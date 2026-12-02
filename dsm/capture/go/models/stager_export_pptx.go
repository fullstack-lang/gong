package models

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"log"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

const (
	// Standard 16:9 widescreen slide in EMUs (13.333 in x 7.5 in)
	// 1 inch = 914400 EMUs; 1 pt = 12700 EMUs; 1 px (96 DPI) = 9525 EMUs
	pptxSlideWidthEmu  = 12192000
	pptxSlideHeightEmu = 6858000

	pptxMarginXEmu     = 457200 // 0.50 in
	pptxTitleTopEmu    = 205740 // 0.225 in
	pptxTitleHeightEmu = 525780 // 0.575 in
	pptxTitleGapEmu    = 137160 // 0.15 in
	pptxBottomMargin   = 365760 // 0.40 in

	pptxDefaultEmuPerPx = 9525.0
)

type diagramSlideEntry struct {
	diagram *Diagram
	library *Library
	title   string
}

type pptxMediaFile struct {
	fileName string
	rID      string
	data     []byte
}

type pptxRenderedSlide struct {
	slideXML string
	relsXML  string
	media    []pptxMediaFile
}

type savedDiagramSvgMaps struct {
	mapDeliverableRect        map[*Deliverable]*svg.Rect
	mapTaskRect               map[*Concern]*svg.Rect
	mapNoteRect               map[*Note]*svg.Rect
	mapStakeholderRect        map[*Stakeholder]*svg.Rect
	mapRequirementRect        map[*Requirement]*svg.Rect
	mapViewRect               map[*View]*svg.Rect
	mapConceptRect            map[*Concept]*svg.Rect
	mapLibraryRect            map[*Library]*svg.Rect
	mapSvgRectDeliverable     map[*svg.Rect]*DeliverableShape
	mapSvgRectConcern         map[*svg.Rect]*ConcernShape
	mapSvgRectNote            map[*svg.Rect]*NoteShape
	mapSvgRectStakeholder     map[*svg.Rect]*StakeholderShape
	mapSvgRectRequirement     map[*svg.Rect]*RequirementShape
	mapSvgRectView            map[*svg.Rect]*ViewShape
	mapSvgRectConcept         map[*svg.Rect]*ConceptShape
	mapSvgRectLibrary         map[*svg.Rect]*LibraryShape
}

func saveDiagramSvgMaps(d *Diagram) savedDiagramSvgMaps {
	if d == nil {
		return savedDiagramSvgMaps{}
	}
	return savedDiagramSvgMaps{
		mapDeliverableRect:    d.map_Deliverable_Rect,
		mapTaskRect:           d.map_Task_Rect,
		mapNoteRect:           d.map_Note_Rect,
		mapStakeholderRect:    d.map_Stakeholder_Rect,
		mapRequirementRect:    d.map_Requirement_Rect,
		mapViewRect:           d.map_View_Rect,
		mapConceptRect:        d.map_Concept_Rect,
		mapLibraryRect:        d.map_Library_Rect,
		mapSvgRectDeliverable: d.map_SvgRect_DeliverableShape,
		mapSvgRectConcern:     d.map_SvgRect_ConcernShape,
		mapSvgRectNote:        d.map_SvgRect_NoteShape,
		mapSvgRectStakeholder: d.map_SvgRect_StakeholderShape,
		mapSvgRectRequirement: d.map_SvgRect_RequirementShape,
		mapSvgRectView:        d.map_SvgRect_ViewShape,
		mapSvgRectConcept:     d.map_SvgRect_ConceptShape,
		mapSvgRectLibrary:     d.map_SvgRect_LibraryShape,
	}
}

func restoreDiagramSvgMaps(d *Diagram, m savedDiagramSvgMaps) {
	if d == nil {
		return
	}
	d.map_Deliverable_Rect = m.mapDeliverableRect
	d.map_Task_Rect = m.mapTaskRect
	d.map_Note_Rect = m.mapNoteRect
	d.map_Stakeholder_Rect = m.mapStakeholderRect
	d.map_Requirement_Rect = m.mapRequirementRect
	d.map_View_Rect = m.mapViewRect
	d.map_Concept_Rect = m.mapConceptRect
	d.map_Library_Rect = m.mapLibraryRect
	d.map_SvgRect_DeliverableShape = m.mapSvgRectDeliverable
	d.map_SvgRect_ConcernShape = m.mapSvgRectConcern
	d.map_SvgRect_NoteShape = m.mapSvgRectNote
	d.map_SvgRect_StakeholderShape = m.mapSvgRectStakeholder
	d.map_SvgRect_RequirementShape = m.mapSvgRectRequirement
	d.map_SvgRect_ViewShape = m.mapSvgRectView
	d.map_SvgRect_ConceptShape = m.mapSvgRectConcept
	d.map_SvgRect_LibraryShape = m.mapSvgRectLibrary
}

// ExportPPTX generates a multi-slide PowerPoint (.pptx) presentation containing all
// diagrams in the given library and its sub-libraries, and triggers a browser download.
func (stager *Stager) ExportPPTX(library *Library) {
	if library == nil {
		library = stager.GetRootLibrary()
	}

	pptxBytes, slideCount, err := stager.GeneratePPTX(library)
	if err != nil {
		log.Println("ExportPPTX error:", err)
		if stager.probeForm != nil {
			stager.probeForm.AddNotification(time.Now(), "PowerPoint export failed: "+err.Error())
		}
		return
	}

	cleanName := strings.TrimSpace(library.Name)
	if cleanName == "" {
		cleanName = "capture"
	}
	safeRe := regexp.MustCompile(`[^a-zA-Z0-9_\-. ]+`)
	cleanName = strings.TrimSpace(safeRe.ReplaceAllString(cleanName, "_"))
	if cleanName == "" {
		cleanName = "capture"
	}

	fileName := time.Now().Format("20060102 1504 ") + cleanName + ".pptx"

	if stager.loadStage != nil {
		stager.loadStage.Reset()
		fileToDownload := &load.FileToDownload{
			Name:                 fileName,
			Base64EncodedContent: base64.StdEncoding.EncodeToString(pptxBytes),
		}
		stager.loadStage.StageBranch(fileToDownload)
		stageLoadInputs(stager)
		stager.loadStage.Commit()
	}

	if stager.probeForm != nil {
		stager.probeForm.AddNotification(
			time.Now(),
			fmt.Sprintf("Exported %s (%d slides)", fileName, slideCount),
		)
	}
}

// GeneratePPTX builds the binary .pptx archive for all diagrams reachable from library
// (including sub-libraries recursively in tree order).
func (stager *Stager) GeneratePPTX(library *Library) ([]byte, int, error) {
	if library == nil {
		library = stager.GetRootLibrary()
	}

	entries := collectLibraryDiagramSlides(library)

	// Preserve active diagram & SVG pointers so exporting has no side effects on live UI state
	prevSvgObject := stager.svgObject
	prevDiagram := stager.diagram
	prevMaps := saveDiagramSvgMaps(prevDiagram)
	defer func() {
		stager.svgObject = prevSvgObject
		stager.diagram = prevDiagram
		restoreDiagramSvgMaps(prevDiagram, prevMaps)
	}()

	var slides []pptxRenderedSlide
	if len(entries) == 0 {
		fallbackTitle := "Capture Diagrams"
		if library != nil && strings.TrimSpace(library.Name) != "" {
			fallbackTitle = strings.TrimSpace(library.Name)
		}
		emptySvg := &svg.SVG{Name: fallbackTitle}
		slides = append(slides, renderDiagramToPptxSlide(1, fallbackTitle, emptySvg))
	} else {
		for idx, entry := range entries {
			svgObj := stager.generateSvgObject(entry.diagram)
			slides = append(slides, renderDiagramToPptxSlide(idx+1, entry.title, svgObj))
		}
	}

	pptxBytes, err := buildMultiSlidePptxArchive(slides)
	if err != nil {
		return nil, 0, err
	}
	return pptxBytes, len(slides), nil
}

func collectLibraryDiagramSlides(root *Library) []diagramSlideEntry {
	var result []diagramSlideEntry
	visitedLibs := make(map[*Library]bool)
	visitedDiags := make(map[*Diagram]bool)

	var walk func(lib *Library)
	walk = func(lib *Library) {
		if lib == nil || visitedLibs[lib] {
			return
		}
		visitedLibs[lib] = true

		defaultCount := 0
		for _, d := range lib.Diagrams {
			if d != nil && (strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.Name) == "Default Diagram") {
				defaultCount++
			}
		}

		defaultIndex := 0
		for _, d := range lib.Diagrams {
			if d == nil || visitedDiags[d] {
				continue
			}
			visitedDiags[d] = true
			isDefault := strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.Name) == "Default Diagram"
			if isDefault {
				defaultIndex++
			}
			title := formatDiagramSlideTitle(lib, d, defaultIndex, defaultCount, len(result)+1)
			result = append(result, diagramSlideEntry{
				diagram: d,
				library: lib,
				title:   title,
			})
		}

		for _, sub := range lib.SubLibraries {
			walk(sub)
		}
	}

	walk(root)
	return result
}

func formatDiagramSlideTitle(lib *Library, diag *Diagram, defaultIdx, defaultCount, slideNum int) string {
	libName := ""
	if lib != nil {
		libName = strings.TrimSpace(lib.Name)
	}
	diagName := ""
	if diag != nil {
		diagName = strings.TrimSpace(diag.Name)
	}

	isDefaultDiag := diagName == "" || diagName == "Default Diagram"
	if isDefaultDiag {
		if libName != "" {
			if defaultCount > 1 {
				return fmt.Sprintf("%s (%d)", libName, defaultIdx)
			}
			return libName
		}
		if diagName != "" {
			if defaultCount > 1 {
				return fmt.Sprintf("%s (%d)", diagName, defaultIdx)
			}
			return diagName
		}
		return fmt.Sprintf("Diagram %d", slideNum)
	}

	if libName == "" || (lib != nil && lib.IsRootLibrary) {
		return diagName
	}
	if strings.EqualFold(libName, diagName) || strings.Contains(strings.ToLower(diagName), strings.ToLower(libName)) {
		return diagName
	}
	return libName + " — " + diagName
}

type slideBuilder struct {
	slideIndex     int
	vbX            float64
	vbY            float64
	scaleEmu       float64
	offsetX        float64
	offsetY        float64
	pxToPt         float64
	shapeIDCounter int
	shapesXML      []string
	mediaFiles     []pptxMediaFile
}

func (b *slideBuilder) toEmuX(x float64) int64 {
	return int64(math.Round(b.offsetX + (x-b.vbX)*b.scaleEmu))
}

func (b *slideBuilder) toEmuY(y float64) int64 {
	return int64(math.Round(b.offsetY + (y-b.vbY)*b.scaleEmu))
}

func (b *slideBuilder) toEmuLen(length float64) int64 {
	return int64(math.Round(length * b.scaleEmu))
}

func (b *slideBuilder) nextShapeID() int {
	id := b.shapeIDCounter
	b.shapeIDCounter++
	return id
}

func renderDiagramToPptxSlide(slideIndex int, title string, svgObj *svg.SVG) pptxRenderedSlide {
	b := &slideBuilder{
		slideIndex:     slideIndex,
		shapeIDCounter: 2, // 1 is reserved for spTree's nvGrpSpPr
	}

	// Emit slide title text box at the top
	if strings.TrimSpace(title) != "" {
		b.emitSlideTitle(title)
	}

	// Compute diagram bounding box across all visible SVG elements
	minX, minY, maxX, maxY, hasBounds := computeSvgBounds(svgObj)
	if !hasBounds {
		minX, minY, maxX, maxY = 0, 0, 800, 450
	} else {
		const padPx = 10.0
		minX -= padPx
		minY -= padPx
		maxX += padPx
		maxY += padPx
	}

	vbW := math.Max(maxX-minX, 100)
	vbH := math.Max(maxY-minY, 100)

	availLeft := float64(pptxMarginXEmu)
	availTop := float64(pptxTitleTopEmu + pptxTitleHeightEmu + pptxTitleGapEmu)
	if strings.TrimSpace(title) == "" {
		availTop = float64(pptxMarginXEmu)
	}
	availW := float64(pptxSlideWidthEmu - 2*pptxMarginXEmu)
	availH := float64(pptxSlideHeightEmu) - availTop - float64(pptxBottomMargin)

	scaleEmu := pptxDefaultEmuPerPx
	if vbW*scaleEmu > availW || vbH*scaleEmu > availH {
		scaleEmu = math.Min(availW/math.Max(vbW, 1), availH/math.Max(vbH, 1))
	}

	renderedW := vbW * scaleEmu
	renderedH := vbH * scaleEmu

	b.vbX = minX
	b.vbY = minY
	b.scaleEmu = scaleEmu
	b.offsetX = availLeft + (availW-renderedW)/2.0
	b.offsetY = availTop + (availH-renderedH)/2.0
	b.pxToPt = scaleEmu / 12700.0

	if svgObj != nil {
		for _, layer := range svgObj.Layers {
			if layer == nil {
				continue
			}
			b.emitLayer(layer)
		}
	}

	var imgRels strings.Builder
	for _, m := range b.mediaFiles {
		imgRels.WriteString(fmt.Sprintf(
			"  <Relationship Id=\"%s\" Type=\"http://schemas.openxmlformats.org/officeDocument/2006/relationships/image\" Target=\"../media/%s\"/>\n",
			m.rID, m.fileName,
		))
	}

	slideXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sld xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main">
  <p:cSld>
    <p:spTree>
      <p:nvGrpSpPr>
        <p:cNvPr id="1" name=""/>
        <p:cNvGrpSpPr/>
        <p:nvPr/>
      </p:nvGrpSpPr>
      <p:grpSpPr>
        <a:xfrm>
          <a:off x="0" y="0"/>
          <a:ext cx="0" cy="0"/>
          <a:chOff x="0" y="0"/>
          <a:chExt cx="0" cy="0"/>
        </a:xfrm>
      </p:grpSpPr>
%s
    </p:spTree>
  </p:cSld>
  <p:clrMapOvr>
    <a:masterClrMapping/>
  </p:clrMapOvr>
</p:sld>`, strings.Join(b.shapesXML, "\n"))

	relsXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideLayout" Target="../slideLayouts/slideLayout1.xml"/>
%s</Relationships>`, imgRels.String())

	return pptxRenderedSlide{
		slideXML: slideXML,
		relsXML:  relsXML,
		media:    b.mediaFiles,
	}
}

