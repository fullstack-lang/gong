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
	modelsPackageName := "github.com/fullstack-lang/gong/dsm/mmp/go/models"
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

	if stage.BookStage != nil {
		for _, book := range __gong__sortStageSetInstances(stage.BookStage.Books, stage.BookStage.Book_stagedOrder) {
			if lastStageDecl != "BookStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "BookStage"
			}
			bookIdent := strings.Replace(book.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.Book{Name: %s}).Stage(stage.BookStage)", bookIdent, __gong__toRawStringLiteral(book.Name)))
			if lastStageVal != "BookStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "BookStage"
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
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapters = append(%s.Chapters, %s)", bookIdent, bookIdent, targetIdent))
			}
			for _, elem := range book.ChaptersWhoseNodeIsExpanded {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ChaptersWhoseNodeIsExpanded = append(%s.ChaptersWhoseNodeIsExpanded, %s)", bookIdent, bookIdent, targetIdent))
			}
		}
	}
	if stage.BookStage != nil {
		for _, bookshape := range __gong__sortStageSetInstances(stage.BookStage.BookShapes, stage.BookStage.BookShape_stagedOrder) {
			if lastStageDecl != "BookStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "BookStage"
			}
			bookshapeIdent := strings.Replace(bookshape.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.BookShape{Name: %s}).Stage(stage.BookStage)", bookshapeIdent, __gong__toRawStringLiteral(bookshape.Name)))
			if lastStageVal != "BookStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "BookStage"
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
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(bookshape.Book.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Book = %s", bookshapeIdent, targetIdent))
			}
		}
	}
	if stage.BookStage != nil {
		for _, chapter := range __gong__sortStageSetInstances(stage.BookStage.Chapters, stage.BookStage.Chapter_stagedOrder) {
			if lastStageDecl != "BookStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "BookStage"
			}
			chapterIdent := strings.Replace(chapter.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.Chapter{Name: %s}).Stage(stage.BookStage)", chapterIdent, __gong__toRawStringLiteral(chapter.Name)))
			if lastStageVal != "BookStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "BookStage"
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
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraphs = append(%s.Paragraphs, %s)", chapterIdent, chapterIdent, targetIdent))
			}
			for _, elem := range chapter.Images {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Images = append(%s.Images, %s)", chapterIdent, chapterIdent, targetIdent))
			}
			for _, elem := range chapter.SubChapters {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubChapters = append(%s.SubChapters, %s)", chapterIdent, chapterIdent, targetIdent))
			}
		}
	}
	if stage.BookStage != nil {
		for _, chaptershape := range __gong__sortStageSetInstances(stage.BookStage.ChapterShapes, stage.BookStage.ChapterShape_stagedOrder) {
			if lastStageDecl != "BookStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "BookStage"
			}
			chaptershapeIdent := strings.Replace(chaptershape.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.ChapterShape{Name: %s}).Stage(stage.BookStage)", chaptershapeIdent, __gong__toRawStringLiteral(chaptershape.Name)))
			if lastStageVal != "BookStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "BookStage"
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
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(chaptershape.Chapter.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapter = %s", chaptershapeIdent, targetIdent))
			}
		}
	}
	if stage.BookStage != nil {
		for _, diagrambook := range __gong__sortStageSetInstances(stage.BookStage.DiagramBooks, stage.BookStage.DiagramBook_stagedOrder) {
			if lastStageDecl != "BookStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "BookStage"
			}
			diagrambookIdent := strings.Replace(diagrambook.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.DiagramBook{Name: %s}).Stage(stage.BookStage)", diagrambookIdent, __gong__toRawStringLiteral(diagrambook.Name)))
			if lastStageVal != "BookStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "BookStage"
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
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Books = append(%s.Books, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Book_Shapes {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Book_Shapes = append(%s.Book_Shapes, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Chapters {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapters = append(%s.Chapters, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Chapter_Shapes {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapter_Shapes = append(%s.Chapter_Shapes, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Paragraphs {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraphs = append(%s.Paragraphs, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Paragraph_Shapes {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraph_Shapes = append(%s.Paragraph_Shapes, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Images {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Images = append(%s.Images, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
			for _, elem := range diagrambook.Image_Shapes {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Image_Shapes = append(%s.Image_Shapes, %s)", diagrambookIdent, diagrambookIdent, targetIdent))
			}
		}
	}
	if stage.BookStage != nil {
		for _, image := range __gong__sortStageSetInstances(stage.BookStage.Images, stage.BookStage.Image_stagedOrder) {
			if lastStageDecl != "BookStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "BookStage"
			}
			imageIdent := strings.Replace(image.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.Image{Name: %s}).Stage(stage.BookStage)", imageIdent, __gong__toRawStringLiteral(image.Name)))
			if lastStageVal != "BookStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "BookStage"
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
	if stage.BookStage != nil {
		for _, imageshape := range __gong__sortStageSetInstances(stage.BookStage.ImageShapes, stage.BookStage.ImageShape_stagedOrder) {
			if lastStageDecl != "BookStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "BookStage"
			}
			imageshapeIdent := strings.Replace(imageshape.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.ImageShape{Name: %s}).Stage(stage.BookStage)", imageshapeIdent, __gong__toRawStringLiteral(imageshape.Name)))
			if lastStageVal != "BookStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "BookStage"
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
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(imageshape.Image.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Image = %s", imageshapeIdent, targetIdent))
			}
		}
	}
	if stage.BookStage != nil {
		for _, library := range __gong__sortStageSetInstances(stage.BookStage.Librarys, stage.BookStage.Library_stagedOrder) {
			if lastStageDecl != "BookStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "BookStage"
			}
			libraryIdent := strings.Replace(library.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.Library{Name: %s}).Stage(stage.BookStage)", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			if lastStageVal != "BookStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "BookStage"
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
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibraries = append(%s.SubLibraries, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Books {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Books = append(%s.Books, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Images {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Images = append(%s.Images, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Diagrams {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Diagrams = append(%s.Diagrams, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SubLibrariesWhoseNodeIsExpanded {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibrariesWhoseNodeIsExpanded = append(%s.SubLibrariesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.BooksWhoseNodeIsExpanded {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BooksWhoseNodeIsExpanded = append(%s.BooksWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ImagesWhoseNodeIsExpanded {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ImagesWhoseNodeIsExpanded = append(%s.ImagesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DiagramsWhoseNodeIsExpanded {
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramsWhoseNodeIsExpanded = append(%s.DiagramsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
		}
	}
	if stage.BookStage != nil {
		for _, paragraph := range __gong__sortStageSetInstances(stage.BookStage.Paragraphs, stage.BookStage.Paragraph_stagedOrder) {
			if lastStageDecl != "BookStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "BookStage"
			}
			paragraphIdent := strings.Replace(paragraph.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.Paragraph{Name: %s}).Stage(stage.BookStage)", paragraphIdent, __gong__toRawStringLiteral(paragraph.Name)))
			if lastStageVal != "BookStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "BookStage"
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
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Images = append(%s.Images, %s)", paragraphIdent, paragraphIdent, targetIdent))
			}
		}
	}
	if stage.BookStage != nil {
		for _, paragraphshape := range __gong__sortStageSetInstances(stage.BookStage.ParagraphShapes, stage.BookStage.ParagraphShape_stagedOrder) {
			if lastStageDecl != "BookStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "BookStage"
			}
			paragraphshapeIdent := strings.Replace(paragraphshape.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&book.ParagraphShape{Name: %s}).Stage(stage.BookStage)", paragraphshapeIdent, __gong__toRawStringLiteral(paragraphshape.Name)))
			if lastStageVal != "BookStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "BookStage"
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
				if lastStagePtr != "BookStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "BookStage"
				}
				targetIdent := strings.Replace(paragraphshape.Paragraph.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraph = %s", paragraphshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, analysisneed := range __gong__sortStageSetInstances(stage.CaptureStage.AnalysisNeeds, stage.CaptureStage.AnalysisNeed_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			analysisneedIdent := strings.Replace(analysisneed.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.AnalysisNeed{Name: %s}).Stage(stage.CaptureStage)", analysisneedIdent, __gong__toRawStringLiteral(analysisneed.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", analysisneedIdent, __gong__toRawStringLiteral(analysisneed.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", analysisneedIdent, __gong__toRawStringLiteral(analysisneed.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", analysisneedIdent, analysisneed.IsExpanded))
		}
	}
	if stage.CaptureStage != nil {
		for _, concept := range __gong__sortStageSetInstances(stage.CaptureStage.Concepts, stage.CaptureStage.Concept_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			conceptIdent := strings.Replace(concept.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.Concept{Name: %s}).Stage(stage.CaptureStage)", conceptIdent, __gong__toRawStringLiteral(concept.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", conceptIdent, __gong__toRawStringLiteral(concept.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", conceptIdent, __gong__toRawStringLiteral(concept.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", conceptIdent, concept.IsExpanded))
			for _, elem := range concept.Tools {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Tools = append(%s.Tools, %s)", conceptIdent, conceptIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, conceptshape := range __gong__sortStageSetInstances(stage.CaptureStage.ConceptShapes, stage.CaptureStage.ConceptShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			conceptshapeIdent := strings.Replace(conceptshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.ConceptShape{Name: %s}).Stage(stage.CaptureStage)", conceptshapeIdent, __gong__toRawStringLiteral(conceptshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", conceptshapeIdent, __gong__toRawStringLiteral(conceptshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", conceptshapeIdent, conceptshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", conceptshapeIdent, conceptshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", conceptshapeIdent, conceptshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", conceptshapeIdent, conceptshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", conceptshapeIdent, conceptshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", conceptshapeIdent, conceptshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", conceptshapeIdent, conceptshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", conceptshapeIdent, __gong__toRawStringLiteral(conceptshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", conceptshapeIdent, conceptshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", conceptshapeIdent, __gong__toRawStringLiteral(conceptshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", conceptshapeIdent, conceptshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", conceptshapeIdent, conceptshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", conceptshapeIdent, __gong__toRawStringLiteral(conceptshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", conceptshapeIdent, conceptshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", conceptshapeIdent, __gong__toRawStringLiteral(conceptshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", conceptshapeIdent, __gong__toRawStringLiteral(conceptshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", conceptshapeIdent, __gong__toRawStringLiteral(conceptshape.FontColor)))
			if conceptshape.Concept != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(conceptshape.Concept.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concept = %s", conceptshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, concern := range __gong__sortStageSetInstances(stage.CaptureStage.Concerns, stage.CaptureStage.Concern_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			concernIdent := strings.Replace(concern.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.Concern{Name: %s}).Stage(stage.CaptureStage)", concernIdent, __gong__toRawStringLiteral(concern.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", concernIdent, __gong__toRawStringLiteral(concern.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IDAirbus = %s", concernIdent, __gong__toRawStringLiteral(concern.IDAirbus)))
			if concern.Priority.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Priority = capture.%s", concernIdent, concern.Priority.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Priority = \"\"", concernIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", concernIdent, __gong__toRawStringLiteral(concern.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", concernIdent, concern.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", concernIdent, __gong__toRawStringLiteral(concern.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInputsNodeExpanded = %t", concernIdent, concern.IsInputsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsOutputsNodeExpanded = %t", concernIdent, concern.IsOutputsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsWithCompletion = %t", concernIdent, concern.IsWithCompletion))
			if concern.Completion.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Completion = capture.%s", concernIdent, concern.Completion.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Completion = \"\"", concernIdent))
			}
			for _, elem := range concern.SubConcerns {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubConcerns = append(%s.SubConcerns, %s)", concernIdent, concernIdent, targetIdent))
			}
			for _, elem := range concern.Inputs {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Inputs = append(%s.Inputs, %s)", concernIdent, concernIdent, targetIdent))
			}
			for _, elem := range concern.Outputs {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Outputs = append(%s.Outputs, %s)", concernIdent, concernIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, concerncompositionshape := range __gong__sortStageSetInstances(stage.CaptureStage.ConcernCompositionShapes, stage.CaptureStage.ConcernCompositionShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			concerncompositionshapeIdent := strings.Replace(concerncompositionshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.ConcernCompositionShape{Name: %s}).Stage(stage.CaptureStage)", concerncompositionshapeIdent, __gong__toRawStringLiteral(concerncompositionshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", concerncompositionshapeIdent, __gong__toRawStringLiteral(concerncompositionshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", concerncompositionshapeIdent, concerncompositionshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", concerncompositionshapeIdent, concerncompositionshape.EndRatio))
			if concerncompositionshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", concerncompositionshapeIdent, concerncompositionshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", concerncompositionshapeIdent))
			}
			if concerncompositionshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", concerncompositionshapeIdent, concerncompositionshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", concerncompositionshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", concerncompositionshapeIdent, concerncompositionshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", concerncompositionshapeIdent, concerncompositionshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", concerncompositionshapeIdent, concerncompositionshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", concerncompositionshapeIdent, __gong__toRawStringLiteral(concerncompositionshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", concerncompositionshapeIdent, concerncompositionshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", concerncompositionshapeIdent, concerncompositionshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", concerncompositionshapeIdent, __gong__toRawStringLiteral(concerncompositionshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", concerncompositionshapeIdent, __gong__toRawStringLiteral(concerncompositionshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", concerncompositionshapeIdent, __gong__toRawStringLiteral(concerncompositionshape.FontColor)))
			if concerncompositionshape.Concern != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(concerncompositionshape.Concern.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concern = %s", concerncompositionshapeIdent, targetIdent))
			}
			for _, elem := range concerncompositionshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", concerncompositionshapeIdent, concerncompositionshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, concerninputshape := range __gong__sortStageSetInstances(stage.CaptureStage.ConcernInputShapes, stage.CaptureStage.ConcernInputShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			concerninputshapeIdent := strings.Replace(concerninputshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.ConcernInputShape{Name: %s}).Stage(stage.CaptureStage)", concerninputshapeIdent, __gong__toRawStringLiteral(concerninputshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", concerninputshapeIdent, __gong__toRawStringLiteral(concerninputshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", concerninputshapeIdent, concerninputshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", concerninputshapeIdent, concerninputshape.EndRatio))
			if concerninputshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", concerninputshapeIdent, concerninputshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", concerninputshapeIdent))
			}
			if concerninputshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", concerninputshapeIdent, concerninputshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", concerninputshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", concerninputshapeIdent, concerninputshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", concerninputshapeIdent, concerninputshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", concerninputshapeIdent, concerninputshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", concerninputshapeIdent, __gong__toRawStringLiteral(concerninputshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", concerninputshapeIdent, concerninputshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", concerninputshapeIdent, concerninputshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", concerninputshapeIdent, __gong__toRawStringLiteral(concerninputshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", concerninputshapeIdent, __gong__toRawStringLiteral(concerninputshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", concerninputshapeIdent, __gong__toRawStringLiteral(concerninputshape.FontColor)))
			if concerninputshape.Deliverable != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(concerninputshape.Deliverable.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Deliverable = %s", concerninputshapeIdent, targetIdent))
			}
			if concerninputshape.Concern != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(concerninputshape.Concern.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concern = %s", concerninputshapeIdent, targetIdent))
			}
			for _, elem := range concerninputshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", concerninputshapeIdent, concerninputshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, concernoutputshape := range __gong__sortStageSetInstances(stage.CaptureStage.ConcernOutputShapes, stage.CaptureStage.ConcernOutputShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			concernoutputshapeIdent := strings.Replace(concernoutputshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.ConcernOutputShape{Name: %s}).Stage(stage.CaptureStage)", concernoutputshapeIdent, __gong__toRawStringLiteral(concernoutputshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", concernoutputshapeIdent, __gong__toRawStringLiteral(concernoutputshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", concernoutputshapeIdent, concernoutputshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", concernoutputshapeIdent, concernoutputshape.EndRatio))
			if concernoutputshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", concernoutputshapeIdent, concernoutputshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", concernoutputshapeIdent))
			}
			if concernoutputshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", concernoutputshapeIdent, concernoutputshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", concernoutputshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", concernoutputshapeIdent, concernoutputshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", concernoutputshapeIdent, concernoutputshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", concernoutputshapeIdent, concernoutputshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", concernoutputshapeIdent, __gong__toRawStringLiteral(concernoutputshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", concernoutputshapeIdent, concernoutputshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", concernoutputshapeIdent, concernoutputshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", concernoutputshapeIdent, __gong__toRawStringLiteral(concernoutputshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", concernoutputshapeIdent, __gong__toRawStringLiteral(concernoutputshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", concernoutputshapeIdent, __gong__toRawStringLiteral(concernoutputshape.FontColor)))
			if concernoutputshape.Concern != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(concernoutputshape.Concern.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concern = %s", concernoutputshapeIdent, targetIdent))
			}
			if concernoutputshape.Deliverable != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(concernoutputshape.Deliverable.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Deliverable = %s", concernoutputshapeIdent, targetIdent))
			}
			for _, elem := range concernoutputshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", concernoutputshapeIdent, concernoutputshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, concernshape := range __gong__sortStageSetInstances(stage.CaptureStage.ConcernShapes, stage.CaptureStage.ConcernShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			concernshapeIdent := strings.Replace(concernshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.ConcernShape{Name: %s}).Stage(stage.CaptureStage)", concernshapeIdent, __gong__toRawStringLiteral(concernshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", concernshapeIdent, __gong__toRawStringLiteral(concernshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", concernshapeIdent, concernshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", concernshapeIdent, concernshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", concernshapeIdent, concernshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", concernshapeIdent, concernshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", concernshapeIdent, concernshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", concernshapeIdent, concernshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", concernshapeIdent, concernshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", concernshapeIdent, __gong__toRawStringLiteral(concernshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", concernshapeIdent, concernshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", concernshapeIdent, __gong__toRawStringLiteral(concernshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", concernshapeIdent, concernshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", concernshapeIdent, concernshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", concernshapeIdent, __gong__toRawStringLiteral(concernshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", concernshapeIdent, concernshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", concernshapeIdent, __gong__toRawStringLiteral(concernshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", concernshapeIdent, __gong__toRawStringLiteral(concernshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", concernshapeIdent, __gong__toRawStringLiteral(concernshape.FontColor)))
			if concernshape.Concern != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(concernshape.Concern.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concern = %s", concernshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, controlpointshape := range __gong__sortStageSetInstances(stage.CaptureStage.ControlPointShapes, stage.CaptureStage.ControlPointShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			controlpointshapeIdent := strings.Replace(controlpointshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.ControlPointShape{Name: %s}).Stage(stage.CaptureStage)", controlpointshapeIdent, __gong__toRawStringLiteral(controlpointshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", controlpointshapeIdent, __gong__toRawStringLiteral(controlpointshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X_Relative = %f", controlpointshapeIdent, controlpointshape.X_Relative))
			values.WriteString(fmt.Sprintf("\n\t%s.Y_Relative = %f", controlpointshapeIdent, controlpointshape.Y_Relative))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStartShapeTheClosestShape = %t", controlpointshapeIdent, controlpointshape.IsStartShapeTheClosestShape))
		}
	}
	if stage.CaptureStage != nil {
		for _, deliverable := range __gong__sortStageSetInstances(stage.CaptureStage.Deliverables, stage.CaptureStage.Deliverable_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			deliverableIdent := strings.Replace(deliverable.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.Deliverable{Name: %s}).Stage(stage.CaptureStage)", deliverableIdent, __gong__toRawStringLiteral(deliverable.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", deliverableIdent, __gong__toRawStringLiteral(deliverable.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", deliverableIdent, __gong__toRawStringLiteral(deliverable.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", deliverableIdent, deliverable.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", deliverableIdent, __gong__toRawStringLiteral(deliverable.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProducersNodeExpanded = %t", deliverableIdent, deliverable.IsProducersNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsConsumersNodeExpanded = %t", deliverableIdent, deliverable.IsConsumersNodeExpanded))
			for _, elem := range deliverable.SubDeliverables {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubDeliverables = append(%s.SubDeliverables, %s)", deliverableIdent, deliverableIdent, targetIdent))
			}
			for _, elem := range deliverable.Views {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Views = append(%s.Views, %s)", deliverableIdent, deliverableIdent, targetIdent))
			}
			for _, elem := range deliverable.Concepts {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concepts = append(%s.Concepts, %s)", deliverableIdent, deliverableIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, deliverablecompositionshape := range __gong__sortStageSetInstances(stage.CaptureStage.DeliverableCompositionShapes, stage.CaptureStage.DeliverableCompositionShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			deliverablecompositionshapeIdent := strings.Replace(deliverablecompositionshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.DeliverableCompositionShape{Name: %s}).Stage(stage.CaptureStage)", deliverablecompositionshapeIdent, __gong__toRawStringLiteral(deliverablecompositionshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", deliverablecompositionshapeIdent, __gong__toRawStringLiteral(deliverablecompositionshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", deliverablecompositionshapeIdent, deliverablecompositionshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", deliverablecompositionshapeIdent, deliverablecompositionshape.EndRatio))
			if deliverablecompositionshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", deliverablecompositionshapeIdent, deliverablecompositionshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", deliverablecompositionshapeIdent))
			}
			if deliverablecompositionshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", deliverablecompositionshapeIdent, deliverablecompositionshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", deliverablecompositionshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", deliverablecompositionshapeIdent, deliverablecompositionshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", deliverablecompositionshapeIdent, deliverablecompositionshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", deliverablecompositionshapeIdent, deliverablecompositionshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", deliverablecompositionshapeIdent, __gong__toRawStringLiteral(deliverablecompositionshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", deliverablecompositionshapeIdent, deliverablecompositionshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", deliverablecompositionshapeIdent, deliverablecompositionshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", deliverablecompositionshapeIdent, __gong__toRawStringLiteral(deliverablecompositionshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", deliverablecompositionshapeIdent, __gong__toRawStringLiteral(deliverablecompositionshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", deliverablecompositionshapeIdent, __gong__toRawStringLiteral(deliverablecompositionshape.FontColor)))
			if deliverablecompositionshape.Deliverable != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(deliverablecompositionshape.Deliverable.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Deliverable = %s", deliverablecompositionshapeIdent, targetIdent))
			}
			for _, elem := range deliverablecompositionshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", deliverablecompositionshapeIdent, deliverablecompositionshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, deliverableconceptshape := range __gong__sortStageSetInstances(stage.CaptureStage.DeliverableConceptShapes, stage.CaptureStage.DeliverableConceptShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			deliverableconceptshapeIdent := strings.Replace(deliverableconceptshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.DeliverableConceptShape{Name: %s}).Stage(stage.CaptureStage)", deliverableconceptshapeIdent, __gong__toRawStringLiteral(deliverableconceptshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", deliverableconceptshapeIdent, __gong__toRawStringLiteral(deliverableconceptshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", deliverableconceptshapeIdent, deliverableconceptshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", deliverableconceptshapeIdent, deliverableconceptshape.EndRatio))
			if deliverableconceptshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", deliverableconceptshapeIdent, deliverableconceptshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", deliverableconceptshapeIdent))
			}
			if deliverableconceptshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", deliverableconceptshapeIdent, deliverableconceptshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", deliverableconceptshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", deliverableconceptshapeIdent, deliverableconceptshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", deliverableconceptshapeIdent, deliverableconceptshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", deliverableconceptshapeIdent, deliverableconceptshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", deliverableconceptshapeIdent, __gong__toRawStringLiteral(deliverableconceptshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", deliverableconceptshapeIdent, deliverableconceptshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", deliverableconceptshapeIdent, deliverableconceptshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", deliverableconceptshapeIdent, __gong__toRawStringLiteral(deliverableconceptshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", deliverableconceptshapeIdent, __gong__toRawStringLiteral(deliverableconceptshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", deliverableconceptshapeIdent, __gong__toRawStringLiteral(deliverableconceptshape.FontColor)))
			if deliverableconceptshape.Deliverable != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(deliverableconceptshape.Deliverable.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Deliverable = %s", deliverableconceptshapeIdent, targetIdent))
			}
			if deliverableconceptshape.Concept != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(deliverableconceptshape.Concept.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concept = %s", deliverableconceptshapeIdent, targetIdent))
			}
			for _, elem := range deliverableconceptshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", deliverableconceptshapeIdent, deliverableconceptshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, deliverableshape := range __gong__sortStageSetInstances(stage.CaptureStage.DeliverableShapes, stage.CaptureStage.DeliverableShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			deliverableshapeIdent := strings.Replace(deliverableshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.DeliverableShape{Name: %s}).Stage(stage.CaptureStage)", deliverableshapeIdent, __gong__toRawStringLiteral(deliverableshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", deliverableshapeIdent, __gong__toRawStringLiteral(deliverableshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", deliverableshapeIdent, deliverableshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", deliverableshapeIdent, deliverableshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", deliverableshapeIdent, deliverableshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", deliverableshapeIdent, deliverableshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", deliverableshapeIdent, deliverableshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", deliverableshapeIdent, deliverableshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", deliverableshapeIdent, deliverableshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", deliverableshapeIdent, __gong__toRawStringLiteral(deliverableshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", deliverableshapeIdent, deliverableshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", deliverableshapeIdent, __gong__toRawStringLiteral(deliverableshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", deliverableshapeIdent, deliverableshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", deliverableshapeIdent, deliverableshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", deliverableshapeIdent, __gong__toRawStringLiteral(deliverableshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", deliverableshapeIdent, deliverableshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", deliverableshapeIdent, __gong__toRawStringLiteral(deliverableshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", deliverableshapeIdent, __gong__toRawStringLiteral(deliverableshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", deliverableshapeIdent, __gong__toRawStringLiteral(deliverableshape.FontColor)))
			if deliverableshape.Deliverable != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(deliverableshape.Deliverable.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Deliverable = %s", deliverableshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, deliverableviewshape := range __gong__sortStageSetInstances(stage.CaptureStage.DeliverableViewShapes, stage.CaptureStage.DeliverableViewShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			deliverableviewshapeIdent := strings.Replace(deliverableviewshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.DeliverableViewShape{Name: %s}).Stage(stage.CaptureStage)", deliverableviewshapeIdent, __gong__toRawStringLiteral(deliverableviewshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", deliverableviewshapeIdent, __gong__toRawStringLiteral(deliverableviewshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", deliverableviewshapeIdent, deliverableviewshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", deliverableviewshapeIdent, deliverableviewshape.EndRatio))
			if deliverableviewshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", deliverableviewshapeIdent, deliverableviewshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", deliverableviewshapeIdent))
			}
			if deliverableviewshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", deliverableviewshapeIdent, deliverableviewshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", deliverableviewshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", deliverableviewshapeIdent, deliverableviewshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", deliverableviewshapeIdent, deliverableviewshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", deliverableviewshapeIdent, deliverableviewshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", deliverableviewshapeIdent, __gong__toRawStringLiteral(deliverableviewshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", deliverableviewshapeIdent, deliverableviewshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", deliverableviewshapeIdent, deliverableviewshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", deliverableviewshapeIdent, __gong__toRawStringLiteral(deliverableviewshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", deliverableviewshapeIdent, __gong__toRawStringLiteral(deliverableviewshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", deliverableviewshapeIdent, __gong__toRawStringLiteral(deliverableviewshape.FontColor)))
			if deliverableviewshape.Deliverable != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(deliverableviewshape.Deliverable.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Deliverable = %s", deliverableviewshapeIdent, targetIdent))
			}
			if deliverableviewshape.View != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(deliverableviewshape.View.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.View = %s", deliverableviewshapeIdent, targetIdent))
			}
			for _, elem := range deliverableviewshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", deliverableviewshapeIdent, deliverableviewshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, diagram := range __gong__sortStageSetInstances(stage.CaptureStage.Diagrams, stage.CaptureStage.Diagram_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			diagramIdent := strings.Replace(diagram.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.Diagram{Name: %s}).Stage(stage.CaptureStage)", diagramIdent, __gong__toRawStringLiteral(diagram.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramIdent, __gong__toRawStringLiteral(diagram.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagramIdent, __gong__toRawStringLiteral(diagram.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagramIdent, diagram.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", diagramIdent, diagram.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable_ = %t", diagramIdent, diagram.IsEditable_))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPivotCorrespondences = %t", diagramIdent, diagram.IsShowPivotCorrespondences))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowPrefix = %t", diagramIdent, diagram.ShowPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxWidth = %f", diagramIdent, diagram.DefaultBoxWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxHeigth = %f", diagramIdent, diagram.DefaultBoxHeigth))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramIdent, diagram.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramIdent, diagram.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRequirementsNodeExpanded = %t", diagramIdent, diagram.IsRequirementsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsViewsNodeExpanded = %t", diagramIdent, diagram.IsViewsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsConceptsNodeExpanded = %t", diagramIdent, diagram.IsConceptsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPBSNodeExpanded = %t", diagramIdent, diagram.IsPBSNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsConcernsNodeExpanded = %t", diagramIdent, diagram.IsConcernsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsNotesNodeExpanded = %t", diagramIdent, diagram.IsNotesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStakeholdersNodeExpanded = %t", diagramIdent, diagram.IsStakeholdersNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLibrariesNodeExpanded = %t", diagramIdent, diagram.IsLibrariesNodeExpanded))
			for _, elem := range diagram.ConcernsWhoseRequirementsNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConcernsWhoseRequirementsNodeIsExpanded = append(%s.ConcernsWhoseRequirementsNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Deliverable_Shapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Deliverable_Shapes = append(%s.Deliverable_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.DeliverablesWhoseNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DeliverablesWhoseNodeIsExpanded = append(%s.DeliverablesWhoseNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.DeliverablesWhoseViewsNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DeliverablesWhoseViewsNodeIsExpanded = append(%s.DeliverablesWhoseViewsNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.DeliverablesWhoseConceptsNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DeliverablesWhoseConceptsNodeIsExpanded = append(%s.DeliverablesWhoseConceptsNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.DeliverableComposition_Shapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DeliverableComposition_Shapes = append(%s.DeliverableComposition_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Concern_Shapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concern_Shapes = append(%s.Concern_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ConcernsWhoseNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConcernsWhoseNodeIsExpanded = append(%s.ConcernsWhoseNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ConcernsWhoseInputNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConcernsWhoseInputNodeIsExpanded = append(%s.ConcernsWhoseInputNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ConcernsWhoseStakeholderNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConcernsWhoseStakeholderNodeIsExpanded = append(%s.ConcernsWhoseStakeholderNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ConcernssWhoseOutputNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConcernssWhoseOutputNodeIsExpanded = append(%s.ConcernssWhoseOutputNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ConcernComposition_Shapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConcernComposition_Shapes = append(%s.ConcernComposition_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ConcernInputShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConcernInputShapes = append(%s.ConcernInputShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ConcernOutputShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConcernOutputShapes = append(%s.ConcernOutputShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Note_Shapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note_Shapes = append(%s.Note_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.NotesWhoseNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NotesWhoseNodeIsExpanded = append(%s.NotesWhoseNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.NoteDeliverableShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NoteDeliverableShapes = append(%s.NoteDeliverableShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.NoteTaskShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NoteTaskShapes = append(%s.NoteTaskShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.NoteResourceShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NoteResourceShapes = append(%s.NoteResourceShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.NoteViewShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NoteViewShapes = append(%s.NoteViewShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.NoteConceptShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NoteConceptShapes = append(%s.NoteConceptShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Stakeholder_Shapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Stakeholder_Shapes = append(%s.Stakeholder_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ResourcesWhoseNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourcesWhoseNodeIsExpanded = append(%s.ResourcesWhoseNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ResourceComposition_Shapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourceComposition_Shapes = append(%s.ResourceComposition_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.StakeholderConcernShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StakeholderConcernShapes = append(%s.StakeholderConcernShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Requirement_Shapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Requirement_Shapes = append(%s.Requirement_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.RequirementsWhoseNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RequirementsWhoseNodeIsExpanded = append(%s.RequirementsWhoseNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.RequirementsWhoseConcernsNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RequirementsWhoseConcernsNodeIsExpanded = append(%s.RequirementsWhoseConcernsNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.RequirementsWhoseViewsNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RequirementsWhoseViewsNodeIsExpanded = append(%s.RequirementsWhoseViewsNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.RequirementsWhoseConceptsNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RequirementsWhoseConceptsNodeIsExpanded = append(%s.RequirementsWhoseConceptsNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.RequirementConcernShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RequirementConcernShapes = append(%s.RequirementConcernShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.RequirementViewShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RequirementViewShapes = append(%s.RequirementViewShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.RequirementConceptShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RequirementConceptShapes = append(%s.RequirementConceptShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.View_Shapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.View_Shapes = append(%s.View_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ViewsWhoseNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ViewsWhoseNodeIsExpanded = append(%s.ViewsWhoseNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ViewsWhoseDeliverablesNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ViewsWhoseDeliverablesNodeIsExpanded = append(%s.ViewsWhoseDeliverablesNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ViewsWhoseConceptsNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ViewsWhoseConceptsNodeIsExpanded = append(%s.ViewsWhoseConceptsNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ViewsWhoseRequirementsNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ViewsWhoseRequirementsNodeIsExpanded = append(%s.ViewsWhoseRequirementsNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ViewsWhoseNotesNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ViewsWhoseNotesNodeIsExpanded = append(%s.ViewsWhoseNotesNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.DeliverableViewShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DeliverableViewShapes = append(%s.DeliverableViewShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ViewConceptShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ViewConceptShapes = append(%s.ViewConceptShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Concept_Shapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concept_Shapes = append(%s.Concept_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ConceptsWhoseNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConceptsWhoseNodeIsExpanded = append(%s.ConceptsWhoseNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ConceptsWhoseViewsNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConceptsWhoseViewsNodeIsExpanded = append(%s.ConceptsWhoseViewsNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ConceptsWhoseDeliverablesNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConceptsWhoseDeliverablesNodeIsExpanded = append(%s.ConceptsWhoseDeliverablesNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ConceptsWhoseRequirementsNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConceptsWhoseRequirementsNodeIsExpanded = append(%s.ConceptsWhoseRequirementsNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ConceptsWhoseNotesNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConceptsWhoseNotesNodeIsExpanded = append(%s.ConceptsWhoseNotesNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.DeliverableConceptShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DeliverableConceptShapes = append(%s.DeliverableConceptShapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Library_Shapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Library_Shapes = append(%s.Library_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.LibrariesWhoseNodeIsExpanded {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LibrariesWhoseNodeIsExpanded = append(%s.LibrariesWhoseNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, library := range __gong__sortStageSetInstances(stage.CaptureStage.Librarys, stage.CaptureStage.Library_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			libraryIdent := strings.Replace(library.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.Library{Name: %s}).Stage(stage.CaptureStage)", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRootLibrary = %t", libraryIdent, library.IsRootLibrary))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", libraryIdent, __gong__toRawStringLiteral(library.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", libraryIdent, library.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NbPixPerCharacter = %f", libraryIdent, library.NbPixPerCharacter))
			for _, elem := range library.RootDeliverables {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootDeliverables = append(%s.RootDeliverables, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootConcerns {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootConcerns = append(%s.RootConcerns, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootStakeholders {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootStakeholders = append(%s.RootStakeholders, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootRequirements {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootRequirements = append(%s.RootRequirements, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootViews {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootViews = append(%s.RootViews, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootConcepts {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootConcepts = append(%s.RootConcepts, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.AnalysisNeeds {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AnalysisNeeds = append(%s.AnalysisNeeds, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Notes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Notes = append(%s.Notes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Diagrams {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Diagrams = append(%s.Diagrams, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SubLibraries {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibraries = append(%s.SubLibraries, %s)", libraryIdent, libraryIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, libraryshape := range __gong__sortStageSetInstances(stage.CaptureStage.LibraryShapes, stage.CaptureStage.LibraryShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			libraryshapeIdent := strings.Replace(libraryshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.LibraryShape{Name: %s}).Stage(stage.CaptureStage)", libraryshapeIdent, __gong__toRawStringLiteral(libraryshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", libraryshapeIdent, __gong__toRawStringLiteral(libraryshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", libraryshapeIdent, libraryshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", libraryshapeIdent, libraryshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", libraryshapeIdent, libraryshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", libraryshapeIdent, libraryshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", libraryshapeIdent, libraryshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", libraryshapeIdent, libraryshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", libraryshapeIdent, libraryshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", libraryshapeIdent, __gong__toRawStringLiteral(libraryshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", libraryshapeIdent, libraryshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", libraryshapeIdent, __gong__toRawStringLiteral(libraryshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", libraryshapeIdent, libraryshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", libraryshapeIdent, libraryshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", libraryshapeIdent, __gong__toRawStringLiteral(libraryshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", libraryshapeIdent, libraryshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", libraryshapeIdent, __gong__toRawStringLiteral(libraryshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", libraryshapeIdent, __gong__toRawStringLiteral(libraryshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", libraryshapeIdent, __gong__toRawStringLiteral(libraryshape.FontColor)))
			if libraryshape.Library != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(libraryshape.Library.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Library = %s", libraryshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, note := range __gong__sortStageSetInstances(stage.CaptureStage.Notes, stage.CaptureStage.Note_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			noteIdent := strings.Replace(note.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.Note{Name: %s}).Stage(stage.CaptureStage)", noteIdent, __gong__toRawStringLiteral(note.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", noteIdent, __gong__toRawStringLiteral(note.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", noteIdent, __gong__toRawStringLiteral(note.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", noteIdent, note.IsExpanded))
			for _, elem := range note.Deliverables {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Deliverables = append(%s.Deliverables, %s)", noteIdent, noteIdent, targetIdent))
			}
			for _, elem := range note.Tasks {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Tasks = append(%s.Tasks, %s)", noteIdent, noteIdent, targetIdent))
			}
			for _, elem := range note.Resources {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Resources = append(%s.Resources, %s)", noteIdent, noteIdent, targetIdent))
			}
			for _, elem := range note.Views {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Views = append(%s.Views, %s)", noteIdent, noteIdent, targetIdent))
			}
			for _, elem := range note.Concepts {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concepts = append(%s.Concepts, %s)", noteIdent, noteIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, noteconceptshape := range __gong__sortStageSetInstances(stage.CaptureStage.NoteConceptShapes, stage.CaptureStage.NoteConceptShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			noteconceptshapeIdent := strings.Replace(noteconceptshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.NoteConceptShape{Name: %s}).Stage(stage.CaptureStage)", noteconceptshapeIdent, __gong__toRawStringLiteral(noteconceptshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", noteconceptshapeIdent, __gong__toRawStringLiteral(noteconceptshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", noteconceptshapeIdent, noteconceptshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", noteconceptshapeIdent, noteconceptshape.EndRatio))
			if noteconceptshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", noteconceptshapeIdent, noteconceptshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", noteconceptshapeIdent))
			}
			if noteconceptshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", noteconceptshapeIdent, noteconceptshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", noteconceptshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", noteconceptshapeIdent, noteconceptshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", noteconceptshapeIdent, noteconceptshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", noteconceptshapeIdent, noteconceptshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", noteconceptshapeIdent, __gong__toRawStringLiteral(noteconceptshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", noteconceptshapeIdent, noteconceptshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", noteconceptshapeIdent, noteconceptshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", noteconceptshapeIdent, __gong__toRawStringLiteral(noteconceptshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", noteconceptshapeIdent, __gong__toRawStringLiteral(noteconceptshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", noteconceptshapeIdent, __gong__toRawStringLiteral(noteconceptshape.FontColor)))
			if noteconceptshape.Note != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(noteconceptshape.Note.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", noteconceptshapeIdent, targetIdent))
			}
			if noteconceptshape.Concept != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(noteconceptshape.Concept.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concept = %s", noteconceptshapeIdent, targetIdent))
			}
			for _, elem := range noteconceptshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", noteconceptshapeIdent, noteconceptshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, notedeliverableshape := range __gong__sortStageSetInstances(stage.CaptureStage.NoteDeliverableShapes, stage.CaptureStage.NoteDeliverableShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			notedeliverableshapeIdent := strings.Replace(notedeliverableshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.NoteDeliverableShape{Name: %s}).Stage(stage.CaptureStage)", notedeliverableshapeIdent, __gong__toRawStringLiteral(notedeliverableshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", notedeliverableshapeIdent, __gong__toRawStringLiteral(notedeliverableshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", notedeliverableshapeIdent, notedeliverableshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", notedeliverableshapeIdent, notedeliverableshape.EndRatio))
			if notedeliverableshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", notedeliverableshapeIdent, notedeliverableshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", notedeliverableshapeIdent))
			}
			if notedeliverableshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", notedeliverableshapeIdent, notedeliverableshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", notedeliverableshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", notedeliverableshapeIdent, notedeliverableshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", notedeliverableshapeIdent, notedeliverableshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", notedeliverableshapeIdent, notedeliverableshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", notedeliverableshapeIdent, __gong__toRawStringLiteral(notedeliverableshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", notedeliverableshapeIdent, notedeliverableshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", notedeliverableshapeIdent, notedeliverableshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", notedeliverableshapeIdent, __gong__toRawStringLiteral(notedeliverableshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", notedeliverableshapeIdent, __gong__toRawStringLiteral(notedeliverableshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", notedeliverableshapeIdent, __gong__toRawStringLiteral(notedeliverableshape.FontColor)))
			if notedeliverableshape.Note != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(notedeliverableshape.Note.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", notedeliverableshapeIdent, targetIdent))
			}
			if notedeliverableshape.Deliverable != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(notedeliverableshape.Deliverable.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Deliverable = %s", notedeliverableshapeIdent, targetIdent))
			}
			for _, elem := range notedeliverableshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", notedeliverableshapeIdent, notedeliverableshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, noteshape := range __gong__sortStageSetInstances(stage.CaptureStage.NoteShapes, stage.CaptureStage.NoteShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			noteshapeIdent := strings.Replace(noteshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.NoteShape{Name: %s}).Stage(stage.CaptureStage)", noteshapeIdent, __gong__toRawStringLiteral(noteshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", noteshapeIdent, noteshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", noteshapeIdent, noteshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", noteshapeIdent, noteshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", noteshapeIdent, noteshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", noteshapeIdent, noteshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", noteshapeIdent, noteshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", noteshapeIdent, noteshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", noteshapeIdent, noteshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", noteshapeIdent, noteshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", noteshapeIdent, noteshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", noteshapeIdent, noteshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.FontColor)))
			if noteshape.Note != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(noteshape.Note.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", noteshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, notestakeholdershape := range __gong__sortStageSetInstances(stage.CaptureStage.NoteStakeholderShapes, stage.CaptureStage.NoteStakeholderShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			notestakeholdershapeIdent := strings.Replace(notestakeholdershape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.NoteStakeholderShape{Name: %s}).Stage(stage.CaptureStage)", notestakeholdershapeIdent, __gong__toRawStringLiteral(notestakeholdershape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", notestakeholdershapeIdent, __gong__toRawStringLiteral(notestakeholdershape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", notestakeholdershapeIdent, notestakeholdershape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", notestakeholdershapeIdent, notestakeholdershape.EndRatio))
			if notestakeholdershape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", notestakeholdershapeIdent, notestakeholdershape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", notestakeholdershapeIdent))
			}
			if notestakeholdershape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", notestakeholdershapeIdent, notestakeholdershape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", notestakeholdershapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", notestakeholdershapeIdent, notestakeholdershape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", notestakeholdershapeIdent, notestakeholdershape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", notestakeholdershapeIdent, notestakeholdershape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", notestakeholdershapeIdent, __gong__toRawStringLiteral(notestakeholdershape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", notestakeholdershapeIdent, notestakeholdershape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", notestakeholdershapeIdent, notestakeholdershape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", notestakeholdershapeIdent, __gong__toRawStringLiteral(notestakeholdershape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", notestakeholdershapeIdent, __gong__toRawStringLiteral(notestakeholdershape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", notestakeholdershapeIdent, __gong__toRawStringLiteral(notestakeholdershape.FontColor)))
			if notestakeholdershape.Note != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(notestakeholdershape.Note.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", notestakeholdershapeIdent, targetIdent))
			}
			if notestakeholdershape.Stakeholder != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(notestakeholdershape.Stakeholder.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Stakeholder = %s", notestakeholdershapeIdent, targetIdent))
			}
			for _, elem := range notestakeholdershape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", notestakeholdershapeIdent, notestakeholdershapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, notetaskshape := range __gong__sortStageSetInstances(stage.CaptureStage.NoteTaskShapes, stage.CaptureStage.NoteTaskShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			notetaskshapeIdent := strings.Replace(notetaskshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.NoteTaskShape{Name: %s}).Stage(stage.CaptureStage)", notetaskshapeIdent, __gong__toRawStringLiteral(notetaskshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", notetaskshapeIdent, __gong__toRawStringLiteral(notetaskshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", notetaskshapeIdent, notetaskshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", notetaskshapeIdent, notetaskshape.EndRatio))
			if notetaskshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", notetaskshapeIdent, notetaskshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", notetaskshapeIdent))
			}
			if notetaskshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", notetaskshapeIdent, notetaskshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", notetaskshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", notetaskshapeIdent, notetaskshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", notetaskshapeIdent, notetaskshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", notetaskshapeIdent, notetaskshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", notetaskshapeIdent, __gong__toRawStringLiteral(notetaskshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", notetaskshapeIdent, notetaskshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", notetaskshapeIdent, notetaskshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", notetaskshapeIdent, __gong__toRawStringLiteral(notetaskshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", notetaskshapeIdent, __gong__toRawStringLiteral(notetaskshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", notetaskshapeIdent, __gong__toRawStringLiteral(notetaskshape.FontColor)))
			if notetaskshape.Note != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(notetaskshape.Note.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", notetaskshapeIdent, targetIdent))
			}
			if notetaskshape.Task != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(notetaskshape.Task.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Task = %s", notetaskshapeIdent, targetIdent))
			}
			for _, elem := range notetaskshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", notetaskshapeIdent, notetaskshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, noteviewshape := range __gong__sortStageSetInstances(stage.CaptureStage.NoteViewShapes, stage.CaptureStage.NoteViewShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			noteviewshapeIdent := strings.Replace(noteviewshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.NoteViewShape{Name: %s}).Stage(stage.CaptureStage)", noteviewshapeIdent, __gong__toRawStringLiteral(noteviewshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", noteviewshapeIdent, __gong__toRawStringLiteral(noteviewshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", noteviewshapeIdent, noteviewshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", noteviewshapeIdent, noteviewshape.EndRatio))
			if noteviewshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", noteviewshapeIdent, noteviewshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", noteviewshapeIdent))
			}
			if noteviewshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", noteviewshapeIdent, noteviewshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", noteviewshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", noteviewshapeIdent, noteviewshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", noteviewshapeIdent, noteviewshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", noteviewshapeIdent, noteviewshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", noteviewshapeIdent, __gong__toRawStringLiteral(noteviewshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", noteviewshapeIdent, noteviewshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", noteviewshapeIdent, noteviewshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", noteviewshapeIdent, __gong__toRawStringLiteral(noteviewshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", noteviewshapeIdent, __gong__toRawStringLiteral(noteviewshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", noteviewshapeIdent, __gong__toRawStringLiteral(noteviewshape.FontColor)))
			if noteviewshape.Note != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(noteviewshape.Note.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", noteviewshapeIdent, targetIdent))
			}
			if noteviewshape.View != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(noteviewshape.View.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.View = %s", noteviewshapeIdent, targetIdent))
			}
			for _, elem := range noteviewshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", noteviewshapeIdent, noteviewshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, requirement := range __gong__sortStageSetInstances(stage.CaptureStage.Requirements, stage.CaptureStage.Requirement_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			requirementIdent := strings.Replace(requirement.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.Requirement{Name: %s}).Stage(stage.CaptureStage)", requirementIdent, __gong__toRawStringLiteral(requirement.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", requirementIdent, __gong__toRawStringLiteral(requirement.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", requirementIdent, __gong__toRawStringLiteral(requirement.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", requirementIdent, requirement.IsExpanded))
			for _, elem := range requirement.SupportLevels {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SupportLevels = append(%s.SupportLevels, %s)", requirementIdent, requirementIdent, targetIdent))
			}
			for _, elem := range requirement.Concerns {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concerns = append(%s.Concerns, %s)", requirementIdent, requirementIdent, targetIdent))
			}
			for _, elem := range requirement.Views {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Views = append(%s.Views, %s)", requirementIdent, requirementIdent, targetIdent))
			}
			for _, elem := range requirement.Concepts {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concepts = append(%s.Concepts, %s)", requirementIdent, requirementIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, requirementconceptshape := range __gong__sortStageSetInstances(stage.CaptureStage.RequirementConceptShapes, stage.CaptureStage.RequirementConceptShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			requirementconceptshapeIdent := strings.Replace(requirementconceptshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.RequirementConceptShape{Name: %s}).Stage(stage.CaptureStage)", requirementconceptshapeIdent, __gong__toRawStringLiteral(requirementconceptshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", requirementconceptshapeIdent, __gong__toRawStringLiteral(requirementconceptshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", requirementconceptshapeIdent, requirementconceptshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", requirementconceptshapeIdent, requirementconceptshape.EndRatio))
			if requirementconceptshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", requirementconceptshapeIdent, requirementconceptshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", requirementconceptshapeIdent))
			}
			if requirementconceptshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", requirementconceptshapeIdent, requirementconceptshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", requirementconceptshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", requirementconceptshapeIdent, requirementconceptshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", requirementconceptshapeIdent, requirementconceptshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", requirementconceptshapeIdent, requirementconceptshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", requirementconceptshapeIdent, __gong__toRawStringLiteral(requirementconceptshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", requirementconceptshapeIdent, requirementconceptshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", requirementconceptshapeIdent, requirementconceptshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", requirementconceptshapeIdent, __gong__toRawStringLiteral(requirementconceptshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", requirementconceptshapeIdent, __gong__toRawStringLiteral(requirementconceptshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", requirementconceptshapeIdent, __gong__toRawStringLiteral(requirementconceptshape.FontColor)))
			if requirementconceptshape.Requirement != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(requirementconceptshape.Requirement.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Requirement = %s", requirementconceptshapeIdent, targetIdent))
			}
			if requirementconceptshape.Concept != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(requirementconceptshape.Concept.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concept = %s", requirementconceptshapeIdent, targetIdent))
			}
			for _, elem := range requirementconceptshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", requirementconceptshapeIdent, requirementconceptshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, requirementconcernshape := range __gong__sortStageSetInstances(stage.CaptureStage.RequirementConcernShapes, stage.CaptureStage.RequirementConcernShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			requirementconcernshapeIdent := strings.Replace(requirementconcernshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.RequirementConcernShape{Name: %s}).Stage(stage.CaptureStage)", requirementconcernshapeIdent, __gong__toRawStringLiteral(requirementconcernshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", requirementconcernshapeIdent, __gong__toRawStringLiteral(requirementconcernshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", requirementconcernshapeIdent, requirementconcernshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", requirementconcernshapeIdent, requirementconcernshape.EndRatio))
			if requirementconcernshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", requirementconcernshapeIdent, requirementconcernshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", requirementconcernshapeIdent))
			}
			if requirementconcernshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", requirementconcernshapeIdent, requirementconcernshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", requirementconcernshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", requirementconcernshapeIdent, requirementconcernshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", requirementconcernshapeIdent, requirementconcernshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", requirementconcernshapeIdent, requirementconcernshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", requirementconcernshapeIdent, __gong__toRawStringLiteral(requirementconcernshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", requirementconcernshapeIdent, requirementconcernshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", requirementconcernshapeIdent, requirementconcernshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", requirementconcernshapeIdent, __gong__toRawStringLiteral(requirementconcernshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", requirementconcernshapeIdent, __gong__toRawStringLiteral(requirementconcernshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", requirementconcernshapeIdent, __gong__toRawStringLiteral(requirementconcernshape.FontColor)))
			if requirementconcernshape.Requirement != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(requirementconcernshape.Requirement.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Requirement = %s", requirementconcernshapeIdent, targetIdent))
			}
			if requirementconcernshape.Concern != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(requirementconcernshape.Concern.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concern = %s", requirementconcernshapeIdent, targetIdent))
			}
			for _, elem := range requirementconcernshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", requirementconcernshapeIdent, requirementconcernshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, requirementshape := range __gong__sortStageSetInstances(stage.CaptureStage.RequirementShapes, stage.CaptureStage.RequirementShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			requirementshapeIdent := strings.Replace(requirementshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.RequirementShape{Name: %s}).Stage(stage.CaptureStage)", requirementshapeIdent, __gong__toRawStringLiteral(requirementshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", requirementshapeIdent, __gong__toRawStringLiteral(requirementshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", requirementshapeIdent, requirementshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", requirementshapeIdent, requirementshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", requirementshapeIdent, requirementshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", requirementshapeIdent, requirementshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", requirementshapeIdent, requirementshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", requirementshapeIdent, requirementshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", requirementshapeIdent, requirementshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", requirementshapeIdent, __gong__toRawStringLiteral(requirementshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", requirementshapeIdent, requirementshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", requirementshapeIdent, __gong__toRawStringLiteral(requirementshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", requirementshapeIdent, requirementshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", requirementshapeIdent, requirementshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", requirementshapeIdent, __gong__toRawStringLiteral(requirementshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", requirementshapeIdent, requirementshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", requirementshapeIdent, __gong__toRawStringLiteral(requirementshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", requirementshapeIdent, __gong__toRawStringLiteral(requirementshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", requirementshapeIdent, __gong__toRawStringLiteral(requirementshape.FontColor)))
			if requirementshape.Requirement != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(requirementshape.Requirement.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Requirement = %s", requirementshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, requirementviewshape := range __gong__sortStageSetInstances(stage.CaptureStage.RequirementViewShapes, stage.CaptureStage.RequirementViewShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			requirementviewshapeIdent := strings.Replace(requirementviewshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.RequirementViewShape{Name: %s}).Stage(stage.CaptureStage)", requirementviewshapeIdent, __gong__toRawStringLiteral(requirementviewshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", requirementviewshapeIdent, __gong__toRawStringLiteral(requirementviewshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", requirementviewshapeIdent, requirementviewshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", requirementviewshapeIdent, requirementviewshape.EndRatio))
			if requirementviewshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", requirementviewshapeIdent, requirementviewshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", requirementviewshapeIdent))
			}
			if requirementviewshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", requirementviewshapeIdent, requirementviewshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", requirementviewshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", requirementviewshapeIdent, requirementviewshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", requirementviewshapeIdent, requirementviewshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", requirementviewshapeIdent, requirementviewshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", requirementviewshapeIdent, __gong__toRawStringLiteral(requirementviewshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", requirementviewshapeIdent, requirementviewshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", requirementviewshapeIdent, requirementviewshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", requirementviewshapeIdent, __gong__toRawStringLiteral(requirementviewshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", requirementviewshapeIdent, __gong__toRawStringLiteral(requirementviewshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", requirementviewshapeIdent, __gong__toRawStringLiteral(requirementviewshape.FontColor)))
			if requirementviewshape.Requirement != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(requirementviewshape.Requirement.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Requirement = %s", requirementviewshapeIdent, targetIdent))
			}
			if requirementviewshape.View != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(requirementviewshape.View.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.View = %s", requirementviewshapeIdent, targetIdent))
			}
			for _, elem := range requirementviewshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", requirementviewshapeIdent, requirementviewshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, stakeholder := range __gong__sortStageSetInstances(stage.CaptureStage.Stakeholders, stage.CaptureStage.Stakeholder_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			stakeholderIdent := strings.Replace(stakeholder.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.Stakeholder{Name: %s}).Stage(stage.CaptureStage)", stakeholderIdent, __gong__toRawStringLiteral(stakeholder.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", stakeholderIdent, __gong__toRawStringLiteral(stakeholder.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IDAirbus = %s", stakeholderIdent, __gong__toRawStringLiteral(stakeholder.IDAirbus)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", stakeholderIdent, __gong__toRawStringLiteral(stakeholder.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", stakeholderIdent, stakeholder.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", stakeholderIdent, __gong__toRawStringLiteral(stakeholder.Description)))
			for _, elem := range stakeholder.Concerns {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concerns = append(%s.Concerns, %s)", stakeholderIdent, stakeholderIdent, targetIdent))
			}
			for _, elem := range stakeholder.SubStakeholders {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubStakeholders = append(%s.SubStakeholders, %s)", stakeholderIdent, stakeholderIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, stakeholdercompositionshape := range __gong__sortStageSetInstances(stage.CaptureStage.StakeholderCompositionShapes, stage.CaptureStage.StakeholderCompositionShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			stakeholdercompositionshapeIdent := strings.Replace(stakeholdercompositionshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.StakeholderCompositionShape{Name: %s}).Stage(stage.CaptureStage)", stakeholdercompositionshapeIdent, __gong__toRawStringLiteral(stakeholdercompositionshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", stakeholdercompositionshapeIdent, __gong__toRawStringLiteral(stakeholdercompositionshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", stakeholdercompositionshapeIdent, stakeholdercompositionshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", stakeholdercompositionshapeIdent, stakeholdercompositionshape.EndRatio))
			if stakeholdercompositionshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", stakeholdercompositionshapeIdent, stakeholdercompositionshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", stakeholdercompositionshapeIdent))
			}
			if stakeholdercompositionshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", stakeholdercompositionshapeIdent, stakeholdercompositionshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", stakeholdercompositionshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", stakeholdercompositionshapeIdent, stakeholdercompositionshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", stakeholdercompositionshapeIdent, stakeholdercompositionshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", stakeholdercompositionshapeIdent, stakeholdercompositionshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", stakeholdercompositionshapeIdent, __gong__toRawStringLiteral(stakeholdercompositionshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", stakeholdercompositionshapeIdent, stakeholdercompositionshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", stakeholdercompositionshapeIdent, stakeholdercompositionshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", stakeholdercompositionshapeIdent, __gong__toRawStringLiteral(stakeholdercompositionshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", stakeholdercompositionshapeIdent, __gong__toRawStringLiteral(stakeholdercompositionshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", stakeholdercompositionshapeIdent, __gong__toRawStringLiteral(stakeholdercompositionshape.FontColor)))
			if stakeholdercompositionshape.Stakeholder != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(stakeholdercompositionshape.Stakeholder.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Stakeholder = %s", stakeholdercompositionshapeIdent, targetIdent))
			}
			for _, elem := range stakeholdercompositionshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", stakeholdercompositionshapeIdent, stakeholdercompositionshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, stakeholderconcernshape := range __gong__sortStageSetInstances(stage.CaptureStage.StakeholderConcernShapes, stage.CaptureStage.StakeholderConcernShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			stakeholderconcernshapeIdent := strings.Replace(stakeholderconcernshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.StakeholderConcernShape{Name: %s}).Stage(stage.CaptureStage)", stakeholderconcernshapeIdent, __gong__toRawStringLiteral(stakeholderconcernshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", stakeholderconcernshapeIdent, __gong__toRawStringLiteral(stakeholderconcernshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", stakeholderconcernshapeIdent, stakeholderconcernshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", stakeholderconcernshapeIdent, stakeholderconcernshape.EndRatio))
			if stakeholderconcernshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", stakeholderconcernshapeIdent, stakeholderconcernshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", stakeholderconcernshapeIdent))
			}
			if stakeholderconcernshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", stakeholderconcernshapeIdent, stakeholderconcernshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", stakeholderconcernshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", stakeholderconcernshapeIdent, stakeholderconcernshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", stakeholderconcernshapeIdent, stakeholderconcernshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", stakeholderconcernshapeIdent, stakeholderconcernshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", stakeholderconcernshapeIdent, __gong__toRawStringLiteral(stakeholderconcernshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", stakeholderconcernshapeIdent, stakeholderconcernshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", stakeholderconcernshapeIdent, stakeholderconcernshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", stakeholderconcernshapeIdent, __gong__toRawStringLiteral(stakeholderconcernshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", stakeholderconcernshapeIdent, __gong__toRawStringLiteral(stakeholderconcernshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", stakeholderconcernshapeIdent, __gong__toRawStringLiteral(stakeholderconcernshape.FontColor)))
			if stakeholderconcernshape.Stakeholder != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(stakeholderconcernshape.Stakeholder.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Stakeholder = %s", stakeholderconcernshapeIdent, targetIdent))
			}
			if stakeholderconcernshape.Concern != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(stakeholderconcernshape.Concern.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concern = %s", stakeholderconcernshapeIdent, targetIdent))
			}
			for _, elem := range stakeholderconcernshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", stakeholderconcernshapeIdent, stakeholderconcernshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, stakeholdershape := range __gong__sortStageSetInstances(stage.CaptureStage.StakeholderShapes, stage.CaptureStage.StakeholderShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			stakeholdershapeIdent := strings.Replace(stakeholdershape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.StakeholderShape{Name: %s}).Stage(stage.CaptureStage)", stakeholdershapeIdent, __gong__toRawStringLiteral(stakeholdershape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", stakeholdershapeIdent, __gong__toRawStringLiteral(stakeholdershape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", stakeholdershapeIdent, stakeholdershape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", stakeholdershapeIdent, stakeholdershape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", stakeholdershapeIdent, stakeholdershape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", stakeholdershapeIdent, stakeholdershape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", stakeholdershapeIdent, stakeholdershape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", stakeholdershapeIdent, stakeholdershape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", stakeholdershapeIdent, stakeholdershape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", stakeholdershapeIdent, __gong__toRawStringLiteral(stakeholdershape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", stakeholdershapeIdent, stakeholdershape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", stakeholdershapeIdent, __gong__toRawStringLiteral(stakeholdershape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", stakeholdershapeIdent, stakeholdershape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", stakeholdershapeIdent, stakeholdershape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", stakeholdershapeIdent, __gong__toRawStringLiteral(stakeholdershape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", stakeholdershapeIdent, stakeholdershape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", stakeholdershapeIdent, __gong__toRawStringLiteral(stakeholdershape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", stakeholdershapeIdent, __gong__toRawStringLiteral(stakeholdershape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", stakeholdershapeIdent, __gong__toRawStringLiteral(stakeholdershape.FontColor)))
			if stakeholdershape.Stakeholder != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(stakeholdershape.Stakeholder.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Stakeholder = %s", stakeholdershapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, supportlevel := range __gong__sortStageSetInstances(stage.CaptureStage.SupportLevels, stage.CaptureStage.SupportLevel_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			supportlevelIdent := strings.Replace(supportlevel.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.SupportLevel{Name: %s}).Stage(stage.CaptureStage)", supportlevelIdent, __gong__toRawStringLiteral(supportlevel.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", supportlevelIdent, __gong__toRawStringLiteral(supportlevel.Name)))
			if supportlevel.Tool != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(supportlevel.Tool.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Tool = %s", supportlevelIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, tool := range __gong__sortStageSetInstances(stage.CaptureStage.Tools, stage.CaptureStage.Tool_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			toolIdent := strings.Replace(tool.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.Tool{Name: %s}).Stage(stage.CaptureStage)", toolIdent, __gong__toRawStringLiteral(tool.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", toolIdent, __gong__toRawStringLiteral(tool.Name)))
		}
	}
	if stage.CaptureStage != nil {
		for _, view := range __gong__sortStageSetInstances(stage.CaptureStage.Views, stage.CaptureStage.View_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			viewIdent := strings.Replace(view.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.View{Name: %s}).Stage(stage.CaptureStage)", viewIdent, __gong__toRawStringLiteral(view.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", viewIdent, __gong__toRawStringLiteral(view.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", viewIdent, __gong__toRawStringLiteral(view.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", viewIdent, view.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", viewIdent, __gong__toRawStringLiteral(view.Description)))
			for _, elem := range view.Concepts {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concepts = append(%s.Concepts, %s)", viewIdent, viewIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, viewconceptshape := range __gong__sortStageSetInstances(stage.CaptureStage.ViewConceptShapes, stage.CaptureStage.ViewConceptShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			viewconceptshapeIdent := strings.Replace(viewconceptshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.ViewConceptShape{Name: %s}).Stage(stage.CaptureStage)", viewconceptshapeIdent, __gong__toRawStringLiteral(viewconceptshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", viewconceptshapeIdent, __gong__toRawStringLiteral(viewconceptshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", viewconceptshapeIdent, viewconceptshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", viewconceptshapeIdent, viewconceptshape.EndRatio))
			if viewconceptshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = capture.%s", viewconceptshapeIdent, viewconceptshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", viewconceptshapeIdent))
			}
			if viewconceptshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = capture.%s", viewconceptshapeIdent, viewconceptshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", viewconceptshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", viewconceptshapeIdent, viewconceptshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", viewconceptshapeIdent, viewconceptshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", viewconceptshapeIdent, viewconceptshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", viewconceptshapeIdent, __gong__toRawStringLiteral(viewconceptshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", viewconceptshapeIdent, viewconceptshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", viewconceptshapeIdent, viewconceptshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", viewconceptshapeIdent, __gong__toRawStringLiteral(viewconceptshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", viewconceptshapeIdent, __gong__toRawStringLiteral(viewconceptshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", viewconceptshapeIdent, __gong__toRawStringLiteral(viewconceptshape.FontColor)))
			if viewconceptshape.View != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(viewconceptshape.View.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.View = %s", viewconceptshapeIdent, targetIdent))
			}
			if viewconceptshape.Concept != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(viewconceptshape.Concept.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concept = %s", viewconceptshapeIdent, targetIdent))
			}
			for _, elem := range viewconceptshape.ControlPointShapes {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", viewconceptshapeIdent, viewconceptshapeIdent, targetIdent))
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, viewshape := range __gong__sortStageSetInstances(stage.CaptureStage.ViewShapes, stage.CaptureStage.ViewShape_stagedOrder) {
			if lastStageDecl != "CaptureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CaptureStage"
			}
			viewshapeIdent := strings.Replace(viewshape.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&capture.ViewShape{Name: %s}).Stage(stage.CaptureStage)", viewshapeIdent, __gong__toRawStringLiteral(viewshape.Name)))
			if lastStageVal != "CaptureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CaptureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", viewshapeIdent, __gong__toRawStringLiteral(viewshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", viewshapeIdent, viewshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", viewshapeIdent, viewshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", viewshapeIdent, viewshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", viewshapeIdent, viewshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", viewshapeIdent, viewshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", viewshapeIdent, viewshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", viewshapeIdent, viewshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", viewshapeIdent, __gong__toRawStringLiteral(viewshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", viewshapeIdent, viewshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", viewshapeIdent, __gong__toRawStringLiteral(viewshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", viewshapeIdent, viewshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", viewshapeIdent, viewshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", viewshapeIdent, __gong__toRawStringLiteral(viewshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", viewshapeIdent, viewshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", viewshapeIdent, __gong__toRawStringLiteral(viewshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", viewshapeIdent, __gong__toRawStringLiteral(viewshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", viewshapeIdent, __gong__toRawStringLiteral(viewshape.FontColor)))
			if viewshape.View != nil {
				if lastStagePtr != "CaptureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "CaptureStage"
				}
				targetIdent := strings.Replace(viewshape.View.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.View = %s", viewshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, booktargetbookshape := range __gong__sortStageSetInstances(stage.BookTargetBookShapes, stage.BookTargetBookShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			booktargetbookshapeIdent := booktargetbookshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.BookTargetBookShape{Name: %s}).Stage(stage)", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", booktargetbookshapeIdent, booktargetbookshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", booktargetbookshapeIdent, booktargetbookshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", booktargetbookshapeIdent, booktargetbookshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", booktargetbookshapeIdent, booktargetbookshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", booktargetbookshapeIdent, booktargetbookshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", booktargetbookshapeIdent, booktargetbookshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", booktargetbookshapeIdent, booktargetbookshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", booktargetbookshapeIdent, booktargetbookshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", booktargetbookshapeIdent, booktargetbookshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", booktargetbookshapeIdent, booktargetbookshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", booktargetbookshapeIdent, booktargetbookshape.IsLayoutDirectionDifferent))
			if booktargetbookshape.Book != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(booktargetbookshape.Book.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Book = %s", booktargetbookshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, booktargetchaptershape := range __gong__sortStageSetInstances(stage.BookTargetChapterShapes, stage.BookTargetChapterShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			booktargetchaptershapeIdent := booktargetchaptershape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.BookTargetChapterShape{Name: %s}).Stage(stage)", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", booktargetchaptershapeIdent, booktargetchaptershape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", booktargetchaptershapeIdent, booktargetchaptershape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", booktargetchaptershapeIdent, booktargetchaptershape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", booktargetchaptershapeIdent, booktargetchaptershape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", booktargetchaptershapeIdent, booktargetchaptershape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", booktargetchaptershapeIdent, booktargetchaptershape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", booktargetchaptershapeIdent, booktargetchaptershape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", booktargetchaptershapeIdent, booktargetchaptershape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", booktargetchaptershapeIdent, booktargetchaptershape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", booktargetchaptershapeIdent, booktargetchaptershape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", booktargetchaptershapeIdent, booktargetchaptershape.IsLayoutDirectionDifferent))
			if booktargetchaptershape.Chapter != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(booktargetchaptershape.Chapter.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Chapter = %s", booktargetchaptershapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, booktargetimageshape := range __gong__sortStageSetInstances(stage.BookTargetImageShapes, stage.BookTargetImageShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			booktargetimageshapeIdent := booktargetimageshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.BookTargetImageShape{Name: %s}).Stage(stage)", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", booktargetimageshapeIdent, booktargetimageshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", booktargetimageshapeIdent, booktargetimageshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", booktargetimageshapeIdent, booktargetimageshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", booktargetimageshapeIdent, booktargetimageshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", booktargetimageshapeIdent, booktargetimageshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", booktargetimageshapeIdent, booktargetimageshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", booktargetimageshapeIdent, booktargetimageshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", booktargetimageshapeIdent, booktargetimageshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", booktargetimageshapeIdent, booktargetimageshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", booktargetimageshapeIdent, booktargetimageshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", booktargetimageshapeIdent, booktargetimageshape.IsLayoutDirectionDifferent))
			if booktargetimageshape.Image != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(booktargetimageshape.Image.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Image = %s", booktargetimageshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, booktargetparagraphshape := range __gong__sortStageSetInstances(stage.BookTargetParagraphShapes, stage.BookTargetParagraphShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			booktargetparagraphshapeIdent := booktargetparagraphshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.BookTargetParagraphShape{Name: %s}).Stage(stage)", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", booktargetparagraphshapeIdent, booktargetparagraphshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", booktargetparagraphshapeIdent, booktargetparagraphshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", booktargetparagraphshapeIdent, booktargetparagraphshape.IsLayoutDirectionDifferent))
			if booktargetparagraphshape.Paragraph != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(booktargetparagraphshape.Paragraph.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraph = %s", booktargetparagraphshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, captureconceptset := range __gong__sortStageSetInstances(stage.CaptureConceptSets, stage.CaptureConceptSet_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			captureconceptsetIdent := captureconceptset.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.CaptureConceptSet{Name: %s}).Stage(stage)", captureconceptsetIdent, __gong__toRawStringLiteral(captureconceptset.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", captureconceptsetIdent, __gong__toRawStringLiteral(captureconceptset.Name)))
			if captureconceptset.Kind.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Kind = models.%s", captureconceptsetIdent, captureconceptset.Kind.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Kind = \"\"", captureconceptsetIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", captureconceptsetIdent, __gong__toRawStringLiteral(captureconceptset.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", captureconceptsetIdent, captureconceptset.IsExpanded))
		}
	}
	if stage != nil {
		for _, captureconceptsetshape := range __gong__sortStageSetInstances(stage.CaptureConceptSetShapes, stage.CaptureConceptSetShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			captureconceptsetshapeIdent := captureconceptsetshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.CaptureConceptSetShape{Name: %s}).Stage(stage)", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", captureconceptsetshapeIdent, captureconceptsetshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", captureconceptsetshapeIdent, captureconceptsetshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", captureconceptsetshapeIdent, captureconceptsetshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", captureconceptsetshapeIdent, captureconceptsetshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", captureconceptsetshapeIdent, captureconceptsetshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", captureconceptsetshapeIdent, captureconceptsetshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", captureconceptsetshapeIdent, captureconceptsetshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", captureconceptsetshapeIdent, captureconceptsetshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", captureconceptsetshapeIdent, captureconceptsetshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", captureconceptsetshapeIdent, captureconceptsetshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", captureconceptsetshapeIdent, captureconceptsetshape.IsLayoutDirectionDifferent))
			if captureconceptsetshape.CaptureConceptSet != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := captureconceptsetshape.CaptureConceptSet.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConceptSet = %s", captureconceptsetshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, captureconceptshape := range __gong__sortStageSetInstances(stage.CaptureConceptShapes, stage.CaptureConceptShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			captureconceptshapeIdent := captureconceptshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.CaptureConceptShape{Name: %s}).Stage(stage)", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", captureconceptshapeIdent, captureconceptshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", captureconceptshapeIdent, captureconceptshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", captureconceptshapeIdent, captureconceptshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", captureconceptshapeIdent, captureconceptshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", captureconceptshapeIdent, captureconceptshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", captureconceptshapeIdent, captureconceptshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", captureconceptshapeIdent, captureconceptshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", captureconceptshapeIdent, captureconceptshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", captureconceptshapeIdent, captureconceptshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", captureconceptshapeIdent, captureconceptshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", captureconceptshapeIdent, captureconceptshape.IsLayoutDirectionDifferent))
			if captureconceptshape.Concept != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(captureconceptshape.Concept.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concept = %s", captureconceptshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, captureconcernshape := range __gong__sortStageSetInstances(stage.CaptureConcernShapes, stage.CaptureConcernShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			captureconcernshapeIdent := captureconcernshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.CaptureConcernShape{Name: %s}).Stage(stage)", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", captureconcernshapeIdent, captureconcernshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", captureconcernshapeIdent, captureconcernshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", captureconcernshapeIdent, captureconcernshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", captureconcernshapeIdent, captureconcernshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", captureconcernshapeIdent, captureconcernshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", captureconcernshapeIdent, captureconcernshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", captureconcernshapeIdent, captureconcernshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", captureconcernshapeIdent, captureconcernshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", captureconcernshapeIdent, captureconcernshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", captureconcernshapeIdent, captureconcernshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", captureconcernshapeIdent, captureconcernshape.IsLayoutDirectionDifferent))
			if captureconcernshape.Concern != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(captureconcernshape.Concern.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Concern = %s", captureconcernshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, capturedeliverableshape := range __gong__sortStageSetInstances(stage.CaptureDeliverableShapes, stage.CaptureDeliverableShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			capturedeliverableshapeIdent := capturedeliverableshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.CaptureDeliverableShape{Name: %s}).Stage(stage)", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", capturedeliverableshapeIdent, capturedeliverableshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", capturedeliverableshapeIdent, capturedeliverableshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", capturedeliverableshapeIdent, capturedeliverableshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", capturedeliverableshapeIdent, capturedeliverableshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", capturedeliverableshapeIdent, capturedeliverableshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", capturedeliverableshapeIdent, capturedeliverableshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", capturedeliverableshapeIdent, capturedeliverableshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", capturedeliverableshapeIdent, capturedeliverableshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", capturedeliverableshapeIdent, capturedeliverableshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", capturedeliverableshapeIdent, capturedeliverableshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", capturedeliverableshapeIdent, capturedeliverableshape.IsLayoutDirectionDifferent))
			if capturedeliverableshape.Deliverable != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(capturedeliverableshape.Deliverable.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Deliverable = %s", capturedeliverableshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, capturediagramshape := range __gong__sortStageSetInstances(stage.CaptureDiagramShapes, stage.CaptureDiagramShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			capturediagramshapeIdent := capturediagramshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.CaptureDiagramShape{Name: %s}).Stage(stage)", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", capturediagramshapeIdent, capturediagramshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", capturediagramshapeIdent, capturediagramshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", capturediagramshapeIdent, capturediagramshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", capturediagramshapeIdent, capturediagramshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", capturediagramshapeIdent, capturediagramshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", capturediagramshapeIdent, capturediagramshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", capturediagramshapeIdent, capturediagramshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", capturediagramshapeIdent, capturediagramshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", capturediagramshapeIdent, capturediagramshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", capturediagramshapeIdent, capturediagramshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", capturediagramshapeIdent, capturediagramshape.IsLayoutDirectionDifferent))
			if capturediagramshape.Diagram != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(capturediagramshape.Diagram.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Diagram = %s", capturediagramshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, capturenoteshape := range __gong__sortStageSetInstances(stage.CaptureNoteShapes, stage.CaptureNoteShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			capturenoteshapeIdent := capturenoteshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.CaptureNoteShape{Name: %s}).Stage(stage)", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", capturenoteshapeIdent, capturenoteshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", capturenoteshapeIdent, capturenoteshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", capturenoteshapeIdent, capturenoteshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", capturenoteshapeIdent, capturenoteshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", capturenoteshapeIdent, capturenoteshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", capturenoteshapeIdent, capturenoteshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", capturenoteshapeIdent, capturenoteshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", capturenoteshapeIdent, capturenoteshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", capturenoteshapeIdent, capturenoteshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", capturenoteshapeIdent, capturenoteshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", capturenoteshapeIdent, capturenoteshape.IsLayoutDirectionDifferent))
			if capturenoteshape.Note != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(capturenoteshape.Note.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", capturenoteshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, capturerequirementshape := range __gong__sortStageSetInstances(stage.CaptureRequirementShapes, stage.CaptureRequirementShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			capturerequirementshapeIdent := capturerequirementshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.CaptureRequirementShape{Name: %s}).Stage(stage)", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", capturerequirementshapeIdent, capturerequirementshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", capturerequirementshapeIdent, capturerequirementshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", capturerequirementshapeIdent, capturerequirementshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", capturerequirementshapeIdent, capturerequirementshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", capturerequirementshapeIdent, capturerequirementshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", capturerequirementshapeIdent, capturerequirementshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", capturerequirementshapeIdent, capturerequirementshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", capturerequirementshapeIdent, capturerequirementshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", capturerequirementshapeIdent, capturerequirementshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", capturerequirementshapeIdent, capturerequirementshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", capturerequirementshapeIdent, capturerequirementshape.IsLayoutDirectionDifferent))
			if capturerequirementshape.Requirement != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(capturerequirementshape.Requirement.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Requirement = %s", capturerequirementshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, capturestakeholdershape := range __gong__sortStageSetInstances(stage.CaptureStakeholderShapes, stage.CaptureStakeholderShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			capturestakeholdershapeIdent := capturestakeholdershape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.CaptureStakeholderShape{Name: %s}).Stage(stage)", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", capturestakeholdershapeIdent, capturestakeholdershape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", capturestakeholdershapeIdent, capturestakeholdershape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", capturestakeholdershapeIdent, capturestakeholdershape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", capturestakeholdershapeIdent, capturestakeholdershape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", capturestakeholdershapeIdent, capturestakeholdershape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", capturestakeholdershapeIdent, capturestakeholdershape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", capturestakeholdershapeIdent, capturestakeholdershape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", capturestakeholdershapeIdent, capturestakeholdershape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", capturestakeholdershapeIdent, capturestakeholdershape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", capturestakeholdershapeIdent, capturestakeholdershape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", capturestakeholdershapeIdent, capturestakeholdershape.IsLayoutDirectionDifferent))
			if capturestakeholdershape.Stakeholder != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(capturestakeholdershape.Stakeholder.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Stakeholder = %s", capturestakeholdershapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, captureviewshape := range __gong__sortStageSetInstances(stage.CaptureViewShapes, stage.CaptureViewShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			captureviewshapeIdent := captureviewshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.CaptureViewShape{Name: %s}).Stage(stage)", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", captureviewshapeIdent, captureviewshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", captureviewshapeIdent, captureviewshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", captureviewshapeIdent, captureviewshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", captureviewshapeIdent, captureviewshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", captureviewshapeIdent, captureviewshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", captureviewshapeIdent, captureviewshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", captureviewshapeIdent, captureviewshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", captureviewshapeIdent, captureviewshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", captureviewshapeIdent, captureviewshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", captureviewshapeIdent, captureviewshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", captureviewshapeIdent, captureviewshape.IsLayoutDirectionDifferent))
			if captureviewshape.View != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(captureviewshape.View.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.View = %s", captureviewshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, contentcorrespondence := range __gong__sortStageSetInstances(stage.ContentCorrespondences, stage.ContentCorrespondence_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			contentcorrespondenceIdent := contentcorrespondence.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ContentCorrespondence{Name: %s}).Stage(stage)", contentcorrespondenceIdent, __gong__toRawStringLiteral(contentcorrespondence.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", contentcorrespondenceIdent, __gong__toRawStringLiteral(contentcorrespondence.Name)))
			if contentcorrespondence.Role.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Role = models.%s", contentcorrespondenceIdent, contentcorrespondence.Role.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Role = \"\"", contentcorrespondenceIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Rationale = %s", contentcorrespondenceIdent, __gong__toRawStringLiteral(contentcorrespondence.Rationale)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", contentcorrespondenceIdent, __gong__toRawStringLiteral(contentcorrespondence.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", contentcorrespondenceIdent, contentcorrespondence.IsExpanded))
			for _, elem := range contentcorrespondence.CaptureConceptSets {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConceptSets = append(%s.CaptureConceptSets, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
			}
			for _, elem := range contentcorrespondence.CaptureStakeholders {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureStakeholders = append(%s.CaptureStakeholders, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)", targetIdent, targetIdent, contentcorrespondenceIdent))
			}
			for _, elem := range contentcorrespondence.CaptureConcerns {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConcerns = append(%s.CaptureConcerns, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)", targetIdent, targetIdent, contentcorrespondenceIdent))
			}
			for _, elem := range contentcorrespondence.CaptureDeliverables {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureDeliverables = append(%s.CaptureDeliverables, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)", targetIdent, targetIdent, contentcorrespondenceIdent))
			}
			for _, elem := range contentcorrespondence.CaptureRequirements {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureRequirements = append(%s.CaptureRequirements, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)", targetIdent, targetIdent, contentcorrespondenceIdent))
			}
			for _, elem := range contentcorrespondence.CaptureViews {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureViews = append(%s.CaptureViews, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)", targetIdent, targetIdent, contentcorrespondenceIdent))
			}
			for _, elem := range contentcorrespondence.CaptureConcepts {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConcepts = append(%s.CaptureConcepts, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)", targetIdent, targetIdent, contentcorrespondenceIdent))
			}
			for _, elem := range contentcorrespondence.CaptureNotes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureNotes = append(%s.CaptureNotes, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)", targetIdent, targetIdent, contentcorrespondenceIdent))
			}
			for _, elem := range contentcorrespondence.TargetBooks {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetBooks = append(%s.TargetBooks, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_sources = append(%s.IF_to_sources, %s)", targetIdent, targetIdent, contentcorrespondenceIdent))
			}
			for _, elem := range contentcorrespondence.TargetChapters {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetChapters = append(%s.TargetChapters, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_sources = append(%s.IF_to_sources, %s)", targetIdent, targetIdent, contentcorrespondenceIdent))
			}
			for _, elem := range contentcorrespondence.TargetParagraphs {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetParagraphs = append(%s.TargetParagraphs, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_sources = append(%s.IF_to_sources, %s)", targetIdent, targetIdent, contentcorrespondenceIdent))
			}
		}
	}
	if stage != nil {
		for _, contentcorrespondenceshape := range __gong__sortStageSetInstances(stage.ContentCorrespondenceShapes, stage.ContentCorrespondenceShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			contentcorrespondenceshapeIdent := contentcorrespondenceshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ContentCorrespondenceShape{Name: %s}).Stage(stage)", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", contentcorrespondenceshapeIdent, contentcorrespondenceshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", contentcorrespondenceshapeIdent, contentcorrespondenceshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", contentcorrespondenceshapeIdent, contentcorrespondenceshape.IsLayoutDirectionDifferent))
			if contentcorrespondenceshape.ContentCorrespondence != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := contentcorrespondenceshape.ContentCorrespondence.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ContentCorrespondence = %s", contentcorrespondenceshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagramcorrespondence := range __gong__sortStageSetInstances(stage.DiagramCorrespondences, stage.DiagramCorrespondence_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			diagramcorrespondenceIdent := diagramcorrespondence.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DiagramCorrespondence{Name: %s}).Stage(stage)", diagramcorrespondenceIdent, __gong__toRawStringLiteral(diagramcorrespondence.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramcorrespondenceIdent, __gong__toRawStringLiteral(diagramcorrespondence.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.CaptionOverride = %s", diagramcorrespondenceIdent, __gong__toRawStringLiteral(diagramcorrespondence.CaptionOverride)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagramcorrespondenceIdent, __gong__toRawStringLiteral(diagramcorrespondence.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagramcorrespondenceIdent, diagramcorrespondence.IsExpanded))
			for _, elem := range diagramcorrespondence.CaptureConceptSets {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConceptSets = append(%s.CaptureConceptSets, %s)", diagramcorrespondenceIdent, diagramcorrespondenceIdent, targetIdent))
			}
			for _, elem := range diagramcorrespondence.CaptureDiagrams {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureDiagrams = append(%s.CaptureDiagrams, %s)", diagramcorrespondenceIdent, diagramcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)", targetIdent, targetIdent, diagramcorrespondenceIdent))
			}
			for _, elem := range diagramcorrespondence.TargetImages {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetImages = append(%s.TargetImages, %s)", diagramcorrespondenceIdent, diagramcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_sources = append(%s.IF_to_sources, %s)", targetIdent, targetIdent, diagramcorrespondenceIdent))
			}
			for _, elem := range diagramcorrespondence.TargetChapters {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetChapters = append(%s.TargetChapters, %s)", diagramcorrespondenceIdent, diagramcorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_sources = append(%s.IF_to_sources, %s)", targetIdent, targetIdent, diagramcorrespondenceIdent))
			}
		}
	}
	if stage != nil {
		for _, diagramcorrespondenceshape := range __gong__sortStageSetInstances(stage.DiagramCorrespondenceShapes, stage.DiagramCorrespondenceShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			diagramcorrespondenceshapeIdent := diagramcorrespondenceshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DiagramCorrespondenceShape{Name: %s}).Stage(stage)", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.IsLayoutDirectionDifferent))
			if diagramcorrespondenceshape.DiagramCorrespondence != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := diagramcorrespondenceshape.DiagramCorrespondence.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramCorrespondence = %s", diagramcorrespondenceshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagrammmp := range __gong__sortStageSetInstances(stage.DiagramMmps, stage.DiagramMmp_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			diagrammmpIdent := diagrammmp.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DiagramMmp{Name: %s}).Stage(stage)", diagrammmpIdent, __gong__toRawStringLiteral(diagrammmp.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagrammmpIdent, __gong__toRawStringLiteral(diagrammmp.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", diagrammmpIdent, __gong__toRawStringLiteral(diagrammmp.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagrammmpIdent, __gong__toRawStringLiteral(diagrammmp.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagrammmpIdent, diagrammmp.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", diagrammmpIdent, diagrammmp.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable_ = %t", diagrammmpIdent, diagrammmp.IsEditable_))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPrefix = %t", diagrammmpIdent, diagrammmp.IsShowPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInAutoLayoutMode = %t", diagrammmpIdent, diagrammmp.IsInAutoLayoutMode))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagrammmpIdent, diagrammmp.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagrammmpIdent, diagrammmp.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxWidth = %f", diagrammmpIdent, diagrammmp.DefaultBoxWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxHeigth = %f", diagrammmpIdent, diagrammmp.DefaultBoxHeigth))
			values.WriteString(fmt.Sprintf("\n\t%s.IsCaptureElementsNodeExpanded = %t", diagrammmpIdent, diagrammmp.IsCaptureElementsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsContentCorrespondencesNodeExpanded = %t", diagrammmpIdent, diagrammmp.IsContentCorrespondencesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDiagramCorrespondencesNodeExpanded = %t", diagrammmpIdent, diagrammmp.IsDiagramCorrespondencesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsBookElementsNodeExpanded = %t", diagrammmpIdent, diagrammmp.IsBookElementsNodeExpanded))
			for _, elem := range diagrammmp.ContentCorrespondences {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ContentCorrespondences = append(%s.ContentCorrespondences, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.ContentCorrespondence_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ContentCorrespondence_Shapes = append(%s.ContentCorrespondence_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.DiagramCorrespondences {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramCorrespondences = append(%s.DiagramCorrespondences, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.DiagramCorrespondence_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramCorrespondence_Shapes = append(%s.DiagramCorrespondence_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureConceptSet_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConceptSet_Shapes = append(%s.CaptureConceptSet_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureStakeholder_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureStakeholder_Shapes = append(%s.CaptureStakeholder_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureConcern_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConcern_Shapes = append(%s.CaptureConcern_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureDeliverable_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureDeliverable_Shapes = append(%s.CaptureDeliverable_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureRequirement_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureRequirement_Shapes = append(%s.CaptureRequirement_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureView_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureView_Shapes = append(%s.CaptureView_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureConcept_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConcept_Shapes = append(%s.CaptureConcept_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureNote_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureNote_Shapes = append(%s.CaptureNote_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureDiagram_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureDiagram_Shapes = append(%s.CaptureDiagram_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.BookTargetBook_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BookTargetBook_Shapes = append(%s.BookTargetBook_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.BookTargetChapter_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BookTargetChapter_Shapes = append(%s.BookTargetChapter_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.BookTargetParagraph_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BookTargetParagraph_Shapes = append(%s.BookTargetParagraph_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.BookTargetImage_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BookTargetImage_Shapes = append(%s.BookTargetImage_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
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
			if library.Language.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Language = models.%s", libraryIdent, library.Language.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Language = \"\"", libraryIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", libraryIdent, __gong__toRawStringLiteral(library.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", libraryIdent, library.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRootLibrary = %t", libraryIdent, library.IsRootLibrary))
			values.WriteString(fmt.Sprintf("\n\t%s.NbPixPerCharacter = %f", libraryIdent, library.NbPixPerCharacter))
			values.WriteString(fmt.Sprintf("\n\t%s.LogoSVGFile = %s", libraryIdent, __gong__toRawStringLiteral(library.LogoSVGFile)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubLibrariesNodeExpanded = %t", libraryIdent, library.IsSubLibrariesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsConceptSetsNodeExpanded = %t", libraryIdent, library.IsConceptSetsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsContentCorrespondencesNodeExpanded = %t", libraryIdent, library.IsContentCorrespondencesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDiagramCorrespondencesNodeExpanded = %t", libraryIdent, library.IsDiagramCorrespondencesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDiagramsNodeExpanded = %t", libraryIdent, library.IsDiagramsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsCaptureToBookNodeExpanded = %t", libraryIdent, library.IsCaptureToBookNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsBookToCaptureNodeExpanded = %t", libraryIdent, library.IsBookToCaptureNodeExpanded))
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
			for _, elem := range library.CaptureConceptSets {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConceptSets = append(%s.CaptureConceptSets, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ContentCorrespondences {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ContentCorrespondences = append(%s.ContentCorrespondences, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DiagramCorrespondences {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramCorrespondences = append(%s.DiagramCorrespondences, %s)", libraryIdent, libraryIdent, targetIdent))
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
			for _, elem := range library.ContentCorrespondencesWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ContentCorrespondencesWhoseNodeIsExpanded = append(%s.ContentCorrespondencesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DiagramCorrespondencesWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramCorrespondencesWhoseNodeIsExpanded = append(%s.DiagramCorrespondencesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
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
go run github.com/fullstack-lang/gong/dsm/mmp/go/models/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/dsm/mmp/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	book "github.com/fullstack-lang/gong/dsm/book/go/models"%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *models.Stage
	_ *capture.Stage
	_ *book.Stage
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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/dsm/mmp/go/models" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/dsm/mmp/go/models\"", fmt.Sprintf("%q", modelsPackageName))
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
	ident := gong_runtime.FormatExportIdentifier("mmp", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_mmp.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_mmp.go")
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

	forced_BookStage := make(map[any]bool)
	forced_CaptureStage := make(map[any]bool)
	if stage.BookStage != nil {
		stage.BookStage.SetForcedExportInstances(forced_BookStage)
		defer stage.BookStage.SetForcedExportInstances(nil)
	}
	if stage.CaptureStage != nil {
		stage.CaptureStage.SetForcedExportInstances(forced_CaptureStage)
		defer stage.CaptureStage.SetForcedExportInstances(nil)
	}

	if stage.BookStage != nil {
		subFile := filepath.Join(dirPath, stage.BookStage.GetDirStageFileName())
		_, statErr := os.Stat(subFile)
		if stage.BookStage.HasLocalInstances() || len(stage.BookStage.GetKnownExportsMap()) > 0 || statErr == nil {
			subImports, errSub := stage.BookStage.MarshallOwnDirectory(dirPath)
			if errSub != nil {
				return errSub
			}
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	if stage.CaptureStage != nil {
		subFile := filepath.Join(dirPath, stage.CaptureStage.GetDirStageFileName())
		_, statErr := os.Stat(subFile)
		if stage.CaptureStage.HasLocalInstances() || len(stage.CaptureStage.GetKnownExportsMap()) > 0 || statErr == nil {
			subImports, errSub := stage.CaptureStage.MarshallOwnDirectory(dirPath)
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
	managedFiles["stage_mmp.go"] = true
	if stage.BookStage != nil {
		managedFiles[stage.BookStage.GetDirStageFileName()] = true
	}
	if stage.CaptureStage != nil {
		managedFiles[stage.CaptureStage.GetDirStageFileName()] = true
	}

	keepRefs := gong_runtime.CollectReferencedExportIdentsInDir(dirPath, managedFiles)
	stage.GongCompactForSquash(make(map[any]bool), keepRefs)

	stage.SetSuppressTombstones(true, keepRefs)
	defer stage.SetSuppressTombstones(false, nil)
	if stage.BookStage != nil {
		stage.BookStage.SetSuppressTombstones(true, keepRefs)
		defer stage.BookStage.SetSuppressTombstones(false, nil)
	}
	if stage.CaptureStage != nil {
		stage.CaptureStage.SetSuppressTombstones(true, keepRefs)
		defer stage.CaptureStage.SetSuppressTombstones(false, nil)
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
	managedFiles["stage_mmp.go"] = true
	if stage.BookStage != nil {
		managedFiles[stage.BookStage.GetDirStageFileName()] = true
	}
	if stage.CaptureStage != nil {
		managedFiles[stage.CaptureStage.GetDirStageFileName()] = true
	}

	keepRefs := gong_runtime.CollectReferencedExportIdentsInFiles(existingFiles, managedFiles)
	stage.GongCompactForSquash(make(map[any]bool), keepRefs)

	stage.SetSuppressTombstones(true, keepRefs)
	defer stage.SetSuppressTombstones(false, nil)
	if stage.BookStage != nil {
		stage.BookStage.SetSuppressTombstones(true, keepRefs)
		defer stage.BookStage.SetSuppressTombstones(false, nil)
	}
	if stage.CaptureStage != nil {
		stage.CaptureStage.SetSuppressTombstones(true, keepRefs)
		defer stage.CaptureStage.SetSuppressTombstones(false, nil)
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
	return "stage_mmp.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_mmp.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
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

	forced_BookStage := make(map[any]bool)
	forced_CaptureStage := make(map[any]bool)
	if stage.BookStage != nil {
		stage.BookStage.SetForcedExportInstances(forced_BookStage)
		defer stage.BookStage.SetForcedExportInstances(nil)
	}
	if stage.CaptureStage != nil {
		stage.CaptureStage.SetForcedExportInstances(forced_CaptureStage)
		defer stage.CaptureStage.SetForcedExportInstances(nil)
	}

	if stage.BookStage != nil {
		if stage.BookStage.HasLocalInstances() || len(stage.BookStage.GetKnownExportsMap()) > 0 {
			subCode, subImports, errSub := stage.BookStage.MarshallOwnDirectoryCode("data", nil)
			if errSub != nil {
				return nil, errSub
			}
			files[stage.BookStage.GetDirStageFileName()] = []byte(subCode)
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	if stage.CaptureStage != nil {
		if stage.CaptureStage.HasLocalInstances() || len(stage.CaptureStage.GetKnownExportsMap()) > 0 {
			subCode, subImports, errSub := stage.CaptureStage.MarshallOwnDirectoryCode("data", nil)
			if errSub != nil {
				return nil, errSub
			}
			files[stage.CaptureStage.GetDirStageFileName()] = []byte(subCode)
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	code, ownImports, err := stage.MarshallOwnDirectoryCode("data", nil)
	if err != nil {
		return nil, err
	}
	files["stage_mmp.go"] = []byte(code)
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
// suitable for directory-based module persistence (exposing StageMmp).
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
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_mmp.go", existingFileBytes) {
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
		for _, booktargetbookshape := range __gong__sortStageSetInstances(stage.BookTargetBookShapes, stage.BookTargetBookShape_stagedOrder) {
			if stage.IsExternalInstance(booktargetbookshape) {
				continue
			}
			booktargetbookshapeIdent := strings.Replace(booktargetbookshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(booktargetbookshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(booktargetbookshape)
				stage.RecordKnownExport(expIdent, "BookTargetBookShape", booktargetbookshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.BookTargetBookShape{Name: %s}", expIdent, __gong__toRawStringLiteral(booktargetbookshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", booktargetbookshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.BookTargetBookShape{Name: %s}).Stage(stage)", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", booktargetbookshapeIdent, booktargetbookshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", booktargetbookshapeIdent, booktargetbookshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", booktargetbookshapeIdent, booktargetbookshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", booktargetbookshapeIdent, booktargetbookshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", booktargetbookshapeIdent, booktargetbookshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", booktargetbookshapeIdent, booktargetbookshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", booktargetbookshapeIdent, booktargetbookshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", booktargetbookshapeIdent, booktargetbookshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", booktargetbookshapeIdent, booktargetbookshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", booktargetbookshapeIdent, booktargetbookshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", booktargetbookshapeIdent, __gong__toRawStringLiteral(booktargetbookshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", booktargetbookshapeIdent, booktargetbookshape.IsLayoutDirectionDifferent))
			if booktargetbookshape.Book != nil {
				if stage.BookStage != nil {
					if extRef, isExt := stage.BookStage.GetExternalExport(booktargetbookshape.Book); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.BookStage.GongGetExportIdentifier(booktargetbookshape.Book)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Book = %s", booktargetbookshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, booktargetchaptershape := range __gong__sortStageSetInstances(stage.BookTargetChapterShapes, stage.BookTargetChapterShape_stagedOrder) {
			if stage.IsExternalInstance(booktargetchaptershape) {
				continue
			}
			booktargetchaptershapeIdent := strings.Replace(booktargetchaptershape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(booktargetchaptershape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(booktargetchaptershape)
				stage.RecordKnownExport(expIdent, "BookTargetChapterShape", booktargetchaptershape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.BookTargetChapterShape{Name: %s}", expIdent, __gong__toRawStringLiteral(booktargetchaptershape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", booktargetchaptershapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.BookTargetChapterShape{Name: %s}).Stage(stage)", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", booktargetchaptershapeIdent, booktargetchaptershape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", booktargetchaptershapeIdent, booktargetchaptershape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", booktargetchaptershapeIdent, booktargetchaptershape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", booktargetchaptershapeIdent, booktargetchaptershape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", booktargetchaptershapeIdent, booktargetchaptershape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", booktargetchaptershapeIdent, booktargetchaptershape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", booktargetchaptershapeIdent, booktargetchaptershape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", booktargetchaptershapeIdent, booktargetchaptershape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", booktargetchaptershapeIdent, booktargetchaptershape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", booktargetchaptershapeIdent, booktargetchaptershape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", booktargetchaptershapeIdent, __gong__toRawStringLiteral(booktargetchaptershape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", booktargetchaptershapeIdent, booktargetchaptershape.IsLayoutDirectionDifferent))
			if booktargetchaptershape.Chapter != nil {
				if stage.BookStage != nil {
					if extRef, isExt := stage.BookStage.GetExternalExport(booktargetchaptershape.Chapter); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.BookStage.GongGetExportIdentifier(booktargetchaptershape.Chapter)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Chapter = %s", booktargetchaptershapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, booktargetimageshape := range __gong__sortStageSetInstances(stage.BookTargetImageShapes, stage.BookTargetImageShape_stagedOrder) {
			if stage.IsExternalInstance(booktargetimageshape) {
				continue
			}
			booktargetimageshapeIdent := strings.Replace(booktargetimageshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(booktargetimageshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(booktargetimageshape)
				stage.RecordKnownExport(expIdent, "BookTargetImageShape", booktargetimageshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.BookTargetImageShape{Name: %s}", expIdent, __gong__toRawStringLiteral(booktargetimageshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", booktargetimageshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.BookTargetImageShape{Name: %s}).Stage(stage)", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", booktargetimageshapeIdent, booktargetimageshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", booktargetimageshapeIdent, booktargetimageshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", booktargetimageshapeIdent, booktargetimageshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", booktargetimageshapeIdent, booktargetimageshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", booktargetimageshapeIdent, booktargetimageshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", booktargetimageshapeIdent, booktargetimageshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", booktargetimageshapeIdent, booktargetimageshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", booktargetimageshapeIdent, booktargetimageshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", booktargetimageshapeIdent, booktargetimageshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", booktargetimageshapeIdent, booktargetimageshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", booktargetimageshapeIdent, __gong__toRawStringLiteral(booktargetimageshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", booktargetimageshapeIdent, booktargetimageshape.IsLayoutDirectionDifferent))
			if booktargetimageshape.Image != nil {
				if stage.BookStage != nil {
					if extRef, isExt := stage.BookStage.GetExternalExport(booktargetimageshape.Image); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.BookStage.GongGetExportIdentifier(booktargetimageshape.Image)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Image = %s", booktargetimageshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, booktargetparagraphshape := range __gong__sortStageSetInstances(stage.BookTargetParagraphShapes, stage.BookTargetParagraphShape_stagedOrder) {
			if stage.IsExternalInstance(booktargetparagraphshape) {
				continue
			}
			booktargetparagraphshapeIdent := strings.Replace(booktargetparagraphshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(booktargetparagraphshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(booktargetparagraphshape)
				stage.RecordKnownExport(expIdent, "BookTargetParagraphShape", booktargetparagraphshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.BookTargetParagraphShape{Name: %s}", expIdent, __gong__toRawStringLiteral(booktargetparagraphshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", booktargetparagraphshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.BookTargetParagraphShape{Name: %s}).Stage(stage)", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", booktargetparagraphshapeIdent, booktargetparagraphshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", booktargetparagraphshapeIdent, booktargetparagraphshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", booktargetparagraphshapeIdent, booktargetparagraphshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", booktargetparagraphshapeIdent, __gong__toRawStringLiteral(booktargetparagraphshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", booktargetparagraphshapeIdent, booktargetparagraphshape.IsLayoutDirectionDifferent))
			if booktargetparagraphshape.Paragraph != nil {
				if stage.BookStage != nil {
					if extRef, isExt := stage.BookStage.GetExternalExport(booktargetparagraphshape.Paragraph); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.BookStage.GongGetExportIdentifier(booktargetparagraphshape.Paragraph)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Paragraph = %s", booktargetparagraphshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, captureconceptset := range __gong__sortStageSetInstances(stage.CaptureConceptSets, stage.CaptureConceptSet_stagedOrder) {
			if stage.IsExternalInstance(captureconceptset) {
				continue
			}
			captureconceptsetIdent := strings.Replace(captureconceptset.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(captureconceptset)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(captureconceptset)
				stage.RecordKnownExport(expIdent, "CaptureConceptSet", captureconceptset.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.CaptureConceptSet{Name: %s}", expIdent, __gong__toRawStringLiteral(captureconceptset.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", captureconceptsetIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.CaptureConceptSet{Name: %s}).Stage(stage)", captureconceptsetIdent, __gong__toRawStringLiteral(captureconceptset.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", captureconceptsetIdent, __gong__toRawStringLiteral(captureconceptset.Name)))
			if captureconceptset.Kind.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Kind = mmp.%s", captureconceptsetIdent, captureconceptset.Kind.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Kind = \"\"", captureconceptsetIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", captureconceptsetIdent, __gong__toRawStringLiteral(captureconceptset.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", captureconceptsetIdent, captureconceptset.IsExpanded))
		}
	}
	if stage != nil {
		for _, captureconceptsetshape := range __gong__sortStageSetInstances(stage.CaptureConceptSetShapes, stage.CaptureConceptSetShape_stagedOrder) {
			if stage.IsExternalInstance(captureconceptsetshape) {
				continue
			}
			captureconceptsetshapeIdent := strings.Replace(captureconceptsetshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(captureconceptsetshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(captureconceptsetshape)
				stage.RecordKnownExport(expIdent, "CaptureConceptSetShape", captureconceptsetshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.CaptureConceptSetShape{Name: %s}", expIdent, __gong__toRawStringLiteral(captureconceptsetshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", captureconceptsetshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.CaptureConceptSetShape{Name: %s}).Stage(stage)", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", captureconceptsetshapeIdent, captureconceptsetshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", captureconceptsetshapeIdent, captureconceptsetshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", captureconceptsetshapeIdent, captureconceptsetshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", captureconceptsetshapeIdent, captureconceptsetshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", captureconceptsetshapeIdent, captureconceptsetshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", captureconceptsetshapeIdent, captureconceptsetshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", captureconceptsetshapeIdent, captureconceptsetshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", captureconceptsetshapeIdent, captureconceptsetshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", captureconceptsetshapeIdent, captureconceptsetshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", captureconceptsetshapeIdent, captureconceptsetshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", captureconceptsetshapeIdent, __gong__toRawStringLiteral(captureconceptsetshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", captureconceptsetshapeIdent, captureconceptsetshape.IsLayoutDirectionDifferent))
			if captureconceptsetshape.CaptureConceptSet != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(captureconceptsetshape.CaptureConceptSet); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(captureconceptsetshape.CaptureConceptSet)
				} else {
					targetIdent = strings.Replace(captureconceptsetshape.CaptureConceptSet.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConceptSet = %s", captureconceptsetshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, captureconceptshape := range __gong__sortStageSetInstances(stage.CaptureConceptShapes, stage.CaptureConceptShape_stagedOrder) {
			if stage.IsExternalInstance(captureconceptshape) {
				continue
			}
			captureconceptshapeIdent := strings.Replace(captureconceptshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(captureconceptshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(captureconceptshape)
				stage.RecordKnownExport(expIdent, "CaptureConceptShape", captureconceptshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.CaptureConceptShape{Name: %s}", expIdent, __gong__toRawStringLiteral(captureconceptshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", captureconceptshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.CaptureConceptShape{Name: %s}).Stage(stage)", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", captureconceptshapeIdent, captureconceptshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", captureconceptshapeIdent, captureconceptshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", captureconceptshapeIdent, captureconceptshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", captureconceptshapeIdent, captureconceptshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", captureconceptshapeIdent, captureconceptshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", captureconceptshapeIdent, captureconceptshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", captureconceptshapeIdent, captureconceptshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", captureconceptshapeIdent, captureconceptshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", captureconceptshapeIdent, captureconceptshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", captureconceptshapeIdent, captureconceptshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", captureconceptshapeIdent, __gong__toRawStringLiteral(captureconceptshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", captureconceptshapeIdent, captureconceptshape.IsLayoutDirectionDifferent))
			if captureconceptshape.Concept != nil {
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(captureconceptshape.Concept); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(captureconceptshape.Concept)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Concept = %s", captureconceptshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, captureconcernshape := range __gong__sortStageSetInstances(stage.CaptureConcernShapes, stage.CaptureConcernShape_stagedOrder) {
			if stage.IsExternalInstance(captureconcernshape) {
				continue
			}
			captureconcernshapeIdent := strings.Replace(captureconcernshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(captureconcernshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(captureconcernshape)
				stage.RecordKnownExport(expIdent, "CaptureConcernShape", captureconcernshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.CaptureConcernShape{Name: %s}", expIdent, __gong__toRawStringLiteral(captureconcernshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", captureconcernshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.CaptureConcernShape{Name: %s}).Stage(stage)", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", captureconcernshapeIdent, captureconcernshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", captureconcernshapeIdent, captureconcernshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", captureconcernshapeIdent, captureconcernshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", captureconcernshapeIdent, captureconcernshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", captureconcernshapeIdent, captureconcernshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", captureconcernshapeIdent, captureconcernshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", captureconcernshapeIdent, captureconcernshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", captureconcernshapeIdent, captureconcernshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", captureconcernshapeIdent, captureconcernshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", captureconcernshapeIdent, captureconcernshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", captureconcernshapeIdent, __gong__toRawStringLiteral(captureconcernshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", captureconcernshapeIdent, captureconcernshape.IsLayoutDirectionDifferent))
			if captureconcernshape.Concern != nil {
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(captureconcernshape.Concern); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(captureconcernshape.Concern)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Concern = %s", captureconcernshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, capturedeliverableshape := range __gong__sortStageSetInstances(stage.CaptureDeliverableShapes, stage.CaptureDeliverableShape_stagedOrder) {
			if stage.IsExternalInstance(capturedeliverableshape) {
				continue
			}
			capturedeliverableshapeIdent := strings.Replace(capturedeliverableshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(capturedeliverableshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(capturedeliverableshape)
				stage.RecordKnownExport(expIdent, "CaptureDeliverableShape", capturedeliverableshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.CaptureDeliverableShape{Name: %s}", expIdent, __gong__toRawStringLiteral(capturedeliverableshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", capturedeliverableshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.CaptureDeliverableShape{Name: %s}).Stage(stage)", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", capturedeliverableshapeIdent, capturedeliverableshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", capturedeliverableshapeIdent, capturedeliverableshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", capturedeliverableshapeIdent, capturedeliverableshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", capturedeliverableshapeIdent, capturedeliverableshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", capturedeliverableshapeIdent, capturedeliverableshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", capturedeliverableshapeIdent, capturedeliverableshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", capturedeliverableshapeIdent, capturedeliverableshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", capturedeliverableshapeIdent, capturedeliverableshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", capturedeliverableshapeIdent, capturedeliverableshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", capturedeliverableshapeIdent, capturedeliverableshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", capturedeliverableshapeIdent, __gong__toRawStringLiteral(capturedeliverableshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", capturedeliverableshapeIdent, capturedeliverableshape.IsLayoutDirectionDifferent))
			if capturedeliverableshape.Deliverable != nil {
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(capturedeliverableshape.Deliverable); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(capturedeliverableshape.Deliverable)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Deliverable = %s", capturedeliverableshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, capturediagramshape := range __gong__sortStageSetInstances(stage.CaptureDiagramShapes, stage.CaptureDiagramShape_stagedOrder) {
			if stage.IsExternalInstance(capturediagramshape) {
				continue
			}
			capturediagramshapeIdent := strings.Replace(capturediagramshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(capturediagramshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(capturediagramshape)
				stage.RecordKnownExport(expIdent, "CaptureDiagramShape", capturediagramshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.CaptureDiagramShape{Name: %s}", expIdent, __gong__toRawStringLiteral(capturediagramshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", capturediagramshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.CaptureDiagramShape{Name: %s}).Stage(stage)", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", capturediagramshapeIdent, capturediagramshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", capturediagramshapeIdent, capturediagramshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", capturediagramshapeIdent, capturediagramshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", capturediagramshapeIdent, capturediagramshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", capturediagramshapeIdent, capturediagramshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", capturediagramshapeIdent, capturediagramshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", capturediagramshapeIdent, capturediagramshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", capturediagramshapeIdent, capturediagramshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", capturediagramshapeIdent, capturediagramshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", capturediagramshapeIdent, capturediagramshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", capturediagramshapeIdent, __gong__toRawStringLiteral(capturediagramshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", capturediagramshapeIdent, capturediagramshape.IsLayoutDirectionDifferent))
			if capturediagramshape.Diagram != nil {
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(capturediagramshape.Diagram); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(capturediagramshape.Diagram)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Diagram = %s", capturediagramshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, capturenoteshape := range __gong__sortStageSetInstances(stage.CaptureNoteShapes, stage.CaptureNoteShape_stagedOrder) {
			if stage.IsExternalInstance(capturenoteshape) {
				continue
			}
			capturenoteshapeIdent := strings.Replace(capturenoteshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(capturenoteshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(capturenoteshape)
				stage.RecordKnownExport(expIdent, "CaptureNoteShape", capturenoteshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.CaptureNoteShape{Name: %s}", expIdent, __gong__toRawStringLiteral(capturenoteshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", capturenoteshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.CaptureNoteShape{Name: %s}).Stage(stage)", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", capturenoteshapeIdent, capturenoteshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", capturenoteshapeIdent, capturenoteshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", capturenoteshapeIdent, capturenoteshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", capturenoteshapeIdent, capturenoteshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", capturenoteshapeIdent, capturenoteshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", capturenoteshapeIdent, capturenoteshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", capturenoteshapeIdent, capturenoteshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", capturenoteshapeIdent, capturenoteshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", capturenoteshapeIdent, capturenoteshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", capturenoteshapeIdent, capturenoteshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", capturenoteshapeIdent, __gong__toRawStringLiteral(capturenoteshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", capturenoteshapeIdent, capturenoteshape.IsLayoutDirectionDifferent))
			if capturenoteshape.Note != nil {
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(capturenoteshape.Note); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(capturenoteshape.Note)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", capturenoteshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, capturerequirementshape := range __gong__sortStageSetInstances(stage.CaptureRequirementShapes, stage.CaptureRequirementShape_stagedOrder) {
			if stage.IsExternalInstance(capturerequirementshape) {
				continue
			}
			capturerequirementshapeIdent := strings.Replace(capturerequirementshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(capturerequirementshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(capturerequirementshape)
				stage.RecordKnownExport(expIdent, "CaptureRequirementShape", capturerequirementshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.CaptureRequirementShape{Name: %s}", expIdent, __gong__toRawStringLiteral(capturerequirementshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", capturerequirementshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.CaptureRequirementShape{Name: %s}).Stage(stage)", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", capturerequirementshapeIdent, capturerequirementshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", capturerequirementshapeIdent, capturerequirementshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", capturerequirementshapeIdent, capturerequirementshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", capturerequirementshapeIdent, capturerequirementshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", capturerequirementshapeIdent, capturerequirementshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", capturerequirementshapeIdent, capturerequirementshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", capturerequirementshapeIdent, capturerequirementshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", capturerequirementshapeIdent, capturerequirementshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", capturerequirementshapeIdent, capturerequirementshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", capturerequirementshapeIdent, capturerequirementshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", capturerequirementshapeIdent, __gong__toRawStringLiteral(capturerequirementshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", capturerequirementshapeIdent, capturerequirementshape.IsLayoutDirectionDifferent))
			if capturerequirementshape.Requirement != nil {
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(capturerequirementshape.Requirement); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(capturerequirementshape.Requirement)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Requirement = %s", capturerequirementshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, capturestakeholdershape := range __gong__sortStageSetInstances(stage.CaptureStakeholderShapes, stage.CaptureStakeholderShape_stagedOrder) {
			if stage.IsExternalInstance(capturestakeholdershape) {
				continue
			}
			capturestakeholdershapeIdent := strings.Replace(capturestakeholdershape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(capturestakeholdershape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(capturestakeholdershape)
				stage.RecordKnownExport(expIdent, "CaptureStakeholderShape", capturestakeholdershape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.CaptureStakeholderShape{Name: %s}", expIdent, __gong__toRawStringLiteral(capturestakeholdershape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", capturestakeholdershapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.CaptureStakeholderShape{Name: %s}).Stage(stage)", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", capturestakeholdershapeIdent, capturestakeholdershape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", capturestakeholdershapeIdent, capturestakeholdershape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", capturestakeholdershapeIdent, capturestakeholdershape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", capturestakeholdershapeIdent, capturestakeholdershape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", capturestakeholdershapeIdent, capturestakeholdershape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", capturestakeholdershapeIdent, capturestakeholdershape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", capturestakeholdershapeIdent, capturestakeholdershape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", capturestakeholdershapeIdent, capturestakeholdershape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", capturestakeholdershapeIdent, capturestakeholdershape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", capturestakeholdershapeIdent, capturestakeholdershape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", capturestakeholdershapeIdent, __gong__toRawStringLiteral(capturestakeholdershape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", capturestakeholdershapeIdent, capturestakeholdershape.IsLayoutDirectionDifferent))
			if capturestakeholdershape.Stakeholder != nil {
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(capturestakeholdershape.Stakeholder); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(capturestakeholdershape.Stakeholder)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Stakeholder = %s", capturestakeholdershapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, captureviewshape := range __gong__sortStageSetInstances(stage.CaptureViewShapes, stage.CaptureViewShape_stagedOrder) {
			if stage.IsExternalInstance(captureviewshape) {
				continue
			}
			captureviewshapeIdent := strings.Replace(captureviewshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(captureviewshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(captureviewshape)
				stage.RecordKnownExport(expIdent, "CaptureViewShape", captureviewshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.CaptureViewShape{Name: %s}", expIdent, __gong__toRawStringLiteral(captureviewshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", captureviewshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.CaptureViewShape{Name: %s}).Stage(stage)", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", captureviewshapeIdent, captureviewshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", captureviewshapeIdent, captureviewshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", captureviewshapeIdent, captureviewshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", captureviewshapeIdent, captureviewshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", captureviewshapeIdent, captureviewshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", captureviewshapeIdent, captureviewshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", captureviewshapeIdent, captureviewshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", captureviewshapeIdent, captureviewshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", captureviewshapeIdent, captureviewshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", captureviewshapeIdent, captureviewshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", captureviewshapeIdent, __gong__toRawStringLiteral(captureviewshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", captureviewshapeIdent, captureviewshape.IsLayoutDirectionDifferent))
			if captureviewshape.View != nil {
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(captureviewshape.View); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(captureviewshape.View)
					pointers.WriteString(fmt.Sprintf("\n\t%s.View = %s", captureviewshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, contentcorrespondence := range __gong__sortStageSetInstances(stage.ContentCorrespondences, stage.ContentCorrespondence_stagedOrder) {
			if stage.IsExternalInstance(contentcorrespondence) {
				continue
			}
			contentcorrespondenceIdent := strings.Replace(contentcorrespondence.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(contentcorrespondence)
				stage.RecordKnownExport(expIdent, "ContentCorrespondence", contentcorrespondence.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.ContentCorrespondence{Name: %s}", expIdent, __gong__toRawStringLiteral(contentcorrespondence.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", contentcorrespondenceIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.ContentCorrespondence{Name: %s}).Stage(stage)", contentcorrespondenceIdent, __gong__toRawStringLiteral(contentcorrespondence.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", contentcorrespondenceIdent, __gong__toRawStringLiteral(contentcorrespondence.Name)))
			if contentcorrespondence.Role.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Role = mmp.%s", contentcorrespondenceIdent, contentcorrespondence.Role.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Role = \"\"", contentcorrespondenceIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Rationale = %s", contentcorrespondenceIdent, __gong__toRawStringLiteral(contentcorrespondence.Rationale)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", contentcorrespondenceIdent, __gong__toRawStringLiteral(contentcorrespondence.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", contentcorrespondenceIdent, contentcorrespondence.IsExpanded))
			for _, elem := range contentcorrespondence.CaptureConceptSets {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConceptSets = append(%s.CaptureConceptSets, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
			}
			for _, elem := range contentcorrespondence.CaptureStakeholders {
				if elem == nil {
					continue
				}
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureStakeholders = append(%s.CaptureStakeholders, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)\n\t}", targetIdent, targetIdent, targetIdent, contentcorrespondenceIdent))
				}
			}
			for _, elem := range contentcorrespondence.CaptureConcerns {
				if elem == nil {
					continue
				}
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConcerns = append(%s.CaptureConcerns, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)\n\t}", targetIdent, targetIdent, targetIdent, contentcorrespondenceIdent))
				}
			}
			for _, elem := range contentcorrespondence.CaptureDeliverables {
				if elem == nil {
					continue
				}
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureDeliverables = append(%s.CaptureDeliverables, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)\n\t}", targetIdent, targetIdent, targetIdent, contentcorrespondenceIdent))
				}
			}
			for _, elem := range contentcorrespondence.CaptureRequirements {
				if elem == nil {
					continue
				}
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureRequirements = append(%s.CaptureRequirements, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)\n\t}", targetIdent, targetIdent, targetIdent, contentcorrespondenceIdent))
				}
			}
			for _, elem := range contentcorrespondence.CaptureViews {
				if elem == nil {
					continue
				}
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureViews = append(%s.CaptureViews, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)\n\t}", targetIdent, targetIdent, targetIdent, contentcorrespondenceIdent))
				}
			}
			for _, elem := range contentcorrespondence.CaptureConcepts {
				if elem == nil {
					continue
				}
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConcepts = append(%s.CaptureConcepts, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)\n\t}", targetIdent, targetIdent, targetIdent, contentcorrespondenceIdent))
				}
			}
			for _, elem := range contentcorrespondence.CaptureNotes {
				if elem == nil {
					continue
				}
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureNotes = append(%s.CaptureNotes, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)\n\t}", targetIdent, targetIdent, targetIdent, contentcorrespondenceIdent))
				}
			}
			for _, elem := range contentcorrespondence.TargetBooks {
				if elem == nil {
					continue
				}
				if stage.BookStage != nil {
					if extRef, isExt := stage.BookStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.BookStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TargetBooks = append(%s.TargetBooks, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_sources = append(%s.IF_to_sources, %s)\n\t}", targetIdent, targetIdent, targetIdent, contentcorrespondenceIdent))
				}
			}
			for _, elem := range contentcorrespondence.TargetChapters {
				if elem == nil {
					continue
				}
				if stage.BookStage != nil {
					if extRef, isExt := stage.BookStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.BookStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TargetChapters = append(%s.TargetChapters, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_sources = append(%s.IF_to_sources, %s)\n\t}", targetIdent, targetIdent, targetIdent, contentcorrespondenceIdent))
				}
			}
			for _, elem := range contentcorrespondence.TargetParagraphs {
				if elem == nil {
					continue
				}
				if stage.BookStage != nil {
					if extRef, isExt := stage.BookStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.BookStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TargetParagraphs = append(%s.TargetParagraphs, %s)", contentcorrespondenceIdent, contentcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_sources = append(%s.IF_to_sources, %s)\n\t}", targetIdent, targetIdent, targetIdent, contentcorrespondenceIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, contentcorrespondenceshape := range __gong__sortStageSetInstances(stage.ContentCorrespondenceShapes, stage.ContentCorrespondenceShape_stagedOrder) {
			if stage.IsExternalInstance(contentcorrespondenceshape) {
				continue
			}
			contentcorrespondenceshapeIdent := strings.Replace(contentcorrespondenceshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(contentcorrespondenceshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(contentcorrespondenceshape)
				stage.RecordKnownExport(expIdent, "ContentCorrespondenceShape", contentcorrespondenceshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.ContentCorrespondenceShape{Name: %s}", expIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", contentcorrespondenceshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.ContentCorrespondenceShape{Name: %s}).Stage(stage)", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", contentcorrespondenceshapeIdent, contentcorrespondenceshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", contentcorrespondenceshapeIdent, contentcorrespondenceshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", contentcorrespondenceshapeIdent, contentcorrespondenceshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", contentcorrespondenceshapeIdent, __gong__toRawStringLiteral(contentcorrespondenceshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", contentcorrespondenceshapeIdent, contentcorrespondenceshape.IsLayoutDirectionDifferent))
			if contentcorrespondenceshape.ContentCorrespondence != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(contentcorrespondenceshape.ContentCorrespondence); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(contentcorrespondenceshape.ContentCorrespondence)
				} else {
					targetIdent = strings.Replace(contentcorrespondenceshape.ContentCorrespondence.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ContentCorrespondence = %s", contentcorrespondenceshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagramcorrespondence := range __gong__sortStageSetInstances(stage.DiagramCorrespondences, stage.DiagramCorrespondence_stagedOrder) {
			if stage.IsExternalInstance(diagramcorrespondence) {
				continue
			}
			diagramcorrespondenceIdent := strings.Replace(diagramcorrespondence.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(diagramcorrespondence)
				stage.RecordKnownExport(expIdent, "DiagramCorrespondence", diagramcorrespondence.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.DiagramCorrespondence{Name: %s}", expIdent, __gong__toRawStringLiteral(diagramcorrespondence.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", diagramcorrespondenceIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.DiagramCorrespondence{Name: %s}).Stage(stage)", diagramcorrespondenceIdent, __gong__toRawStringLiteral(diagramcorrespondence.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramcorrespondenceIdent, __gong__toRawStringLiteral(diagramcorrespondence.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.CaptionOverride = %s", diagramcorrespondenceIdent, __gong__toRawStringLiteral(diagramcorrespondence.CaptionOverride)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagramcorrespondenceIdent, __gong__toRawStringLiteral(diagramcorrespondence.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagramcorrespondenceIdent, diagramcorrespondence.IsExpanded))
			for _, elem := range diagramcorrespondence.CaptureConceptSets {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConceptSets = append(%s.CaptureConceptSets, %s)", diagramcorrespondenceIdent, diagramcorrespondenceIdent, targetIdent))
			}
			for _, elem := range diagramcorrespondence.CaptureDiagrams {
				if elem == nil {
					continue
				}
				if stage.CaptureStage != nil {
					if extRef, isExt := stage.CaptureStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.CaptureStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureDiagrams = append(%s.CaptureDiagrams, %s)", diagramcorrespondenceIdent, diagramcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_book_correspondences = append(%s.IF_to_book_correspondences, %s)\n\t}", targetIdent, targetIdent, targetIdent, diagramcorrespondenceIdent))
				}
			}
			for _, elem := range diagramcorrespondence.TargetImages {
				if elem == nil {
					continue
				}
				if stage.BookStage != nil {
					if extRef, isExt := stage.BookStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.BookStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TargetImages = append(%s.TargetImages, %s)", diagramcorrespondenceIdent, diagramcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_sources = append(%s.IF_to_sources, %s)\n\t}", targetIdent, targetIdent, targetIdent, diagramcorrespondenceIdent))
				}
			}
			for _, elem := range diagramcorrespondence.TargetChapters {
				if elem == nil {
					continue
				}
				if stage.BookStage != nil {
					if extRef, isExt := stage.BookStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.BookStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TargetChapters = append(%s.TargetChapters, %s)", diagramcorrespondenceIdent, diagramcorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_sources = append(%s.IF_to_sources, %s)\n\t}", targetIdent, targetIdent, targetIdent, diagramcorrespondenceIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, diagramcorrespondenceshape := range __gong__sortStageSetInstances(stage.DiagramCorrespondenceShapes, stage.DiagramCorrespondenceShape_stagedOrder) {
			if stage.IsExternalInstance(diagramcorrespondenceshape) {
				continue
			}
			diagramcorrespondenceshapeIdent := strings.Replace(diagramcorrespondenceshape.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(diagramcorrespondenceshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(diagramcorrespondenceshape)
				stage.RecordKnownExport(expIdent, "DiagramCorrespondenceShape", diagramcorrespondenceshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.DiagramCorrespondenceShape{Name: %s}", expIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", diagramcorrespondenceshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.DiagramCorrespondenceShape{Name: %s}).Stage(stage)", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", diagramcorrespondenceshapeIdent, __gong__toRawStringLiteral(diagramcorrespondenceshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", diagramcorrespondenceshapeIdent, diagramcorrespondenceshape.IsLayoutDirectionDifferent))
			if diagramcorrespondenceshape.DiagramCorrespondence != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(diagramcorrespondenceshape.DiagramCorrespondence); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(diagramcorrespondenceshape.DiagramCorrespondence)
				} else {
					targetIdent = strings.Replace(diagramcorrespondenceshape.DiagramCorrespondence.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramCorrespondence = %s", diagramcorrespondenceshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagrammmp := range __gong__sortStageSetInstances(stage.DiagramMmps, stage.DiagramMmp_stagedOrder) {
			if stage.IsExternalInstance(diagrammmp) {
				continue
			}
			diagrammmpIdent := strings.Replace(diagrammmp.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(diagrammmp)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(diagrammmp)
				stage.RecordKnownExport(expIdent, "DiagramMmp", diagrammmp.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.DiagramMmp{Name: %s}", expIdent, __gong__toRawStringLiteral(diagrammmp.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", diagrammmpIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.DiagramMmp{Name: %s}).Stage(stage)", diagrammmpIdent, __gong__toRawStringLiteral(diagrammmp.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagrammmpIdent, __gong__toRawStringLiteral(diagrammmp.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", diagrammmpIdent, __gong__toRawStringLiteral(diagrammmp.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagrammmpIdent, __gong__toRawStringLiteral(diagrammmp.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagrammmpIdent, diagrammmp.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", diagrammmpIdent, diagrammmp.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable_ = %t", diagrammmpIdent, diagrammmp.IsEditable_))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPrefix = %t", diagrammmpIdent, diagrammmp.IsShowPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInAutoLayoutMode = %t", diagrammmpIdent, diagrammmp.IsInAutoLayoutMode))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagrammmpIdent, diagrammmp.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagrammmpIdent, diagrammmp.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxWidth = %f", diagrammmpIdent, diagrammmp.DefaultBoxWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxHeigth = %f", diagrammmpIdent, diagrammmp.DefaultBoxHeigth))
			values.WriteString(fmt.Sprintf("\n\t%s.IsCaptureElementsNodeExpanded = %t", diagrammmpIdent, diagrammmp.IsCaptureElementsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsContentCorrespondencesNodeExpanded = %t", diagrammmpIdent, diagrammmp.IsContentCorrespondencesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDiagramCorrespondencesNodeExpanded = %t", diagrammmpIdent, diagrammmp.IsDiagramCorrespondencesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsBookElementsNodeExpanded = %t", diagrammmpIdent, diagrammmp.IsBookElementsNodeExpanded))
			for _, elem := range diagrammmp.ContentCorrespondences {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ContentCorrespondences = append(%s.ContentCorrespondences, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.ContentCorrespondence_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ContentCorrespondence_Shapes = append(%s.ContentCorrespondence_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.DiagramCorrespondences {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramCorrespondences = append(%s.DiagramCorrespondences, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.DiagramCorrespondence_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramCorrespondence_Shapes = append(%s.DiagramCorrespondence_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureConceptSet_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConceptSet_Shapes = append(%s.CaptureConceptSet_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureStakeholder_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureStakeholder_Shapes = append(%s.CaptureStakeholder_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureConcern_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConcern_Shapes = append(%s.CaptureConcern_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureDeliverable_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureDeliverable_Shapes = append(%s.CaptureDeliverable_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureRequirement_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureRequirement_Shapes = append(%s.CaptureRequirement_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureView_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureView_Shapes = append(%s.CaptureView_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureConcept_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConcept_Shapes = append(%s.CaptureConcept_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureNote_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureNote_Shapes = append(%s.CaptureNote_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.CaptureDiagram_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureDiagram_Shapes = append(%s.CaptureDiagram_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.BookTargetBook_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.BookTargetBook_Shapes = append(%s.BookTargetBook_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.BookTargetChapter_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.BookTargetChapter_Shapes = append(%s.BookTargetChapter_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.BookTargetParagraph_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.BookTargetParagraph_Shapes = append(%s.BookTargetParagraph_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
			for _, elem := range diagrammmp.BookTargetImage_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.BookTargetImage_Shapes = append(%s.BookTargetImage_Shapes, %s)", diagrammmpIdent, diagrammmpIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, library := range __gong__sortStageSetInstances(stage.Librarys, stage.Library_stagedOrder) {
			if stage.IsExternalInstance(library) {
				continue
			}
			libraryIdent := strings.Replace(library.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
			isInstExported := stage.IsForcedExportInstance(library)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(library)
				stage.RecordKnownExport(expIdent, "Library", library.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &mmp.Library{Name: %s}", expIdent, __gong__toRawStringLiteral(library.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", libraryIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&mmp.Library{Name: %s}).Stage(stage)", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", libraryIdent, __gong__toRawStringLiteral(library.Description)))
			if library.Language.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Language = mmp.%s", libraryIdent, library.Language.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Language = \"\"", libraryIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", libraryIdent, __gong__toRawStringLiteral(library.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", libraryIdent, library.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRootLibrary = %t", libraryIdent, library.IsRootLibrary))
			values.WriteString(fmt.Sprintf("\n\t%s.NbPixPerCharacter = %f", libraryIdent, library.NbPixPerCharacter))
			values.WriteString(fmt.Sprintf("\n\t%s.LogoSVGFile = %s", libraryIdent, __gong__toRawStringLiteral(library.LogoSVGFile)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubLibrariesNodeExpanded = %t", libraryIdent, library.IsSubLibrariesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsConceptSetsNodeExpanded = %t", libraryIdent, library.IsConceptSetsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsContentCorrespondencesNodeExpanded = %t", libraryIdent, library.IsContentCorrespondencesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDiagramCorrespondencesNodeExpanded = %t", libraryIdent, library.IsDiagramCorrespondencesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDiagramsNodeExpanded = %t", libraryIdent, library.IsDiagramsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsCaptureToBookNodeExpanded = %t", libraryIdent, library.IsCaptureToBookNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsBookToCaptureNodeExpanded = %t", libraryIdent, library.IsBookToCaptureNodeExpanded))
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibraries = append(%s.SubLibraries, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.CaptureConceptSets {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.CaptureConceptSets = append(%s.CaptureConceptSets, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ContentCorrespondences {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ContentCorrespondences = append(%s.ContentCorrespondences, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DiagramCorrespondences {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramCorrespondences = append(%s.DiagramCorrespondences, %s)", libraryIdent, libraryIdent, targetIdent))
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibrariesWhoseNodeIsExpanded = append(%s.SubLibrariesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ContentCorrespondencesWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ContentCorrespondencesWhoseNodeIsExpanded = append(%s.ContentCorrespondencesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DiagramCorrespondencesWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramCorrespondencesWhoseNodeIsExpanded = append(%s.DiagramCorrespondencesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__mmp__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramsWhoseNodeIsExpanded = append(%s.DiagramsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
		}
	}
	validLocalStructs := map[string]bool{"BookTargetBookShape": true, "BookTargetChapterShape": true, "BookTargetImageShape": true, "BookTargetParagraphShape": true, "CaptureConceptSet": true, "CaptureConceptSetShape": true, "CaptureConceptShape": true, "CaptureConcernShape": true, "CaptureDeliverableShape": true, "CaptureDiagramShape": true, "CaptureNoteShape": true, "CaptureRequirementShape": true, "CaptureStakeholderShape": true, "CaptureViewShape": true, "ContentCorrespondence": true, "ContentCorrespondenceShape": true, "DiagramCorrespondence": true, "DiagramCorrespondenceShape": true, "DiagramMmp": true, "Library": true}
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
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *mmp.%s = nil", ke.ExportIdent, ke.StructName))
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

	mmp "github.com/fullstack-lang/gong/dsm/mmp/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	book "github.com/fullstack-lang/gong/dsm/book/go/models"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *mmp.Stage
	_ *capture.Stage
	_ *book.Stage
)%s%s

// StageMmp stages objects into stage
func StageMmp(stage *mmp.Stage) {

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
func (booktargetbookshape *BookTargetBookShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := booktargetbookshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", booktargetbookshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", booktargetbookshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", booktargetbookshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", booktargetbookshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", booktargetbookshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", booktargetbookshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", booktargetbookshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", booktargetbookshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", booktargetbookshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", booktargetbookshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", booktargetbookshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", booktargetbookshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", booktargetbookshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", booktargetbookshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", booktargetbookshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", booktargetbookshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", booktargetbookshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", booktargetbookshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct BookTargetBookShape", fieldName)
	}
	return
}

func (booktargetchaptershape *BookTargetChapterShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := booktargetchaptershape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", booktargetchaptershape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", booktargetchaptershape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", booktargetchaptershape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", booktargetchaptershape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", booktargetchaptershape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", booktargetchaptershape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", booktargetchaptershape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", booktargetchaptershape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", booktargetchaptershape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", booktargetchaptershape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", booktargetchaptershape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", booktargetchaptershape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", booktargetchaptershape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", booktargetchaptershape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", booktargetchaptershape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", booktargetchaptershape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", booktargetchaptershape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", booktargetchaptershape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct BookTargetChapterShape", fieldName)
	}
	return
}

func (booktargetimageshape *BookTargetImageShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := booktargetimageshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", booktargetimageshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", booktargetimageshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", booktargetimageshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", booktargetimageshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", booktargetimageshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", booktargetimageshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", booktargetimageshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", booktargetimageshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", booktargetimageshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", booktargetimageshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", booktargetimageshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", booktargetimageshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", booktargetimageshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", booktargetimageshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", booktargetimageshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", booktargetimageshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", booktargetimageshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", booktargetimageshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct BookTargetImageShape", fieldName)
	}
	return
}

func (booktargetparagraphshape *BookTargetParagraphShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := booktargetparagraphshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", booktargetparagraphshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", booktargetparagraphshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", booktargetparagraphshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", booktargetparagraphshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", booktargetparagraphshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", booktargetparagraphshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", booktargetparagraphshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", booktargetparagraphshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", booktargetparagraphshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", booktargetparagraphshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", booktargetparagraphshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", booktargetparagraphshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", booktargetparagraphshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", booktargetparagraphshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", booktargetparagraphshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", booktargetparagraphshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", booktargetparagraphshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", booktargetparagraphshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct BookTargetParagraphShape", fieldName)
	}
	return
}

func (captureconceptset *CaptureConceptSet) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := captureconceptset.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", captureconceptset.Name)
	case "Kind":
		res = __gong__marshallEnumString(ident, "Kind", captureconceptset.Kind.ToCodeString())
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", captureconceptset.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", captureconceptset.IsExpanded)

	default:
		log.Panicf("Unknown field %s for Gongstruct CaptureConceptSet", fieldName)
	}
	return
}

func (captureconceptsetshape *CaptureConceptSetShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := captureconceptsetshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", captureconceptsetshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", captureconceptsetshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", captureconceptsetshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", captureconceptsetshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", captureconceptsetshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", captureconceptsetshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", captureconceptsetshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", captureconceptsetshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", captureconceptsetshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", captureconceptsetshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", captureconceptsetshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", captureconceptsetshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", captureconceptsetshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", captureconceptsetshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", captureconceptsetshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", captureconceptsetshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", captureconceptsetshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", captureconceptsetshape.IsLayoutDirectionDifferent)

	case "CaptureConceptSet":
		if captureconceptsetshape.CaptureConceptSet != nil {
			res = __gong__marshallPointer(ident, "CaptureConceptSet", captureconceptsetshape.CaptureConceptSet.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "CaptureConceptSet", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct CaptureConceptSetShape", fieldName)
	}
	return
}

func (captureconceptshape *CaptureConceptShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := captureconceptshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", captureconceptshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", captureconceptshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", captureconceptshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", captureconceptshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", captureconceptshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", captureconceptshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", captureconceptshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", captureconceptshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", captureconceptshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", captureconceptshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", captureconceptshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", captureconceptshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", captureconceptshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", captureconceptshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", captureconceptshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", captureconceptshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", captureconceptshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", captureconceptshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct CaptureConceptShape", fieldName)
	}
	return
}

func (captureconcernshape *CaptureConcernShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := captureconcernshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", captureconcernshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", captureconcernshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", captureconcernshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", captureconcernshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", captureconcernshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", captureconcernshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", captureconcernshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", captureconcernshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", captureconcernshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", captureconcernshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", captureconcernshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", captureconcernshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", captureconcernshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", captureconcernshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", captureconcernshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", captureconcernshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", captureconcernshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", captureconcernshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct CaptureConcernShape", fieldName)
	}
	return
}

func (capturedeliverableshape *CaptureDeliverableShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := capturedeliverableshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", capturedeliverableshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", capturedeliverableshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", capturedeliverableshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", capturedeliverableshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", capturedeliverableshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", capturedeliverableshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", capturedeliverableshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", capturedeliverableshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", capturedeliverableshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", capturedeliverableshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", capturedeliverableshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", capturedeliverableshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", capturedeliverableshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", capturedeliverableshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", capturedeliverableshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", capturedeliverableshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", capturedeliverableshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", capturedeliverableshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct CaptureDeliverableShape", fieldName)
	}
	return
}

func (capturediagramshape *CaptureDiagramShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := capturediagramshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", capturediagramshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", capturediagramshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", capturediagramshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", capturediagramshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", capturediagramshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", capturediagramshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", capturediagramshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", capturediagramshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", capturediagramshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", capturediagramshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", capturediagramshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", capturediagramshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", capturediagramshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", capturediagramshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", capturediagramshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", capturediagramshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", capturediagramshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", capturediagramshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct CaptureDiagramShape", fieldName)
	}
	return
}

func (capturenoteshape *CaptureNoteShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := capturenoteshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", capturenoteshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", capturenoteshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", capturenoteshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", capturenoteshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", capturenoteshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", capturenoteshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", capturenoteshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", capturenoteshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", capturenoteshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", capturenoteshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", capturenoteshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", capturenoteshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", capturenoteshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", capturenoteshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", capturenoteshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", capturenoteshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", capturenoteshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", capturenoteshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct CaptureNoteShape", fieldName)
	}
	return
}

func (capturerequirementshape *CaptureRequirementShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := capturerequirementshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", capturerequirementshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", capturerequirementshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", capturerequirementshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", capturerequirementshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", capturerequirementshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", capturerequirementshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", capturerequirementshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", capturerequirementshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", capturerequirementshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", capturerequirementshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", capturerequirementshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", capturerequirementshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", capturerequirementshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", capturerequirementshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", capturerequirementshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", capturerequirementshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", capturerequirementshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", capturerequirementshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct CaptureRequirementShape", fieldName)
	}
	return
}

func (capturestakeholdershape *CaptureStakeholderShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := capturestakeholdershape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", capturestakeholdershape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", capturestakeholdershape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", capturestakeholdershape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", capturestakeholdershape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", capturestakeholdershape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", capturestakeholdershape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", capturestakeholdershape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", capturestakeholdershape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", capturestakeholdershape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", capturestakeholdershape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", capturestakeholdershape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", capturestakeholdershape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", capturestakeholdershape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", capturestakeholdershape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", capturestakeholdershape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", capturestakeholdershape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", capturestakeholdershape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", capturestakeholdershape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct CaptureStakeholderShape", fieldName)
	}
	return
}

func (captureviewshape *CaptureViewShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := captureviewshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", captureviewshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", captureviewshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", captureviewshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", captureviewshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", captureviewshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", captureviewshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", captureviewshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", captureviewshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", captureviewshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", captureviewshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", captureviewshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", captureviewshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", captureviewshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", captureviewshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", captureviewshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", captureviewshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", captureviewshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", captureviewshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct CaptureViewShape", fieldName)
	}
	return
}

func (contentcorrespondence *ContentCorrespondence) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := contentcorrespondence.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", contentcorrespondence.Name)
	case "Role":
		res = __gong__marshallEnumString(ident, "Role", contentcorrespondence.Role.ToCodeString())
	case "Rationale":
		res = __gong__marshallString(ident, "Rationale", contentcorrespondence.Rationale)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", contentcorrespondence.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", contentcorrespondence.IsExpanded)

	case "CaptureConceptSets":
		var sb strings.Builder
		for _, _captureconceptset := range contentcorrespondence.CaptureConceptSets {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "CaptureConceptSets", _captureconceptset.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct ContentCorrespondence", fieldName)
	}
	return
}

func (contentcorrespondenceshape *ContentCorrespondenceShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := contentcorrespondenceshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", contentcorrespondenceshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", contentcorrespondenceshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", contentcorrespondenceshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", contentcorrespondenceshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", contentcorrespondenceshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", contentcorrespondenceshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", contentcorrespondenceshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", contentcorrespondenceshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", contentcorrespondenceshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", contentcorrespondenceshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", contentcorrespondenceshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", contentcorrespondenceshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", contentcorrespondenceshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", contentcorrespondenceshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", contentcorrespondenceshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", contentcorrespondenceshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", contentcorrespondenceshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", contentcorrespondenceshape.IsLayoutDirectionDifferent)

	case "ContentCorrespondence":
		if contentcorrespondenceshape.ContentCorrespondence != nil {
			res = __gong__marshallPointer(ident, "ContentCorrespondence", contentcorrespondenceshape.ContentCorrespondence.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ContentCorrespondence", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct ContentCorrespondenceShape", fieldName)
	}
	return
}

func (diagramcorrespondence *DiagramCorrespondence) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := diagramcorrespondence.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", diagramcorrespondence.Name)
	case "CaptionOverride":
		res = __gong__marshallString(ident, "CaptionOverride", diagramcorrespondence.CaptionOverride)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", diagramcorrespondence.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", diagramcorrespondence.IsExpanded)

	case "CaptureConceptSets":
		var sb strings.Builder
		for _, _captureconceptset := range diagramcorrespondence.CaptureConceptSets {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "CaptureConceptSets", _captureconceptset.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct DiagramCorrespondence", fieldName)
	}
	return
}

func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := diagramcorrespondenceshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", diagramcorrespondenceshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", diagramcorrespondenceshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", diagramcorrespondenceshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", diagramcorrespondenceshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", diagramcorrespondenceshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", diagramcorrespondenceshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", diagramcorrespondenceshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", diagramcorrespondenceshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", diagramcorrespondenceshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", diagramcorrespondenceshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", diagramcorrespondenceshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", diagramcorrespondenceshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", diagramcorrespondenceshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", diagramcorrespondenceshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", diagramcorrespondenceshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", diagramcorrespondenceshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", diagramcorrespondenceshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", diagramcorrespondenceshape.IsLayoutDirectionDifferent)

	case "DiagramCorrespondence":
		if diagramcorrespondenceshape.DiagramCorrespondence != nil {
			res = __gong__marshallPointer(ident, "DiagramCorrespondence", diagramcorrespondenceshape.DiagramCorrespondence.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "DiagramCorrespondence", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct DiagramCorrespondenceShape", fieldName)
	}
	return
}

func (diagrammmp *DiagramMmp) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := diagrammmp.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", diagrammmp.Name)
	case "Description":
		res = __gong__marshallString(ident, "Description", diagrammmp.Description)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", diagrammmp.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", diagrammmp.IsExpanded)
	case "IsChecked":
		res = __gong__marshallBool(ident, "IsChecked", diagrammmp.IsChecked)
	case "IsEditable_":
		res = __gong__marshallBool(ident, "IsEditable_", diagrammmp.IsEditable_)
	case "IsShowPrefix":
		res = __gong__marshallBool(ident, "IsShowPrefix", diagrammmp.IsShowPrefix)
	case "IsInAutoLayoutMode":
		res = __gong__marshallBool(ident, "IsInAutoLayoutMode", diagrammmp.IsInAutoLayoutMode)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", diagrammmp.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", diagrammmp.Height)
	case "DefaultBoxWidth":
		res = __gong__marshallFloat(ident, "DefaultBoxWidth", diagrammmp.DefaultBoxWidth)
	case "DefaultBoxHeigth":
		res = __gong__marshallFloat(ident, "DefaultBoxHeigth", diagrammmp.DefaultBoxHeigth)
	case "IsCaptureElementsNodeExpanded":
		res = __gong__marshallBool(ident, "IsCaptureElementsNodeExpanded", diagrammmp.IsCaptureElementsNodeExpanded)
	case "IsContentCorrespondencesNodeExpanded":
		res = __gong__marshallBool(ident, "IsContentCorrespondencesNodeExpanded", diagrammmp.IsContentCorrespondencesNodeExpanded)
	case "IsDiagramCorrespondencesNodeExpanded":
		res = __gong__marshallBool(ident, "IsDiagramCorrespondencesNodeExpanded", diagrammmp.IsDiagramCorrespondencesNodeExpanded)
	case "IsBookElementsNodeExpanded":
		res = __gong__marshallBool(ident, "IsBookElementsNodeExpanded", diagrammmp.IsBookElementsNodeExpanded)

	case "ContentCorrespondences":
		var sb strings.Builder
		for _, _contentcorrespondence := range diagrammmp.ContentCorrespondences {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ContentCorrespondences", _contentcorrespondence.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ContentCorrespondence_Shapes":
		var sb strings.Builder
		for _, _contentcorrespondenceshape := range diagrammmp.ContentCorrespondence_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ContentCorrespondence_Shapes", _contentcorrespondenceshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DiagramCorrespondences":
		var sb strings.Builder
		for _, _diagramcorrespondence := range diagrammmp.DiagramCorrespondences {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DiagramCorrespondences", _diagramcorrespondence.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DiagramCorrespondence_Shapes":
		var sb strings.Builder
		for _, _diagramcorrespondenceshape := range diagrammmp.DiagramCorrespondence_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DiagramCorrespondence_Shapes", _diagramcorrespondenceshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "CaptureConceptSet_Shapes":
		var sb strings.Builder
		for _, _captureconceptsetshape := range diagrammmp.CaptureConceptSet_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "CaptureConceptSet_Shapes", _captureconceptsetshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "CaptureStakeholder_Shapes":
		var sb strings.Builder
		for _, _capturestakeholdershape := range diagrammmp.CaptureStakeholder_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "CaptureStakeholder_Shapes", _capturestakeholdershape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "CaptureConcern_Shapes":
		var sb strings.Builder
		for _, _captureconcernshape := range diagrammmp.CaptureConcern_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "CaptureConcern_Shapes", _captureconcernshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "CaptureDeliverable_Shapes":
		var sb strings.Builder
		for _, _capturedeliverableshape := range diagrammmp.CaptureDeliverable_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "CaptureDeliverable_Shapes", _capturedeliverableshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "CaptureRequirement_Shapes":
		var sb strings.Builder
		for _, _capturerequirementshape := range diagrammmp.CaptureRequirement_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "CaptureRequirement_Shapes", _capturerequirementshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "CaptureView_Shapes":
		var sb strings.Builder
		for _, _captureviewshape := range diagrammmp.CaptureView_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "CaptureView_Shapes", _captureviewshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "CaptureConcept_Shapes":
		var sb strings.Builder
		for _, _captureconceptshape := range diagrammmp.CaptureConcept_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "CaptureConcept_Shapes", _captureconceptshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "CaptureNote_Shapes":
		var sb strings.Builder
		for _, _capturenoteshape := range diagrammmp.CaptureNote_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "CaptureNote_Shapes", _capturenoteshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "CaptureDiagram_Shapes":
		var sb strings.Builder
		for _, _capturediagramshape := range diagrammmp.CaptureDiagram_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "CaptureDiagram_Shapes", _capturediagramshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "BookTargetBook_Shapes":
		var sb strings.Builder
		for _, _booktargetbookshape := range diagrammmp.BookTargetBook_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "BookTargetBook_Shapes", _booktargetbookshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "BookTargetChapter_Shapes":
		var sb strings.Builder
		for _, _booktargetchaptershape := range diagrammmp.BookTargetChapter_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "BookTargetChapter_Shapes", _booktargetchaptershape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "BookTargetParagraph_Shapes":
		var sb strings.Builder
		for _, _booktargetparagraphshape := range diagrammmp.BookTargetParagraph_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "BookTargetParagraph_Shapes", _booktargetparagraphshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "BookTargetImage_Shapes":
		var sb strings.Builder
		for _, _booktargetimageshape := range diagrammmp.BookTargetImage_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "BookTargetImage_Shapes", _booktargetimageshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct DiagramMmp", fieldName)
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
	case "Language":
		res = __gong__marshallEnumString(ident, "Language", library.Language.ToCodeString())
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
	case "IsConceptSetsNodeExpanded":
		res = __gong__marshallBool(ident, "IsConceptSetsNodeExpanded", library.IsConceptSetsNodeExpanded)
	case "IsContentCorrespondencesNodeExpanded":
		res = __gong__marshallBool(ident, "IsContentCorrespondencesNodeExpanded", library.IsContentCorrespondencesNodeExpanded)
	case "IsDiagramCorrespondencesNodeExpanded":
		res = __gong__marshallBool(ident, "IsDiagramCorrespondencesNodeExpanded", library.IsDiagramCorrespondencesNodeExpanded)
	case "IsDiagramsNodeExpanded":
		res = __gong__marshallBool(ident, "IsDiagramsNodeExpanded", library.IsDiagramsNodeExpanded)
	case "IsCaptureToBookNodeExpanded":
		res = __gong__marshallBool(ident, "IsCaptureToBookNodeExpanded", library.IsCaptureToBookNodeExpanded)
	case "IsBookToCaptureNodeExpanded":
		res = __gong__marshallBool(ident, "IsBookToCaptureNodeExpanded", library.IsBookToCaptureNodeExpanded)

	case "SubLibraries":
		var sb strings.Builder
		for _, _library := range library.SubLibraries {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubLibraries", _library.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "CaptureConceptSets":
		var sb strings.Builder
		for _, _captureconceptset := range library.CaptureConceptSets {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "CaptureConceptSets", _captureconceptset.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ContentCorrespondences":
		var sb strings.Builder
		for _, _contentcorrespondence := range library.ContentCorrespondences {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ContentCorrespondences", _contentcorrespondence.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DiagramCorrespondences":
		var sb strings.Builder
		for _, _diagramcorrespondence := range library.DiagramCorrespondences {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DiagramCorrespondences", _diagramcorrespondence.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Diagrams":
		var sb strings.Builder
		for _, _diagrammmp := range library.Diagrams {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Diagrams", _diagrammmp.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SubLibrariesWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubLibrariesWhoseNodeIsExpanded", _library.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ContentCorrespondencesWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _contentcorrespondence := range library.ContentCorrespondencesWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ContentCorrespondencesWhoseNodeIsExpanded", _contentcorrespondence.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DiagramCorrespondencesWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _diagramcorrespondence := range library.DiagramCorrespondencesWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DiagramCorrespondencesWhoseNodeIsExpanded", _diagramcorrespondence.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DiagramsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _diagrammmp := range library.DiagramsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DiagramsWhoseNodeIsExpanded", _diagrammmp.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Library", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (booktargetbookshape *BookTargetBookShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(booktargetbookshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (booktargetchaptershape *BookTargetChapterShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(booktargetchaptershape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (booktargetimageshape *BookTargetImageShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(booktargetimageshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (booktargetparagraphshape *BookTargetParagraphShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(booktargetparagraphshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (captureconceptset *CaptureConceptSet) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(captureconceptset.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(captureconceptset.GongMarshallField(stage, "Kind"))
		initializerStatements.WriteString(captureconceptset.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(captureconceptset.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (captureconceptsetshape *CaptureConceptSetShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "CaptureConceptSet"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(captureconceptsetshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (captureconceptshape *CaptureConceptShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(captureconceptshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (captureconcernshape *CaptureConcernShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(captureconcernshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (capturedeliverableshape *CaptureDeliverableShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(capturedeliverableshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (capturediagramshape *CaptureDiagramShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(capturediagramshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (capturenoteshape *CaptureNoteShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(capturenoteshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (capturerequirementshape *CaptureRequirementShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(capturerequirementshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (capturestakeholdershape *CaptureStakeholderShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(capturestakeholdershape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (captureviewshape *CaptureViewShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(captureviewshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (contentcorrespondence *ContentCorrespondence) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(contentcorrespondence.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(contentcorrespondence.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(contentcorrespondence.GongMarshallField(stage, "Rationale"))
		pointersInitializesStatements.WriteString(contentcorrespondence.GongMarshallField(stage, "CaptureConceptSets"))
		initializerStatements.WriteString(contentcorrespondence.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(contentcorrespondence.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (contentcorrespondenceshape *ContentCorrespondenceShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "ContentCorrespondence"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(contentcorrespondenceshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (diagramcorrespondence *DiagramCorrespondence) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(diagramcorrespondence.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(diagramcorrespondence.GongMarshallField(stage, "CaptionOverride"))
		pointersInitializesStatements.WriteString(diagramcorrespondence.GongMarshallField(stage, "CaptureConceptSets"))
		initializerStatements.WriteString(diagramcorrespondence.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(diagramcorrespondence.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (diagramcorrespondenceshape *DiagramCorrespondenceShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "DiagramCorrespondence"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(diagramcorrespondenceshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (diagrammmp *DiagramMmp) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "IsChecked"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "IsEditable_"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "IsShowPrefix"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "IsInAutoLayoutMode"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "DefaultBoxWidth"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "DefaultBoxHeigth"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "ContentCorrespondences"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "ContentCorrespondence_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "DiagramCorrespondences"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "DiagramCorrespondence_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "CaptureConceptSet_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "CaptureStakeholder_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "CaptureConcern_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "CaptureDeliverable_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "CaptureRequirement_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "CaptureView_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "CaptureConcept_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "CaptureNote_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "CaptureDiagram_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "BookTargetBook_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "BookTargetChapter_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "BookTargetParagraph_Shapes"))
		pointersInitializesStatements.WriteString(diagrammmp.GongMarshallField(stage, "BookTargetImage_Shapes"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "IsCaptureElementsNodeExpanded"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "IsContentCorrespondencesNodeExpanded"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "IsDiagramCorrespondencesNodeExpanded"))
		initializerStatements.WriteString(diagrammmp.GongMarshallField(stage, "IsBookElementsNodeExpanded"))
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
		initializerStatements.WriteString(library.GongMarshallField(stage, "Language"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SubLibraries"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "CaptureConceptSets"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "ContentCorrespondences"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "DiagramCorrespondences"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "Diagrams"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsRootLibrary"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "NbPixPerCharacter"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "LogoSVGFile"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsSubLibrariesNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SubLibrariesWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsConceptSetsNodeExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsContentCorrespondencesNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "ContentCorrespondencesWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsDiagramCorrespondencesNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "DiagramCorrespondencesWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsDiagramsNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "DiagramsWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsCaptureToBookNodeExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsBookToCaptureNodeExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
