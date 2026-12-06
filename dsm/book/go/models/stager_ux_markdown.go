package models

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
)

// ux_markdown refreshes the live lib/markdown stage with the full publication
// hierarchy (Books, Chapters, SubChapters, Paragraphs, Callouts, Tables, Images,
// and upstream Multi-DSM IF_to_source Markdown and SVG payloads).
func (stager *Stager) ux_markdown() {
	if stager == nil || stager.markdownStage == nil {
		return
	}

	stager.markdownStage.Reset()

	title, mdText := stager.buildMarkdownPublication(stager.markdownStage)
	(&markdown.Content{
		Name:    title,
		Content: mdText,
	}).Stage(stager.markdownStage)

	stager.markdownStage.Commit()
}

// BuildMarkdownString renders the publication into a standalone, self-contained
// Markdown (.md) document with inline data-URI images.
func (stager *Stager) BuildMarkdownString() string {
	if stager == nil || stager.stage == nil {
		return ""
	}
	_, mdText := stager.buildMarkdownPublication(nil)
	return mdText
}

// ExportMarkdown generates a standalone Markdown (.md) file for the Book library
// and stages a FileToDownload onto loadStage (and externalLoadStage when embedded).
func (stager *Stager) ExportMarkdown() (string, error) {
	mdText := stager.BuildMarkdownString()
	mdBase64 := base64.StdEncoding.EncodeToString([]byte(mdText))

	downloadName := "book-publication.md"
	books := stager.stage.GetInstancesByOrder[*Book]()
	if len(books) > 0 && strings.TrimSpace(books[0].Name) != "" {
		slug := strings.ToLower(strings.TrimSpace(books[0].Name))
		slug = strings.NewReplacer(" ", "-", "/", "-", ":", "-", "\\", "-").Replace(slug)
		downloadName = slug + ".md"
	}

	stageDownload := func(ls *load.Stage) {
		if ls == nil {
			return
		}
		ls.Reset()
		(&load.FileToDownload{
			Name:                 downloadName,
			Base64EncodedContent: mdBase64,
		}).Stage(ls)
		ls.Commit()
	}

	stageDownload(stager.loadStage)
	if stager.externalLoadStage != nil && stager.externalLoadStage != stager.loadStage {
		stageDownload(stager.externalLoadStage)
	}

	if stager.probeForm != nil {
		stager.probeForm.AddNotification(time.Now(), "Exported Markdown publication: "+downloadName)
	}

	return mdText, nil
}

// buildMarkdownPublication builds the Markdown text for all Books in the stage.
// When mdStage is non-nil, SVG/PNG/JPG images are staged onto mdStage and referenced
// via lib/markdown's svg:/png:/jpg: scheme; when mdStage is nil, standard RFC 2397
// data: URIs are emitted for standalone .md export.
func (stager *Stager) buildMarkdownPublication(mdStage *markdown.Stage) (title string, content string) {
	books := stager.stage.GetInstancesByOrder[*Book]()

	title = "Book Publication"
	if len(books) == 1 && strings.TrimSpace(books[0].Name) != "" {
		title = strings.TrimSpace(books[0].Name)
	} else if len(books) > 1 {
		if root := stager.getRootLibrary(); root != nil && strings.TrimSpace(root.Name) != "" {
			title = strings.TrimSpace(root.Name)
		}
	}

	if len(books) == 0 {
		return title, "*No Book defined in this library yet.*\n"
	}

	imgCounter := 0
	nextImgKey := func(prefix string) string {
		imgCounter++
		return fmt.Sprintf("%s_%d", prefix, imgCounter)
	}

	var md strings.Builder
	for bIdx, b := range books {
		if b == nil {
			continue
		}
		if bIdx > 0 {
			md.WriteString("\n---\n\n")
		}

		bookTitle := strings.TrimSpace(b.Name)
		if bookTitle == "" {
			bookTitle = "Untitled Book"
		}
		md.WriteString("# " + bookTitle + "\n\n")

		if sub := strings.TrimSpace(b.Subtitle); sub != "" {
			md.WriteString("*" + sub + "*\n\n")
		}

		var metaParts []string
		if authors := strings.TrimSpace(b.Authors); authors != "" {
			metaParts = append(metaParts, "**Authors:** "+authors)
		}
		if ver := strings.TrimSpace(b.VersionInfo); ver != "" {
			metaParts = append(metaParts, "**Version:** "+ver)
		}
		if len(metaParts) > 0 {
			md.WriteString(strings.Join(metaParts, " | ") + "\n\n")
		}

		if logo := strings.TrimSpace(b.LogoSVG); logo != "" {
			writeSVGMarkdown(&md, mdStage, nextImgKey("book_logo"), bookTitle+" Logo", logo, "120px")
		}

		if intro := strings.TrimSpace(b.Introduction); intro != "" {
			md.WriteString(intro + "\n\n")
		}
		appendSourceMarkdown(&md, b.IF_to_sources)
		appendSourceSVGsMarkdown(&md, mdStage, nextImgKey, b.IF_to_sources)

		if len(b.Chapters) > 0 {
			md.WriteString("---\n\n")
			for _, ch := range b.Chapters {
				writeChapterMarkdown(&md, mdStage, nextImgKey, ch, 2)
			}
		}
	}

	return title, md.String()
}