func (b *slideBuilder) emitSlideTitle(title string) {
	id := b.nextShapeID()
	titleW := int64(pptxSlideWidthEmu - 2*pptxMarginXEmu)
	cleanTitle := pptxEscapeXML(stripEmojiRunes(title))

	b.shapesXML = append(b.shapesXML, fmt.Sprintf(`      <p:sp>
        <p:nvSpPr>
          <p:cNvPr id="%d" name="Slide Title %d"/>
          <p:cNvSpPr txBox="1"/>
          <p:nvPr/>
        </p:nvSpPr>
        <p:spPr>
          <a:xfrm>
            <a:off x="%d" y="%d"/>
            <a:ext cx="%d" cy="%d"/>
          </a:xfrm>
          <a:prstGeom prst="rect"><a:avLst/></a:prstGeom>
          <a:noFill/>
          <a:ln><a:noFill/></a:ln>
        </p:spPr>
        <p:txBody>
          <a:bodyPr wrap="square" lIns="0" tIns="0" rIns="0" bIns="0" anchor="ctr"/>
          <a:lstStyle/>
          <a:p>
            <a:pPr algn="l"/>
            <a:r>
              <a:rPr lang="en-US" sz="2000" b="1" dirty="0">
                <a:solidFill><a:srgbClr val="1F2937"/></a:solidFill>
                <a:latin typeface="Arial"/>
                <a:cs typeface="Arial"/>
              </a:rPr>
              <a:t>%s</a:t>
            </a:r>
          </a:p>
        </p:txBody>
      </p:sp>`, id, id, pptxMarginXEmu, pptxTitleTopEmu, titleW, pptxTitleHeightEmu, cleanTitle))
}

func (b *slideBuilder) emitLayer(layer *svg.Layer) {
	for _, circle := range layer.Circles {
		if circle != nil {
			b.emitOval(circle.CX-circle.Radius, circle.CY-circle.Radius, circle.Radius*2, circle.Radius*2, circle.Presentation)
		}
	}
	for _, ell := range layer.Ellipses {
		if ell != nil {
			b.emitOval(ell.CX-ell.RX, ell.CY-ell.RY, ell.RX*2, ell.RY*2, ell.Presentation)
		}
	}
	for _, line := range layer.Lines {
		if line != nil {
			b.emitLine(line.X1, line.Y1, line.X2, line.Y2, line.Presentation, false)
		}
	}
	for _, txt := range layer.Texts {
		if txt != nil && strings.TrimSpace(txt.Content) != "" {
			b.emitStandaloneText(
				txt.Content, txt.X, txt.Y,
				txt.FontSize, txt.FontWeight, txt.FontStyle, txt.FontFamily,
				"start", "", txt.Presentation,
			)
		}
	}
	for _, p := range layer.Paths {
		if p != nil && strings.TrimSpace(p.Definition) != "" {
			t := parseSvgTransform(p.Transform, svgTransform{sx: 1, sy: 1})
			b.emitSvgPath(p.Definition, t, p.Presentation, false)
		}
	}
	for _, poly := range layer.Polygones {
		if poly != nil {
			t := parseSvgTransform(poly.Transform, svgTransform{sx: 1, sy: 1})
			b.emitPoly(poly.Points, t, poly.Presentation, true)
		}
	}
	for _, poly := range layer.Polylines {
		if poly != nil {
			t := parseSvgTransform(poly.Transform, svgTransform{sx: 1, sy: 1})
			b.emitPoly(poly.Points, t, poly.Presentation, false)
		}
	}
	for _, rect := range layer.Rects {
		if rect != nil && len(rect.DisplayConditions) == 0 {
			b.emitRect(rect)
		}
	}
	for _, link := range layer.Links {
		if link != nil && link.Start != nil && link.End != nil {
			b.emitLink(link)
		}
	}
	for _, rll := range layer.RectLinkLinks {
		if rll != nil && rll.Start != nil && rll.End != nil {
			sx := rll.Start.X + rll.Start.Width/2
			sy := rll.Start.Y + rll.Start.Height/2
			segs := computeLinkSegments(rll.End)
			if len(segs) > 0 {
				mid := segs[len(segs)/2]
				ex := (mid.start.x + mid.end.x) / 2
				ey := (mid.start.y + mid.end.y) / 2
				b.emitLine(sx, sy, ex, ey, rll.Presentation, false)
			}
		}
	}
}

func (b *slideBuilder) emitRect(rect *svg.Rect) {
	if rect.Width <= 0 || rect.Height <= 0 {
		return
	}

	t := parseSvgTransform(rect.Transform, svgTransform{sx: 1, sy: 1})
	x := rect.X*t.sx + t.tx
	y := rect.Y*t.sy + t.ty
	w := rect.Width * math.Abs(t.sx)
	h := rect.Height * math.Abs(t.sy)

	var embeddedText *svg.RectAnchoredText
	var externalTexts []*svg.RectAnchoredText
	for _, rat := range rect.RectAnchoredTexts {
		if rat == nil {
			continue
		}
		ax, ay := rectAnchorCoords(rect, rat.RectAnchorType, rat.X_Offset, rat.Y_Offset)
		tol := 2.0
		if embeddedText == nil &&
			ax >= rect.X-tol && ax <= rect.X+rect.Width+tol &&
			ay >= rect.Y-tol && ay <= rect.Y+rect.Height+tol {
			embeddedText = rat
		} else {
			externalTexts = append(externalTexts, rat)
		}
	}

	isFillInvis := isFillInvisible(rect.Presentation)
	isStrokeInvis := isStrokeInvisible(rect.Presentation)
	if !isFillInvis || !isStrokeInvis || embeddedText != nil {
		emuX := b.toEmuX(x)
		emuY := b.toEmuY(y)
		emuW := maxInt64(b.toEmuLen(w), 1)
		emuH := maxInt64(b.toEmuLen(h), 1)

		rx := rect.RX * math.Abs(t.sx)
		prst := "rect"
		avLst := "<a:avLst/>"
		if rx > 0 {
			prst = "roundRect"
			minDim := math.Min(w, h)
			ratio := 0.0
			if minDim > 0 {
				ratio = math.Min(math.Max(rx/minDim, 0), 0.5)
			}
			adj := int64(math.Round(ratio * 100000))
			avLst = fmt.Sprintf(`<a:avLst><a:gd name="adj" fmla="val %d"/></a:avLst>`, adj)
		}

		rotAttr := ""
		if t.rotDeg != 0 {
			rotAttr = fmt.Sprintf(` rot="%d"`, int64(math.Round(t.rotDeg*60000)))
		}

		fillXML := "<a:noFill/>"
		if !isFillInvis {
			fillXML = buildPresentationFillXML(rect.Presentation)
		}
		lnXML := buildPresentationLineXML(rect.Presentation, b.scaleEmu, false)
		txBodyXML := ""
		if embeddedText != nil {
			txBodyXML = b.buildEmbeddedTxBodyXML(rect, embeddedText, t.sy)
		}

		id := b.nextShapeID()
		shapeName := pptxEscapeXML(stripEmojiRunes(rect.Name))
		if shapeName == "" {
			shapeName = fmt.Sprintf("Rect %d", id)
		}

		b.shapesXML = append(b.shapesXML, fmt.Sprintf(`      <p:sp>
        <p:nvSpPr>
          <p:cNvPr id="%d" name="%s"/>
          <p:cNvSpPr/>
          <p:nvPr/>
        </p:nvSpPr>
        <p:spPr>
          <a:xfrm%s>
            <a:off x="%d" y="%d"/>
            <a:ext cx="%d" cy="%d"/>
          </a:xfrm>
          <a:prstGeom prst="%s">%s</a:prstGeom>
          %s
          %s
        </p:spPr>%s
      </p:sp>`, id, shapeName, rotAttr, emuX, emuY, emuW, emuH, prst, avLst, fillXML, lnXML, txBodyXML))
	}

	// Anchored sub-rects
	for _, rar := range rect.RectAnchoredRects {
		if rar == nil {
			continue
		}
		ax, ay := anchoredRectCoords(rect, rar)
		rw := rar.Width
		if rar.WidthFollowRect {
			rw = rect.Width
		}
		if rw > 0 && rar.Height > 0 {
			subRect := &svg.Rect{
				Name:         rar.Name,
				X:            ax,
				Y:            ay,
				Width:        rw,
				Height:       rar.Height,
				RX:           rar.RX,
				Presentation: rar.Presentation,
			}
			b.emitRect(subRect)
		}
	}

	// Anchored vector icon paths
	for _, rap := range rect.RectAnchoredPaths {
		if rap == nil || strings.TrimSpace(rap.Definition) == "" {
			continue
		}
		ax, ay := rectAnchorCoords(rect, rap.RectAnchorType, rap.X_Offset, rap.Y_Offset)
		scale := 1.0
		if rap.ScalePropotionnally && rap.AppliedScaling != 0 {
			scale = rap.AppliedScaling
		}
		pt := svgTransform{
			tx: ax,
			ty: ay,
			sx: scale,
			sy: scale,
		}
		if rap.Transform != "" {
			pt = parseSvgTransform(rap.Transform, pt)
		}
		b.emitSvgPath(rap.Definition, pt, rap.Presentation, false)
	}

	// Anchored PNG images
	for _, img := range rect.RectAnchoredPngImages {
		if img == nil || img.Width <= 0 || img.Height <= 0 {
			continue
		}
		b.emitPngImage(rect.X+img.X_Offset, rect.Y+img.Y_Offset, img.Width, img.Height, img.Base64Content)
	}

	// External anchored texts (e.g. IDAirbus above top-left corner)
	for _, rat := range externalTexts {
		ax, ay := rectAnchorCoords(rect, rat.RectAnchorType, rat.X_Offset, rat.Y_Offset)
		dominant := string(rat.DominantBaseline)
		if dominant == "" && (rat.RectAnchorType == svg.RECT_CENTER_MIDDLE || rat.RectAnchorType == svg.RECT_LEFT_MIDDLE) {
			dominant = "central"
		}
		b.emitStandaloneText(
			rat.Content, ax, ay,
			rat.FontSize, rat.FontWeight, rat.FontStyle, rat.FontFamily,
			string(rat.TextAnchorType), dominant, rat.Presentation,
		)
	}
}

func (b *slideBuilder) buildEmbeddedTxBodyXML(rect *svg.Rect, textEl *svg.RectAnchoredText, sy float64) string {
	cleanContent := stripEmojiRunes(textEl.Content)
	if strings.TrimSpace(cleanContent) == "" {
		return ""
	}
	lines := strings.Split(cleanContent, "\n")

	algn := "l"
	switch strings.ToLower(strings.TrimSpace(string(textEl.TextAnchorType))) {
	case "middle", "center":
		algn = "ctr"
	case "end":
		algn = "r"
	}

	anchor := "ctr"
	anchorTypeStr := string(textEl.RectAnchorType)
	domBase := strings.ToLower(strings.TrimSpace(string(textEl.DominantBaseline)))
	if strings.Contains(anchorTypeStr, "TOP") {
		anchor = "t"
	} else if strings.Contains(anchorTypeStr, "BOTTOM") {
		anchor = "b"
	} else if strings.Contains(anchorTypeStr, "MIDDLE") || strings.Contains(anchorTypeStr, "CENTER") || domBase == "central" || domBase == "middle" {
		anchor = "ctr"
	}

	anchorX, anchorY := rectAnchorCoords(rect, textEl.RectAnchorType, textEl.X_Offset, textEl.Y_Offset)
	rawFontSize := parseFontSizePx(textEl.FontSize, 16)

	lIns := b.toEmuLen(4)
	rIns := b.toEmuLen(4)
	tIns := b.toEmuLen(2)
	bIns := b.toEmuLen(2)

	switch algn {
	case "l":
		leftPadPx := math.Max(anchorX-rect.X, 4)
		lIns = b.toEmuLen(leftPadPx)
	case "r":
		rightPadPx := math.Max(rect.X+rect.Width-anchorX, 4)
		rIns = b.toEmuLen(rightPadPx)
	case "ctr":
		shiftFromCenterPx := anchorX - (rect.X + rect.Width/2.0)
		if shiftFromCenterPx > 2 {
			lIns = b.toEmuLen(shiftFromCenterPx * 2)
		} else if shiftFromCenterPx < -2 {
			rIns = b.toEmuLen(-shiftFromCenterPx * 2)
		}
	}

	if anchor == "t" {
		topPadPx := math.Max(anchorY-rect.Y-rawFontSize*0.85, 2)
		tIns = b.toEmuLen(topPadPx)
	}

	paragraphsXML := b.buildParagraphsXML(
		lines, sy, algn,
		textEl.FontSize, textEl.FontWeight, textEl.FontStyle, textEl.FontFamily,
		textEl.Presentation,
	)

	return fmt.Sprintf(`
        <p:txBody>
          <a:bodyPr wrap="square" lIns="%d" tIns="%d" rIns="%d" bIns="%d" anchor="%s"/>
          <a:lstStyle/>
%s
        </p:txBody>`, lIns, tIns, rIns, bIns, anchor, paragraphsXML)
}

