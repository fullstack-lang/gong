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
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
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

	// Verify Images are first-class objects on Library and accessible in the UX tree
	rootLib := stager.getRootLibrary()
	if rootLib == nil || len(rootLib.Images) != 1 {
		t.Fatalf("expected 1 first-class Image on root Library, got %+v", rootLib)
	}
	foundLibraryImagesNode := false
	for _, n := range stager.treeStage.GetInstancesSorted[*tree.Node]() {
		if n.Name == "Images (1)" {
			foundLibraryImagesNode = true
			if len(n.Children) != 1 {
				t.Fatalf("expected 1 child under %q tree node, got %d", n.Name, len(n.Children))
			}
		}
	}
	if !foundLibraryImagesNode {
		t.Fatalf("expected 'Images (1)' category node in the UX tree")
	}

	// Verify standalone staged Image is automatically adopted by root Library
	standaloneImg := (&Image{Name: "Standalone Architecture Diagram"}).Stage(stage)
	stage.Commit()
	if len(rootLib.Images) != 2 {
		t.Fatalf("expected standalone Image to be adopted into Library.Images (want 2, got %d)", len(rootLib.Images))
	}
	standaloneImg.Unstage(stage)
	stage.Clean()
	stage.Commit()
	if len(rootLib.Images) != 1 {
		t.Fatalf("expected unstaged Image to be cleaned from Library.Images (want 1, got %d)", len(rootLib.Images))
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
	for _, unwantedHeading := range []string{
		"### Objectives",
		"### Governance Principle",
		"#### SVG Vector Fidelity",
	} {
		if strings.Contains(mdDoc, unwantedHeading) {
			t.Fatalf("expected paragraph Name heading %q to be hidden by default when IsShowNameInMarkdown is false, got:\n%s", unwantedHeading, mdDoc)
		}
	}

	// Verify opt-in IsShowNameInMarkdown emits the paragraph Name heading
	targetPara := book.Chapters[1].SubChapters[0].Paragraphs[0]
	targetPara.IsShowNameInMarkdown = true
	stage.Commit()
	mdContentsAfter := mdStage.GetInstancesSorted[*markdown.Content]()
	if len(mdContentsAfter) != 1 || !strings.Contains(mdContentsAfter[0].Content, "#### SVG Vector Fidelity") {
		t.Fatalf("expected '#### SVG Vector Fidelity' when IsShowNameInMarkdown is true, got:\n%v", mdContentsAfter)
	}
	targetPara.IsShowNameInMarkdown = false
	stage.Commit()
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

func TestBookDiagramAutoLayoutAndOrientationToggle(t *testing.T) {
	stage := NewStage("book-autolayout")
	book := SeedSampleBook(stage)

	mux := http.NewServeMux()
	stager := NewStager(mux, stage, nil)

	diag := stager.getCurrentDiagram()
	if diag == nil || !diag.IsInAutoLayoutMode {
		t.Fatalf("expected active DiagramBook in auto layout mode")
	}

	findChapterShape := func(ch *Chapter) *ChapterShape {
		for _, sh := range diag.Chapter_Shapes {
			if sh != nil && sh.Chapter == ch {
				return sh
			}
		}
		return nil
	}
	findParaShape := func(p *Paragraph) *ParagraphShape {
		for _, sh := range diag.Paragraph_Shapes {
			if sh != nil && sh.Paragraph == p {
				return sh
			}
		}
		return nil
	}

	ch1 := book.Chapters[0]
	ch2 := book.Chapters[1]
	p1 := ch1.Paragraphs[0]
	p2 := ch1.Paragraphs[1]

	ch1Shape := findChapterShape(ch1)
	ch2Shape := findChapterShape(ch2)
	p1Shape := findParaShape(p1)
	p2Shape := findParaShape(p2)
	if ch1Shape == nil || ch2Shape == nil || p1Shape == nil || p2Shape == nil {
		t.Fatalf("expected shapes for ch1, ch2, p1, p2 on DiagramBook")
	}

	// 1. Default Vertical layout arranges paragraphs side-by-side horizontally under Chapter 1
	initP1X, initP1Y := p1Shape.X, p1Shape.Y
	initP2X, initP2Y := p2Shape.X, p2Shape.Y
	if initP1Y != initP2Y || initP2X <= initP1X {
		t.Fatalf("expected p1 and p2 side-by-side in Vertical mode, got p1=(%v,%v), p2=(%v,%v)", initP1X, initP1Y, initP2X, initP2Y)
	}
	if ch2Shape.X <= ch1Shape.X {
		t.Fatalf("expected ch2 to the right of ch1, got ch1.X=%v, ch2.X=%v", ch1Shape.X, ch2Shape.X)
	}

	// 2. Reordering paragraphs swaps their X positions when IsInAutoLayoutMode is true
	ch1.Paragraphs = []*Paragraph{p2, p1}
	stage.Commit()
	if p2Shape.X != initP1X || p1Shape.X != initP2X {
		t.Fatalf("expected reordered paragraphs to swap X positions: want p2=%v, p1=%v; got p2=%v, p1=%v",
			initP1X, initP2X, p2Shape.X, p1Shape.X)
	}
	ch1.Paragraphs = []*Paragraph{p1, p2}
	stage.Commit()

	// 3. Disabling auto layout preserves manual coordinates across commits
	diag.IsInAutoLayoutMode = false
	p1Shape.SetX(145)
	p1Shape.SetY(360)
	stage.Commit()
	if p1Shape.X != 145 || p1Shape.Y != 360 {
		t.Fatalf("expected manual position (145, 360) preserved when IsInAutoLayoutMode=false, got (%v, %v)", p1Shape.X, p1Shape.Y)
	}

	// 4. Toggle Chapter 1 abstract LayoutDirection to Horizontal via its UX tree menu button
	var diagCh1Node *tree.Node
	for _, n := range stager.treeStage.GetInstancesSorted[*tree.Node]() {
		if strings.HasPrefix(n.Name, "Chapter: 1 ") {
			diagCh1Node = n
			break
		}
	}
	if diagCh1Node == nil || diagCh1Node.Menu == nil {
		t.Fatalf("expected diagram tree node with menu for Chapter 1")
	}

	var toggleAbstractBtn *tree.Button
	for _, b := range diagCh1Node.Menu.Buttons {
		if strings.HasPrefix(b.Name, "Toggle Abstract Layout Direction") {
			toggleAbstractBtn = b
			break
		}
	}
	if toggleAbstractBtn == nil {
		t.Fatalf("expected 'Toggle Abstract Layout Direction' button in Chapter 1 menu")
	}
	toggleAbstractBtn.OnClick()

	if ch1.GetLayoutDirection() != Horizontal {
		t.Fatalf("expected ch1 LayoutDirection == Horizontal after toggle, got %v", ch1.GetLayoutDirection())
	}
	// In Horizontal mode, paragraphs stack vertically and indented to the right of ch1's center
	if p1Shape.X != p2Shape.X || p2Shape.Y <= p1Shape.Y || p1Shape.X <= ch1Shape.X+ch1Shape.Width/2 {
		t.Fatalf("expected p1 and p2 stacked vertically & indented under ch1, got ch1=(%v,%v), p1=(%v,%v), p2=(%v,%v)",
			ch1Shape.X, ch1Shape.Y, p1Shape.X, p1Shape.Y, p2Shape.X, p2Shape.Y)
	}

	// Verify SVG composition links from ch1 to p1/p2 use VERTICAL -> HORIZONTAL orientation
	foundIndentedLink := false
	for _, lnk := range stager.svgStage.GetInstancesSorted[*svg.Link]() {
		if lnk.Start != nil && lnk.Start.Name == ch1Shape.Name &&
			lnk.StartOrientation == svg.ORIENTATION_VERTICAL &&
			lnk.EndOrientation == svg.ORIENTATION_HORIZONTAL {
			foundIndentedLink = true
			break
		}
	}
	if !foundIndentedLink {
		t.Fatalf("expected SVG composition link from ch1 to use VERTICAL->HORIZONTAL orientation in Horizontal mode")
	}

	// 5. Toggle per-shape IsLayoutDirectionDifferent on Chapter 1 shape to invert back to Vertical on this diagram
	for _, n := range stager.treeStage.GetInstancesSorted[*tree.Node]() {
		if strings.HasPrefix(n.Name, "Chapter: 1 ") && n.Menu != nil {
			for _, b := range n.Menu.Buttons {
				if b.Name == "Toggle Layout Direction Difference from Abstract" {
					b.OnClick()
					break
				}
			}
			break
		}
	}
	if !ch1Shape.GetIsLayoutDirectionDifferent() || GetConcreteLayoutDirection(ch1Shape) != Vertical {
		t.Fatalf("expected ch1Shape concrete layout direction to invert to Vertical while abstract stays Horizontal")
	}
	if p1Shape.Y != p2Shape.Y || p2Shape.X <= p1Shape.X {
		t.Fatalf("expected p1 and p2 back side-by-side when concrete layout is inverted to Vertical, got p1=(%v,%v), p2=(%v,%v)",
			p1Shape.X, p1Shape.Y, p2Shape.X, p2Shape.Y)
	}
}

func TestBookExportDocxOpenXMLIntegrity(t *testing.T) {
	stage := NewStage("book-docx")
	book := SeedSampleBook(stage)

	// Enrich Chapter 1 with GFM table, formatting, lists, and hyperlink to exercise all OpenXML converters
	richPara := (&Paragraph{
		Name:                 "Rich Markdown Matrix",
		IsShowNameInMarkdown: true,
		Style:                PARA_NORMAL,
		MarkdownText: strings.Join([]string{
			"This paragraph tests **bold**, *italic*, ~~strikethrough~~, `inline code`, and [ISO 42010](https://iso-architecture.org/42010/).",
			"",
			"- First bullet item",
			"- Second bullet item",
			"",
			"1. Step one",
			"2. Step two",
			"",
			"| ID | Viewpoint | Status |",
			"| --- | --- | --- |",
			"| VP-01 | Operational | Approved |",
			"| VP-02 | Logical & Physical | Review |",
		}, "\n"),
	}).Stage(stage)
	book.Chapters[0].Paragraphs = append(book.Chapters[0].Paragraphs, richPara)

	extLoad := load.NewStage("external-load")
	mux := http.NewServeMux()
	stager := NewStager(mux, stage, nil)
	stager.SetExternalLoadStage(extLoad)
	stage.Commit()

	// Find and click the UX tree toolbar button for Word export
	var exportDocxBtn *tree.Button
	for btn := range *stager.treeStage.GetInstancesSet[*tree.Button]() {
		if strings.HasSuffix(btn.Name, "-export-docx") {
			exportDocxBtn = btn
			break
		}
	}
	if exportDocxBtn == nil {
		t.Fatalf("expected '-export-docx' toolbar button in Book UX tree")
	}
	exportDocxBtn.OnClick()

	downloads := stager.loadStage.GetInstancesSorted[*load.FileToDownload]()
	if len(downloads) != 1 || !strings.HasSuffix(downloads[0].Name, ".docx") {
		t.Fatalf("expected .docx FileToDownload staged on loadStage, got %+v", downloads)
	}
	extDownloads := extLoad.GetInstancesSorted[*load.FileToDownload]()
	if len(extDownloads) != 1 || extDownloads[0].Name != downloads[0].Name {
		t.Fatalf("expected .docx FileToDownload mirrored onto externalLoadStage, got %+v", extDownloads)
	}

	rawZip, err := base64.StdEncoding.DecodeString(downloads[0].Base64EncodedContent)
	if err != nil {
		t.Fatalf("decode .docx base64: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(rawZip), int64(len(rawZip)))
	if err != nil {
		t.Fatalf("open .docx zip archive: %v", err)
	}

	entries := make(map[string][]byte, len(zr.File))
	hasSVGMedia := false
	hasPNGMedia := false
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open zip entry %s: %v", f.Name, err)
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("read zip entry %s: %v", f.Name, err)
		}
		entries[f.Name] = data
		if strings.HasPrefix(f.Name, "word/media/") && strings.HasSuffix(f.Name, ".svg") {
			hasSVGMedia = true
		}
		if strings.HasPrefix(f.Name, "word/media/") && strings.HasSuffix(f.Name, ".png") {
			hasPNGMedia = true
		}

		// Strictly validate every XML, .rels, and .svg file inside the .docx container
		if strings.HasSuffix(f.Name, ".xml") || strings.HasSuffix(f.Name, ".rels") || strings.HasSuffix(f.Name, ".svg") {
			dec := xml.NewDecoder(bytes.NewReader(data))
			dec.Strict = true
			for {
				_, xmlErr := dec.Token()
				if xmlErr == io.EOF {
					break
				}
				if xmlErr != nil {
					t.Fatalf("strict XML parse error in .docx entry %q: %v\ncontent:\n%s", f.Name, xmlErr, string(data))
				}
			}
		}
	}

	for _, requiredPart := range []string{
		"[Content_Types].xml",
		"_rels/.rels",
		"docProps/core.xml",
		"docProps/app.xml",
		"word/document.xml",
		"word/styles.xml",
		"word/numbering.xml",
		"word/_rels/document.xml.rels",
	} {
		if _, ok := entries[requiredPart]; !ok {
			t.Fatalf("missing required OpenXML part %q in exported .docx", requiredPart)
		}
	}
	if !hasSVGMedia || !hasPNGMedia {
		t.Fatalf("expected both vector .svg and fallback .png media in word/media/, got svg=%v png=%v", hasSVGMedia, hasPNGMedia)
	}

	docXML := string(entries["word/document.xml"])
	for _, wantXML := range []string{
		"<w:tbl>",
		"CalloutImportant",
		"CalloutNote",
		"asvg:svgBlip",
		"<w:hyperlink",
	} {
		if !strings.Contains(docXML, wantXML) {
			t.Fatalf("expected word/document.xml to contain %q, got:\n%s", wantXML, docXML)
		}
	}

	var plainBuf strings.Builder
	textDec := xml.NewDecoder(strings.NewReader(docXML))
	inWT := false
	for {
		tok, xmlErr := textDec.Token()
		if xmlErr == io.EOF {
			break
		}
		if xmlErr != nil {
			t.Fatalf("unexpected XML error extracting text: %v", xmlErr)
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if el.Name.Local == "t" {
				inWT = true
			} else if el.Name.Local == "p" || el.Name.Local == "tr" {
				plainBuf.WriteByte('\n')
			} else if el.Name.Local == "tc" {
				plainBuf.WriteByte('\t')
			}
		case xml.EndElement:
			if el.Name.Local == "t" {
				inWT = false
			}
		case xml.CharData:
			if inWT {
				plainBuf.Write(el)
			}
		}
	}
	plainText := plainBuf.String()
	for _, wantText := range []string{
		"Systems Engineering Modelling Handbook",
		"1 Purpose and Scope",
		"2 Architecture Viewpoints & Figures",
		"2.1 Diagram Conventions",
		"Rich Markdown Matrix",
		"VP-01",
		"Logical & Physical",
		"First bullet item",
		"Step one",
		"ISO 42010",
	} {
		if !strings.Contains(plainText, wantText) {
			t.Fatalf("expected rendered .docx text to contain %q, got:\n%s", wantText, plainText)
		}
	}

	// Verify all wp:docPr id attributes are unique positive integers (Word rejects duplicate docPr ids)
	seenDocPrIDs := make(map[string]bool)
	dec := xml.NewDecoder(strings.NewReader(docXML))
	for {
		tok, xmlErr := dec.Token()
		if xmlErr == io.EOF {
			break
		}
		if xmlErr != nil {
			t.Fatalf("unexpected XML error scanning docPr ids: %v", xmlErr)
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "docPr" {
			for _, attr := range se.Attr {
				if attr.Name.Local == "id" {
					if attr.Value == "" || attr.Value == "0" {
						t.Fatalf("invalid non-positive wp:docPr id=%q", attr.Value)
					}
					if seenDocPrIDs[attr.Value] {
						t.Fatalf("duplicate wp:docPr id=%q in word/document.xml", attr.Value)
					}
					seenDocPrIDs[attr.Value] = true
				}
			}
		}
	}
	if len(seenDocPrIDs) == 0 {
		t.Fatalf("expected at least 1 wp:docPr element for embedded figure in word/document.xml")
	}
}