func writeChapterMarkdown(
	md *strings.Builder,
	mdStage *markdown.Stage,
	nextImgKey func(string) string,
	ch *Chapter,
	level int,
) {
	if ch == nil {
		return
	}
	if level < 2 {
		level = 2
	}
	if level > 6 {
		level = 6
	}

	heading := strings.TrimSpace(ch.Name)
	if prefix := strings.TrimSpace(ch.GetComputedPrefix()); prefix != "" {
		if !strings.HasPrefix(heading, prefix+" ") {
			heading = prefix + " " + heading
		}
	}
	md.WriteString(strings.Repeat("#", level) + " " + heading + "\n\n")

	if summary := strings.TrimSpace(ch.Summary); summary != "" {
		md.WriteString(summary + "\n\n")
	}
	appendSourceMarkdown(md, ch.IF_to_sources)

	paraHeadingLevel := level + 1
	if paraHeadingLevel > 6 {
		paraHeadingLevel = 6
	}
	for _, p := range ch.Paragraphs {
		writeParagraphMarkdown(md, mdStage, nextImgKey, p, paraHeadingLevel)
	}

	appendSourceSVGsMarkdown(md, mdStage, nextImgKey, ch.IF_to_sources)
	for _, img := range ch.Images {
		writeImageMarkdown(md, mdStage, nextImgKey, img)
	}

	subLevel := level + 1
	if subLevel > 6 {
		subLevel = 6
	}
	for _, sub := range ch.SubChapters {
		writeChapterMarkdown(md, mdStage, nextImgKey, sub, subLevel)
	}
}

func writeParagraphMarkdown(
	md *strings.Builder,
	mdStage *markdown.Stage,
	nextImgKey func(string) string,
	p *Paragraph,
	headingLevel int,
) {
	if p == nil {
		return
	}
	if p.IsShowNameInMarkdown {
		if pName := strings.TrimSpace(p.Name); pName != "" {
			md.WriteString(strings.Repeat("#", headingLevel) + " " + pName + "\n\n")
		}
	}

	if body := strings.TrimSpace(p.MarkdownText); body != "" {
		switch p.Style {
		case PARA_CALLOUT_NOTE:
			md.WriteString("> **Note:** " + strings.ReplaceAll(body, "\n", "\n> ") + "\n\n")
		case PARA_CALLOUT_IMPORTANT:
			md.WriteString("> **Important:** " + strings.ReplaceAll(body, "\n", "\n> ") + "\n\n")
		default:
			md.WriteString(body + "\n\n")
		}
	}

	appendSourceMarkdown(md, p.IF_to_sources)
	appendSourceSVGsMarkdown(md, mdStage, nextImgKey, p.IF_to_sources)

	for _, img := range p.Images {
		writeImageMarkdown(md, mdStage, nextImgKey, img)
	}
}