func (b *slideBuilder) buildParagraphsXML(
	lines []string,
	sy float64,
	algn string,
	fontSizeStr, fontWeightStr, fontStyleStr, fontFamilyStr string,
	pres svg.Presentation,
) string {
	rawFontSize := parseFontSizePx(fontSizeStr, 16)
	scaledFontSizePx := rawFontSize * math.Abs(sy)
	fontPt := math.Max(scaledFontSizePx*b.pxToPt, 4)
	szHundredths := int(math.Round(fontPt * 100))

	fw := strings.ToLower(strings.TrimSpace(fontWeightStr))
	isBold := fw == "bold"
	if n, err := strconv.Atoi(fw); err == nil && n >= 600 {
		isBold = true
	}
	fs := strings.ToLower(strings.TrimSpace(fontStyleStr))
	isItalic := fs == "italic" || fs == "oblique"

	fontFamily := normalizeFontFamily(fontFamilyStr)

	fillHex, ok := toHex6(pres.Color)
	if !ok {
		fillHex = "000000"
	}
	alphaXML := ""
	if pres.FillOpacity > 0 && pres.FillOpacity < 1 {
		alphaXML = fmt.Sprintf(`<a:alpha val="%d"/>`, int(math.Round(pres.FillOpacity*100000)))
	}

	boldAttr := ""
	if isBold {
		boldAttr = ` b="1"`
	}
	italicAttr := ""
	if isItalic {
		italicAttr = ` i="1"`
	}

	var sb strings.Builder
	for _, lineText := range lines {
		if strings.TrimSpace(lineText) == "" {
			sb.WriteString(fmt.Sprintf(`          <a:p>
            <a:pPr algn="%s"/>
            <a:endParaRPr lang="en-US" sz="%d"%s%s dirty="0"/>
          </a:p>`+"\n", algn, szHundredths, boldAttr, italicAttr))
			continue
		}
		escaped := pptxEscapeXML(lineText)
		escapedFont := pptxEscapeXML(fontFamily)
		sb.WriteString(fmt.Sprintf(`          <a:p>
            <a:pPr algn="%s"/>
            <a:r>
              <a:rPr lang="en-US" sz="%d"%s%s dirty="0">
                <a:solidFill><a:srgbClr val="%s">%s</a:srgbClr></a:solidFill>
                <a:latin typeface="%s"/>
                <a:cs typeface="%s"/>
              </a:rPr>
              <a:t>%s</a:t>
            </a:r>
          </a:p>`+"\n", algn, szHundredths, boldAttr, italicAttr, fillHex, alphaXML, escapedFont, escapedFont, escaped))
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

func (b *slideBuilder) emitStandaloneText(
	content string,
	x, y float64,
	fontSizeStr, fontWeightStr, fontStyleStr, fontFamilyStr string,
	textAnchorStr, dominantBaselineStr string,
	pres svg.Presentation,
) {
	cleanContent := stripEmojiRunes(content)
	if strings.TrimSpace(cleanContent) == "" {
		return
	}
	lines := strings.Split(cleanContent, "\n")

	rawFontSize := parseFontSizePx(fontSizeStr, 14)
	fw := strings.ToLower(strings.TrimSpace(fontWeightStr))
	isBold := fw == "bold"
	if n, err := strconv.Atoi(fw); err == nil && n >= 600 {
		isBold = true
	}

	maxLineWidthPx := 20.0
	for _, l := range lines {
		w := estimateTextWidthPx(l, rawFontSize, isBold)
		if w > maxLineWidthPx {
			maxLineWidthPx = w
		}
	}

	boxWidthPx := maxLineWidthPx + rawFontSize*1.2 + 12.0
	lineHeightPx := rawFontSize * 1.22
	boxHeightPx := math.Max(float64(len(lines))*lineHeightPx+6.0, rawFontSize*1.4)

	boxX := x
	algn := "l"
	switch strings.ToLower(strings.TrimSpace(textAnchorStr)) {
	case "middle", "center":
		boxX = x - boxWidthPx/2.0
		algn = "ctr"
	case "end":
		boxX = x - boxWidthPx
		algn = "r"
	}

	firstBaselineY := y
	dom := strings.ToLower(strings.TrimSpace(dominantBaselineStr))
	if dom == "central" || dom == "middle" {
		firstBaselineY += rawFontSize * 0.32
		if len(lines) > 1 {
			firstBaselineY -= float64(len(lines)-1) * 0.5 * rawFontSize
		}
	}
	boxY := firstBaselineY - rawFontSize*0.85

	emuX := b.toEmuX(boxX)
	emuY := b.toEmuY(boxY)
	emuW := maxInt64(b.toEmuLen(boxWidthPx), 91440)
	emuH := maxInt64(b.toEmuLen(boxHeightPx), 45720)

	if pres.Color == "" {
		pres.Color = "#000000"
		pres.FillOpacity = 1.0
	}
	paragraphsXML := b.buildParagraphsXML(
		lines, 1.0, algn,
		fontSizeStr, fontWeightStr, fontStyleStr, fontFamilyStr,
		pres,
	)

	id := b.nextShapeID()
	b.shapesXML = append(b.shapesXML, fmt.Sprintf(`      <p:sp>
        <p:nvSpPr>
          <p:cNvPr id="%d" name="TextBox %d"/>
          <p:cNvSpPr txBox="1"/>
          <p:nvPr/>
        </p:nvSpPr>
        <p:spPr>
          <a:xfrm>
            <a:off x="%d" y="%d"/>
            <a:ext cx="%d" cy="%d"/>
          </a:xfrm>
          <a:prstGeom prst="rect"><a:avLst/></a:prstGeom>
          <a:noFill/>
          <a:ln><a:noFill/></a:ln>
        </p:spPr>
        <p:txBody>
          <a:bodyPr wrap="none" lIns="0" tIns="0" rIns="0" bIns="0" anchor="t">
            <a:spAutoFit/>
          </a:bodyPr>
          <a:lstStyle/>
%s
        </p:txBody>
      </p:sp>`, id, id, emuX, emuY, emuW, emuH, paragraphsXML))
}

func (b *slideBuilder) emitOval(x, y, w, h float64, pres svg.Presentation) {
	if w <= 0 || h <= 0 {
		return
	}
	emuX := b.toEmuX(x)
	emuY := b.toEmuY(y)
	emuW := maxInt64(b.toEmuLen(w), 1)
	emuH := maxInt64(b.toEmuLen(h), 1)
	fillXML := buildPresentationFillXML(pres)
	lnXML := buildPresentationLineXML(pres, b.scaleEmu, false)
	id := b.nextShapeID()

	b.shapesXML = append(b.shapesXML, fmt.Sprintf(`      <p:sp>
        <p:nvSpPr>
          <p:cNvPr id="%d" name="Ellipse %d"/>
          <p:cNvSpPr/>
          <p:nvPr/>
        </p:nvSpPr>
        <p:spPr>
          <a:xfrm>
            <a:off x="%d" y="%d"/>
            <a:ext cx="%d" cy="%d"/>
          </a:xfrm>
          <a:prstGeom prst="ellipse"><a:avLst/></a:prstGeom>
          %s
          %s
        </p:spPr>
      </p:sp>`, id, id, emuX, emuY, emuW, emuH, fillXML, lnXML))
}

func (b *slideBuilder) emitLine(x1, y1, x2, y2 float64, pres svg.Presentation, forceSolid bool) {
	if isStrokeInvisible(pres) {
		return
	}
	ex1 := b.toEmuX(x1)
	ey1 := b.toEmuY(y1)
	ex2 := b.toEmuX(x2)
	ey2 := b.toEmuY(y2)

	offX := ex1
	if ex2 < offX {
		offX = ex2
	}
	offY := ey1
	if ey2 < offY {
		offY = ey2
	}
	extW := absInt64(ex2 - ex1)
	extH := absInt64(ey2 - ey1)

	flipH := ""
	if ex2 < ex1 {
		flipH = ` flipH="1"`
	}
	flipV := ""
	if ey2 < ey1 {
		flipV = ` flipV="1"`
	}

	lnXML := buildPresentationLineXML(pres, b.scaleEmu, forceSolid)
	id := b.nextShapeID()

	b.shapesXML = append(b.shapesXML, fmt.Sprintf(`      <p:sp>
        <p:nvSpPr>
          <p:cNvPr id="%d" name="Line %d"/>
          <p:cNvSpPr/>
          <p:nvPr/>
        </p:nvSpPr>
        <p:spPr>
          <a:xfrm%s%s>
            <a:off x="%d" y="%d"/>
            <a:ext cx="%d" cy="%d"/>
          </a:xfrm>
          <a:prstGeom prst="line"><a:avLst/></a:prstGeom>
          <a:noFill/>
          %s
        </p:spPr>
      </p:sp>`, id, id, flipH, flipV, offX, offY, extW, extH, lnXML))
}

func (b *slideBuilder) emitPoly(pointsStr string, t svgTransform, pres svg.Presentation, closePoly bool) {
	nums := scanSvgNumbers(pointsStr)
	if len(nums) < 4 {
		return
	}
	type emuPt struct{ x, y int64 }
	var pts []emuPt
	for i := 0; i < len(nums)-1; i += 2 {
		pts = append(pts, emuPt{
			x: b.toEmuX(nums[i]*t.sx + t.tx),
			y: b.toEmuY(nums[i+1]*t.sy + t.ty),
		})
	}
	minX, maxX := pts[0].x, pts[0].x
	minY, maxY := pts[0].y, pts[0].y
	for _, p := range pts[1:] {
		if p.x < minX {
			minX = p.x
		}
		if p.x > maxX {
			maxX = p.x
		}
		if p.y < minY {
			minY = p.y
		}
		if p.y > maxY {
			maxY = p.y
		}
	}
	extW := maxInt64(maxX-minX, 1)
	extH := maxInt64(maxY-minY, 1)

	var pathCmds strings.Builder
	pathCmds.WriteString(fmt.Sprintf(`<a:moveTo><a:pt x="%d" y="%d"/></a:moveTo>`, pts[0].x-minX, pts[0].y-minY))
	for _, p := range pts[1:] {
		pathCmds.WriteString(fmt.Sprintf(`<a:lnTo><a:pt x="%d" y="%d"/></a:lnTo>`, p.x-minX, p.y-minY))
	}
	if closePoly {
		pathCmds.WriteString(`<a:close/>`)
	}

	fillXML := "<a:noFill/>"
	if closePoly {
		fillXML = buildPresentationFillXML(pres)
	}
	lnXML := buildPresentationLineXML(pres, b.scaleEmu, false)
	id := b.nextShapeID()
	label := "Polyline"
	if closePoly {
		label = "Polygon"
	}

	b.shapesXML = append(b.shapesXML, fmt.Sprintf(`      <p:sp>
        <p:nvSpPr>
          <p:cNvPr id="%d" name="%s %d"/>
          <p:cNvSpPr/>
          <p:nvPr/>
        </p:nvSpPr>
        <p:spPr>
          <a:xfrm>
            <a:off x="%d" y="%d"/>
            <a:ext cx="%d" cy="%d"/>
          </a:xfrm>
          <a:custGeom>
            <a:avLst/>
            <a:gdLst/>
            <a:ahLst/>
            <a:cxnLst/>
            <a:rect l="0" t="0" r="r" b="b"/>
            <a:pathLst>
              <a:path w="%d" h="%d">%s</a:path>
            </a:pathLst>
          </a:custGeom>
          %s
          %s
        </p:spPr>
      </p:sp>`, id, label, id, minX, minY, extW, extH, extW, extH, pathCmds.String(), fillXML, lnXML))
}

func (b *slideBuilder) emitPngImage(x, y, w, h float64, raw string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return
	}
	if idx := strings.Index(trimmed, "base64,"); idx != -1 {
		trimmed = trimmed[idx+len("base64,"):]
	}
	data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(trimmed))
	if err != nil || len(data) == 0 {
		return
	}

	imgNum := len(b.mediaFiles) + 1
	rID := fmt.Sprintf("rIdImg%d", imgNum)
	fileName := fmt.Sprintf("slide%d_image%d.png", b.slideIndex, imgNum)
	b.mediaFiles = append(b.mediaFiles, pptxMediaFile{
		fileName: fileName,
		rID:      rID,
		data:     data,
	})

	emuX := b.toEmuX(x)
	emuY := b.toEmuY(y)
	emuW := maxInt64(b.toEmuLen(w), 1)
	emuH := maxInt64(b.toEmuLen(h), 1)
	id := b.nextShapeID()

	b.shapesXML = append(b.shapesXML, fmt.Sprintf(`      <p:pic>
        <p:nvPicPr>
          <p:cNvPr id="%d" name="Picture %d"/>
          <p:cNvPicPr><a:picLocks noChangeAspect="1"/></p:cNvPicPr>
          <p:nvPr/>
        </p:nvPicPr>
        <p:blipFill>
          <a:blip r:embed="%s"/>
          <a:stretch><a:fillRect/></a:stretch>
        </p:blipFill>
        <p:spPr>
          <a:xfrm>
            <a:off x="%d" y="%d"/>
            <a:ext cx="%d" cy="%d"/>
          </a:xfrm>
          <a:prstGeom prst="rect"><a:avLst/></a:prstGeom>
        </p:spPr>
      </p:pic>`, id, id, rID, emuX, emuY, emuW, emuH))
}

