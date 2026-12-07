package models

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"math"
	"strconv"
	"strings"
	"time"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

const (
	docxEmuPerInch  = 914400.0
	docxEmuPerPx    = 9525.0    // 96 DPI
	docxMaxWidthEmu = 5486400.0 // 6.0 inches printable width
	docxMaxHeighEmu = 6400800.0 // 7.0 inches max figure height
	docxPageTextDxa = 9360      // 6.5 inches in twentieths of a point (twips)
)

// ExportDocx generates a standalone Microsoft Word (.docx) document for the Book library
// and stages a FileToDownload onto loadStage (and externalLoadStage when embedded).
func (stager *Stager) ExportDocx() (string, error) {
	docxBytes, err := stager.BuildDocxBytes()
	if err != nil {
		return "", err
	}
	docxBase64 := base64.StdEncoding.EncodeToString(docxBytes)

	downloadName := "book-publication.docx"
	books := stager.stage.GetInstancesByOrder[*Book]()
	if len(books) > 0 && strings.TrimSpace(books[0].Name) != "" {
		slug := strings.ToLower(strings.TrimSpace(books[0].Name))
		slug = strings.NewReplacer(" ", "-", "/", "-", ":", "-", "\\", "-", "—", "-").Replace(slug)
		for strings.Contains(slug, "--") {
			slug = strings.ReplaceAll(slug, "--", "-")
		}
		slug = strings.Trim(slug, "-")
		if slug != "" {
			downloadName = slug + ".docx"
		}
	}

	stageDownload := func(ls *load.Stage) {
		if ls == nil {
			return
		}
		ls.Reset()
		(&load.FileToDownload{
			Name:                 downloadName,
			Base64EncodedContent: docxBase64,
		}).Stage(ls)
		ls.Commit()
	}

	stageDownload(stager.loadStage)
	if stager.externalLoadStage != nil && stager.externalLoadStage != stager.loadStage {
		stageDownload(stager.externalLoadStage)
	}

	if stager.probeForm != nil {
		stager.probeForm.AddNotification(time.Now(), "Exported Word document: "+downloadName)
	}

	return docxBase64, nil
}

type docxRel struct {
	id         string
	relType    string
	target     string
	targetMode string
}

type docxMedia struct {
	fileName string
	data     []byte
}

type docxRunStyle struct {
	bold      bool
	italic    bool
	strike    bool
	code      bool
	hyperlink string // relationship ID when inside an external link
}

type docxParagraphOpts struct {
	styleID     string
	leftBorder  string // hex RGB e.g. "2563EB"
	shadingFill string // hex RGB e.g. "EFF6FF"
	numID       int    // 1 = bullet, 2 = decimal
	ilvl        int
	align       string // "center", "left", etc.
	pageBreak   bool
}

type docxBuilder struct {
	bodyXML     strings.Builder
	rels        []docxRel
	media       []docxMedia
	nextRelSeq  int
	nextDocPrID int
	nextMediaID int
	title       string
	creator     string
	mdParser    goldmark.Markdown
	fallbackPNG []byte
}

func newDocxBuilder() *docxBuilder {
	b := &docxBuilder{
		title:   "Book Publication",
		mdParser: goldmark.New(goldmark.WithExtensions(extension.GFM)),
	}
	b.rels = append(b.rels,
		docxRel{
			id:      "rIdStyles",
			relType: "http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles",
			target:  "styles.xml",
		},
		docxRel{
			id:      "rIdNumbering",
			relType: "http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering",
			target:  "numbering.xml",
		},
	)
	b.fallbackPNG = buildCleanFallbackPNG(240, 120)
	return b
}

