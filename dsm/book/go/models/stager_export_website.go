package models

import (
	"fmt"
	"log"
	"strings"
	"time"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	ssg "github.com/fullstack-lang/gong/lib/ssg/go/models"
)

func (stager *Stager) exportWebsite() {
	stager.ExportWebsite()
}

// BuildSSGContent constructs the ssg.Content model for the primary Book (or all Books)
// in the stage, weaving both authored Chapters/Paragraphs/Images and any upstream
// Multi-DSM IF_to_source Markdown and SVG payloads.
func (stager *Stager) BuildSSGContent() *ssg.Content {
	books := stager.stage.GetInstancesByOrder[*Book]()

	title := "Book Publication"
	intro := ""
	versionInfo := ""
	logoSVG := ""

	if len(books) == 1 {
		b := books[0]
		if b.Name != "" {
			title = b.Name
		}
		var introBuilder strings.Builder
		if b.Subtitle != "" {
			introBuilder.WriteString("### " + b.Subtitle + "\n\n")
		}
		if b.Authors != "" {
			introBuilder.WriteString("*Authors:* " + b.Authors + "\n\n")
		}
		if strings.TrimSpace(b.Introduction) != "" {
			introBuilder.WriteString(b.Introduction + "\n\n")
		}
		appendSourceMarkdown(&introBuilder, b.IF_to_sources)
		intro = introBuilder.String()
		versionInfo = b.VersionInfo
		logoSVG = b.LogoSVG
	} else if len(books) > 1 {
		if root := stager.getRootLibrary(); root != nil && root.Name != "" {
			title = root.Name
		}
		var introBuilder strings.Builder
		introBuilder.WriteString("## Books Included\n\n")
		for _, b := range books {
			introBuilder.WriteString("- **" + b.Name + "**")
			if b.Subtitle != "" {
				introBuilder.WriteString(" — " + b.Subtitle)
			}
			introBuilder.WriteString("\n")
		}
		intro = introBuilder.String()
	}

	content := &ssg.Content{
		Name:           title,
		ContentPath:    "/tmp/book_ssg_content",
		OutputPath:     "./generated_book_site",
		MardownContent: intro,
		VersionInfo:    versionInfo,
		LogoSVGFile:    logoSVG,
	}

	if len(books) == 1 {
		for _, ch := range books[0].Chapters {
			content.Chapters = append(content.Chapters, buildSSGChapter(ch))
		}
	} else {
		for _, b := range books {
			bookChap := &ssg.Chapter{
				Name:           b.Name,
				MardownContent: "## " + b.Name + "\n\n" + b.Introduction,
			}
			for _, ch := range b.Chapters {
				bookChap.SubChapters = append(bookChap.SubChapters, buildSSGChapter(ch))
			}
			content.Chapters = append(content.Chapters, bookChap)
		}
	}

	return content
}

// ExportWebsite generates the static HTML website ZIP archive via lib/ssg and
// stages a FileToDownload on loadStage (and externalLoadStage when embedded).
func (stager *Stager) ExportWebsite() (string, error) {
	stager.ssgStage.Reset()

	content := stager.BuildSSGContent()
	stager.ssgStage.StageBranch(content)
	stager.ssgStage.Commit()

	zipBase64, err := stager.ssgStage.Generation(true)
	if err != nil {
		log.Println("Book ExportWebsite error:", err)
		return "", err
	}

	downloadName := "book-website.zip"
	books := stager.stage.GetInstancesByOrder[*Book]()
	if len(books) > 0 && books[0].Name != "" {
		slug := strings.ToLower(strings.TrimSpace(books[0].Name))
		slug = strings.NewReplacer(" ", "-", "/", "-", ":", "-", "\\", "-").Replace(slug)
		downloadName = slug + "-site.zip"
	}

	stageDownload := func(ls *load.Stage) {
		if ls == nil {
			return
		}
		ls.Reset()
		dl := (&load.FileToDownload{
			Name:                 downloadName,
			Base64EncodedContent: zipBase64,
		}).Stage(ls)
		_ = dl
		ls.Commit()
	}

	stageDownload(stager.loadStage)
	if stager.externalLoadStage != nil && stager.externalLoadStage != stager.loadStage {
		stageDownload(stager.externalLoadStage)
	}

	if stager.probeForm != nil {
		stager.probeForm.AddNotification(time.Now(), "Exported static website archive: "+downloadName)
	}

	return zipBase64, nil
}