func (b *slideBuilder) emitLink(link *svg.Link) {
	segs := computeLinkSegments(link)
	if len(segs) == 0 {
		return
	}

	if link.Type == svg.LINK_TYPE_FLOATING_ORTHOGONAL && link.IsBezierCurve {
		s0 := segs[0]
		sLast := segs[len(segs)-1]
		d := fmt.Sprintf(
			"M %g %g C %g %g %g %g %g %g",
			s0.start.x, s0.start.y,
			s0.end.x, s0.end.y,
			sLast.start.x, sLast.start.y,
			sLast.end.x, sLast.end.y,
		)
		b.emitSvgPath(d, svgTransform{sx: 1, sy: 1}, link.Presentation, false)
	} else {
		for idx, seg := range segs {
			b.emitLine(seg.drawStart().x, seg.drawStart().y, seg.drawEnd().x, seg.drawEnd().y, link.Presentation, false)
			if idx < len(segs)-1 && link.CornerRadius > 0 {
				arcPath := buildCornerArcPath(link, seg, segs[idx+1])
				if arcPath != "" {
					arcPres := link.Presentation
					arcPres.Color = ""
					arcPres.FillOpacity = 0
					b.emitSvgPath(arcPath, svgTransform{sx: 1, sy: 1}, arcPres, false)
				}
			}
		}
	}

	// Arrowheads (drawn with solid stroke so dashed-link arrows remain crisp)
	arrowPres := link.Presentation
	arrowPres.Color = ""
	arrowPres.FillOpacity = 0
	if link.HasEndArrow {
		lastSeg := segs[len(segs)-1]
		arrowSize := link.EndArrowSize
		if arrowSize <= 0 {
			arrowSize = 10
		}
		if arrowD := buildArrowPath(lastSeg.noRadiusStart, lastSeg.noRadiusEnd, arrowSize, link.StrokeWidth); arrowD != "" {
			b.emitSvgPath(arrowD, svgTransform{sx: 1, sy: 1}, arrowPres, true)
		}
	}
	if link.HasStartArrow {
		firstSeg := segs[0]
		arrowSize := link.StartArrowSize
		if arrowSize <= 0 {
			arrowSize = link.EndArrowSize
		}
		if arrowSize <= 0 {
			arrowSize = 10
		}
		if arrowD := buildArrowPath(firstSeg.noRadiusEnd, firstSeg.noRadiusStart, arrowSize, link.StrokeWidth); arrowD != "" {
			b.emitSvgPath(arrowD, svgTransform{sx: 1, sy: 1}, arrowPres, true)
		}
	}

	// Link anchored texts & paths
	firstSeg := segs[0]
	lastSeg := segs[len(segs)-1]

	for _, pat := range link.PathAtArrowStart {
		if pat != nil && strings.TrimSpace(pat.Definition) != "" {
			scale := 1.0
			if pat.ScalePropotionnally && pat.AppliedScaling != 0 {
				scale = pat.AppliedScaling
			}
			b.emitSvgPath(pat.Definition, svgTransform{
				tx: firstSeg.start.x + pat.X_Offset,
				ty: firstSeg.start.y + pat.Y_Offset,
				sx: scale,
				sy: scale,
			}, pat.Presentation, false)
		}
	}
	for _, pat := range link.PathAtArrowEnd {
		if pat != nil && strings.TrimSpace(pat.Definition) != "" {
			scale := 1.0
			if pat.ScalePropotionnally && pat.AppliedScaling != 0 {
				scale = pat.AppliedScaling
			}
			b.emitSvgPath(pat.Definition, svgTransform{
				tx: lastSeg.end.x + pat.X_Offset,
				ty: lastSeg.end.y + pat.Y_Offset,
				sx: scale,
				sy: scale,
			}, pat.Presentation, false)
		}
	}

	for _, lat := range link.TextAtArrowStart {
		if lat != nil && strings.TrimSpace(lat.Content) != "" {
			tx, ty, anchor := computeLinkEndpointTextPos(link, firstSeg, lat, true)
			b.emitStandaloneText(lat.Content, tx, ty, lat.FontSize, lat.FontWeight, lat.FontStyle, lat.FontFamily, anchor, "", lat.Presentation)
		}
	}
	for _, lat := range link.TextAtArrowEnd {
		if lat != nil && strings.TrimSpace(lat.Content) != "" {
			tx, ty, anchor := computeLinkEndpointTextPos(link, lastSeg, lat, false)
			b.emitStandaloneText(lat.Content, tx, ty, lat.FontSize, lat.FontWeight, lat.FontStyle, lat.FontFamily, anchor, "", lat.Presentation)
		}
	}
	for _, lat := range link.TextAtCorner {
		if lat != nil && strings.TrimSpace(lat.Content) != "" {
			tx, ty, anchor := computeLinkCornerTextPos(link, segs, lat)
			b.emitStandaloneText(lat.Content, tx, ty, lat.FontSize, lat.FontWeight, lat.FontStyle, lat.FontFamily, anchor, "", lat.Presentation)
		}
	}
}

// ---------------------------------------------------------------------------
// SVG Path Parser -> DrawingML <a:custGeom>
// ---------------------------------------------------------------------------

type svgTransform struct {
	tx     float64
	ty     float64
	sx     float64
	sy     float64
	rotDeg float64
}

func parseSvgTransform(attr string, parent svgTransform) svgTransform {
	res := parent
	if res.sx == 0 {
		res.sx = 1
	}
	if res.sy == 0 {
		res.sy = 1
	}
	if strings.TrimSpace(attr) == "" {
		return res
	}
	re := regexp.MustCompile(`(translate|scale|rotate)\s*\(([^)]+)\)`)
	for _, m := range re.FindAllStringSubmatch(attr, -1) {
		fn := m[1]
		args := scanSvgNumbers(m[2])
		switch fn {
		case "translate":
			dx, dy := 0.0, 0.0
			if len(args) >= 1 {
				dx = args[0]
			}
			if len(args) >= 2 {
				dy = args[1]
			}
			res.tx += dx * res.sx
			res.ty += dy * res.sy
		case "scale":
			if len(args) >= 1 {
				dsx := args[0]
				dsy := dsx
				if len(args) >= 2 {
					dsy = args[1]
				}
				res.sx *= dsx
				res.sy *= dsy
			}
		case "rotate":
			if len(args) >= 1 {
				res.rotDeg = math.Mod(res.rotDeg+args[0], 360)
			}
		}
	}
	return res
}

type pathEmuPt struct {
	x int64
	y int64
}

type pathEmuCmd struct {
	op  byte // 'M', 'L', 'C', 'Q', 'Z'
	pts []pathEmuPt
}

func (b *slideBuilder) emitSvgPath(d string, t svgTransform, pres svg.Presentation, forceSolidStroke bool) {
	rawCmds := parseSvgPathCommands(d)
	if len(rawCmds) == 0 {
		return
	}

	toAbsEmu := func(x, y float64) pathEmuPt {
		return pathEmuPt{
			x: b.toEmuX(x*t.sx + t.tx),
			y: b.toEmuY(y*t.sy + t.ty),
		}
	}

	var cmds []pathEmuCmd
	curX, curY := 0.0, 0.0
	startX, startY := 0.0, 0.0
	lastCtrlX, lastCtrlY := 0.0, 0.0
	var lastOp byte

	for _, rc := range rawCmds {
		args := rc.args
		switch rc.op {
		case 'M':
			for i := 0; i+1 < len(args); i += 2 {
				curX, curY = args[i], args[i+1]
				if i == 0 {
					startX, startY = curX, curY
					cmds = append(cmds, pathEmuCmd{op: 'M', pts: []pathEmuPt{toAbsEmu(curX, curY)}})
					lastOp = 'M'
				} else {
					cmds = append(cmds, pathEmuCmd{op: 'L', pts: []pathEmuPt{toAbsEmu(curX, curY)}})
					lastOp = 'L'
				}
			}
		case 'm':
			for i := 0; i+1 < len(args); i += 2 {
				curX += args[i]
				curY += args[i+1]
				if i == 0 {
					startX, startY = curX, curY
					cmds = append(cmds, pathEmuCmd{op: 'M', pts: []pathEmuPt{toAbsEmu(curX, curY)}})
					lastOp = 'M'
				} else {
					cmds = append(cmds, pathEmuCmd{op: 'L', pts: []pathEmuPt{toAbsEmu(curX, curY)}})
					lastOp = 'L'
				}
			}
		case 'L':
			for i := 0; i+1 < len(args); i += 2 {
				curX, curY = args[i], args[i+1]
				cmds = append(cmds, pathEmuCmd{op: 'L', pts: []pathEmuPt{toAbsEmu(curX, curY)}})
				lastOp = 'L'
			}
		case 'l':
			for i := 0; i+1 < len(args); i += 2 {
				curX += args[i]
				curY += args[i+1]
				cmds = append(cmds, pathEmuCmd{op: 'L', pts: []pathEmuPt{toAbsEmu(curX, curY)}})
				lastOp = 'L'
			}
		case 'H':
			for _, x := range args {
				curX = x
				cmds = append(cmds, pathEmuCmd{op: 'L', pts: []pathEmuPt{toAbsEmu(curX, curY)}})
				lastOp = 'L'
			}
		case 'h':
			for _, dx := range args {
				curX += dx
				cmds = append(cmds, pathEmuCmd{op: 'L', pts: []pathEmuPt{toAbsEmu(curX, curY)}})
				lastOp = 'L'
			}
		case 'V':
			for _, y := range args {
				curY = y
				cmds = append(cmds, pathEmuCmd{op: 'L', pts: []pathEmuPt{toAbsEmu(curX, curY)}})
				lastOp = 'L'
			}
		case 'v':
			for _, dy := range args {
				curY += dy
				cmds = append(cmds, pathEmuCmd{op: 'L', pts: []pathEmuPt{toAbsEmu(curX, curY)}})
				lastOp = 'L'
			}
		case 'C':
			for i := 0; i+5 < len(args); i += 6 {
				p1 := toAbsEmu(args[i], args[i+1])
				lastCtrlX, lastCtrlY = args[i+2], args[i+3]
				p2 := toAbsEmu(lastCtrlX, lastCtrlY)
				curX, curY = args[i+4], args[i+5]
				p3 := toAbsEmu(curX, curY)
				cmds = append(cmds, pathEmuCmd{op: 'C', pts: []pathEmuPt{p1, p2, p3}})
				lastOp = 'C'
			}
		case 'c':
			for i := 0; i+5 < len(args); i += 6 {
				p1 := toAbsEmu(curX+args[i], curY+args[i+1])
				lastCtrlX = curX + args[i+2]
				lastCtrlY = curY + args[i+3]
				p2 := toAbsEmu(lastCtrlX, lastCtrlY)
				curX += args[i+4]
				curY += args[i+5]
				p3 := toAbsEmu(curX, curY)
				cmds = append(cmds, pathEmuCmd{op: 'C', pts: []pathEmuPt{p1, p2, p3}})
				lastOp = 'C'
			}
		case 'S':
			for i := 0; i+3 < len(args); i += 4 {
				c1x, c1y := curX, curY
				if lastOp == 'C' || lastOp == 'S' {
					c1x = 2*curX - lastCtrlX
					c1y = 2*curY - lastCtrlY
				}
				p1 := toAbsEmu(c1x, c1y)
				lastCtrlX, lastCtrlY = args[i], args[i+1]
				p2 := toAbsEmu(lastCtrlX, lastCtrlY)
				curX, curY = args[i+2], args[i+3]
				p3 := toAbsEmu(curX, curY)
				cmds = append(cmds, pathEmuCmd{op: 'C', pts: []pathEmuPt{p1, p2, p3}})
				lastOp = 'S'
			}
		case 's':
			for i := 0; i+3 < len(args); i += 4 {
				c1x, c1y := curX, curY
				if lastOp == 'C' || lastOp == 'S' {
					c1x = 2*curX - lastCtrlX
					c1y = 2*curY - lastCtrlY
				}
				p1 := toAbsEmu(c1x, c1y)
				lastCtrlX = curX + args[i]
				lastCtrlY = curY + args[i+1]
				p2 := toAbsEmu(lastCtrlX, lastCtrlY)
				curX += args[i+2]
				curY += args[i+3]
				p3 := toAbsEmu(curX, curY)
				cmds = append(cmds, pathEmuCmd{op: 'C', pts: []pathEmuPt{p1, p2, p3}})
				lastOp = 'S'
			}
		case 'Q':
			for i := 0; i+3 < len(args); i += 4 {
				lastCtrlX, lastCtrlY = args[i], args[i+1]
				p1 := toAbsEmu(lastCtrlX, lastCtrlY)
				curX, curY = args[i+2], args[i+3]
				p2 := toAbsEmu(curX, curY)
				cmds = append(cmds, pathEmuCmd{op: 'Q', pts: []pathEmuPt{p1, p2}})
				lastOp = 'Q'
			}
		case 'q':
			for i := 0; i+3 < len(args); i += 4 {
				lastCtrlX = curX + args[i]
				lastCtrlY = curY + args[i+1]
				p1 := toAbsEmu(lastCtrlX, lastCtrlY)
				curX += args[i+2]
				curY += args[i+3]
				p2 := toAbsEmu(curX, curY)
				cmds = append(cmds, pathEmuCmd{op: 'Q', pts: []pathEmuPt{p1, p2}})
				lastOp = 'Q'
			}
		case 'T':
			for i := 0; i+1 < len(args); i += 2 {
				if lastOp == 'Q' || lastOp == 'T' {
					lastCtrlX = 2*curX - lastCtrlX
					lastCtrlY = 2*curY - lastCtrlY
				} else {
					lastCtrlX, lastCtrlY = curX, curY
				}
				p1 := toAbsEmu(lastCtrlX, lastCtrlY)
				curX, curY = args[i], args[i+1]
				p2 := toAbsEmu(curX, curY)
				cmds = append(cmds, pathEmuCmd{op: 'Q', pts: []pathEmuPt{p1, p2}})
				lastOp = 'T'
			}
		case 't':
			for i := 0; i+1 < len(args); i += 2 {
				if lastOp == 'Q' || lastOp == 'T' {
					lastCtrlX = 2*curX - lastCtrlX
					lastCtrlY = 2*curY - lastCtrlY
				} else {
					lastCtrlX, lastCtrlY = curX, curY
				}
				p1 := toAbsEmu(lastCtrlX, lastCtrlY)
				curX += args[i]
				curY += args[i+1]
				p2 := toAbsEmu(curX, curY)
				cmds = append(cmds, pathEmuCmd{op: 'Q', pts: []pathEmuPt{p1, p2}})
				lastOp = 'T'
			}
		case 'A', 'a':
			rel := rc.op == 'a'
			for i := 0; i+6 < len(args); i += 7 {
				rx, ry := args[i], args[i+1]
				rot := args[i+2]
				largeArc := args[i+3] != 0
				sweep := args[i+4] != 0
				endX, endY := args[i+5], args[i+6]
				if rel {
					endX += curX
					endY += curY
				}
				for _, seg := range svgArcToCubicBeziers(curX, curY, rx, ry, rot, largeArc, sweep, endX, endY) {
					cmds = append(cmds, pathEmuCmd{
						op: 'C',
						pts: []pathEmuPt{
							toAbsEmu(seg.cp1x, seg.cp1y),
							toAbsEmu(seg.cp2x, seg.cp2y),
							toAbsEmu(seg.x, seg.y),
						},
					})
				}
				curX, curY = endX, endY
				lastOp = 'A'
			}
		case 'Z', 'z':
			curX, curY = startX, startY
			cmds = append(cmds, pathEmuCmd{op: 'Z'})
			lastOp = 'Z'
		}
	}

	if len(cmds) == 0 {
		return
	}

	hasPt := false
	var minX, minY, maxX, maxY int64
	for _, c := range cmds {
		for _, p := range c.pts {
			if !hasPt {
				minX, maxX = p.x, p.x
				minY, maxY = p.y, p.y
				hasPt = true
			} else {
				if p.x < minX {
					minX = p.x
				}
				if p.x > maxX {
					maxX = p.x
				}
				if p.y < minY {
					minY = p.y
				}
				if p.y > maxY {
					maxY = p.y
				}
			}
		}
	}
	if !hasPt {
		return
	}

	extW := maxInt64(maxX-minX, 1)
	extH := maxInt64(maxY-minY, 1)

	var pathXML strings.Builder
	for _, c := range cmds {
		switch c.op {
		case 'M':
			p := c.pts[0]
			pathXML.WriteString(fmt.Sprintf(`<a:moveTo><a:pt x="%d" y="%d"/></a:moveTo>`, p.x-minX, p.y-minY))
		case 'L':
			p := c.pts[0]
			pathXML.WriteString(fmt.Sprintf(`<a:lnTo><a:pt x="%d" y="%d"/></a:lnTo>`, p.x-minX, p.y-minY))
		case 'C':
			p1, p2, p3 := c.pts[0], c.pts[1], c.pts[2]
			pathXML.WriteString(fmt.Sprintf(
				`<a:cubicBezTo><a:pt x="%d" y="%d"/><a:pt x="%d" y="%d"/><a:pt x="%d" y="%d"/></a:cubicBezTo>`,
				p1.x-minX, p1.y-minY, p2.x-minX, p2.y-minY, p3.x-minX, p3.y-minY,
			))
		case 'Q':
			p1, p2 := c.pts[0], c.pts[1]
			pathXML.WriteString(fmt.Sprintf(
				`<a:quadBezTo><a:pt x="%d" y="%d"/><a:pt x="%d" y="%d"/></a:quadBezTo>`,
				p1.x-minX, p1.y-minY, p2.x-minX, p2.y-minY,
			))
		case 'Z':
			pathXML.WriteString(`<a:close/>`)
		}
	}

	fillXML := buildPresentationFillXML(pres)
	lnXML := buildPresentationLineXML(pres, b.scaleEmu, forceSolidStroke)
	id := b.nextShapeID()

	b.shapesXML = append(b.shapesXML, fmt.Sprintf(`      <p:sp>
        <p:nvSpPr>
          <p:cNvPr id="%d" name="Path %d"/>
          <p:cNvSpPr/>
          <p:nvPr/>
        </p:nvSpPr>
        <p:spPr>
          <a:xfrm>
            <a:off x="%d" y="%d"/>
            <a:ext cx="%d" cy="%d"/>
          </a:xfrm>
          <a:custGeom>
            <a:avLst/>
            <a:gdLst/>
            <a:ahLst/>
            <a:cxnLst/>
            <a:rect l="0" t="0" r="r" b="b"/>
            <a:pathLst>
              <a:path w="%d" h="%d">%s</a:path>
            </a:pathLst>
          </a:custGeom>
          %s
          %s
        </p:spPr>
      </p:sp>`, id, id, minX, minY, extW, extH, extW, extH, pathXML.String(), fillXML, lnXML))
}