func buildCleanFallbackPNG(w, h int) []byte {
	if w <= 0 {
		w = 64
	}
	if h <= 0 {
		h = 64
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, white)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func (b *docxBuilder) allocRelID() string {
	b.nextRelSeq++
	return fmt.Sprintf("rId%d", b.nextRelSeq)
}

func (b *docxBuilder) allocDocPrID() int {
	b.nextDocPrID++
	return b.nextDocPrID
}

func (b *docxBuilder) addHyperlinkRel(url string) string {
	id := b.allocRelID()
	b.rels = append(b.rels, docxRel{
		id:         id,
		relType:    "http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink",
		target:     url,
		targetMode: "External",
	})
	return id
}

func (b *docxBuilder) addImageMedia(ext string, payload []byte) string {
	b.nextMediaID++
	fileName := fmt.Sprintf("image%d.%s", b.nextMediaID, ext)
	b.media = append(b.media, docxMedia{
		fileName: fileName,
		data:     payload,
	})
	id := b.allocRelID()
	b.rels = append(b.rels, docxRel{
		id:      id,
		relType: "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image",
		target:  "media/" + fileName,
	})
	return id
}

// BuildDocxBytes constructs an in-memory OpenXML Word (.docx) archive from all staged Books.
func (stager *Stager) BuildDocxBytes() ([]byte, error) {
	if stager == nil || stager.stage == nil {
		return nil, fmt.Errorf("nil book stager or stage")
	}

	b := newDocxBuilder()
	books := stager.stage.GetInstancesByOrder[*Book]()

	if len(books) == 0 {
		b.writeStyledTextParagraph("No Book defined in this library yet.", docxParagraphOpts{styleID: "Normal"}, docxRunStyle{italic: true})
		return b.packageZip()
	}

	if strings.TrimSpace(books[0].Name) != "" {
		b.title = strings.TrimSpace(books[0].Name)
	}
	if strings.TrimSpace(books[0].Authors) != "" {
		b.creator = strings.TrimSpace(books[0].Authors)
	}

	for bIdx, bk := range books {
		if bk == nil {
			continue
		}
		bookTitle := strings.TrimSpace(bk.Name)
		if bookTitle == "" {
			bookTitle = "Untitled Book"
		}
		b.writeStyledTextParagraph(bookTitle, docxParagraphOpts{
			styleID:   "Title",
			pageBreak: bIdx > 0,
		}, docxRunStyle{})

		if sub := strings.TrimSpace(bk.Subtitle); sub != "" {
			b.writeStyledTextParagraph(sub, docxParagraphOpts{styleID: "Subtitle"}, docxRunStyle{})
		}

		var metaParts []string
		if authors := strings.TrimSpace(bk.Authors); authors != "" {
			metaParts = append(metaParts, authors)
		}
		if ver := strings.TrimSpace(bk.VersionInfo); ver != "" {
			metaParts = append(metaParts, "Version "+ver)
		}
		if len(metaParts) > 0 {
			b.writeStyledTextParagraph(strings.Join(metaParts, "  ·  "), docxParagraphOpts{styleID: "Subtitle"}, docxRunStyle{})
		}

		if logo := strings.TrimSpace(bk.LogoSVG); logo != "" {
			b.writeSVGFigure(logo, "", 1.6*docxEmuPerInch)
		}

		if intro := strings.TrimSpace(bk.Introduction); intro != "" {
			b.writeMarkdownBlocks(intro, docxParagraphOpts{styleID: "Normal"})
		}

		b.writeSourceMarkdownBlocks(bk.IF_to_sources)
		b.writeSourceSVGFigures(bk.IF_to_sources)

		for _, ch := range bk.Chapters {
			b.writeChapter(ch, 1)
		}
	}

	return b.packageZip()
}

func (b *docxBuilder) writeChapter(ch *Chapter, depth int) {
	if ch == nil {
		return
	}
	if depth < 1 {
		depth = 1
	}
	styleID := fmt.Sprintf("Heading%d", minInt(depth, 4))

	heading := strings.TrimSpace(ch.Name)
	if prefix := strings.TrimSpace(ch.GetComputedPrefix()); prefix != "" {
		if !strings.HasPrefix(heading, prefix+" ") {
			heading = prefix + " " + heading
		}
	}
	if heading != "" {
		b.writeStyledTextParagraph(heading, docxParagraphOpts{styleID: styleID}, docxRunStyle{})
	}

	if summary := strings.TrimSpace(ch.Summary); summary != "" {
		b.writeMarkdownBlocks(summary, docxParagraphOpts{styleID: "Normal"})
	}

	b.writeSourceMarkdownBlocks(ch.IF_to_sources)

	for _, p := range ch.Paragraphs {
		b.writeBookParagraph(p, minInt(depth+1, 4))
	}

	b.writeSourceSVGFigures(ch.IF_to_sources)
	for _, img := range ch.Images {
		b.writeBookImage(img)
	}

	for _, sub := range ch.SubChapters {
		b.writeChapter(sub, depth+1)
	}
}

func (b *docxBuilder) writeBookParagraph(p *Paragraph, headingDepth int) {
	if p == nil {
		return
	}
	if p.IsShowNameInMarkdown {
		if pName := strings.TrimSpace(p.Name); pName != "" {
			b.writeStyledTextParagraph(pName, docxParagraphOpts{
				styleID: fmt.Sprintf("Heading%d", minInt(headingDepth, 4)),
			}, docxRunStyle{})
		}
	}

	if body := strings.TrimSpace(p.MarkdownText); body != "" {
		switch p.Style {
		case PARA_CALLOUT_NOTE:
			b.writeMarkdownBlocks("**Note:** "+body, docxParagraphOpts{
				styleID:     "CalloutNote",
				leftBorder:  "2563EB",
				shadingFill: "EFF6FF",
			})
		case PARA_CALLOUT_IMPORTANT:
			b.writeMarkdownBlocks("**Important:** "+body, docxParagraphOpts{
				styleID:     "CalloutImportant",
				leftBorder:  "D97706",
				shadingFill: "FFFBEB",
			})
		default:
			b.writeMarkdownBlocks(body, docxParagraphOpts{styleID: "Normal"})
		}
	}

	b.writeSourceMarkdownBlocks(p.IF_to_sources)
	b.writeSourceSVGFigures(p.IF_to_sources)

	for _, img := range p.Images {
		b.writeBookImage(img)
	}
}

func (b *docxBuilder) writeBookImage(img *Image) {
	if img == nil {
		return
	}
	caption := strings.TrimSpace(img.Caption)
	if caption == "" {
		if prefix := strings.TrimSpace(img.GetComputedPrefix()); prefix != "" && strings.TrimSpace(img.Name) != "" {
			caption = prefix + " — " + strings.TrimSpace(img.Name)
		} else {
			caption = strings.TrimSpace(img.Name)
		}
	}

	switch img.Format {
	case IMAGE_PNG:
		if raw := decodeBase64Bytes(img.Base64Content); len(raw) > 0 {
			b.writeRasterFigure("png", raw, caption)
		}
	case IMAGE_JPG:
		if raw := decodeBase64Bytes(img.Base64Content); len(raw) > 0 {
			b.writeRasterFigure("jpg", raw, caption)
		}
	default:
		svgPayload := strings.TrimSpace(img.SvgContent)
		if svgPayload == "" {
			for _, src := range img.IF_to_sources {
				if src == nil {
					continue
				}
				svgs := splitRenderedSVGs(src.GetRenderedSVG())
				if len(svgs) > 0 {
					svgPayload = svgs[0]
					break
				}
			}
		}
		if svgPayload != "" {
			b.writeSVGFigure(svgPayload, caption, docxMaxWidthEmu)
		}
	}

	b.writeSourceMarkdownBlocks(img.IF_to_sources)
}

func (b *docxBuilder) writeSourceMarkdownBlocks(sources []IF_to_source) {
	for _, src := range sources {
		if src == nil {
			continue
		}
		if rendered := strings.TrimSpace(src.GetRenderedMarkdown()); rendered != "" {
			b.writeMarkdownBlocks(rendered, docxParagraphOpts{styleID: "Normal"})
		}
	}
}

func (b *docxBuilder) writeSourceSVGFigures(sources []IF_to_source) {
	for _, src := range sources {
		if src == nil {
			continue
		}
		svgs := splitRenderedSVGs(src.GetRenderedSVG())
		for idx, svgContent := range svgs {
			caption := strings.TrimSpace(src.GetSourceCounterpartLabel())
			if caption == "" {
				caption = strings.TrimSpace(src.GetName())
			}
			if len(svgs) > 1 && caption != "" {
				caption = fmt.Sprintf("%s (%d)", caption, idx+1)
			}
			b.writeSVGFigure(svgContent, caption, docxMaxWidthEmu)
		}
	}
}

func decodeBase64Bytes(raw string) []byte {
	cleaned := cleanBase64Payload(raw)
	if cleaned == "" {
		return nil
	}
	out, err := base64.StdEncoding.DecodeString(cleaned)
	if err != nil {
		return nil
	}
	return out
}

func (b *docxBuilder) writeSVGFigure(svgPayload string, caption string, maxWidthEmu float64) {
	normalized := ensureSVGXmlns(svgPayload)
	if strings.TrimSpace(normalized) == "" {
		return
	}
	pxW, pxH := parseSVGDimensions(normalized)
	cx, cy := fitDimensionsToEmu(pxW, pxH, maxWidthEmu, docxMaxHeighEmu)

	rIdSvg := b.addImageMedia("svg", []byte(normalized))
	rIdPng := b.addImageMedia("png", b.fallbackPNG)
	docPrID := b.allocDocPrID()
	figName := fmt.Sprintf("Figure %d", docPrID)

	b.bodyXML.WriteString(`<w:p><w:pPr><w:jc w:val="center"/><w:spacing w:before="120" w:after="60"/></w:pPr><w:r><w:drawing>`)
	b.bodyXML.WriteString(fmt.Sprintf(`<wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="%d" cy="%d"/><wp:effectExtent l="0" t="0" r="0" b="0"/>`, cx, cy))
	b.bodyXML.WriteString(fmt.Sprintf(`<wp:docPr id="%d" name="%s"/>`, docPrID, docxEscapeAttr(figName)))
	b.bodyXML.WriteString(`<wp:cNvGraphicFramePr><a:graphicFrameLocks noChangeAspect="1"/></wp:cNvGraphicFramePr>`)
	b.bodyXML.WriteString(`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">`)
	b.bodyXML.WriteString(`<pic:pic><pic:nvPicPr>`)
	b.bodyXML.WriteString(fmt.Sprintf(`<pic:cNvPr id="%d" name="%s"/><pic:cNvPicPr/>`, docPrID, docxEscapeAttr(figName)))
	b.bodyXML.WriteString(`</pic:nvPicPr><pic:blipFill>`)
	b.bodyXML.WriteString(fmt.Sprintf(`<a:blip r:embed="%s"><a:extLst><a:ext uri="{96DAC541-7B7A-43D3-8B79-37D633B846F1}"><asvg:svgBlip r:embed="%s"/></a:ext></a:extLst></a:blip>`, rIdPng, rIdSvg))
	b.bodyXML.WriteString(`<a:stretch><a:fillRect/></a:stretch></pic:blipFill>`)
	b.bodyXML.WriteString(fmt.Sprintf(`<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr>`, cx, cy))
	b.bodyXML.WriteString(`</pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`)

	if strings.TrimSpace(caption) != "" {
		b.writeStyledTextParagraph(strings.TrimSpace(caption), docxParagraphOpts{
			styleID: "Caption",
			align:   "center",
		}, docxRunStyle{italic: true})
	}
}

func (b *docxBuilder) writeRasterFigure(ext string, raw []byte, caption string) {
	pxW, pxH := 640.0, 400.0
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(raw)); err == nil && cfg.Width > 0 && cfg.Height > 0 {
		pxW = float64(cfg.Width)
		pxH = float64(cfg.Height)
	}
	cx, cy := fitDimensionsToEmu(pxW, pxH, docxMaxWidthEmu, docxMaxHeighEmu)

	rIdImg := b.addImageMedia(ext, raw)
	docPrID := b.allocDocPrID()
	figName := fmt.Sprintf("Image %d", docPrID)

	b.bodyXML.WriteString(`<w:p><w:pPr><w:jc w:val="center"/><w:spacing w:before="120" w:after="60"/></w:pPr><w:r><w:drawing>`)
	b.bodyXML.WriteString(fmt.Sprintf(`<wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="%d" cy="%d"/><wp:effectExtent l="0" t="0" r="0" b="0"/>`, cx, cy))
	b.bodyXML.WriteString(fmt.Sprintf(`<wp:docPr id="%d" name="%s"/>`, docPrID, docxEscapeAttr(figName)))
	b.bodyXML.WriteString(`<wp:cNvGraphicFramePr><a:graphicFrameLocks noChangeAspect="1"/></wp:cNvGraphicFramePr>`)
	b.bodyXML.WriteString(`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">`)
	b.bodyXML.WriteString(`<pic:pic><pic:nvPicPr>`)
	b.bodyXML.WriteString(fmt.Sprintf(`<pic:cNvPr id="%d" name="%s"/><pic:cNvPicPr/>`, docPrID, docxEscapeAttr(figName)))
	b.bodyXML.WriteString(`</pic:nvPicPr><pic:blipFill>`)
	b.bodyXML.WriteString(fmt.Sprintf(`<a:blip r:embed="%s"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>`, rIdImg))
	b.bodyXML.WriteString(fmt.Sprintf(`<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr>`, cx, cy))
	b.bodyXML.WriteString(`</pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`)

	if strings.TrimSpace(caption) != "" {
		b.writeStyledTextParagraph(strings.TrimSpace(caption), docxParagraphOpts{
			styleID: "Caption",
			align:   "center",
		}, docxRunStyle{italic: true})
	}
}