func writeImageMarkdown(
	md *strings.Builder,
	mdStage *markdown.Stage,
	nextImgKey func(string) string,
	img *Image,
) {
	if img == nil {
		return
	}

	alt := strings.TrimSpace(img.Caption)
	if alt == "" {
		alt = strings.TrimSpace(img.Name)
	}
	if alt == "" {
		alt = "Figure"
	}

	switch img.Format {
	case IMAGE_PNG:
		if b64 := cleanBase64Payload(img.Base64Content); b64 != "" {
			writeRasterMarkdown(md, mdStage, nextImgKey("png_fig"), alt, b64, IMAGE_PNG)
		}
	case IMAGE_JPG:
		if b64 := cleanBase64Payload(img.Base64Content); b64 != "" {
			writeRasterMarkdown(md, mdStage, nextImgKey("jpg_fig"), alt, b64, IMAGE_JPG)
		}
	default:
		svgPayload := strings.TrimSpace(img.SvgContent)
		if svgPayload == "" {
			for _, src := range img.IF_to_sources {
				if src == nil {
					continue
				}
				if s := strings.TrimSpace(src.GetRenderedSVG()); s != "" {
					svgPayload = s
					break
				}
			}
		}
		if svgPayload != "" {
			writeSVGMarkdown(md, mdStage, nextImgKey("svg_fig"), alt, svgPayload, "")
		}
	}

	if caption := strings.TrimSpace(img.Caption); caption != "" {
		md.WriteString("*" + caption + "*\n\n")
	} else if prefix := strings.TrimSpace(img.GetComputedPrefix()); prefix != "" && strings.TrimSpace(img.Name) != "" {
		md.WriteString("*" + prefix + " — " + strings.TrimSpace(img.Name) + "*\n\n")
	}

	appendSourceMarkdown(md, img.IF_to_sources)
}

func splitRenderedSVGs(payload string) []string {
	trimmed := strings.TrimSpace(payload)
	if trimmed == "" {
		return nil
	}
	const closeTag = "</svg>"
	var res []string
	rem := trimmed
	for {
		idx := strings.Index(rem, closeTag)
		if idx == -1 {
			if s := strings.TrimSpace(rem); s != "" {
				res = append(res, s)
			}
			break
		}
		end := idx + len(closeTag)
		if chunk := strings.TrimSpace(rem[:end]); chunk != "" {
			res = append(res, chunk)
		}
		rem = strings.TrimSpace(rem[end:])
		if rem == "" {
			break
		}
	}
	return res
}

func appendSourceSVGsMarkdown(
	md *strings.Builder,
	mdStage *markdown.Stage,
	nextImgKey func(string) string,
	sources []IF_to_source,
) {
	for _, src := range sources {
		if src == nil {
			continue
		}
		svgs := splitRenderedSVGs(src.GetRenderedSVG())
		for _, svgContent := range svgs {
			alt := strings.TrimSpace(src.GetSourceCounterpartLabel())
			if alt == "" {
				alt = strings.TrimSpace(src.GetName())
			}
			writeSVGMarkdown(md, mdStage, nextImgKey("src_svg"), alt, svgContent, "")
		}
	}
}

func writeSVGMarkdown(
	md *strings.Builder,
	mdStage *markdown.Stage,
	key string,
	alt string,
	svgPayload string,
	widthQuery string,
) {
	normalizedSVG := ensureSVGXmlns(svgPayload)
	safeAlt := sanitizeMarkdownAlt(alt)

	if mdStage != nil {
		(&markdown.SvgImage{
			Name:    key,
			Content: normalizedSVG,
		}).Stage(mdStage)
		if widthQuery != "" {
			md.WriteString(fmt.Sprintf("![%s](svg:%s?width=%s)\n\n", safeAlt, key, widthQuery))
		} else {
			md.WriteString(fmt.Sprintf("![%s](svg:%s)\n\n", safeAlt, key))
		}
		return
	}

	encoded := base64.StdEncoding.EncodeToString([]byte(normalizedSVG))
	md.WriteString(fmt.Sprintf("![%s](data:image/svg+xml;base64,%s)\n\n", safeAlt, encoded))
}