func buildSSGChapter(ch *Chapter) *ssg.Chapter {
	heading := ch.Name
	if ch.GetComputedPrefix() != "" {
		heading = ch.GetComputedPrefix() + " " + ch.Name
	}

	var md strings.Builder
	md.WriteString("## " + heading + "\n\n")
	if strings.TrimSpace(ch.Summary) != "" {
		md.WriteString(ch.Summary + "\n\n")
	}
	appendSourceMarkdown(&md, ch.IF_to_sources)

	ssgCh := &ssg.Chapter{
		Name:           heading,
		MardownContent: md.String(),
	}

	appendSourceSVGSections(&ssgCh.Sections, ch.IF_to_sources)
	for _, img := range ch.Images {
		if sec := buildSSGImageSection(img); sec != nil {
			ssgCh.Sections = append(ssgCh.Sections, sec)
		}
	}

	if len(ch.Paragraphs) > 0 {
		for _, p := range ch.Paragraphs {
			page := buildSSGParagraphPage(p)
			ssgCh.Pages = append(ssgCh.Pages, page)
		}
	}

	for _, sub := range ch.SubChapters {
		ssgCh.SubChapters = append(ssgCh.SubChapters, buildSSGChapter(sub))
	}

	return ssgCh
}

func buildSSGParagraphPage(p *Paragraph) *ssg.Page {
	var md strings.Builder
	if p.IsShowNameInMarkdown {
		if pName := strings.TrimSpace(p.Name); pName != "" {
			md.WriteString("### " + pName + "\n\n")
		}
	}

	body := strings.TrimSpace(p.MarkdownText)
	if body != "" {
		switch p.Style {
		case PARA_CALLOUT_NOTE:
			md.WriteString("> **Note:** " + strings.ReplaceAll(body, "\n", "\n> ") + "\n\n")
		case PARA_CALLOUT_IMPORTANT:
			md.WriteString("> **Important:** " + strings.ReplaceAll(body, "\n", "\n> ") + "\n\n")
		default:
			md.WriteString(body + "\n\n")
		}
	}

	appendSourceMarkdown(&md, p.IF_to_sources)

	page := &ssg.Page{
		Name:           p.Name,
		MardownContent: md.String(),
	}

	appendSourceSVGSections(&page.Sections, p.IF_to_sources)
	for _, img := range p.Images {
		if sec := buildSSGImageSection(img); sec != nil {
			page.Sections = append(page.Sections, sec)
		}
	}

	return page
}

func buildSSGImageSection(img *Image) *ssg.Section {
	if img == nil {
		return nil
	}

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

	var captionMD strings.Builder
	if strings.TrimSpace(img.Caption) != "" {
		captionMD.WriteString(fmt.Sprintf("*%s*\n\n", strings.TrimSpace(img.Caption)))
	}
	appendSourceMarkdown(&captionMD, img.IF_to_sources)

	sec := &ssg.Section{
		Name:           img.Name,
		MardownContent: captionMD.String(),
	}

	switch img.Format {
	case IMAGE_PNG:
		if strings.TrimSpace(img.Base64Content) != "" {
			sec.IsImage = true
			sec.PngImage = &ssg.PngImage{
				Name:          img.Name + ".png",
				Base64Content: strings.TrimSpace(img.Base64Content),
			}
		}
	case IMAGE_JPG:
		if strings.TrimSpace(img.Base64Content) != "" {
			sec.IsImage = true
			sec.JpgImage = &ssg.JpgImage{
				Name:          img.Name + ".jpg",
				Base64Content: strings.TrimSpace(img.Base64Content),
			}
		}
	default:
		if svgPayload != "" {
			sec.IsImage = true
			sec.SvgImage = &ssg.SvgImage{
				Name:    img.Name + ".svg",
				Content: ensureSVGXmlns(svgPayload),
			}
		}
	}

	return sec
}

func appendSourceMarkdown(md *strings.Builder, sources []IF_to_source) {
	for _, src := range sources {
		if src == nil {
			continue
		}
		if rendered := strings.TrimSpace(src.GetRenderedMarkdown()); rendered != "" {
			md.WriteString(rendered + "\n\n")
		}
	}
}

func appendSourceSVGSections(sections *[]*ssg.Section, sources []IF_to_source) {
	for _, src := range sources {
		if src == nil {
			continue
		}
		svgs := splitRenderedSVGs(src.GetRenderedSVG())
		for idx, svgContent := range svgs {
			secName := src.GetName()
			if len(svgs) > 1 {
				secName = fmt.Sprintf("%s (%d)", secName, idx+1)
			}
			*sections = append(*sections, &ssg.Section{
				Name:    secName,
				IsImage: true,
				SvgImage: &ssg.SvgImage{
					Name:    secName + ".svg",
					Content: ensureSVGXmlns(svgContent),
				},
			})
		}
	}
}