func parseSVGDimensions(svgStr string) (w, h float64) {
	w, h = 800, 480
	idx := strings.Index(svgStr, "<svg")
	if idx == -1 {
		return w, h
	}
	end := strings.Index(svgStr[idx:], ">")
	if end == -1 {
		return w, h
	}
	openTag := svgStr[idx : idx+end]

	if vb := extractXMLAttrValue(openTag, "viewBox"); vb != "" {
		fields := strings.Fields(strings.ReplaceAll(vb, ",", " "))
		if len(fields) == 4 {
			if vw, err1 := strconv.ParseFloat(fields[2], 64); err1 == nil && vw > 0 {
				if vh, err2 := strconv.ParseFloat(fields[3], 64); err2 == nil && vh > 0 {
					w, h = vw, vh
				}
			}
		}
	}
	if attrW := parseNumericSVGAttr(extractXMLAttrValue(openTag, "width")); attrW > 0 {
		w = attrW
	}
	if attrH := parseNumericSVGAttr(extractXMLAttrValue(openTag, "height")); attrH > 0 {
		h = attrH
	}
	return w, h
}

func extractXMLAttrValue(tag, attrName string) string {
	needle := attrName + `="`
	pos := strings.Index(tag, needle)
	if pos == -1 {
		return ""
	}
	rest := tag[pos+len(needle):]
	end := strings.IndexByte(rest, '"')
	if end == -1 {
		return ""
	}
	return strings.TrimSpace(rest[:end])
}