type rawSvgPathCmd struct {
	op   byte
	args []float64
}

func isSvgCmdByte(ch byte) bool {
	switch ch {
	case 'M', 'm', 'L', 'l', 'H', 'h', 'V', 'v', 'C', 'c', 'S', 's', 'Q', 'q', 'T', 't', 'A', 'a', 'Z', 'z':
		return true
	}
	return false
}

func parseSvgPathCommands(d string) []rawSvgPathCmd {
	var cmds []rawSvgPathCmd
	i := 0
	n := len(d)

	skipSep := func() {
		for i < n && (d[i] == ' ' || d[i] == '\t' || d[i] == '\n' || d[i] == '\r' || d[i] == ',') {
			i++
		}
	}

	readNumber := func() (float64, bool) {
		skipSep()
		if i >= n || isSvgCmdByte(d[i]) {
			return 0, false
		}
		start := i
		if d[i] == '+' || d[i] == '-' {
			i++
		}
		hasDigits := false
		for i < n && d[i] >= '0' && d[i] <= '9' {
			i++
			hasDigits = true
		}
		if i < n && d[i] == '.' {
			i++
			for i < n && d[i] >= '0' && d[i] <= '9' {
				i++
				hasDigits = true
			}
		}
		if !hasDigits {
			return 0, false
		}
		if i < n && (d[i] == 'e' || d[i] == 'E') {
			expStart := i
			i++
			if i < n && (d[i] == '+' || d[i] == '-') {
				i++
			}
			expDigits := false
			for i < n && d[i] >= '0' && d[i] <= '9' {
				i++
				expDigits = true
			}
			if !expDigits {
				i = expStart
			}
		}
		v, err := strconv.ParseFloat(d[start:i], 64)
		if err != nil {
			return 0, false
		}
		return v, true
	}

	readArcFlag := func() (float64, bool) {
		skipSep()
		if i < n && (d[i] == '0' || d[i] == '1') {
			v := float64(d[i] - '0')
			i++
			return v, true
		}
		return 0, false
	}

	for {
		skipSep()
		if i >= n {
			break
		}
		if !isSvgCmdByte(d[i]) {
			i++
			continue
		}
		op := d[i]
		i++
		if op == 'Z' || op == 'z' {
			cmds = append(cmds, rawSvgPathCmd{op: op})
			continue
		}

		var args []float64
		if op == 'A' || op == 'a' {
			for {
				rx, ok1 := readNumber()
				if !ok1 {
					break
				}
				ry, ok2 := readNumber()
				rot, ok3 := readNumber()
				largeArc, ok4 := readArcFlag()
				sweep, ok5 := readArcFlag()
				ex, ok6 := readNumber()
				ey, ok7 := readNumber()
				if !(ok2 && ok3 && ok4 && ok5 && ok6 && ok7) {
					break
				}
				args = append(args, rx, ry, rot, largeArc, sweep, ex, ey)
			}
		} else {
			for {
				v, ok := readNumber()
				if !ok {
					break
				}
				args = append(args, v)
			}
		}
		cmds = append(cmds, rawSvgPathCmd{op: op, args: args})
	}
	return cmds
}

func scanSvgNumbers(s string) []float64 {
	var nums []float64
	i := 0
	n := len(s)
	for i < n {
		for i < n && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' || s[i] == ',') {
			i++
		}
		if i >= n {
			break
		}
		start := i
		if s[i] == '+' || s[i] == '-' {
			i++
		}
		hasDigits := false
		for i < n && s[i] >= '0' && s[i] <= '9' {
			i++
			hasDigits = true
		}
		if i < n && s[i] == '.' {
			i++
			for i < n && s[i] >= '0' && s[i] <= '9' {
				i++
				hasDigits = true
			}
		}
		if !hasDigits {
			i++
			continue
		}
		if i < n && (s[i] == 'e' || s[i] == 'E') {
			i++
			if i < n && (s[i] == '+' || s[i] == '-') {
				i++
			}
			for i < n && s[i] >= '0' && s[i] <= '9' {
				i++
			}
		}
		if v, err := strconv.ParseFloat(s[start:i], 64); err == nil {
			nums = append(nums, v)
		}
	}
	return nums
}

type cubicBezierSeg struct {
	cp1x, cp1y float64
	cp2x, cp2y float64
	x, y       float64
}

func svgArcToCubicBeziers(x1, y1, rx, ry, phiDeg float64, largeArcFlag, sweepFlag bool, x2, y2 float64) []cubicBezierSeg {
	if x1 == x2 && y1 == y2 {
		return nil
	}
	if rx == 0 || ry == 0 {
		return []cubicBezierSeg{{cp1x: x1, cp1y: y1, cp2x: x2, cp2y: y2, x: x2, y: y2}}
	}
	rx = math.Abs(rx)
	ry = math.Abs(ry)
	phi := phiDeg * math.Pi / 180.0
	cosPhi := math.Cos(phi)
	sinPhi := math.Sin(phi)

	dx2 := (x1 - x2) / 2.0
	dy2 := (y1 - y2) / 2.0
	x1p := cosPhi*dx2 + sinPhi*dy2
	y1p := -sinPhi*dx2 + cosPhi*dy2

	lambda := (x1p*x1p)/(rx*rx) + (y1p*y1p)/(ry*ry)
	if lambda > 1 {
		s := math.Sqrt(lambda)
		rx *= s
		ry *= s
	}

	rx2 := rx * rx
	ry2 := ry * ry
	x1p2 := x1p * x1p
	y1p2 := y1p * y1p

	num := math.Max(0, rx2*ry2-rx2*y1p2-ry2*x1p2)
	den := rx2*y1p2 + ry2*x1p2
	sign := 1.0
	if largeArcFlag == sweepFlag {
		sign = -1.0
	}
	coef := 0.0
	if den > 0 {
		coef = sign * math.Sqrt(num/den)
	}

	cxp := coef * ((rx * y1p) / ry)
	cyp := coef * (-(ry * x1p) / rx)

	cx := cosPhi*cxp - sinPhi*cyp + (x1+x2)/2.0
	cy := sinPhi*cxp + cosPhi*cyp + (y1+y2)/2.0

	vecAngle := func(ux, uy, vx, vy float64) float64 {
		dot := ux*vx + uy*vy
		l := math.Sqrt(ux*ux+uy*uy) * math.Sqrt(vx*vx+vy*vy)
		c := 1.0
		if l > 0 {
			c = math.Min(math.Max(dot/l, -1), 1)
		}
		a := math.Acos(c)
		if ux*vy-uy*vx < 0 {
			return -a
		}
		return a
	}

	theta1 := vecAngle(1, 0, (x1p-cxp)/rx, (y1p-cyp)/ry)
	dTheta := vecAngle((x1p-cxp)/rx, (y1p-cyp)/ry, (-x1p-cxp)/rx, (-y1p-cyp)/ry)

	if !sweepFlag && dTheta > 0 {
		dTheta -= 2 * math.Pi
	} else if sweepFlag && dTheta < 0 {
		dTheta += 2 * math.Pi
	}

	numSegs := int(math.Max(1, math.Ceil(math.Abs(dTheta)/(math.Pi/2.0))))
	delta := dTheta / float64(numSegs)
	alpha := (4.0 / 3.0) * math.Tan(delta/4.0)

	type arcEval struct{ x, y, dx, dy float64 }
	evalPt := func(theta float64) arcEval {
		cosT := math.Cos(theta)
		sinT := math.Sin(theta)
		return arcEval{
			x:  cosPhi*rx*cosT - sinPhi*ry*sinT + cx,
			y:  sinPhi*rx*cosT + cosPhi*ry*sinT + cy,
			dx: -cosPhi*rx*sinT - sinPhi*ry*cosT,
			dy: -sinPhi*rx*sinT + cosPhi*ry*cosT,
		}
	}

	segs := make([]cubicBezierSeg, 0, numSegs)
	pA := evalPt(theta1)
	for i := 1; i <= numSegs; i++ {
		pB := evalPt(theta1 + delta*float64(i))
		ex, ey := pB.x, pB.y
		if i == numSegs {
			ex, ey = x2, y2
		}
		segs = append(segs, cubicBezierSeg{
			cp1x: pA.x + alpha*pA.dx,
			cp1y: pA.y + alpha*pA.dy,
			cp2x: pB.x - alpha*pB.dx,
			cp2y: pB.y - alpha*pB.dy,
			x:    ex,
			y:    ey,
		})
		pA = pB
	}
	return segs
}

// ---------------------------------------------------------------------------
// Link Segment Geometry & Bounding Box Calculation
// ---------------------------------------------------------------------------

type pt2d struct {
	x float64
	y float64
}

type linkSeg2d struct {
	start         pt2d
	end           pt2d
	noRadiusStart pt2d
	noRadiusEnd   pt2d
	orientation   svg.OrientationType
	isStart       bool
	isEnd         bool
}

func (s linkSeg2d) drawStart() pt2d {
	if s.isStart {
		return s.noRadiusStart
	}
	return s.start
}

func (s linkSeg2d) drawEnd() pt2d {
	if s.isEnd {
		return s.noRadiusEnd
	}
	return s.end
}