func writeRasterMarkdown(
	md *strings.Builder,
	mdStage *markdown.Stage,
	key string,
	alt string,
	base64Payload string,
	format ImageFormat,
) {
	safeAlt := sanitizeMarkdownAlt(alt)

	if mdStage != nil {
		if format == IMAGE_JPG {
			(&markdown.JpgImage{
				Name:          key,
				Base64Content: base64Payload,
			}).Stage(mdStage)
			md.WriteString(fmt.Sprintf("![%s](jpg:%s)\n\n", safeAlt, key))
		} else {
			(&markdown.PngImage{
				Name:          key,
				Base64Content: base64Payload,
			}).Stage(mdStage)
			md.WriteString(fmt.Sprintf("![%s](png:%s)\n\n", safeAlt, key))
		}
		return
	}

	mime := "image/png"
	if format == IMAGE_JPG {
		mime = "image/jpeg"
	}
	md.WriteString(fmt.Sprintf("![%s](data:%s;base64,%s)\n\n", safeAlt, mime, base64Payload))
}

func ensureSVGXmlns(svgPayload string) string {
	trimmed := escapeBareXMLAmpersands(strings.TrimSpace(svgPayload))
	idx := strings.Index(trimmed, "<svg")
	if idx == -1 {
		return trimmed
	}
	endTag := strings.Index(trimmed[idx:], ">")
	if endTag == -1 {
		return trimmed
	}
	openTag := trimmed[idx : idx+endTag]
	if strings.Contains(openTag, "xmlns=") {
		return trimmed
	}
	return trimmed[:idx+4] + ` xmlns="http://www.w3.org/2000/svg"` + trimmed[idx+4:]
}

// escapeBareXMLAmpersands escapes any '&' that is not the start of a valid XML 1.0
// predefined entity (&amp;, &lt;, &gt;, &quot;, &apos;) or numeric character reference
// (&#123;, &#x1F;), preventing strict XML parser failures in SVG <img> data URIs.
func escapeBareXMLAmpersands(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var sb strings.Builder
	sb.Grow(len(s) + 16)
	for i := 0; i < len(s); i++ {
		if s[i] != '&' {
			sb.WriteByte(s[i])
			continue
		}
		if isValidXMLEntityAt(s[i:]) {
			sb.WriteByte('&')
		} else {
			sb.WriteString("&amp;")
		}
	}
	return sb.String()
}

func isValidXMLEntityAt(rest string) bool {
	for _, named := range []string{"&amp;", "&lt;", "&gt;", "&quot;", "&apos;"} {
		if strings.HasPrefix(rest, named) {
			return true
		}
	}
	if strings.HasPrefix(rest, "&#x") || strings.HasPrefix(rest, "&#X") {
		semi := strings.IndexByte(rest, ';')
		if semi <= 3 {
			return false
		}
		for k := 3; k < semi; k++ {
			c := rest[k]
			isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
			if !isHex {
				return false
			}
		}
		return true
	}
	if strings.HasPrefix(rest, "&#") {
		semi := strings.IndexByte(rest, ';')
		if semi <= 2 {
			return false
		}
		for k := 2; k < semi; k++ {
			c := rest[k]
			if c < '0' || c > '9' {
				return false
			}
		}
		return true
	}
	return false
}

func cleanBase64Payload(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if commaIdx := strings.Index(trimmed, ","); strings.HasPrefix(trimmed, "data:") && commaIdx != -1 {
		return strings.TrimSpace(trimmed[commaIdx+1:])
	}
	return trimmed
}

func sanitizeMarkdownAlt(alt string) string {
	cleaned := strings.NewReplacer("[", "(", "]", ")", "\r", " ", "\n", " ").Replace(strings.TrimSpace(alt))
	if cleaned == "" {
		return "Figure"
	}
	return cleaned
}