func parseNumericSVGAttr(v string) float64 {
	if v == "" || strings.HasSuffix(v, "%") {
		return 0
	}
	v = strings.TrimSuffix(strings.TrimSuffix(v, "px"), "pt")
	f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil || f <= 0 {
		return 0
	}
	return f
}

func fitDimensionsToEmu(pxW, pxH, maxWEmu, maxHEmu float64) (cx, cy int64) {
	if pxW <= 0 {
		pxW = 640
	}
	if pxH <= 0 {
		pxH = 400
	}
	emuW := pxW * docxEmuPerPx
	emuH := pxH * docxEmuPerPx
	if maxWEmu > 0 && emuW > maxWEmu {
		scale := maxWEmu / emuW
		emuW *= scale
		emuH *= scale
	}
	if maxHEmu > 0 && emuH > maxHEmu {
		scale := maxHEmu / emuH
		emuW *= scale
		emuH *= scale
	}
	return int64(math.Round(emuW)), int64(math.Round(emuH))
}

func (b *docxBuilder) writeMarkdownBlocks(mdText string, baseOpts docxParagraphOpts) {
	src := []byte(mdText)
	doc := b.mdParser.Parser().Parse(text.NewReader(src))
	for child := doc.FirstChild(); child != nil; child = child.NextSibling() {
		b.renderBlockNode(child, src, baseOpts, 0)
	}
}

