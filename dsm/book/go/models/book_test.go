package models

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"io"
	"net/http"
	"strings"
	"testing"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

func TestStandaloneBookAndSSGWebsiteExport(t *testing.T) {
	stage := NewStage("book")
	book := SeedSampleBook(stage)

	mux := http.NewServeMux()
	stager := NewStager(mux, stage, nil)

	if len(book.Chapters) != 2 {
		t.Fatalf("expected 2 root chapters, got %d", len(book.Chapters))
	}
	if book.Chapters[0].GetComputedPrefix() != "1" || book.Chapters[1].GetComputedPrefix() != "2" {
		t.Fatalf("unexpected chapter prefixes: %q, %q", book.Chapters[0].GetComputedPrefix(), book.Chapters[1].GetComputedPrefix())
	}
	if len(book.Chapters[1].SubChapters) != 1 || book.Chapters[1].SubChapters[0].GetComputedPrefix() != "2.1" {
		t.Fatalf("expected sub-chapter prefix 2.1, got %+v", book.Chapters[1].SubChapters)
	}

	// Verify orphan shape cleanup
	orphan := (&ChapterShape{Name: "Orphan"}).Stage(stage)
	stage.Commit()
	if stage.IsStaged(orphan) {
		t.Fatalf("expected orphan ChapterShape to be unstaged by enforceShapeOrphans")
	}

	// Verify static website export via lib/ssg
	zipB64, err := stager.ExportWebsite()
	if err != nil {
		t.Fatalf("ExportWebsite failed: %v", err)
	}
	if zipB64 == "" {
		t.Fatalf("expected non-empty base64 zip archive from ExportWebsite")
	}
	rawZip, err := base64.StdEncoding.DecodeString(zipB64)
	if err != nil {
		t.Fatalf("decode zip base64: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(rawZip), int64(len(rawZip)))
	if err != nil {
		t.Fatalf("open exported zip: %v", err)
	}
	if len(zr.File) == 0 {
		t.Fatalf("expected exported website zip to contain generated HTML/static files")
	}

	foundIndex := false
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "index.html") {
			foundIndex = true
			break
		}
	}
	if !foundIndex {
		t.Fatalf("expected index.html inside exported static website zip")
	}

	// Verify live lib/markdown visualization stage
	mdStage := stager.GetMarkdownStage()
	if mdStage == nil {
		t.Fatalf("expected non-nil markdownStage on Book Stager")
	}
	mdContents := mdStage.GetInstancesSorted[*markdown.Content]()
	if len(mdContents) != 1 {
		t.Fatalf("expected 1 markdown.Content in markdownStage, got %d", len(mdContents))
	}
	mdDoc := mdContents[0].Content
	for _, want := range []string{
		"# Systems Engineering Modelling Handbook",
		"## 1 Purpose and Scope",
		"> **Important:**",
		"## 2 Architecture Viewpoints & Figures",
		"![Figure 2.1 — Book, Chapter, Paragraph, and Image composition.](svg:svg_fig_1)",
		"### 2.1 Diagram Conventions",
		"> **Note:**",
	} {
		if !strings.Contains(mdDoc, want) {
			t.Fatalf("expected live markdown preview to contain %q, got:\n%s", want, mdDoc)
		}
	}
	svgImgs := mdStage.GetInstancesSorted[*markdown.SvgImage]()
	if len(svgImgs) != 1 || !strings.Contains(svgImgs[0].Content, "<svg") {
		t.Fatalf("expected 1 staged markdown.SvgImage with <svg>, got %+v", svgImgs)
	}
	for _, svgImg := range svgImgs {
		dec := xml.NewDecoder(strings.NewReader(svgImg.Content))
		dec.Strict = true
		for {
			_, xmlErr := dec.Token()
			if xmlErr == io.EOF {
				break
			}
			if xmlErr != nil {
				t.Fatalf("expected strict well-formed XML in staged SvgImage %q, got XML parse error: %v", svgImg.Name, xmlErr)
			}
		}
	}

	// Verify Markdown split view is registered
	foundMarkdownView := false
	for _, v := range stager.GetSplitStage().GetInstancesSorted[*split.View]() {
		if v.Name == "Markdown" {
			foundMarkdownView = true
			break
		}
	}
	if !foundMarkdownView {
		t.Fatalf("expected 'Markdown' split.View in standalone dsm/book")
	}

	// Verify standalone .md export and FileToDownload staging
	exportedMD, err := stager.ExportMarkdown()
	if err != nil {
		t.Fatalf("ExportMarkdown failed: %v", err)
	}
	if !strings.Contains(exportedMD, "data:image/svg+xml;base64,") {
		t.Fatalf("expected exported .md to inline SVG data URI, got:\n%s", exportedMD)
	}
	downloads := stager.loadStage.GetInstancesSorted[*load.FileToDownload]()
	if len(downloads) != 1 || !strings.HasSuffix(downloads[0].Name, ".md") {
		t.Fatalf("expected .md FileToDownload staged on loadStage, got %+v", downloads)
	}
}