func computeLinkSegments(link *svg.Link) []linkSeg2d {
	if link == nil || link.Start == nil || link.End == nil {
		return nil
	}
	if link.Type == svg.LINK_TYPE_LINE_WITH_CONTROL_POINTS {
		return computeControlPointLinkSegments(link)
	}
	return computeOrthogonalLinkSegments(link)
}

func computeControlPointLinkSegments(link *svg.Link) []linkSeg2d {
	pts := []pt2d{{
		x: link.Start.X + link.Start.Width/2.0,
		y: link.Start.Y + link.Start.Height/2.0,
	}}
	for _, cp := range link.ControlPoints {
		if cp == nil {
			continue
		}
		x := cp.X_Relative
		y := cp.Y_Relative
		if cp.ClosestRect != nil {
			x = cp.ClosestRect.X + cp.X_Relative*cp.ClosestRect.Width
			y = cp.ClosestRect.Y + cp.Y_Relative*cp.ClosestRect.Height
		}
		pts = append(pts, pt2d{x: x, y: y})
	}
	pts = append(pts, pt2d{
		x: link.End.X + link.End.Width/2.0,
		y: link.End.Y + link.End.Height/2.0,
	})

	startPt := pts[0]
	startIdx := 0
	for i := len(pts) - 2; i >= 0; i-- {
		if ix, iy, ok := intersectRectLast(pts[i], pts[i+1], link.Start); ok {
			startPt = pt2d{x: ix, y: iy}
			startIdx = i
			break
		}
	}

	endPt := pts[len(pts)-1]
	endIdx := len(pts) - 1
	for i := 0; i < len(pts)-1; i++ {
		if ix, iy, ok := intersectRectFirst(pts[i], pts[i+1], link.End); ok {
			endPt = pt2d{x: ix, y: iy}
			endIdx = i + 1
			break
		}
	}

	trimmed := []pt2d{startPt}
	for i := startIdx + 1; i < endIdx; i++ {
		trimmed = append(trimmed, pts[i])
	}
	trimmed = append(trimmed, endPt)

	if len(trimmed) >= 2 {
		if link.StartArrowOffset > 0 {
			dx := trimmed[1].x - trimmed[0].x
			dy := trimmed[1].y - trimmed[0].y
			l := math.Hypot(dx, dy)
			if l > link.StartArrowOffset {
				r := link.StartArrowOffset / l
				trimmed[0].x += dx * r
				trimmed[0].y += dy * r
			}
		}
		if link.EndArrowOffset > 0 {
			last := len(trimmed) - 1
			dx := trimmed[last].x - trimmed[last-1].x
			dy := trimmed[last].y - trimmed[last-1].y
			l := math.Hypot(dx, dy)
			if l > link.EndArrowOffset {
				r := link.EndArrowOffset / l
				trimmed[last].x -= dx * r
				trimmed[last].y -= dy * r
			}
		}
	}

	var segs []linkSeg2d
	for i := 0; i < len(trimmed)-1; i++ {
		s := trimmed[i]
		e := trimmed[i+1]
		sRaw := s
		eRaw := e
		if link.CornerRadius > 0 {
			dx := e.x - s.x
			dy := e.y - s.y
			l := math.Hypot(dx, dy)
			if l > 0 {
				if i > 0 {
					pb := math.Min(link.CornerRadius, l/2.0)
					s.x += (dx / l) * pb
					s.y += (dy / l) * pb
				}
				if i < len(trimmed)-2 {
					pb := math.Min(link.CornerRadius, l/2.0)
					e.x -= (dx / l) * pb
					e.y -= (dy / l) * pb
				}
			}
		}
		orient := svg.ORIENTATION_HORIZONTAL
		if math.Abs(eRaw.y-sRaw.y) > math.Abs(eRaw.x-sRaw.x) {
			orient = svg.ORIENTATION_VERTICAL
		}
		segs = append(segs, linkSeg2d{
			start:         s,
			end:           e,
			noRadiusStart: sRaw,
			noRadiusEnd:   eRaw,
			orientation:   orient,
			isStart:       i == 0,
			isEnd:         i == len(trimmed)-2,
		})
	}
	return segs
}

func computeOrthogonalLinkSegments(link *svg.Link) []linkSeg2d {
	sr, er := link.Start, link.End
	sd, ed := link.StartOrientation, link.EndOrientation
	sRatio, eRatio := link.StartRatio, link.EndRatio
	coRatio, cr := link.CornerOffsetRatio, link.CornerRadius

	makePtPt := func(a, b pt2d, orient svg.OrientationType, radius float64, isStart, isEnd bool) linkSeg2d {
		ns, ne := a, b
		if orient == svg.ORIENTATION_HORIZONTAL {
			if a.x < b.x {
				ns.x += radius
				ne.x -= radius
			} else {
				ns.x -= radius
				ne.x += radius
			}
		} else {
			if a.y < b.y {
				ns.y += radius
				ne.y -= radius
			} else {
				ns.y -= radius
				ne.y += radius
			}
		}
		return linkSeg2d{
			start: ns, end: ne,
			noRadiusStart: a, noRadiusEnd: b,
			orientation: orient,
			isStart:     isStart,
			isEnd:       isEnd,
		}
	}

	makePtRect := func(p pt2d, r *svg.Rect, dir svg.OrientationType, radius float64, isStart, isEnd bool) linkSeg2d {
		var conn pt2d
		if dir == svg.ORIENTATION_HORIZONTAL {
			conn.y = p.y
			if p.x <= r.X+r.Width/2.0 {
				conn.x = r.X
			} else {
				conn.x = r.X + r.Width
			}
		} else {
			conn.x = p.x
			if p.y <= r.Y+r.Height/2.0 {
				conn.y = r.Y
			} else {
				conn.y = r.Y + r.Height
			}
		}
		seg := makePtPt(p, conn, dir, radius, isStart, isEnd)
		if isStart {
			seg.start, seg.end = seg.end, seg.start
			seg.noRadiusStart, seg.noRadiusEnd = seg.noRadiusEnd, seg.noRadiusStart
		}
		return seg
	}

	switch {
	case sd == svg.ORIENTATION_HORIZONTAL && ed == svg.ORIENTATION_VERTICAL:
		c1 := pt2d{x: er.X + eRatio*er.Width, y: sr.Y + sRatio*sr.Height}
		return []linkSeg2d{
			makePtRect(c1, sr, sd, cr, true, false),
			makePtRect(c1, er, ed, cr, false, true),
		}
	case sd == svg.ORIENTATION_VERTICAL && ed == svg.ORIENTATION_HORIZONTAL:
		c1 := pt2d{x: sr.X + sRatio*sr.Width, y: er.Y + eRatio*er.Height}
		return []linkSeg2d{
			makePtRect(c1, sr, sd, cr, true, false),
			makePtRect(c1, er, ed, cr, false, true),
		}
	case sd == svg.ORIENTATION_HORIZONTAL && ed == svg.ORIENTATION_HORIZONTAL:
		c1 := pt2d{x: sr.X + coRatio*sr.Width, y: sr.Y + sRatio*sr.Height}
		c2 := pt2d{x: c1.x, y: er.Y + eRatio*er.Height}
		if math.Abs(c1.y-c2.y) <= 2*cr && cr > 0 {
			c2a := pt2d{x: c2.x, y: c1.y}
			return []linkSeg2d{
				makePtRect(c1, sr, sd, 0, true, false),
				makePtPt(c1, c2a, svg.ORIENTATION_HORIZONTAL, 0, false, false),
				makePtRect(c2a, er, ed, 0, false, true),
			}
		}
		return []linkSeg2d{
			makePtRect(c1, sr, sd, cr, true, false),
			makePtPt(c1, c2, svg.ORIENTATION_VERTICAL, cr, false, false),
			makePtRect(c2, er, ed, cr, false, true),
		}
	case sd == svg.ORIENTATION_VERTICAL && ed == svg.ORIENTATION_VERTICAL:
		c1 := pt2d{x: sr.X + sRatio*sr.Width, y: sr.Y + coRatio*sr.Height}
		c2 := pt2d{x: er.X + eRatio*er.Width, y: c1.y}
		if math.Abs(c1.x-c2.x) <= 2*cr && cr > 0 {
			c2a := pt2d{x: c1.x, y: c2.y}
			return []linkSeg2d{
				makePtRect(c1, sr, sd, 0, true, false),
				makePtPt(c1, c2a, svg.ORIENTATION_VERTICAL, 0, false, false),
				makePtRect(c2a, er, ed, 0, false, true),
			}
		}
		return []linkSeg2d{
			makePtRect(c1, sr, sd, cr, true, false),
			makePtPt(c1, c2, svg.ORIENTATION_HORIZONTAL, cr, false, false),
			makePtRect(c2, er, ed, cr, false, true),
		}
	}
	return nil
}

func intersectRectLast(p1, p2 pt2d, r *svg.Rect) (float64, float64, bool) {
	tMax := -1.0
	var ix, iy float64
	var ok bool
	check := func(t, x, y float64) {
		if t >= 0 && t <= 1 &&
			x >= r.X-0.001 && x <= r.X+r.Width+0.001 &&
			y >= r.Y-0.001 && y <= r.Y+r.Height+0.001 && t > tMax {
			tMax = t
			ix, iy = x, y
			ok = true
		}
	}
	if p1.x != p2.x {
		t1 := (r.X - p1.x) / (p2.x - p1.x)
		check(t1, r.X, p1.y+t1*(p2.y-p1.y))
		t2 := (r.X + r.Width - p1.x) / (p2.x - p1.x)
		check(t2, r.X+r.Width, p1.y+t2*(p2.y-p1.y))
	}
	if p1.y != p2.y {
		t1 := (r.Y - p1.y) / (p2.y - p1.y)
		check(t1, p1.x+t1*(p2.x-p1.x), r.Y)
		t2 := (r.Y + r.Height - p1.y) / (p2.y - p1.y)
		check(t2, p1.x+t2*(p2.x-p1.x), r.Y+r.Height)
	}
	return ix, iy, ok
}

func intersectRectFirst(p1, p2 pt2d, r *svg.Rect) (float64, float64, bool) {
	tMin := 2.0
	var ix, iy float64
	var ok bool
	check := func(t, x, y float64) {
		if t >= 0 && t <= 1 &&
			x >= r.X-0.001 && x <= r.X+r.Width+0.001 &&
			y >= r.Y-0.001 && y <= r.Y+r.Height+0.001 && t < tMin {
			tMin = t
			ix, iy = x, y
			ok = true
		}
	}
	if p1.x != p2.x {
		t1 := (r.X - p1.x) / (p2.x - p1.x)
		check(t1, r.X, p1.y+t1*(p2.y-p1.y))
		t2 := (r.X + r.Width - p1.x) / (p2.x - p1.x)
		check(t2, r.X+r.Width, p1.y+t2*(p2.y-p1.y))
	}
	if p1.y != p2.y {
		t1 := (r.Y - p1.y) / (p2.y - p1.y)
		check(t1, p1.x+t1*(p2.x-p1.x), r.Y)
		t2 := (r.Y + r.Height - p1.y) / (p2.y - p1.y)
		check(t2, p1.x+t2*(p2.x-p1.x), r.Y+r.Height)
	}
	return ix, iy, ok
}

func buildArrowPath(fromPt, tipPt pt2d, arrowSize, strokeWidth float64) string {
	const ratio = 0.707106781 / 2.0
	dx := tipPt.x - fromPt.x
	dy := tipPt.y - fromPt.y
	l := math.Hypot(dx, dy)
	if l == 0 {
		return ""
	}
	ux, uy := dx/l, dy/l
	nx, ny := -uy, ux
	offset := strokeWidth * ratio

	s1x := tipPt.x - offset*ux + offset*nx
	s1y := tipPt.y - offset*uy + offset*ny
	s2x := tipPt.x - offset*ux - offset*nx
	s2y := tipPt.y - offset*uy - offset*ny

	t1x := tipPt.x - arrowSize*ux + arrowSize*nx
	t1y := tipPt.y - arrowSize*uy + arrowSize*ny
	t2x := tipPt.x - arrowSize*ux - arrowSize*nx
	t2y := tipPt.y - arrowSize*uy - arrowSize*ny

	return fmt.Sprintf("M %g %g L %g %g M %g %g L %g %g", s1x, s1y, t1x, t1y, s2x, s2y, t2x, t2y)
}

func buildCornerArcPath(link *svg.Link, seg, nextSeg linkSeg2d) string {
	if link.Type == svg.LINK_TYPE_LINE_WITH_CONTROL_POINTS {
		return fmt.Sprintf(
			"M %g %g Q %g %g %g %g",
			seg.end.x, seg.end.y,
			seg.noRadiusEnd.x, seg.noRadiusEnd.y,
			nextSeg.start.x, nextSeg.start.y,
		)
	}
	sweep := 0
	if seg.orientation == svg.ORIENTATION_HORIZONTAL {
		sd, cd := -1, -1
		if seg.end.x > seg.start.x {
			sd = 1
		}
		if seg.end.y < nextSeg.start.y {
			cd = 1
		}
		if sd*cd == 1 {
			sweep = 1
		}
	} else {
		sd, cd := -1, -1
		if seg.end.y > seg.start.y {
			sd = 1
		}
		if seg.end.x < nextSeg.start.x {
			cd = 1
		}
		if sd*cd != 1 {
			sweep = 1
		}
	}
	return fmt.Sprintf(
		"M %g %g A %g %g 0 0 %d %g %g",
		seg.end.x, seg.end.y,
		link.CornerRadius, link.CornerRadius,
		sweep,
		nextSeg.start.x, nextSeg.start.y,
	)
}