func (b *docxBuilder) renderBlockNode(node ast.Node, src []byte, baseOpts docxParagraphOpts, listDepth int) {
	switch n := node.(type) {
	case *ast.Heading:
		lvl := minInt(maxInt(n.Level, 1), 4)
		b.openParagraph(&b.bodyXML, docxParagraphOpts{styleID: fmt.Sprintf("Heading%d", lvl)})
		b.renderInlineChildren(&b.bodyXML, n, src, docxRunStyle{})
		b.bodyXML.WriteString(`</w:p>`)

	case *ast.Paragraph, *ast.TextBlock:
		b.openParagraph(&b.bodyXML, baseOpts)
		b.renderInlineChildren(&b.bodyXML, n, src, docxRunStyle{})
		b.bodyXML.WriteString(`</w:p>`)

	case *ast.Blockquote:
		qOpts := baseOpts
		if qOpts.styleID == "" || qOpts.styleID == "Normal" {
			qOpts.styleID = "Quote"
			qOpts.leftBorder = "94A3B8"
			qOpts.shadingFill = "F8FAFC"
		}
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			b.renderBlockNode(c, src, qOpts, listDepth)
		}

	case *ast.List:
		numID := 1
		if n.IsOrdered() {
			numID = 2
		}
		for item := n.FirstChild(); item != nil; item = item.NextSibling() {
			for sub := item.FirstChild(); sub != nil; sub = sub.NextSibling() {
				if subList, ok := sub.(*ast.List); ok {
					b.renderBlockNode(subList, src, baseOpts, minInt(listDepth+1, 3))
					continue
				}
				itemOpts := baseOpts
				itemOpts.numID = numID
				itemOpts.ilvl = minInt(listDepth, 3)
				b.renderBlockNode(sub, src, itemOpts, listDepth)
			}
		}

	case *ast.FencedCodeBlock, *ast.CodeBlock:
		var lines []string
		segCount := n.Lines().Len()
		for i := 0; i < segCount; i++ {
			seg := n.Lines().At(i)
			line := strings.TrimRight(string(seg.Value(src)), "\r\n")
			lines = append(lines, line)
		}
		b.openParagraph(&b.bodyXML, docxParagraphOpts{
			styleID:     "CodeBlock",
			shadingFill: "F1F5F9",
		})
		for idx, ln := range lines {
			if idx > 0 {
				b.bodyXML.WriteString(`<w:r><w:br/></w:r>`)
			}
			b.writeTextRun(&b.bodyXML, ln, docxRunStyle{code: true})
		}
		b.bodyXML.WriteString(`</w:p>`)

	case *extast.Table:
		b.renderTable(n, src)

	case *ast.ThematicBreak:
		b.bodyXML.WriteString(`<w:p><w:pPr><w:pBdr><w:bottom w:val="single" w:sz="6" w:space="1" w:color="CBD5E1"/></w:pBdr><w:spacing w:before="120" w:after="120"/></w:pPr></w:p>`)

	default:
		for c := node.FirstChild(); c != nil; c = c.NextSibling() {
			b.renderBlockNode(c, src, baseOpts, listDepth)
		}
	}
}

