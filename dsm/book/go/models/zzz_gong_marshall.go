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
	modelsPackageName := "github.com/fullstack-lang/gong/dsm/book/go/models"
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
		for _, book := range __gong__sortStageSetInstances(stage.Books, stage.Book_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			bookIdent := book.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Book{Name: %s}).Stage(stage)", bookIdent, __gong__toRawStringLiteral(book.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", bookIdent, __gong__toRawStringLiteral(book.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Subtitle = %s", bookIdent, __gong__toRawStringLiteral(book.Subtitle)))
			values.WriteString(fmt.Sprintf("\n\t%s.Authors = %s", bookIdent, __gong__toRawStringLiteral(book.Authors)))
			values.WriteString(fmt.Sprintf("\n\t%s.VersionInfo = %s", bookIdent, __gong__toRawStringLiteral(book.VersionInfo)))
			values.WriteString(fmt.Sprintf("\n\t%s.Introduction = %s", bookIdent, __gong__toRawStringLiteral(book.Introduction)))
			values.WriteString(fmt.Sprintf("\n\t%s.LogoSVG = %s", bookIdent, __gong__toRawStringLiteral(book.LogoSVG)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChaptersNodeExpanded = %t", bookIdent, book.IsChaptersNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", bookIdent, __gong__toRawStringLiteral(book.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", bookIdent, book.IsExpanded))
			if book.LayoutDirection.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = models.%s", bookIdent, book.LayoutDirection.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = 0", bookIdent))
			}
			for _, elem := range book.Chapters {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapters = append(%s.Chapters, %s)", bookIdent, bookIdent, targetIdent))
			}
			for _, elem := range book.ChaptersWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ChaptersWhoseNodeIsExpanded = append(%s.ChaptersWhoseNodeIsExpanded, %s)", bookIdent, bookIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, bookshape := range __gong__sortStageSetInstances(stage.BookShapes, stage.BookShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			bookshapeIdent := bookshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.BookShape{Name: %s}).Stage(stage)", bookshapeIdent, __gong__toRawStringLiteral(bookshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", bookshapeIdent, bookshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", bookshapeIdent, bookshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", bookshapeIdent, bookshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", bookshapeIdent, bookshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", bookshapeIdent, bookshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", bookshapeIdent, bookshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", bookshapeIdent, bookshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", bookshapeIdent, bookshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", bookshapeIdent, bookshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", bookshapeIdent, bookshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", bookshapeIdent, bookshape.IsLayoutDirectionDifferent))
			if bookshape.Book != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := bookshape.Book.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Book = %s", bookshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, chapter := range __gong__sortStageSetInstances(stage.Chapters, stage.Chapter_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			chapterIdent := chapter.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Chapter{Name: %s}).Stage(stage)", chapterIdent, __gong__toRawStringLiteral(chapter.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", chapterIdent, __gong__toRawStringLiteral(chapter.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.PrefixCode = %s", chapterIdent, __gong__toRawStringLiteral(chapter.PrefixCode)))
			values.WriteString(fmt.Sprintf("\n\t%s.Summary = %s", chapterIdent, __gong__toRawStringLiteral(chapter.Summary)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsParagraphsNodeExpanded = %t", chapterIdent, chapter.IsParagraphsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsImagesNodeExpanded = %t", chapterIdent, chapter.IsImagesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubChaptersNodeExpanded = %t", chapterIdent, chapter.IsSubChaptersNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", chapterIdent, __gong__toRawStringLiteral(chapter.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", chapterIdent, chapter.IsExpanded))
			if chapter.LayoutDirection.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = models.%s", chapterIdent, chapter.LayoutDirection.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = 0", chapterIdent))
			}
			for _, elem := range chapter.Paragraphs {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraphs = append(%s.Paragraphs, %s)", chapterIdent, chapterIdent, targetIdent))
			}
			for _, elem := range chapter.Images {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Images = append(%s.Images, %s)", chapterIdent, chapterIdent, targetIdent))
			}
			for _, elem := range chapter.SubChapters {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubChapters = append(%s.SubChapters, %s)", chapterIdent, chapterIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, chaptershape := range __gong__sortStageSetInstances(stage.ChapterShapes, stage.ChapterShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			chaptershapeIdent := chaptershape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ChapterShape{Name: %s}).Stage(stage)", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", chaptershapeIdent, chaptershape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", chaptershapeIdent, chaptershape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", chaptershapeIdent, chaptershape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", chaptershapeIdent, chaptershape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", chaptershapeIdent, chaptershape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", chaptershapeIdent, chaptershape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", chaptershapeIdent, chaptershape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", chaptershapeIdent, chaptershape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", chaptershapeIdent, chaptershape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", chaptershapeIdent, chaptershape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", chaptershapeIdent, chaptershape.IsLayoutDirectionDifferent))
			if chaptershape.Chapter != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := chaptershape.Chapter.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapter = %s", chaptershapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagrambook := range __gong__sortStageSetInstances(stage.DiagramBooks, stage.DiagramBook_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			diagrambookIdent := diagrambook.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DiagramBook{Name: %s}).Stage(stage)", diagrambookIdent, __gong__toRawStringLiteral(diagrambook.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagrambookIdent, __gong__toRawStringLiteral(diagrambook.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", diagrambookIdent, __gong__toRawStringLiteral(diagrambook.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagrambookIdent, __gong__toRawStringLiteral(diagrambook.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagrambookIdent, diagrambook.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", diagrambookIdent, diagrambook.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable_ = %t", diagrambookIdent, diagrambook.IsEditable_))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPrefix = %t", diagrambookIdent, diagrambook.IsShowPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPivotCorrespondences = %t", diagrambookIdent, diagrambook.IsShowPivotCorrespondences))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInAutoLayoutMode = %t", diagrambookIdent, diagrambook.IsInAutoLayoutMode))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagrambookIdent, diagrambook.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagrambookIdent, diagrambook.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxWidth = %f", diagrambookIdent, diagrambook.DefaultBoxWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxHeigth = %f", diagrambookIdent, diagrambook.DefaultBoxHeigth))
			values.WriteString(fmt.Sprintf("\n\t%s.IsBooksNodeExpanded = %t", diagrambookIdent, diagrambook.IsBooksNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChaptersNodeExpanded = %t", diagrambookIdent, diagrambook.IsChaptersNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsParagraphsNodeExpanded = %t", diagrambookIdent, diagrambook.IsParagraphsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsImagesNodeExpanded = %t", diagrambookIdent, diagrambook.IsImagesNodeExpanded))
			for _, elem := range diagrambook.Books {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Books = append(%s.Books, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Book_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Book_Shapes = append(%s.Book_Shapes, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Chapters {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapters = append(%s.Chapters, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Chapter_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapter_Shapes = append(%s.Chapter_Shapes, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Paragraphs {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraphs = append(%s.Paragraphs, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Paragraph_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraph_Shapes = append(%s.Paragraph_Shapes, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Images {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Images = append(%s.Images, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Image_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Image_Shapes = append(%s.Image_Shapes, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, image := range __gong__sortStageSetInstances(stage.Images, stage.Image_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			imageIdent := image.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Image{Name: %s}).Stage(stage)", imageIdent, __gong__toRawStringLiteral(image.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", imageIdent, __gong__toRawStringLiteral(image.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Caption = %s", imageIdent, __gong__toRawStringLiteral(image.Caption)))
			if image.Format.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Format = models.%s", imageIdent, image.Format.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Format = \"\"", imageIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.SvgContent = %s", imageIdent, __gong__toRawStringLiteral(image.SvgContent)))
			values.WriteString(fmt.Sprintf("\n\t%s.Base64Content = %s", imageIdent, __gong__toRawStringLiteral(image.Base64Content)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", imageIdent, __gong__toRawStringLiteral(image.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", imageIdent, image.IsExpanded))
		}
	}
	if stage != nil {
		for _, imageshape := range __gong__sortStageSetInstances(stage.ImageShapes, stage.ImageShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			imageshapeIdent := imageshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ImageShape{Name: %s}).Stage(stage)", imageshapeIdent, __gong__toRawStringLiteral(imageshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", imageshapeIdent, imageshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", imageshapeIdent, imageshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", imageshapeIdent, imageshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", imageshapeIdent, imageshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", imageshapeIdent, imageshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", imageshapeIdent, imageshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", imageshapeIdent, imageshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", imageshapeIdent, imageshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", imageshapeIdent, imageshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", imageshapeIdent, imageshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", imageshapeIdent, imageshape.IsLayoutDirectionDifferent))
			if imageshape.Image != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := imageshape.Image.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Image = %s", imageshapeIdent, targetIdent))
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
			values.WriteString(fmt.Sprintf("\n\t%s.IsBooksNodeExpanded = %t", libraryIdent, library.IsBooksNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsImagesNodeExpanded = %t", libraryIdent, library.IsImagesNodeExpanded))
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
			for _, elem := range library.Books {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Books = append(%s.Books, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Images {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Images = append(%s.Images, %s)", libraryIdent, libraryIdent, targetIdent))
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
			for _, elem := range library.BooksWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BooksWhoseNodeIsExpanded = append(%s.BooksWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ImagesWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ImagesWhoseNodeIsExpanded = append(%s.ImagesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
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
		for _, paragraph := range __gong__sortStageSetInstances(stage.Paragraphs, stage.Paragraph_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			paragraphIdent := paragraph.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Paragraph{Name: %s}).Stage(stage)", paragraphIdent, __gong__toRawStringLiteral(paragraph.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", paragraphIdent, __gong__toRawStringLiteral(paragraph.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowNameInMarkdown = %t", paragraphIdent, paragraph.IsShowNameInMarkdown))
			if paragraph.Style.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Style = models.%s", paragraphIdent, paragraph.Style.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Style = \"\"", paragraphIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.MarkdownText = %s", paragraphIdent, __gong__toRawStringLiteral(paragraph.MarkdownText)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsImagesNodeExpanded = %t", paragraphIdent, paragraph.IsImagesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", paragraphIdent, __gong__toRawStringLiteral(paragraph.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", paragraphIdent, paragraph.IsExpanded))
			if paragraph.LayoutDirection.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = models.%s", paragraphIdent, paragraph.LayoutDirection.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = 0", paragraphIdent))
			}
			for _, elem := range paragraph.Images {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Images = append(%s.Images, %s)", paragraphIdent, paragraphIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, paragraphshape := range __gong__sortStageSetInstances(stage.ParagraphShapes, stage.ParagraphShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			paragraphshapeIdent := paragraphshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ParagraphShape{Name: %s}).Stage(stage)", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", paragraphshapeIdent, paragraphshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", paragraphshapeIdent, paragraphshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", paragraphshapeIdent, paragraphshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", paragraphshapeIdent, paragraphshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", paragraphshapeIdent, paragraphshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", paragraphshapeIdent, paragraphshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", paragraphshapeIdent, paragraphshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", paragraphshapeIdent, paragraphshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", paragraphshapeIdent, paragraphshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", paragraphshapeIdent, paragraphshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", paragraphshapeIdent, paragraphshape.IsLayoutDirectionDifferent))
			if paragraphshape.Paragraph != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := paragraphshape.Paragraph.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraph = %s", paragraphshapeIdent, targetIdent))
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
go run github.com/fullstack-lang/gong/dsm/book/go/models/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/dsm/book/go/models"%s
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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/dsm/book/go/models" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/dsm/book/go/models\"", fmt.Sprintf("%q", modelsPackageName))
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
	ident := gong_runtime.FormatExportIdentifier("book", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_book.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_book.go")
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
	managedFiles["stage_book.go"] = true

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
	managedFiles["stage_book.go"] = true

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
	return "stage_book.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_book.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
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
	files["stage_book.go"] = []byte(code)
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
// suitable for directory-based module persistence (exposing StageBook).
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
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_book.go", existingFileBytes) {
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
		for _, book := range __gong__sortStageSetInstances(stage.Books, stage.Book_stagedOrder) {
			if stage.IsExternalInstance(book) {
				continue
			}
			bookIdent := strings.Replace(book.GongGetIdentifier(stage), "__models__", "__book__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(book)
				stage.RecordKnownExport(expIdent, "Book", book.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &book.Book{Name: %s}", expIdent, __gong__toRawStringLiteral(book.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", bookIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.Book{Name: %s}).Stage(stage)", bookIdent, __gong__toRawStringLiteral(book.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", bookIdent, __gong__toRawStringLiteral(book.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Subtitle = %s", bookIdent, __gong__toRawStringLiteral(book.Subtitle)))
			values.WriteString(fmt.Sprintf("\n\t%s.Authors = %s", bookIdent, __gong__toRawStringLiteral(book.Authors)))
			values.WriteString(fmt.Sprintf("\n\t%s.VersionInfo = %s", bookIdent, __gong__toRawStringLiteral(book.VersionInfo)))
			values.WriteString(fmt.Sprintf("\n\t%s.Introduction = %s", bookIdent, __gong__toRawStringLiteral(book.Introduction)))
			values.WriteString(fmt.Sprintf("\n\t%s.LogoSVG = %s", bookIdent, __gong__toRawStringLiteral(book.LogoSVG)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChaptersNodeExpanded = %t", bookIdent, book.IsChaptersNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", bookIdent, __gong__toRawStringLiteral(book.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", bookIdent, book.IsExpanded))
			if book.LayoutDirection.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = book.%s", bookIdent, book.LayoutDirection.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = 0", bookIdent))
			}
			for _, elem := range book.Chapters {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapters = append(%s.Chapters, %s)", bookIdent, bookIdent, targetIdent))
			}
			for _, elem := range book.ChaptersWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ChaptersWhoseNodeIsExpanded = append(%s.ChaptersWhoseNodeIsExpanded, %s)", bookIdent, bookIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, bookshape := range __gong__sortStageSetInstances(stage.BookShapes, stage.BookShape_stagedOrder) {
			if stage.IsExternalInstance(bookshape) {
				continue
			}
			bookshapeIdent := strings.Replace(bookshape.GongGetIdentifier(stage), "__models__", "__book__", 1)
			isInstExported := stage.IsForcedExportInstance(bookshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(bookshape)
				stage.RecordKnownExport(expIdent, "BookShape", bookshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &book.BookShape{Name: %s}", expIdent, __gong__toRawStringLiteral(bookshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", bookshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.BookShape{Name: %s}).Stage(stage)", bookshapeIdent, __gong__toRawStringLiteral(bookshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", bookshapeIdent, bookshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", bookshapeIdent, bookshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", bookshapeIdent, bookshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", bookshapeIdent, bookshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", bookshapeIdent, bookshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", bookshapeIdent, bookshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", bookshapeIdent, bookshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", bookshapeIdent, bookshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", bookshapeIdent, bookshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", bookshapeIdent, bookshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", bookshapeIdent, __gong__toRawStringLiteral(bookshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", bookshapeIdent, bookshape.IsLayoutDirectionDifferent))
			if bookshape.Book != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(bookshape.Book); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(bookshape.Book)
				} else {
					targetIdent = strings.Replace(bookshape.Book.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Book = %s", bookshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, chapter := range __gong__sortStageSetInstances(stage.Chapters, stage.Chapter_stagedOrder) {
			if stage.IsExternalInstance(chapter) {
				continue
			}
			chapterIdent := strings.Replace(chapter.GongGetIdentifier(stage), "__models__", "__book__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(chapter)
				stage.RecordKnownExport(expIdent, "Chapter", chapter.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &book.Chapter{Name: %s}", expIdent, __gong__toRawStringLiteral(chapter.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", chapterIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.Chapter{Name: %s}).Stage(stage)", chapterIdent, __gong__toRawStringLiteral(chapter.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", chapterIdent, __gong__toRawStringLiteral(chapter.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.PrefixCode = %s", chapterIdent, __gong__toRawStringLiteral(chapter.PrefixCode)))
			values.WriteString(fmt.Sprintf("\n\t%s.Summary = %s", chapterIdent, __gong__toRawStringLiteral(chapter.Summary)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsParagraphsNodeExpanded = %t", chapterIdent, chapter.IsParagraphsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsImagesNodeExpanded = %t", chapterIdent, chapter.IsImagesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubChaptersNodeExpanded = %t", chapterIdent, chapter.IsSubChaptersNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", chapterIdent, __gong__toRawStringLiteral(chapter.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", chapterIdent, chapter.IsExpanded))
			if chapter.LayoutDirection.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = book.%s", chapterIdent, chapter.LayoutDirection.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = 0", chapterIdent))
			}
			for _, elem := range chapter.Paragraphs {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraphs = append(%s.Paragraphs, %s)", chapterIdent, chapterIdent, targetIdent))
			}
			for _, elem := range chapter.Images {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Images = append(%s.Images, %s)", chapterIdent, chapterIdent, targetIdent))
			}
			for _, elem := range chapter.SubChapters {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubChapters = append(%s.SubChapters, %s)", chapterIdent, chapterIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, chaptershape := range __gong__sortStageSetInstances(stage.ChapterShapes, stage.ChapterShape_stagedOrder) {
			if stage.IsExternalInstance(chaptershape) {
				continue
			}
			chaptershapeIdent := strings.Replace(chaptershape.GongGetIdentifier(stage), "__models__", "__book__", 1)
			isInstExported := stage.IsForcedExportInstance(chaptershape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(chaptershape)
				stage.RecordKnownExport(expIdent, "ChapterShape", chaptershape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &book.ChapterShape{Name: %s}", expIdent, __gong__toRawStringLiteral(chaptershape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", chaptershapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.ChapterShape{Name: %s}).Stage(stage)", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", chaptershapeIdent, chaptershape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", chaptershapeIdent, chaptershape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", chaptershapeIdent, chaptershape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", chaptershapeIdent, chaptershape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", chaptershapeIdent, chaptershape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", chaptershapeIdent, chaptershape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", chaptershapeIdent, chaptershape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", chaptershapeIdent, chaptershape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", chaptershapeIdent, chaptershape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", chaptershapeIdent, chaptershape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", chaptershapeIdent, chaptershape.IsLayoutDirectionDifferent))
			if chaptershape.Chapter != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(chaptershape.Chapter); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(chaptershape.Chapter)
				} else {
					targetIdent = strings.Replace(chaptershape.Chapter.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapter = %s", chaptershapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagrambook := range __gong__sortStageSetInstances(stage.DiagramBooks, stage.DiagramBook_stagedOrder) {
			if stage.IsExternalInstance(diagrambook) {
				continue
			}
			diagrambookIdent := strings.Replace(diagrambook.GongGetIdentifier(stage), "__models__", "__book__", 1)
			isInstExported := stage.IsForcedExportInstance(diagrambook)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(diagrambook)
				stage.RecordKnownExport(expIdent, "DiagramBook", diagrambook.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &book.DiagramBook{Name: %s}", expIdent, __gong__toRawStringLiteral(diagrambook.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", diagrambookIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.DiagramBook{Name: %s}).Stage(stage)", diagrambookIdent, __gong__toRawStringLiteral(diagrambook.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagrambookIdent, __gong__toRawStringLiteral(diagrambook.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", diagrambookIdent, __gong__toRawStringLiteral(diagrambook.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagrambookIdent, __gong__toRawStringLiteral(diagrambook.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagrambookIdent, diagrambook.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", diagrambookIdent, diagrambook.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable_ = %t", diagrambookIdent, diagrambook.IsEditable_))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPrefix = %t", diagrambookIdent, diagrambook.IsShowPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPivotCorrespondences = %t", diagrambookIdent, diagrambook.IsShowPivotCorrespondences))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInAutoLayoutMode = %t", diagrambookIdent, diagrambook.IsInAutoLayoutMode))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagrambookIdent, diagrambook.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagrambookIdent, diagrambook.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxWidth = %f", diagrambookIdent, diagrambook.DefaultBoxWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxHeigth = %f", diagrambookIdent, diagrambook.DefaultBoxHeigth))
			values.WriteString(fmt.Sprintf("\n\t%s.IsBooksNodeExpanded = %t", diagrambookIdent, diagrambook.IsBooksNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChaptersNodeExpanded = %t", diagrambookIdent, diagrambook.IsChaptersNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsParagraphsNodeExpanded = %t", diagrambookIdent, diagrambook.IsParagraphsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsImagesNodeExpanded = %t", diagrambookIdent, diagrambook.IsImagesNodeExpanded))
			for _, elem := range diagrambook.Books {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Books = append(%s.Books, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Book_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Book_Shapes = append(%s.Book_Shapes, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Chapters {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapters = append(%s.Chapters, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Chapter_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapter_Shapes = append(%s.Chapter_Shapes, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Paragraphs {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraphs = append(%s.Paragraphs, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Paragraph_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraph_Shapes = append(%s.Paragraph_Shapes, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Images {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Images = append(%s.Images, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Image_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Image_Shapes = append(%s.Image_Shapes, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, image := range __gong__sortStageSetInstances(stage.Images, stage.Image_stagedOrder) {
			if stage.IsExternalInstance(image) {
				continue
			}
			imageIdent := strings.Replace(image.GongGetIdentifier(stage), "__models__", "__book__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(image)
				stage.RecordKnownExport(expIdent, "Image", image.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &book.Image{Name: %s}", expIdent, __gong__toRawStringLiteral(image.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", imageIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.Image{Name: %s}).Stage(stage)", imageIdent, __gong__toRawStringLiteral(image.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", imageIdent, __gong__toRawStringLiteral(image.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Caption = %s", imageIdent, __gong__toRawStringLiteral(image.Caption)))
			if image.Format.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Format = book.%s", imageIdent, image.Format.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Format = \"\"", imageIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.SvgContent = %s", imageIdent, __gong__toRawStringLiteral(image.SvgContent)))
			values.WriteString(fmt.Sprintf("\n\t%s.Base64Content = %s", imageIdent, __gong__toRawStringLiteral(image.Base64Content)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", imageIdent, __gong__toRawStringLiteral(image.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", imageIdent, image.IsExpanded))
		}
	}
	if stage != nil {
		for _, imageshape := range __gong__sortStageSetInstances(stage.ImageShapes, stage.ImageShape_stagedOrder) {
			if stage.IsExternalInstance(imageshape) {
				continue
			}
			imageshapeIdent := strings.Replace(imageshape.GongGetIdentifier(stage), "__models__", "__book__", 1)
			isInstExported := stage.IsForcedExportInstance(imageshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(imageshape)
				stage.RecordKnownExport(expIdent, "ImageShape", imageshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &book.ImageShape{Name: %s}", expIdent, __gong__toRawStringLiteral(imageshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", imageshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.ImageShape{Name: %s}).Stage(stage)", imageshapeIdent, __gong__toRawStringLiteral(imageshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", imageshapeIdent, imageshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", imageshapeIdent, imageshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", imageshapeIdent, imageshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", imageshapeIdent, imageshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", imageshapeIdent, imageshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", imageshapeIdent, imageshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", imageshapeIdent, imageshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", imageshapeIdent, imageshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", imageshapeIdent, imageshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", imageshapeIdent, imageshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", imageshapeIdent, __gong__toRawStringLiteral(imageshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", imageshapeIdent, imageshape.IsLayoutDirectionDifferent))
			if imageshape.Image != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(imageshape.Image); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(imageshape.Image)
				} else {
					targetIdent = strings.Replace(imageshape.Image.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Image = %s", imageshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, library := range __gong__sortStageSetInstances(stage.Librarys, stage.Library_stagedOrder) {
			if stage.IsExternalInstance(library) {
				continue
			}
			libraryIdent := strings.Replace(library.GongGetIdentifier(stage), "__models__", "__book__", 1)
			isInstExported := stage.IsForcedExportInstance(library)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(library)
				stage.RecordKnownExport(expIdent, "Library", library.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &book.Library{Name: %s}", expIdent, __gong__toRawStringLiteral(library.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", libraryIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.Library{Name: %s}).Stage(stage)", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", libraryIdent, __gong__toRawStringLiteral(library.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", libraryIdent, __gong__toRawStringLiteral(library.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", libraryIdent, library.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRootLibrary = %t", libraryIdent, library.IsRootLibrary))
			values.WriteString(fmt.Sprintf("\n\t%s.NbPixPerCharacter = %f", libraryIdent, library.NbPixPerCharacter))
			values.WriteString(fmt.Sprintf("\n\t%s.LogoSVGFile = %s", libraryIdent, __gong__toRawStringLiteral(library.LogoSVGFile)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubLibrariesNodeExpanded = %t", libraryIdent, library.IsSubLibrariesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsBooksNodeExpanded = %t", libraryIdent, library.IsBooksNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsImagesNodeExpanded = %t", libraryIdent, library.IsImagesNodeExpanded))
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibraries = append(%s.SubLibraries, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Books {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Books = append(%s.Books, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Images {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Images = append(%s.Images, %s)", libraryIdent, libraryIdent, targetIdent))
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibrariesWhoseNodeIsExpanded = append(%s.SubLibrariesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.BooksWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.BooksWhoseNodeIsExpanded = append(%s.BooksWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ImagesWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ImagesWhoseNodeIsExpanded = append(%s.ImagesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramsWhoseNodeIsExpanded = append(%s.DiagramsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, paragraph := range __gong__sortStageSetInstances(stage.Paragraphs, stage.Paragraph_stagedOrder) {
			if stage.IsExternalInstance(paragraph) {
				continue
			}
			paragraphIdent := strings.Replace(paragraph.GongGetIdentifier(stage), "__models__", "__book__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(paragraph)
				stage.RecordKnownExport(expIdent, "Paragraph", paragraph.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &book.Paragraph{Name: %s}", expIdent, __gong__toRawStringLiteral(paragraph.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", paragraphIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.Paragraph{Name: %s}).Stage(stage)", paragraphIdent, __gong__toRawStringLiteral(paragraph.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", paragraphIdent, __gong__toRawStringLiteral(paragraph.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowNameInMarkdown = %t", paragraphIdent, paragraph.IsShowNameInMarkdown))
			if paragraph.Style.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Style = book.%s", paragraphIdent, paragraph.Style.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Style = \"\"", paragraphIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.MarkdownText = %s", paragraphIdent, __gong__toRawStringLiteral(paragraph.MarkdownText)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsImagesNodeExpanded = %t", paragraphIdent, paragraph.IsImagesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", paragraphIdent, __gong__toRawStringLiteral(paragraph.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", paragraphIdent, paragraph.IsExpanded))
			if paragraph.LayoutDirection.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = book.%s", paragraphIdent, paragraph.LayoutDirection.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = 0", paragraphIdent))
			}
			for _, elem := range paragraph.Images {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Images = append(%s.Images, %s)", paragraphIdent, paragraphIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, paragraphshape := range __gong__sortStageSetInstances(stage.ParagraphShapes, stage.ParagraphShape_stagedOrder) {
			if stage.IsExternalInstance(paragraphshape) {
				continue
			}
			paragraphshapeIdent := strings.Replace(paragraphshape.GongGetIdentifier(stage), "__models__", "__book__", 1)
			isInstExported := stage.IsForcedExportInstance(paragraphshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(paragraphshape)
				stage.RecordKnownExport(expIdent, "ParagraphShape", paragraphshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &book.ParagraphShape{Name: %s}", expIdent, __gong__toRawStringLiteral(paragraphshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", paragraphshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.ParagraphShape{Name: %s}).Stage(stage)", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", paragraphshapeIdent, paragraphshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", paragraphshapeIdent, paragraphshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", paragraphshapeIdent, paragraphshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", paragraphshapeIdent, paragraphshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", paragraphshapeIdent, paragraphshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", paragraphshapeIdent, paragraphshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", paragraphshapeIdent, paragraphshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", paragraphshapeIdent, paragraphshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", paragraphshapeIdent, paragraphshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", paragraphshapeIdent, paragraphshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", paragraphshapeIdent, paragraphshape.IsLayoutDirectionDifferent))
			if paragraphshape.Paragraph != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(paragraphshape.Paragraph); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(paragraphshape.Paragraph)
				} else {
					targetIdent = strings.Replace(paragraphshape.Paragraph.GongGetIdentifier(stage), "__models__", "__book__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraph = %s", paragraphshapeIdent, targetIdent))
			}
		}
	}
	validLocalStructs := map[string]bool{"Book": true, "BookShape": true, "Chapter": true, "ChapterShape": true, "DiagramBook": true, "Image": true, "ImageShape": true, "Library": true, "Paragraph": true, "ParagraphShape": true}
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
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *book.%s = nil", ke.ExportIdent, ke.StructName))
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

	book "github.com/fullstack-lang/gong/dsm/book/go/models"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *book.Stage
)%s%s

// StageBook stages objects into stage
func StageBook(stage *book.Stage) {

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
func (book *Book) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := book.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", book.Name)
	case "Subtitle":
		res = __gong__marshallString(ident, "Subtitle", book.Subtitle)
	case "Authors":
		res = __gong__marshallString(ident, "Authors", book.Authors)
	case "VersionInfo":
		res = __gong__marshallString(ident, "VersionInfo", book.VersionInfo)
	case "Introduction":
		res = __gong__marshallString(ident, "Introduction", book.Introduction)
	case "LogoSVG":
		res = __gong__marshallString(ident, "LogoSVG", book.LogoSVG)
	case "IsChaptersNodeExpanded":
		res = __gong__marshallBool(ident, "IsChaptersNodeExpanded", book.IsChaptersNodeExpanded)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", book.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", book.IsExpanded)
	case "LayoutDirection":
		res = __gong__marshallEnumInt(ident, "LayoutDirection", book.LayoutDirection.ToCodeString())

	case "Chapters":
		var sb strings.Builder
		for _, _chapter := range book.Chapters {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Chapters", _chapter.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "IF_to_sources":
		res = ""
	case "ChaptersWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _chapter := range book.ChaptersWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ChaptersWhoseNodeIsExpanded", _chapter.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Book", fieldName)
	}
	return
}

func (bookshape *BookShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := bookshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", bookshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", bookshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", bookshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", bookshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", bookshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", bookshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", bookshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", bookshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", bookshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", bookshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", bookshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", bookshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", bookshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", bookshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", bookshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", bookshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", bookshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", bookshape.IsLayoutDirectionDifferent)

	case "Book":
		if bookshape.Book != nil {
			res = __gong__marshallPointer(ident, "Book", bookshape.Book.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Book", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct BookShape", fieldName)
	}
	return
}

func (chapter *Chapter) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := chapter.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", chapter.Name)
	case "PrefixCode":
		res = __gong__marshallString(ident, "PrefixCode", chapter.PrefixCode)
	case "Summary":
		res = __gong__marshallString(ident, "Summary", chapter.Summary)
	case "IsParagraphsNodeExpanded":
		res = __gong__marshallBool(ident, "IsParagraphsNodeExpanded", chapter.IsParagraphsNodeExpanded)
	case "IsImagesNodeExpanded":
		res = __gong__marshallBool(ident, "IsImagesNodeExpanded", chapter.IsImagesNodeExpanded)
	case "IsSubChaptersNodeExpanded":
		res = __gong__marshallBool(ident, "IsSubChaptersNodeExpanded", chapter.IsSubChaptersNodeExpanded)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", chapter.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", chapter.IsExpanded)
	case "LayoutDirection":
		res = __gong__marshallEnumInt(ident, "LayoutDirection", chapter.LayoutDirection.ToCodeString())

	case "Paragraphs":
		var sb strings.Builder
		for _, _paragraph := range chapter.Paragraphs {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Paragraphs", _paragraph.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Images":
		var sb strings.Builder
		for _, _image := range chapter.Images {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Images", _image.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SubChapters":
		var sb strings.Builder
		for _, _chapter := range chapter.SubChapters {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubChapters", _chapter.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "IF_to_sources":
		res = ""
	default:
		log.Panicf("Unknown field %s for Gongstruct Chapter", fieldName)
	}
	return
}

func (chaptershape *ChapterShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := chaptershape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", chaptershape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", chaptershape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", chaptershape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", chaptershape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", chaptershape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", chaptershape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", chaptershape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", chaptershape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", chaptershape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", chaptershape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", chaptershape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", chaptershape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", chaptershape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", chaptershape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", chaptershape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", chaptershape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", chaptershape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", chaptershape.IsLayoutDirectionDifferent)

	case "Chapter":
		if chaptershape.Chapter != nil {
			res = __gong__marshallPointer(ident, "Chapter", chaptershape.Chapter.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Chapter", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct ChapterShape", fieldName)
	}
	return
}

func (diagrambook *DiagramBook) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := diagrambook.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", diagrambook.Name)
	case "Description":
		res = __gong__marshallString(ident, "Description", diagrambook.Description)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", diagrambook.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", diagrambook.IsExpanded)
	case "IsChecked":
		res = __gong__marshallBool(ident, "IsChecked", diagrambook.IsChecked)
	case "IsEditable_":
		res = __gong__marshallBool(ident, "IsEditable_", diagrambook.IsEditable_)
	case "IsShowPrefix":
		res = __gong__marshallBool(ident, "IsShowPrefix", diagrambook.IsShowPrefix)
	case "IsShowPivotCorrespondences":
		res = __gong__marshallBool(ident, "IsShowPivotCorrespondences", diagrambook.IsShowPivotCorrespondences)
	case "IsInAutoLayoutMode":
		res = __gong__marshallBool(ident, "IsInAutoLayoutMode", diagrambook.IsInAutoLayoutMode)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", diagrambook.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", diagrambook.Height)
	case "DefaultBoxWidth":
		res = __gong__marshallFloat(ident, "DefaultBoxWidth", diagrambook.DefaultBoxWidth)
	case "DefaultBoxHeigth":
		res = __gong__marshallFloat(ident, "DefaultBoxHeigth", diagrambook.DefaultBoxHeigth)
	case "IsBooksNodeExpanded":
		res = __gong__marshallBool(ident, "IsBooksNodeExpanded", diagrambook.IsBooksNodeExpanded)
	case "IsChaptersNodeExpanded":
		res = __gong__marshallBool(ident, "IsChaptersNodeExpanded", diagrambook.IsChaptersNodeExpanded)
	case "IsParagraphsNodeExpanded":
		res = __gong__marshallBool(ident, "IsParagraphsNodeExpanded", diagrambook.IsParagraphsNodeExpanded)
	case "IsImagesNodeExpanded":
		res = __gong__marshallBool(ident, "IsImagesNodeExpanded", diagrambook.IsImagesNodeExpanded)

	case "Books":
		var sb strings.Builder
		for _, _book := range diagrambook.Books {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Books", _book.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Book_Shapes":
		var sb strings.Builder
		for _, _bookshape := range diagrambook.Book_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Book_Shapes", _bookshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Chapters":
		var sb strings.Builder
		for _, _chapter := range diagrambook.Chapters {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Chapters", _chapter.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Chapter_Shapes":
		var sb strings.Builder
		for _, _chaptershape := range diagrambook.Chapter_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Chapter_Shapes", _chaptershape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Paragraphs":
		var sb strings.Builder
		for _, _paragraph := range diagrambook.Paragraphs {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Paragraphs", _paragraph.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Paragraph_Shapes":
		var sb strings.Builder
		for _, _paragraphshape := range diagrambook.Paragraph_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Paragraph_Shapes", _paragraphshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Images":
		var sb strings.Builder
		for _, _image := range diagrambook.Images {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Images", _image.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Image_Shapes":
		var sb strings.Builder
		for _, _imageshape := range diagrambook.Image_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Image_Shapes", _imageshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct DiagramBook", fieldName)
	}
	return
}

func (image *Image) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := image.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", image.Name)
	case "Caption":
		res = __gong__marshallString(ident, "Caption", image.Caption)
	case "Format":
		res = __gong__marshallEnumString(ident, "Format", image.Format.ToCodeString())
	case "SvgContent":
		res = __gong__marshallString(ident, "SvgContent", image.SvgContent)
	case "Base64Content":
		res = __gong__marshallString(ident, "Base64Content", image.Base64Content)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", image.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", image.IsExpanded)

	case "IF_to_sources":
		res = ""
	default:
		log.Panicf("Unknown field %s for Gongstruct Image", fieldName)
	}
	return
}

func (imageshape *ImageShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := imageshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", imageshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", imageshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", imageshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", imageshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", imageshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", imageshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", imageshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", imageshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", imageshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", imageshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", imageshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", imageshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", imageshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", imageshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", imageshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", imageshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", imageshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", imageshape.IsLayoutDirectionDifferent)

	case "Image":
		if imageshape.Image != nil {
			res = __gong__marshallPointer(ident, "Image", imageshape.Image.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Image", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct ImageShape", fieldName)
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
	case "IsBooksNodeExpanded":
		res = __gong__marshallBool(ident, "IsBooksNodeExpanded", library.IsBooksNodeExpanded)
	case "IsImagesNodeExpanded":
		res = __gong__marshallBool(ident, "IsImagesNodeExpanded", library.IsImagesNodeExpanded)
	case "IsDiagramsNodeExpanded":
		res = __gong__marshallBool(ident, "IsDiagramsNodeExpanded", library.IsDiagramsNodeExpanded)

	case "SubLibraries":
		var sb strings.Builder
		for _, _library := range library.SubLibraries {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubLibraries", _library.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Books":
		var sb strings.Builder
		for _, _book := range library.Books {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Books", _book.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Images":
		var sb strings.Builder
		for _, _image := range library.Images {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Images", _image.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Diagrams":
		var sb strings.Builder
		for _, _diagrambook := range library.Diagrams {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Diagrams", _diagrambook.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SubLibrariesWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubLibrariesWhoseNodeIsExpanded", _library.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "BooksWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _book := range library.BooksWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "BooksWhoseNodeIsExpanded", _book.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ImagesWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _image := range library.ImagesWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ImagesWhoseNodeIsExpanded", _image.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DiagramsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _diagrambook := range library.DiagramsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DiagramsWhoseNodeIsExpanded", _diagrambook.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Library", fieldName)
	}
	return
}

func (paragraph *Paragraph) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := paragraph.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", paragraph.Name)
	case "IsShowNameInMarkdown":
		res = __gong__marshallBool(ident, "IsShowNameInMarkdown", paragraph.IsShowNameInMarkdown)
	case "Style":
		res = __gong__marshallEnumString(ident, "Style", paragraph.Style.ToCodeString())
	case "MarkdownText":
		res = __gong__marshallString(ident, "MarkdownText", paragraph.MarkdownText)
	case "IsImagesNodeExpanded":
		res = __gong__marshallBool(ident, "IsImagesNodeExpanded", paragraph.IsImagesNodeExpanded)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", paragraph.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", paragraph.IsExpanded)
	case "LayoutDirection":
		res = __gong__marshallEnumInt(ident, "LayoutDirection", paragraph.LayoutDirection.ToCodeString())

	case "Images":
		var sb strings.Builder
		for _, _image := range paragraph.Images {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Images", _image.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "IF_to_sources":
		res = ""
	default:
		log.Panicf("Unknown field %s for Gongstruct Paragraph", fieldName)
	}
	return
}

func (paragraphshape *ParagraphShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := paragraphshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", paragraphshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", paragraphshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", paragraphshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", paragraphshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", paragraphshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", paragraphshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", paragraphshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", paragraphshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", paragraphshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", paragraphshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", paragraphshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", paragraphshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", paragraphshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", paragraphshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", paragraphshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", paragraphshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", paragraphshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", paragraphshape.IsLayoutDirectionDifferent)

	case "Paragraph":
		if paragraphshape.Paragraph != nil {
			res = __gong__marshallPointer(ident, "Paragraph", paragraphshape.Paragraph.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Paragraph", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct ParagraphShape", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (book *Book) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(book.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(book.GongMarshallField(stage, "Subtitle"))
		initializerStatements.WriteString(book.GongMarshallField(stage, "Authors"))
		initializerStatements.WriteString(book.GongMarshallField(stage, "VersionInfo"))
		initializerStatements.WriteString(book.GongMarshallField(stage, "Introduction"))
		initializerStatements.WriteString(book.GongMarshallField(stage, "LogoSVG"))
		pointersInitializesStatements.WriteString(book.GongMarshallField(stage, "Chapters"))
		initializerStatements.WriteString(book.GongMarshallField(stage, "IsChaptersNodeExpanded"))
		pointersInitializesStatements.WriteString(book.GongMarshallField(stage, "ChaptersWhoseNodeIsExpanded"))
		initializerStatements.WriteString(book.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(book.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(book.GongMarshallField(stage, "LayoutDirection"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (bookshape *BookShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(bookshape.GongMarshallField(stage, "Book"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(bookshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (chapter *Chapter) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(chapter.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(chapter.GongMarshallField(stage, "PrefixCode"))
		initializerStatements.WriteString(chapter.GongMarshallField(stage, "Summary"))
		pointersInitializesStatements.WriteString(chapter.GongMarshallField(stage, "Paragraphs"))
		pointersInitializesStatements.WriteString(chapter.GongMarshallField(stage, "Images"))
		pointersInitializesStatements.WriteString(chapter.GongMarshallField(stage, "SubChapters"))
		initializerStatements.WriteString(chapter.GongMarshallField(stage, "IsParagraphsNodeExpanded"))
		initializerStatements.WriteString(chapter.GongMarshallField(stage, "IsImagesNodeExpanded"))
		initializerStatements.WriteString(chapter.GongMarshallField(stage, "IsSubChaptersNodeExpanded"))
		initializerStatements.WriteString(chapter.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(chapter.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(chapter.GongMarshallField(stage, "LayoutDirection"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (chaptershape *ChapterShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(chaptershape.GongMarshallField(stage, "Chapter"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(chaptershape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (diagrambook *DiagramBook) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "IsChecked"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "IsEditable_"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "IsShowPrefix"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "IsShowPivotCorrespondences"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "IsInAutoLayoutMode"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "DefaultBoxWidth"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "DefaultBoxHeigth"))
		pointersInitializesStatements.WriteString(diagrambook.GongMarshallField(stage, "Books"))
		pointersInitializesStatements.WriteString(diagrambook.GongMarshallField(stage, "Book_Shapes"))
		pointersInitializesStatements.WriteString(diagrambook.GongMarshallField(stage, "Chapters"))
		pointersInitializesStatements.WriteString(diagrambook.GongMarshallField(stage, "Chapter_Shapes"))
		pointersInitializesStatements.WriteString(diagrambook.GongMarshallField(stage, "Paragraphs"))
		pointersInitializesStatements.WriteString(diagrambook.GongMarshallField(stage, "Paragraph_Shapes"))
		pointersInitializesStatements.WriteString(diagrambook.GongMarshallField(stage, "Images"))
		pointersInitializesStatements.WriteString(diagrambook.GongMarshallField(stage, "Image_Shapes"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "IsBooksNodeExpanded"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "IsChaptersNodeExpanded"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "IsParagraphsNodeExpanded"))
		initializerStatements.WriteString(diagrambook.GongMarshallField(stage, "IsImagesNodeExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (image *Image) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(image.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(image.GongMarshallField(stage, "Caption"))
		initializerStatements.WriteString(image.GongMarshallField(stage, "Format"))
		initializerStatements.WriteString(image.GongMarshallField(stage, "SvgContent"))
		initializerStatements.WriteString(image.GongMarshallField(stage, "Base64Content"))
		initializerStatements.WriteString(image.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(image.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (imageshape *ImageShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(imageshape.GongMarshallField(stage, "Image"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(imageshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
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
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "Books"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "Images"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "Diagrams"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsRootLibrary"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "NbPixPerCharacter"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "LogoSVGFile"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsSubLibrariesNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SubLibrariesWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsBooksNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "BooksWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsImagesNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "ImagesWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsDiagramsNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "DiagramsWhoseNodeIsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (paragraph *Paragraph) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(paragraph.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(paragraph.GongMarshallField(stage, "IsShowNameInMarkdown"))
		initializerStatements.WriteString(paragraph.GongMarshallField(stage, "Style"))
		initializerStatements.WriteString(paragraph.GongMarshallField(stage, "MarkdownText"))
		pointersInitializesStatements.WriteString(paragraph.GongMarshallField(stage, "Images"))
		initializerStatements.WriteString(paragraph.GongMarshallField(stage, "IsImagesNodeExpanded"))
		initializerStatements.WriteString(paragraph.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(paragraph.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(paragraph.GongMarshallField(stage, "LayoutDirection"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (paragraphshape *ParagraphShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(paragraphshape.GongMarshallField(stage, "Paragraph"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(paragraphshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