func computeLinkEndpointTextPos(link *svg.Link, seg linkSeg2d, lat *svg.LinkAnchoredText, isStart bool) (float64, float64, string) {
	base := seg.noRadiusEnd
	if isStart {
		base = seg.noRadiusStart
	}
	if !lat.AutomaticLayout {
		return base.x + lat.X_Offset, base.y + lat.Y_Offset, "start"
	}
	anchor := "start"
	if seg.orientation == svg.ORIENTATION_VERTICAL {
		if lat.LinkAnchorType == svg.LINK_LEFT_OR_TOP {
			anchor = "end"
		}
	} else {
		if !isStart {
			if seg.end.x > seg.start.x {
				anchor = "end"
			}
		} else {
			if seg.end.x <= seg.start.x {
				anchor = "end"
			}
		}
	}
	x := base.x
	switch anchor {
	case "end":
		x -= 10
	case "start":
		x += 10
	}

	oneEm := 16.0
	offsetSign := 1.0
	if isStart {
		offsetSign = -1.0
	}
	orient := link.EndOrientation
	if isStart {
		orient = link.StartOrientation
	}
	if orient == svg.ORIENTATION_VERTICAL {
		if seg.end.y > seg.start.y {
			offsetSign = -offsetSign
		}
	} else {
		if !isStart {
			offsetSign = -offsetSign
		}
		if lat.LinkAnchorType == svg.LINK_RIGHT_OR_BOTTOM {
			offsetSign = -offsetSign
		}
	}
	offset := 0.0
	if link.HasEndArrow {
		offset += link.EndArrowSize
	}
	if offsetSign == 1 {
		offset += oneEm
	} else {
		offset += oneEm * 0.4
	}
	y := base.y + offset*offsetSign + lat.Y_Offset
	return x, y, anchor
}

func computeLinkCornerTextPos(link *svg.Link, segs []linkSeg2d, lat *svg.LinkAnchoredText) (float64, float64, string) {
	if link.Type == svg.LINK_TYPE_LINE_WITH_CONTROL_POINTS {
		mid := segs[len(segs)/2]
		mx := (mid.start.x + mid.end.x) / 2.0
		my := (mid.start.y + mid.end.y) / 2.0
		if !lat.AutomaticLayout {
			return mx + lat.X_Offset, my + lat.Y_Offset, "start"
		}
		return mx + 12, my - 8, "start"
	}
	if len(segs) < 2 {
		return segs[0].end.x + lat.X_Offset, segs[0].end.y + lat.Y_Offset, "start"
	}
	s0, s1 := segs[0], segs[1]
	if !lat.AutomaticLayout {
		return s0.end.x + lat.X_Offset, s0.end.y + lat.Y_Offset, "start"
	}
	var x, y float64
	anchor := "middle"
	if s0.orientation == svg.ORIENTATION_HORIZONTAL {
		x = s0.end.x
		anchor = "middle"
	} else {
		dirX := s1.end.x - s1.start.x
		if dirX >= 0 {
			x = s0.end.x - 12
			anchor = "end"
		} else {
			x = s0.end.x + 12
			anchor = "start"
		}
	}
	dirY := s1.end.y - s1.start.y
	if s0.orientation == svg.ORIENTATION_VERTICAL {
		dirY = s0.end.y - s0.start.y
	}
	signY := 1.0
	if dirY < 0 {
		signY = -1.0
	}
	yOff := -signY * 8.0
	if s0.orientation == svg.ORIENTATION_VERTICAL {
		yOff = signY * 8.0
	}
	if yOff > 0 {
		yOff += 12.8
	}
	y = s0.end.y + yOff
	return x, y, anchor
}

func computeSvgBounds(svgObj *svg.SVG) (minX, minY, maxX, maxY float64, ok bool) {
	if svgObj == nil {
		return 0, 0, 0, 0, false
	}

	includePt := func(x, y float64) {
		if math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) {
			return
		}
		if !ok {
			minX, maxX = x, x
			minY, maxY = y, y
			ok = true
			return
		}
		if x < minX {
			minX = x
		}
		if x > maxX {
			maxX = x
		}
		if y < minY {
			minY = y
		}
		if y > maxY {
			maxY = y
		}
	}

	includeText := func(content string, x, y, fontSize float64, anchor string) {
		trimmed := strings.TrimSpace(stripEmojiRunes(content))
		if trimmed == "" {
			return
		}
		lines := strings.Split(trimmed, "\n")
		maxW := 10.0
		for _, l := range lines {
			w := estimateTextWidthPx(l, fontSize, false)
			if w > maxW {
				maxW = w
			}
		}
		x0, x1 := x, x+maxW
		switch strings.ToLower(strings.TrimSpace(anchor)) {
		case "middle", "center":
			x0, x1 = x-maxW/2.0, x+maxW/2.0
		case "end":
			x0, x1 = x-maxW, x
		}
		includePt(x0, y-fontSize*0.85)
		includePt(x1, y+float64(len(lines))*fontSize*1.2)
	}

	for _, layer := range svgObj.Layers {
		if layer == nil {
			continue
		}
		for _, c := range layer.Circles {
			if c != nil && c.Radius > 0 {
				includePt(c.CX-c.Radius, c.CY-c.Radius)
				includePt(c.CX+c.Radius, c.CY+c.Radius)
			}
		}
		for _, e := range layer.Ellipses {
			if e != nil && e.RX > 0 && e.RY > 0 {
				includePt(e.CX-e.RX, e.CY-e.RY)
				includePt(e.CX+e.RX, e.CY+e.RY)
			}
		}
		for _, l := range layer.Lines {
			if l != nil && !isStrokeInvisible(l.Presentation) {
				includePt(l.X1, l.Y1)
				includePt(l.X2, l.Y2)
			}
		}
		for _, txt := range layer.Texts {
			if txt != nil {
				includeText(txt.Content, txt.X, txt.Y, parseFontSizePx(txt.FontSize, 14), "start")
			}
		}
		for _, r := range layer.Rects {
			if r == nil || r.Width <= 0 || r.Height <= 0 || len(r.DisplayConditions) > 0 {
				continue
			}
			t := parseSvgTransform(r.Transform, svgTransform{sx: 1, sy: 1})
			rx := r.X*t.sx + t.tx
			ry := r.Y*t.sy + t.ty
			rw := r.Width * math.Abs(t.sx)
			rh := r.Height * math.Abs(t.sy)
			includePt(rx, ry)
			includePt(rx+rw, ry+rh)

			for _, rat := range r.RectAnchoredTexts {
				if rat == nil {
					continue
				}
				ax, ay := rectAnchorCoords(r, rat.RectAnchorType, rat.X_Offset, rat.Y_Offset)
				if ax < r.X-2 || ax > r.X+r.Width+2 || ay < r.Y-2 || ay > r.Y+r.Height+2 {
					includeText(rat.Content, ax, ay, parseFontSizePx(rat.FontSize, 12), string(rat.TextAnchorType))
				}
			}
		}
		for _, link := range layer.Links {
			if link == nil || link.Start == nil || link.End == nil {
				continue
			}
			for _, seg := range computeLinkSegments(link) {
				includePt(seg.noRadiusStart.x, seg.noRadiusStart.y)
				includePt(seg.noRadiusEnd.x, seg.noRadiusEnd.y)
			}
		}
	}
	return minX, minY, maxX, maxY, ok
}

func rectAnchorCoords(rect *svg.Rect, anchorType svg.RectAnchorType, xOff, yOff float64) (float64, float64) {
	switch anchorType {
	case svg.RECT_TOP_LEFT:
		return rect.X + xOff, rect.Y + yOff
	case svg.RECT_TOP:
		return rect.X + rect.Width/2.0 + xOff, rect.Y + yOff
	case svg.RECT_TOP_RIGHT:
		return rect.X + rect.Width + xOff, rect.Y + yOff
	case svg.RECT_LEFT, svg.RECT_LEFT_MIDDLE:
		return rect.X + xOff, rect.Y + rect.Height/2.0 + yOff
	case svg.RECT_RIGHT:
		return rect.X + rect.Width + xOff, rect.Y + rect.Height/2.0 + yOff
	case svg.RECT_BOTTOM_LEFT:
		return rect.X + xOff, rect.Y + rect.Height + yOff
	case svg.RECT_BOTTOM:
		return rect.X + rect.Width/2.0 + xOff, rect.Y + rect.Height + yOff
	case svg.RECT_BOTTOM_RIGHT, svg.RECT_BOTTOM_INSIDE_RIGHT:
		return rect.X + rect.Width + xOff, rect.Y + rect.Height + yOff
	case svg.RECT_BOTTOM_LEFT_LEFT:
		return rect.X - rect.Height + xOff, rect.Y + rect.Height + yOff
	case svg.RECT_BOTTOM_BOTTOM_LEFT:
		return rect.X + xOff, rect.Y + 2*rect.Height + yOff
	default:
		return rect.X + rect.Width/2.0 + xOff, rect.Y + rect.Height/2.0 + yOff
	}
}

func anchoredRectCoords(parent *svg.Rect, rar *svg.RectAnchoredRect) (float64, float64) {
	if rar.RectAnchorType == svg.RECT_BOTTOM_INSIDE_RIGHT {
		return parent.X + parent.Width - rar.Width + rar.X_Offset, parent.Y + parent.Height - rar.Height + rar.Y_Offset
	}
	return rectAnchorCoords(parent, rar.RectAnchorType, rar.X_Offset, rar.Y_Offset)
}

// ---------------------------------------------------------------------------
// Presentation Styling & Color Helpers
// ---------------------------------------------------------------------------

func isFillInvisible(p svg.Presentation) bool {
	c := strings.ToLower(strings.TrimSpace(p.Color))
	if c == "" || c == "none" || c == "transparent" {
		return true
	}
	op := p.FillOpacity
	if op > 1 {
		op /= 100.0
	}
	return op <= 0.001
}

func isStrokeInvisible(p svg.Presentation) bool {
	s := strings.ToLower(strings.TrimSpace(p.Stroke))
	if s == "" || s == "none" || s == "transparent" || p.StrokeWidth <= 0 {
		return true
	}
	op := p.StrokeOpacity
	if op > 1 {
		op /= 100.0
	}
	return op <= 0.001
}

func buildPresentationFillXML(p svg.Presentation) string {
	if isFillInvisible(p) {
		return "<a:noFill/>"
	}
	hex, ok := toHex6(p.Color)
	if !ok {
		return "<a:noFill/>"
	}
	op := p.FillOpacity
	if op > 1 {
		op /= 100.0
	}
	if op < 1 {
		return fmt.Sprintf(`<a:solidFill><a:srgbClr val="%s"><a:alpha val="%d"/></a:srgbClr></a:solidFill>`, hex, int(math.Round(op*100000)))
	}
	return fmt.Sprintf(`<a:solidFill><a:srgbClr val="%s"/></a:solidFill>`, hex)
}

func buildPresentationLineXML(p svg.Presentation, scaleEmu float64, forceSolid bool) string {
	if isStrokeInvisible(p) {
		return "<a:ln><a:noFill/></a:ln>"
	}
	hex, ok := toHex6(p.Stroke)
	if !ok {
		hex = "000000"
	}
	widthEmu := maxInt64(int64(math.Round(p.StrokeWidth*scaleEmu)), 6350) // min 0.5pt
	op := p.StrokeOpacity
	if op > 1 {
		op /= 100.0
	}
	alphaXML := ""
	if op < 1 {
		alphaXML = fmt.Sprintf(`<a:alpha val="%d"/>`, int(math.Round(op*100000)))
	}
	dashXML := ""
	if !forceSolid {
		dash := strings.TrimSpace(p.StrokeDashArray)
		if dash != "" && strings.ToLower(dash) != "none" {
			nums := scanSvgNumbers(dash)
			if len(nums) > 0 && nums[0] <= 3 {
				dashXML = `<a:prstDash val="sysDot"/>`
			} else if len(nums) > 0 {
				dashXML = `<a:prstDash val="dash"/>`
			}
		}
	}
	return fmt.Sprintf(
		`<a:ln w="%d"><a:solidFill><a:srgbClr val="%s">%s</a:srgbClr></a:solidFill>%s</a:ln>`,
		widthEmu, hex, alphaXML, dashXML,
	)
}