func (b *docxBuilder) renderTable(tbl *extast.Table, src []byte) {
	colCount := 0
	for row := tbl.FirstChild(); row != nil; row = row.NextSibling() {
		cells := 0
		for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
			cells++
		}
		if cells > colCount {
			colCount = cells
		}
	}
	if colCount == 0 {
		return
	}

	colWidthDxa := docxPageTextDxa / colCount

	b.bodyXML.WriteString(`<w:tbl><w:tblPr>`)
	b.bodyXML.WriteString(`<w:tblW w:w="5000" w:type="pct"/>`)
	b.bodyXML.WriteString(`<w:tblBorders>`)
	b.bodyXML.WriteString(`<w:top w:val="single" w:sz="4" w:space="0" w:color="CBD5E1"/>`)
	b.bodyXML.WriteString(`<w:left w:val="single" w:sz="4" w:space="0" w:color="CBD5E1"/>`)
	b.bodyXML.WriteString(`<w:bottom w:val="single" w:sz="4" w:space="0" w:color="CBD5E1"/>`)
	b.bodyXML.WriteString(`<w:right w:val="single" w:sz="4" w:space="0" w:color="CBD5E1"/>`)
	b.bodyXML.WriteString(`<w:insideH w:val="single" w:sz="4" w:space="0" w:color="E2E8F0"/>`)
	b.bodyXML.WriteString(`<w:insideV w:val="single" w:sz="4" w:space="0" w:color="E2E8F0"/>`)
	b.bodyXML.WriteString(`</w:tblBorders>`)
	b.bodyXML.WriteString(`<w:tblCellMar><w:top w:w="80" w:type="dxa"/><w:left w:w="120" w:type="dxa"/><w:bottom w:w="80" w:type="dxa"/><w:right w:w="120" w:type="dxa"/></w:tblCellMar>`)
	b.bodyXML.WriteString(`</w:tblPr><w:tblGrid>`)
	for c := 0; c < colCount; c++ {
		b.bodyXML.WriteString(fmt.Sprintf(`<w:gridCol w:w="%d"/>`, colWidthDxa))
	}
	b.bodyXML.WriteString(`</w:tblGrid>`)

	for rowNode := tbl.FirstChild(); rowNode != nil; rowNode = rowNode.NextSibling() {
		_, isHeader := rowNode.(*extast.TableHeader)
		b.bodyXML.WriteString(`<w:tr>`)
		if isHeader {
			b.bodyXML.WriteString(`<w:trPr><w:tblHeader/><w:cantSplit/></w:trPr>`)
		} else {
			b.bodyXML.WriteString(`<w:trPr><w:cantSplit/></w:trPr>`)
		}

		cellIdx := 0
		for cellNode := rowNode.FirstChild(); cellNode != nil; cellNode = cellNode.NextSibling() {
			cellIdx++
			b.bodyXML.WriteString(`<w:tc><w:tcPr>`)
			b.bodyXML.WriteString(fmt.Sprintf(`<w:tcW w:w="%d" w:type="dxa"/>`, colWidthDxa))
			if isHeader {
				b.bodyXML.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="EEF2FF"/>`)
			}
			b.bodyXML.WriteString(`</w:tcPr><w:p><w:pPr><w:spacing w:before="40" w:after="40"/></w:pPr>`)
			b.renderInlineChildren(&b.bodyXML, cellNode, src, docxRunStyle{bold: isHeader})
			b.bodyXML.WriteString(`</w:p></w:tc>`)
		}
		for ; cellIdx < colCount; cellIdx++ {
			b.bodyXML.WriteString(fmt.Sprintf(`<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/></w:tcPr><w:p/></w:tc>`, colWidthDxa))
		}
		b.bodyXML.WriteString(`</w:tr>`)
	}

	b.bodyXML.WriteString(`</w:tbl><w:p><w:pPr><w:spacing w:before="0" w:after="80"/></w:pPr></w:p>`)
}

func (b *docxBuilder) renderInlineChildren(out *strings.Builder, parent ast.Node, src []byte, style docxRunStyle) {
	for c := parent.FirstChild(); c != nil; c = c.NextSibling() {
		switch n := c.(type) {
		case *ast.Text:
			txt := string(n.Segment.Value(src))
			b.writeTextRun(out, txt, style)
			if n.HardLineBreak() {
				out.WriteString(`<w:r><w:br/></w:r>`)
			} else if n.SoftLineBreak() {
				b.writeTextRun(out, " ", style)
			}

		case *ast.String:
			b.writeTextRun(out, string(n.Value), style)

		case *ast.Emphasis:
			nextStyle := style
			if n.Level >= 2 {
				nextStyle.bold = true
			} else {
				nextStyle.italic = true
			}
			b.renderInlineChildren(out, n, src, nextStyle)

		case *extast.Strikethrough:
			nextStyle := style
			nextStyle.strike = true
			b.renderInlineChildren(out, n, src, nextStyle)

		case *ast.CodeSpan:
			var codeBuf strings.Builder
			for k := n.FirstChild(); k != nil; k = k.NextSibling() {
				if t, ok := k.(*ast.Text); ok {
					codeBuf.Write(t.Segment.Value(src))
				}
			}
			nextStyle := style
			nextStyle.code = true
			b.writeTextRun(out, codeBuf.String(), nextStyle)

		case *ast.Link:
			dest := strings.TrimSpace(string(n.Destination))
			if strings.HasPrefix(dest, "http://") || strings.HasPrefix(dest, "https://") || strings.HasPrefix(dest, "mailto:") {
				relID := b.addHyperlinkRel(dest)
				out.WriteString(fmt.Sprintf(`<w:hyperlink r:id="%s">`, relID))
				nextStyle := style
				nextStyle.hyperlink = relID
				b.renderInlineChildren(out, n, src, nextStyle)
				out.WriteString(`</w:hyperlink>`)
			} else {
				b.renderInlineChildren(out, n, src, style)
			}

		case *ast.AutoLink:
			url := strings.TrimSpace(string(n.URL(src)))
			if url != "" {
				relID := b.addHyperlinkRel(url)
				out.WriteString(fmt.Sprintf(`<w:hyperlink r:id="%s">`, relID))
				nextStyle := style
				nextStyle.hyperlink = relID
				b.writeTextRun(out, string(n.Label(src)), nextStyle)
				out.WriteString(`</w:hyperlink>`)
			}

		default:
			if c.HasChildren() {
				b.renderInlineChildren(out, c, src, style)
			}
		}
	}
}

func (b *docxBuilder) writeStyledTextParagraph(txt string, opts docxParagraphOpts, rStyle docxRunStyle) {
	b.openParagraph(&b.bodyXML, opts)
	b.writeTextRun(&b.bodyXML, txt, rStyle)
	b.bodyXML.WriteString(`</w:p>`)
}

func (b *docxBuilder) openParagraph(out *strings.Builder, opts docxParagraphOpts) {
	out.WriteString(`<w:p><w:pPr>`)
	if opts.styleID != "" {
		out.WriteString(fmt.Sprintf(`<w:pStyle w:val="%s"/>`, docxEscapeAttr(opts.styleID)))
	}
	if opts.pageBreak {
		out.WriteString(`<w:pageBreakBefore/>`)
	}
	if opts.numID > 0 {
		out.WriteString(fmt.Sprintf(`<w:numPr><w:ilvl w:val="%d"/><w:numId w:val="%d"/></w:numPr>`, opts.ilvl, opts.numID))
	}
	if opts.leftBorder != "" {
		out.WriteString(fmt.Sprintf(`<w:pBdr><w:left w:val="single" w:sz="18" w:space="8" w:color="%s"/></w:pBdr>`, docxEscapeAttr(opts.leftBorder)))
	}
	if opts.shadingFill != "" {
		out.WriteString(fmt.Sprintf(`<w:shd w:val="clear" w:color="auto" w:fill="%s"/>`, docxEscapeAttr(opts.shadingFill)))
	}
	if opts.align != "" {
		out.WriteString(fmt.Sprintf(`<w:jc w:val="%s"/>`, docxEscapeAttr(opts.align)))
	}
	out.WriteString(`</w:pPr>`)
}

func (b *docxBuilder) writeTextRun(out *strings.Builder, txt string, style docxRunStyle) {
	clean := sanitizeXMLChars(txt)
	if clean == "" {
		return
	}
	out.WriteString(`<w:r>`)
	if style.bold || style.italic || style.strike || style.code || style.hyperlink != "" {
		out.WriteString(`<w:rPr>`)
		if style.code {
			out.WriteString(`<w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:cs="Consolas"/>`)
		}
		if style.bold {
			out.WriteString(`<w:b/>`)
		}
		if style.italic {
			out.WriteString(`<w:i/>`)
		}
		if style.strike {
			out.WriteString(`<w:strike/>`)
		}
		if style.hyperlink != "" {
			out.WriteString(`<w:color w:val="1D4ED8"/><w:u w:val="single"/>`)
		}
		if style.code {
			out.WriteString(`<w:sz w:val="20"/><w:shd w:val="clear" w:color="auto" w:fill="F1F5F9"/>`)
		}
		out.WriteString(`</w:rPr>`)
	}
	out.WriteString(`<w:t xml:space="preserve">`)
	out.WriteString(docxEscapeText(clean))
	out.WriteString(`</w:t></w:r>`)
}

func sanitizeXMLChars(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for _, r := range s {
		if r == '\t' || r == '\n' || r == '\r' || (r >= 0x20 && r <= 0xD7FF) || (r >= 0xE000 && r <= 0xFFFD) || (r >= 0x10000 && r <= 0x10FFFF) {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func docxEscapeText(s string) string {
	return strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
	).Replace(s)
}

func docxEscapeAttr(s string) string {
	return strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	).Replace(sanitizeXMLChars(s))
}

func (b *docxBuilder) packageZip() ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	writePart := func(name, content string) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(content))
		return err
	}

	if err := writePart("[Content_Types].xml", docxContentTypesXML()); err != nil {
		return nil, err
	}
	if err := writePart("_rels/.rels", docxRootRelsXML()); err != nil {
		return nil, err
	}
	if err := writePart("docProps/core.xml", b.corePropsXML()); err != nil {
		return nil, err
	}
	if err := writePart("docProps/app.xml", docxAppPropsXML()); err != nil {
		return nil, err
	}
	if err := writePart("word/styles.xml", docxStylesXML()); err != nil {
		return nil, err
	}
	if err := writePart("word/numbering.xml", docxNumberingXML()); err != nil {
		return nil, err
	}
	if err := writePart("word/_rels/document.xml.rels", b.documentRelsXML()); err != nil {
		return nil, err
	}
	if err := writePart("word/document.xml", b.documentXML()); err != nil {
		return nil, err
	}

	for _, m := range b.media {
		mw, err := zw.Create("word/media/" + m.fileName)
		if err != nil {
			return nil, err
		}
		if _, err := mw.Write(m.data); err != nil {
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (b *docxBuilder) documentXML() string {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	sb.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture" xmlns:asvg="http://schemas.microsoft.com/office/drawing/2016/SVG/main">`)
	sb.WriteString(`<w:body>`)
	sb.WriteString(b.bodyXML.String())
	sb.WriteString(`<w:sectPr><w:pgSz w:w="12240" w:h="15840"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"/></w:sectPr>`)
	sb.WriteString(`</w:body></w:document>`)
	return sb.String()
}

func (b *docxBuilder) documentRelsXML() string {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	sb.WriteString(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for _, rel := range b.rels {
		if rel.targetMode != "" {
			sb.WriteString(fmt.Sprintf(`<Relationship Id="%s" Type="%s" Target="%s" TargetMode="%s"/>`,
				docxEscapeAttr(rel.id), docxEscapeAttr(rel.relType), docxEscapeAttr(rel.target), docxEscapeAttr(rel.targetMode)))
		} else {
			sb.WriteString(fmt.Sprintf(`<Relationship Id="%s" Type="%s" Target="%s"/>`,
				docxEscapeAttr(rel.id), docxEscapeAttr(rel.relType), docxEscapeAttr(rel.target)))
		}
	}
	sb.WriteString(`</Relationships>`)
	return sb.String()
}

func (b *docxBuilder) corePropsXML() string {
	nowUTC := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	creator := b.creator
	if creator == "" {
		creator = "Gong Book DSM"
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+
		`<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">`+
		`<dc:title>%s</dc:title>`+
		`<dc:creator>%s</dc:creator>`+
		`<dcterms:created xsi:type="dcterms:W3CDTF">%s</dcterms:created>`+
		`<dcterms:modified xsi:type="dcterms:W3CDTF">%s</dcterms:modified>`+
		`</cp:coreProperties>`,
		docxEscapeText(sanitizeXMLChars(b.title)),
		docxEscapeText(sanitizeXMLChars(creator)),
		nowUTC,
		nowUTC,
	)
}

func docxAppPropsXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/extended-properties">` +
		`<Application>Gong Book DSM</Application>` +
		`</Properties>`
}

func docxContentTypesXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Default Extension="png" ContentType="image/png"/>` +
		`<Default Extension="jpg" ContentType="image/jpeg"/>` +
		`<Default Extension="jpeg" ContentType="image/jpeg"/>` +
		`<Default Extension="svg" ContentType="image/svg+xml"/>` +
		`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
		`<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>` +
		`<Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/>` +
		`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>` +
		`<Override PartName="/docProps/app.xml" ContentType="application/vnd.openxmlformats-officedocument.extended-properties+xml"/>` +
		`</Types>`
}

func docxRootRelsXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>` +
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>` +
		`<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties" Target="docProps/app.xml"/>` +
		`</Relationships>`
}

func docxStylesXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
		`<w:docDefaults>` +
		`<w:rPrDefault><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri" w:cs="Calibri"/><w:color w:val="1E293B"/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:rPrDefault>` +
		`<w:pPrDefault><w:pPr><w:spacing w:after="120" w:line="276" w:lineRule="auto"/></w:pPr></w:pPrDefault>` +
		`</w:docDefaults>` +
		`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Title"><w:name w:val="Title"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:pBdr><w:bottom w:val="single" w:sz="12" w:space="6" w:color="1D4ED8"/></w:pBdr><w:spacing w:before="120" w:after="160"/></w:pPr><w:rPr><w:b/><w:color w:val="0F172A"/><w:sz w:val="48"/><w:szCs w:val="48"/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Subtitle"><w:name w:val="Subtitle"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:spacing w:before="0" w:after="160"/></w:pPr><w:rPr><w:i/><w:color w:val="475569"/><w:sz w:val="26"/><w:szCs w:val="26"/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:keepNext/><w:spacing w:before="320" w:after="120"/><w:outlineLvl w:val="0"/></w:pPr><w:rPr><w:b/><w:color w:val="1E3A8A"/><w:sz w:val="36"/><w:szCs w:val="36"/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:keepNext/><w:spacing w:before="240" w:after="100"/><w:outlineLvl w:val="1"/></w:pPr><w:rPr><w:b/><w:color w:val="1E40AF"/><w:sz w:val="28"/><w:szCs w:val="28"/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Heading3"><w:name w:val="heading 3"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:keepNext/><w:spacing w:before="180" w:after="80"/><w:outlineLvl w:val="2"/></w:pPr><w:rPr><w:b/><w:color w:val="334155"/><w:sz w:val="25"/><w:szCs w:val="25"/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Heading4"><w:name w:val="heading 4"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:keepNext/><w:spacing w:before="140" w:after="60"/><w:outlineLvl w:val="3"/></w:pPr><w:rPr><w:b/><w:color w:val="334155"/><w:sz w:val="23"/><w:szCs w:val="23"/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="CalloutNote"><w:name w:val="Callout Note"/><w:basedOn w:val="Normal"/><w:pPr><w:ind w:left="240" w:right="240"/><w:spacing w:before="100" w:after="120"/></w:pPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="CalloutImportant"><w:name w:val="Callout Important"/><w:basedOn w:val="Normal"/><w:pPr><w:ind w:left="240" w:right="240"/><w:spacing w:before="100" w:after="120"/></w:pPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Quote"><w:name w:val="Quote"/><w:basedOn w:val="Normal"/><w:pPr><w:ind w:left="360" w:right="240"/><w:spacing w:before="80" w:after="120"/></w:pPr><w:rPr><w:i/><w:color w:val="334155"/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Caption"><w:name w:val="Caption"/><w:basedOn w:val="Normal"/><w:pPr><w:spacing w:before="40" w:after="180"/></w:pPr><w:rPr><w:i/><w:color w:val="475569"/><w:sz w:val="20"/><w:szCs w:val="20"/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="CodeBlock"><w:name w:val="Code Block"/><w:basedOn w:val="Normal"/><w:pPr><w:ind w:left="180" w:right="180"/><w:spacing w:before="80" w:after="120" w:line="240" w:lineRule="auto"/></w:pPr><w:rPr><w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:cs="Consolas"/><w:sz w:val="19"/><w:szCs w:val="19"/></w:rPr></w:style>` +
		`</w:styles>`
}