var cssNamedColorsHex = map[string]string{
	"aliceblue": "F0F8FF", "antiquewhite": "FAEBD7", "aqua": "00FFFF", "aquamarine": "7FFFD4",
	"azure": "F0FFFF", "beige": "F5F5DC", "bisque": "FFE4C4", "black": "000000",
	"blanchedalmond": "FFEBCD", "blue": "0000FF", "blueviolet": "8A2BE2", "brown": "A52A2A",
	"burlywood": "DEB887", "cadetblue": "5F9EA0", "chartreuse": "7FFF00", "chocolate": "D2691E",
	"coral": "FF7F50", "cornflowerblue": "6495ED", "cornsilk": "FFF8DC", "crimson": "DC143C",
	"cyan": "00FFFF", "darkblue": "00008B", "darkcyan": "008B8B", "darkgoldenrod": "B8860B",
	"darkgray": "A9A9A9", "darkgreen": "006400", "darkgrey": "A9A9A9", "darkkhaki": "BDB76B",
	"darkmagenta": "8B008B", "darkolivegreen": "556B2F", "darkorange": "FF8C00", "darkorchid": "9932CC",
	"darkred": "8B0000", "darksalmon": "E9967A", "darkseagreen": "8FBC8F", "darkslateblue": "483D8B",
	"darkslategray": "2F4F4F", "darkslategrey": "2F4F4F", "darkturquoise": "00CED1", "darkviolet": "9400D3",
	"deeppink": "FF1493", "deepskyblue": "00BFFF", "dimgray": "696969", "dimgrey": "696969",
	"dodgerblue": "1E90FF", "firebrick": "B22222", "floralwhite": "FFFAF0", "forestgreen": "228B22",
	"fuchsia": "FF00FF", "gainsboro": "DCDCDC", "ghostwhite": "F8F8FF", "gold": "FFD700",
	"goldenrod": "DAA520", "gray": "808080", "green": "008000", "greenyellow": "ADFF2F",
	"grey": "808080", "honeydew": "F0FFF0", "hotpink": "FF69B4", "indianred": "CD5C5C",
	"indigo": "4B0082", "ivory": "FFFFF0", "khaki": "F0E68C", "lavender": "E6E6FA",
	"lavenderblush": "FFF0F5", "lawngreen": "7CFC00", "lemonchiffon": "FFFACD", "lightblue": "ADD8E6",
	"lightcoral": "F08080", "lightcyan": "E0FFFF", "lightgoldenrodyellow": "FAFAD2", "lightgray": "D3D3D3",
	"lightgreen": "90EE90", "lightgrey": "D3D3D3", "lightpink": "FFB6C1", "lightsalmon": "FFA07A",
	"lightseagreen": "20B2AA", "lightskyblue": "87CEFA", "lightslategray": "778899", "lightslategrey": "778899",
	"lightsteelblue": "B0C4DE", "lightyellow": "FFFFE0", "lime": "00FF00", "limegreen": "32CD32",
	"linen": "FAF0E6", "magenta": "FF00FF", "maroon": "800000", "mediumaquamarine": "66CDAA",
	"mediumblue": "0000CD", "mediumorchid": "BA55D3", "mediumpurple": "9370DB", "mediumseagreen": "3CB371",
	"mediumslateblue": "7B68EE", "mediumspringgreen": "00FA9A", "mediumturquoise": "48D1CC", "mediumvioletred": "C71585",
	"midnightblue": "191970", "mintcream": "F5FFFA", "mistyrose": "FFE4E1", "moccasin": "FFE4B5",
	"navajowhite": "FFDEAD", "navy": "000080", "oldlace": "FDF5E6", "olive": "808000",
	"olivedrab": "6B8E23", "orange": "FFA500", "orangered": "FF4500", "orchid": "DA70D6",
	"palegoldenrod": "EEE8AA", "palegreen": "98FB98", "paleturquoise": "AFEEEE", "palevioletred": "DB7093",
	"papayawhip": "FFEFD5", "peachpuff": "FFDAB9", "peru": "CD853F", "pink": "FFC0CB",
	"plum": "DDA0DD", "powderblue": "B0E0E6", "purple": "800080", "red": "FF0000",
	"rosybrown": "BC8F8F", "royalblue": "4169E1", "saddlebrown": "8B4513", "salmon": "FA8072",
	"sandybrown": "F4A460", "seagreen": "2E8B57", "seashell": "FFF5EE", "sienna": "A0522D",
	"silver": "C0C0C0", "skyblue": "87CEEB", "slateblue": "6A5ACD", "slategray": "708090",
	"slategrey": "708090", "snow": "FFFAFA", "springgreen": "00FF7F", "steelblue": "4682B4",
	"tan": "D2B48C", "teal": "008080", "thistle": "D8BFD8", "tomato": "FF6347",
	"turquoise": "40E0D0", "violet": "EE82EE", "wheat": "F5DEB3", "white": "FFFFFF",
	"whitesmoke": "F5F5F5", "yellow": "FFFF00", "yellowgreen": "9ACD32",
}

func toHex6(color string) (string, bool) {
	c := strings.ToLower(strings.TrimSpace(color))
	if c == "" || c == "none" || c == "transparent" {
		return "", false
	}
	if hex, ok := cssNamedColorsHex[c]; ok {
		return hex, true
	}
	if strings.HasPrefix(c, "#") {
		h := c[1:]
		if len(h) == 3 {
			return strings.ToUpper(string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})), true
		}
		if len(h) >= 6 {
			return strings.ToUpper(h[:6]), true
		}
	}
	if strings.HasPrefix(c, "rgb") {
		nums := scanSvgNumbers(c)
		if len(nums) >= 3 {
			clamp := func(v float64) int {
				iv := int(math.Round(v))
				if iv < 0 {
					return 0
				}
				if iv > 255 {
					return 255
				}
				return iv
			}
			return fmt.Sprintf("%02X%02X%02X", clamp(nums[0]), clamp(nums[1]), clamp(nums[2])), true
		}
	}
	return "000000", true
}

func parseFontSizePx(fontSize string, fallback float64) float64 {
	s := strings.TrimSpace(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(fontSize)), "px"))
	if s == "" {
		return fallback
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}

func normalizeFontFamily(fontFamily string) string {
	f := strings.TrimSpace(fontFamily)
	if f == "" {
		return "Arial"
	}
	first := strings.Split(f, ",")[0]
	first = strings.Trim(first, " \t\"'")
	switch strings.ToLower(first) {
	case "", "sans-serif", "serif", "monospace":
		return "Arial"
	}
	return first
}

func estimateTextWidthPx(text string, fontSizePx float64, isBold bool) float64 {
	nRunes := float64(utf8.RuneCountInString(text))
	factor := 0.58
	if isBold {
		factor = 0.65
	}
	return nRunes * fontSizePx * factor
}

func stripEmojiRunes(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for _, r := range s {
		if (r >= 0x1F300 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x27BF) {
			continue
		}
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' {
			continue
		}
		if !unicode.IsPrint(r) && r != '\t' && r != '\n' && r != '\r' {
			continue
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

func pptxEscapeXML(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for _, r := range s {
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' {
			continue
		}
		switch r {
		case '&':
			sb.WriteString("&amp;")
		case '<':
			sb.WriteString("&lt;")
		case '>':
			sb.WriteString("&gt;")
		case '"':
			sb.WriteString("&quot;")
		case '\'':
			sb.WriteString("&apos;")
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// ---------------------------------------------------------------------------
// OpenXML Multi-Slide Package Builder
// ---------------------------------------------------------------------------

func buildMultiSlidePptxArchive(slides []pptxRenderedSlide) ([]byte, error) {
	var slideOverrides strings.Builder
	var sldIDList strings.Builder
	var presSlideRels strings.Builder

	for i := range slides {
		slideNum := i + 1
		rID := fmt.Sprintf("rId%d", slideNum+2) // rId1 = slideMaster1, rId2 = theme1
		sldID := 256 + i
		slideOverrides.WriteString(fmt.Sprintf(
			"  <Override PartName=\"/ppt/slides/slide%d.xml\" ContentType=\"application/vnd.openxmlformats-officedocument.presentationml.slide+xml\"/>\n",
			slideNum,
		))
		sldIDList.WriteString(fmt.Sprintf(
			"    <p:sldId id=\"%d\" r:id=\"%s\"/>\n",
			sldID, rID,
		))
		presSlideRels.WriteString(fmt.Sprintf(
			"  <Relationship Id=\"%s\" Type=\"http://schemas.openxmlformats.org/officeDocument/2006/relationships/slide\" Target=\"slides/slide%d.xml\"/>\n",
			rID, slideNum,
		))
	}

	contentTypesXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Default Extension="png" ContentType="image/png"/>
  <Override PartName="/ppt/presentation.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.presentation.main+xml"/>
  <Override PartName="/ppt/slideMasters/slideMaster1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideMaster+xml"/>
  <Override PartName="/ppt/slideLayouts/slideLayout1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideLayout+xml"/>
  <Override PartName="/ppt/theme/theme1.xml" ContentType="application/vnd.openxmlformats-officedocument.theme+xml"/>
%s</Types>`, slideOverrides.String())

	rootRelsXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="ppt/presentation.xml"/>
</Relationships>`

	presentationXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:presentation xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" saveSubsetFonts="1">
  <p:sldMasterIdLst>
    <p:sldMasterId id="2147483648" r:id="rId1"/>
  </p:sldMasterIdLst>
  <p:sldIdLst>
%s  </p:sldIdLst>
  <p:sldSz cx="%d" cy="%d" type="screen16x9"/>
  <p:notesSz cx="%d" cy="%d"/>
</p:presentation>`, sldIDList.String(), pptxSlideWidthEmu, pptxSlideHeightEmu, pptxSlideHeightEmu, pptxSlideWidthEmu)

	presentationRelsXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideMaster" Target="slideMasters/slideMaster1.xml"/>
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/theme" Target="theme/theme1.xml"/>
%s</Relationships>`, presSlideRels.String())

	slideMasterXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sldMaster xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main">
  <p:cSld>
    <p:bg>
      <p:bgRef idx="1001">
        <a:schemeClr val="bg1"/>
      </p:bgRef>
    </p:bg>
    <p:spTree>
      <p:nvGrpSpPr>
        <p:cNvPr id="1" name=""/>
        <p:cNvGrpSpPr/>
        <p:nvPr/>
      </p:nvGrpSpPr>
      <p:grpSpPr>
        <a:xfrm>
          <a:off x="0" y="0"/>
          <a:ext cx="0" cy="0"/>
          <a:chOff x="0" y="0"/>
          <a:chExt cx="0" cy="0"/>
        </a:xfrm>
      </p:grpSpPr>
    </p:spTree>
  </p:cSld>
  <p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>
  <p:sldLayoutIdLst>
    <p:sldLayoutId id="2147483649" r:id="rId1"/>
  </p:sldLayoutIdLst>
</p:sldMaster>`

	slideMasterRelsXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideLayout" Target="../slideLayouts/slideLayout1.xml"/>
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/theme" Target="../theme/theme1.xml"/>
</Relationships>`

	slideLayoutXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sldLayout xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" type="blank" preserve="1">
  <p:cSld name="Blank">
    <p:spTree>
      <p:nvGrpSpPr>
        <p:cNvPr id="1" name=""/>
        <p:cNvGrpSpPr/>
        <p:nvPr/>
      </p:nvGrpSpPr>
      <p:grpSpPr>
        <a:xfrm>
          <a:off x="0" y="0"/>
          <a:ext cx="0" cy="0"/>
          <a:chOff x="0" y="0"/>
          <a:chExt cx="0" cy="0"/>
        </a:xfrm>
      </p:grpSpPr>
    </p:spTree>
  </p:cSld>
  <p:clrMapOvr>
    <a:masterClrMapping/>
  </p:clrMapOvr>
</p:sldLayout>`

	slideLayoutRelsXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideMaster" Target="../slideMasters/slideMaster1.xml"/>
</Relationships>`

	themeXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<a:theme xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" name="Office Theme">
  <a:themeElements>
    <a:clrScheme name="Office">
      <a:dk1><a:sysClr val="windowText" lastClr="000000"/></a:dk1>
      <a:lt1><a:sysClr val="window" lastClr="FFFFFF"/></a:lt1>
      <a:dk2><a:srgbClr val="1F497D"/></a:dk2>
      <a:lt2><a:srgbClr val="EEECE1"/></a:lt2>
      <a:accent1><a:srgbClr val="4F81BD"/></a:accent1>
      <a:accent2><a:srgbClr val="C0504D"/></a:accent2>
      <a:accent3><a:srgbClr val="9BBB59"/></a:accent3>
      <a:accent4><a:srgbClr val="8064A2"/></a:accent4>
      <a:accent5><a:srgbClr val="4BACC6"/></a:accent5>
      <a:accent6><a:srgbClr val="F79646"/></a:accent6>
      <a:hlink><a:srgbClr val="0000FF"/></a:hlink>
      <a:folHlink><a:srgbClr val="800080"/></a:folHlink>
    </a:clrScheme>
    <a:fontScheme name="Office">
      <a:majorFont>
        <a:latin typeface="Arial"/>
        <a:ea typeface=""/>
        <a:cs typeface=""/>
      </a:majorFont>
      <a:minorFont>
        <a:latin typeface="Arial"/>
        <a:ea typeface=""/>
        <a:cs typeface=""/>
      </a:minorFont>
    </a:fontScheme>
    <a:fmtScheme name="Office">
      <a:fillStyleLst>
        <a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
        <a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
        <a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
      </a:fillStyleLst>
      <a:lnStyleLst>
        <a:ln w="9525"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>
        <a:ln w="25400"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>
        <a:ln w="38100"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>
      </a:lnStyleLst>
      <a:effectStyleLst>
        <a:effectStyle><a:effectLst/></a:effectStyle>
        <a:effectStyle><a:effectLst/></a:effectStyle>
        <a:effectStyle><a:effectLst/></a:effectStyle>
      </a:effectStyleLst>
      <a:bgFillStyleLst>
        <a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
        <a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
        <a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
      </a:bgFillStyleLst>
    </a:fmtScheme>
  </a:themeElements>
  <a:objectDefaults/>
  <a:extraClrSchemeLst/>
</a:theme>`

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	writePart := func(name string, data []byte) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}

	baseParts := []struct {
		name    string
		content string
	}{
		{"[Content_Types].xml", contentTypesXML},
		{"_rels/.rels", rootRelsXML},
		{"ppt/presentation.xml", presentationXML},
		{"ppt/_rels/presentation.xml.rels", presentationRelsXML},
		{"ppt/slideMasters/slideMaster1.xml", slideMasterXML},
		{"ppt/slideMasters/_rels/slideMaster1.xml.rels", slideMasterRelsXML},
		{"ppt/slideLayouts/slideLayout1.xml", slideLayoutXML},
		{"ppt/slideLayouts/_rels/slideLayout1.xml.rels", slideLayoutRelsXML},
		{"ppt/theme/theme1.xml", themeXML},
	}

	for _, part := range baseParts {
		if err := writePart(part.name, []byte(part.content)); err != nil {
			return nil, err
		}
	}

	for i, s := range slides {
		slideNum := i + 1
		if err := writePart(fmt.Sprintf("ppt/slides/slide%d.xml", slideNum), []byte(s.slideXML)); err != nil {
			return nil, err
		}
		if err := writePart(fmt.Sprintf("ppt/slides/_rels/slide%d.xml.rels", slideNum), []byte(s.relsXML)); err != nil {
			return nil, err
		}
		for _, m := range s.media {
			if err := writePart("ppt/media/"+m.fileName, m.data); err != nil {
				return nil, err
			}
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