func docxNumberingXML() string {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	sb.WriteString(`<w:numbering xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">`)

	// abstractNumId="0": bullet list
	sb.WriteString(`<w:abstractNum w:abstractNumId="0"><w:multiLevelType w:val="hybridMultilevel"/>`)
	for lvl := 0; lvl <= 3; lvl++ {
		left := 720 * (lvl + 1)
		sb.WriteString(fmt.Sprintf(`<w:lvl w:ilvl="%d"><w:start w:val="1"/><w:numFmt w:val="bullet"/><w:lvlText w:val="•"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="%d" w:hanging="360"/></w:pPr></w:lvl>`, lvl, left))
	}
	sb.WriteString(`</w:abstractNum>`)

	// abstractNumId="1": decimal ordered list
	sb.WriteString(`<w:abstractNum w:abstractNumId="1"><w:multiLevelType w:val="hybridMultilevel"/>`)
	for lvl := 0; lvl <= 3; lvl++ {
		left := 720 * (lvl + 1)
		sb.WriteString(fmt.Sprintf(`<w:lvl w:ilvl="%d"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%%%d."/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="%d" w:hanging="360"/></w:pPr></w:lvl>`, lvl, lvl+1, left))
	}
	sb.WriteString(`</w:abstractNum>`)

	sb.WriteString(`<w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num>`)
	sb.WriteString(`<w:num w:numId="2"><w:abstractNumId w:val="1"/></w:num>`)
	sb.WriteString(`</w:numbering>`)
	return sb.String()
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
