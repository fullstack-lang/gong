package diagrams_test

import (
	"fmt"
	"math"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	embed_book "github.com/fullstack-lang/gong/dsm/book/go"
	_ "github.com/fullstack-lang/gong/dsm/book/go/models/diagrams"
	gong "github.com/fullstack-lang/gong/go/models"
	doc_models "github.com/fullstack-lang/gong/lib/doc/go/models"
	"github.com/fullstack-lang/gong/lib/doc/go/prepare"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	"github.com/fullstack-lang/gong/lib/strutils"
	"github.com/fullstack-lang/gong/lib/svg/go/linklayout"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func bookMetaPackageImports() []*doc_models.MetaPackageImport {
	return []*doc_models.MetaPackageImport{
		{Alias: "ref_models", Path: "\"github.com/fullstack-lang/gong/dsm/book/go/models\""},
	}
}

type routedLinkUpdater struct {
	spec  linklayout.LinkSpec
	apply func(r linklayout.LinkRoute)
}

type checkedRoute struct {
	id       string
	sourceID string
	targetID string
	getRoute func() linklayout.LinkRoute
}

type diagramBuilder struct {
	t             *testing.T
	stage         *doc_models.Stage
	diag          *doc_models.Classdiagram
	notes         map[string]*gong.GongNote
	boxes         []linklayout.Box
	boxByID       map[string]linklayout.Box
	fixedLinks    []linklayout.LinkSpec
	links         []routedLinkUpdater
	checkedRoutes []checkedRoute
}

func newDiagramBuilder(
	t *testing.T,
	stage *doc_models.Stage,
	notes map[string]*gong.GongNote,
	name string,
	description string,
) *diagramBuilder {
	diag := (&doc_models.Classdiagram{
		Name:                         name,
		Description:                  description,
		IsIncludedInStaticWebSite:    true,
		ShowNbInstances:              false,
		ShowMultiplicity:             true,
		ShowLinkNames:                true,
		IsExpanded:                   false,
		NodeGongStructsIsExpanded:    true,
		NodeGongInterfacesIsExpanded: true,
		NodeGongEnumsIsExpanded:      true,
		NodeGongNotesIsExpanded:      true,
	}).Stage(stage)

	return &diagramBuilder{
		t:       t,
		stage:   stage,
		diag:    diag,
		notes:   notes,
		boxByID: make(map[string]linklayout.Box),
	}
}

type attrDef struct {
	name     string
	typeName string
}

func (b *diagramBuilder) registerBox(id string, x, y, w, h float64) {
	if _, exists := b.boxByID[id]; exists {
		b.t.Fatalf("diagram %q: duplicate box id %q", b.diag.Name, id)
	}
	bx := linklayout.Box{
		ID:     id,
		X:      x,
		Y:      y,
		Width:  w,
		Height: h,
	}
	b.boxByID[id] = bx
	b.boxes = append(b.boxes, bx)
}

func (b *diagramBuilder) addStruct(structName string, x, y, w float64, attrs ...attrDef) *doc_models.GongStructShape {
	h := 64.0 + float64(len(attrs))*20.0
	if minTitleW := float64(len(structName))*9.0 + 40.0; w < minTitleW {
		b.t.Fatalf("diagram %q: struct %q width %.0f too narrow for title (min %.0f)", b.diag.Name, structName, w, minTitleW)
	}
	meta := doc_models.GongStructNameToIdentifierWithPackage("models", structName) + "{}"
	sh := (&doc_models.GongStructShape{
		Name:           b.diag.Name + "-" + structName,
		IdentifierMeta: meta,
	}).Stage(b.stage)
	sh.X = x
	sh.Y = y
	sh.Width = w
	sh.Height = h

	for _, a := range attrs {
		line := a.name + " : " + a.typeName
		if minAttrW := float64(len(line))*8.2 + 24.0; w < minAttrW {
			b.t.Fatalf("diagram %q: struct %q width %.0f too narrow for attribute %q (min %.0f)", b.diag.Name, structName, w, line, minAttrW)
		}
		attrSh := (&doc_models.AttributeShape{
			Name:           a.name,
			IdentifierMeta: meta + "." + a.name,
			Structname:     structName,
			Fieldtypename:  a.typeName,
		}).Stage(b.stage)
		sh.AttributeShapes = append(sh.AttributeShapes, attrSh)
	}

	b.diag.GongStructShapes = append(b.diag.GongStructShapes, sh)
	b.registerBox("models."+structName, x, y, w, h)
	return sh
}

type methodDef struct {
	name string
	sig  string
}

func (b *diagramBuilder) addInterface(ifaceName string, x, y, w float64, methods ...methodDef) *doc_models.GongInterfaceShape {
	h := 68.0 + float64(len(methods))*20.0
	meta := "new(" + doc_models.GongStructNameToIdentifierWithPackage("models", ifaceName) + ")"
	sh := (&doc_models.GongInterfaceShape{
		Name:           b.diag.Name + "-" + ifaceName,
		IdentifierMeta: meta,
	}).Stage(b.stage)
	sh.X = x
	sh.Y = y
	sh.Width = w
	sh.Height = h

	for _, m := range methods {
		if minW := float64(len(m.sig))*8.2 + 24.0; w < minW {
			b.t.Fatalf("diagram %q: interface %q width %.0f too narrow for method %q (min %.0f)", b.diag.Name, ifaceName, w, m.sig, minW)
		}
		ms := (&doc_models.GongInterfaceMethodShape{
			Name:      m.name,
			Signature: m.sig,
		}).Stage(b.stage)
		sh.GongInterfaceMethodShapes = append(sh.GongInterfaceMethodShapes, ms)
	}

	b.diag.GongInterfaceShapes = append(b.diag.GongInterfaceShapes, sh)
	b.registerBox("models."+ifaceName, x, y, w, h)
	return sh
}

func (b *diagramBuilder) addEnum(enumName string, x, y, w float64, values ...string) *doc_models.GongEnumShape {
	h := 64.0 + float64(len(values))*20.0
	meta := "new(" + doc_models.GongStructNameToIdentifierWithPackage("models", enumName) + ")"
	sh := (&doc_models.GongEnumShape{
		Name:           b.diag.Name + "-" + enumName,
		IdentifierMeta: meta,
	}).Stage(b.stage)
	sh.X = x
	sh.Y = y
	sh.Width = w
	sh.Height = h

	for _, v := range values {
		if minW := float64(len(v))*8.5 + 24.0; w < minW {
			b.t.Fatalf("diagram %q: enum %q width %.0f too narrow for value %q (min %.0f)", b.diag.Name, enumName, w, v, minW)
		}
		vs := (&doc_models.GongEnumValueShape{
			Name:           v,
			IdentifierMeta: doc_models.GongEnumValueToIdentifierMetaWithPackage("models", v),
		}).Stage(b.stage)
		sh.GongEnumValueShapes = append(sh.GongEnumValueShapes, vs)
	}

	b.diag.GongEnumShapes = append(b.diag.GongEnumShapes, sh)
	b.registerBox("models."+enumName, x, y, w, h)
	return sh
}

var noteModelLinkRe = regexp.MustCompile(`\[models\.([^\]]+)\]`)

func (b *diagramBuilder) addNote(noteName string, x, y, w, h float64, targetNames ...string) *doc_models.GongNoteShape {
	gn, ok := b.notes[noteName]
	if !ok {
		b.t.Fatalf("GongNote %q not found in parsed models", noteName)
	}

	bodyLines := strings.SplitN(gn.Body, "\n", 2)
	noteTitle := strings.TrimSpace(bodyLines[0])
	if minTitleW := float64(len(noteTitle))*8.2 + 32.0; w < minTitleW {
		b.t.Fatalf("diagram %q: note %q width %.0f too narrow for title %q (min %.0f)", b.diag.Name, noteName, w, noteTitle, minTitleW)
	}
	if len(bodyLines) > 1 {
		noteContent := noteModelLinkRe.ReplaceAllString(strings.TrimSpace(bodyLines[1]), "$1")
		wrapped := strutils.WrapString(noteContent, int(w/8.0))
		numLines := len(strings.Split(wrapped, "\n"))
		if minH := 40.0 + float64(numLines)*20.0 + 16.0; h < minH {
			b.t.Fatalf("diagram %q: note %q height %.0f too short for %d wrapped lines (min %.0f)", b.diag.Name, noteName, h, numLines, minH)
		}
	}

	sh := (&doc_models.GongNoteShape{
		Name:       b.diag.Name + "-" + noteName,
		Identifier: doc_models.GongNoteNameToIdentifier(noteName),
		Body:       gn.Body,
		BodyHTML:   gn.BodyHTML,
		IsExpanded: true,
	}).Stage(b.stage)
	sh.X = x
	sh.Y = y
	sh.Width = w
	sh.Height = h

	for _, target := range targetNames {
		nl := (&doc_models.GongNoteLinkShape{
			Name:       b.diag.Name + "-" + sh.Name + "-" + target,
			Identifier: doc_models.GongStructNameToIdentifier(target),
			Type:       doc_models.NOTE_SHAPE_LINK_TO_GONG_STRUCT_OR_ENUM_SHAPE,
		}).Stage(b.stage)
		sh.GongNoteLinkShapes = append(sh.GongNoteLinkShapes, nl)
	}

	b.diag.GongNoteShapes = append(b.diag.GongNoteShapes, sh)
	b.registerBox("note."+noteName, x, y, w, h)
	return sh
}

func boxKeyFromMeta(meta any) string {
	pkg, name := doc_models.IdentifierMetaToPackageAndGongStructName(meta)
	if pkg == "" {
		pkg = "models"
	}
	return pkg + "." + name
}

func (b *diagramBuilder) addLink(
	src *doc_models.GongStructShape,
	fieldName string,
	targetMeta string,
	targetMult doc_models.MultiplicityType,
) *doc_models.LinkShape {
	srcMeta := src.IdentifierMeta.(string)
	ls := (&doc_models.LinkShape{
		Name:                    fieldName,
		IdentifierMeta:          srcMeta + "." + fieldName,
		FieldTypeIdentifierMeta: targetMeta,
		SourceMultiplicity:      doc_models.MANY,
		TargetMultiplicity:      targetMult,
		StartOrientation:        doc_models.ORIENTATION_HORIZONTAL,
		StartRatio:              0.5,
		EndOrientation:          doc_models.ORIENTATION_HORIZONTAL,
		EndRatio:                0.5,
		CornerOffsetRatio:       0.5,
	}).Stage(b.stage)
	src.LinkShapes = append(src.LinkShapes, ls)

	srcID := boxKeyFromMeta(srcMeta)
	dstID := boxKeyFromMeta(targetMeta)
	id := fmt.Sprintf("assoc-%d-%s-%s-%s", len(b.links), srcID, fieldName, dstID)
	b.links = append(b.links, routedLinkUpdater{
		spec: linklayout.LinkSpec{
			ID:                id,
			SourceID:          srcID,
			TargetID:          dstID,
			StartOrientation:  linklayout.OrientationHorizontal,
			StartRatio:        0.5,
			EndOrientation:    linklayout.OrientationHorizontal,
			EndRatio:          0.5,
			CornerOffsetRatio: 0.5,
			HasStartLabel:     true,
			HasEndLabel:       true,
		},
		apply: func(r linklayout.LinkRoute) {
			ls.StartOrientation = doc_models.OrientationType(r.StartOrientation)
			ls.StartRatio = r.StartRatio
			ls.EndOrientation = doc_models.OrientationType(r.EndOrientation)
			ls.EndRatio = r.EndRatio
			ls.CornerOffsetRatio = r.CornerOffsetRatio
		},
	})
	b.checkedRoutes = append(b.checkedRoutes, checkedRoute{
		id:       id,
		sourceID: srcID,
		targetID: dstID,
		getRoute: func() linklayout.LinkRoute {
			return linklayout.LinkRoute{
				ID:                id,
				StartOrientation:  linklayout.Orientation(ls.StartOrientation),
				EndOrientation:    linklayout.Orientation(ls.EndOrientation),
				StartRatio:        ls.StartRatio,
				EndRatio:          ls.EndRatio,
				CornerOffsetRatio: ls.CornerOffsetRatio,
			}
		},
	})
	return ls
}

func (b *diagramBuilder) addStructLink(
	src *doc_models.GongStructShape,
	fieldName string,
	dst *doc_models.GongStructShape,
	isSlice bool,
) *doc_models.LinkShape {
	mult := doc_models.ZERO_ONE
	if isSlice {
		mult = doc_models.MANY
	}
	return b.addLink(src, fieldName, dst.IdentifierMeta.(string), mult)
}

func (b *diagramBuilder) addSelfLink(
	src *doc_models.GongStructShape,
	fieldName string,
	side string,
	isSlice bool,
) *doc_models.LinkShape {
	srcMeta := src.IdentifierMeta.(string)
	srcID := boxKeyFromMeta(srcMeta)
	bx := b.boxByID[srcID]
	mult := doc_models.ZERO_ONE
	if isSlice {
		mult = doc_models.MANY
	}

	var startOrient, endOrient doc_models.OrientationType
	var startRatio, endRatio, cornerRatio float64
	const loopOutPx = 42.0

	switch side {
	case "left":
		startOrient = doc_models.ORIENTATION_HORIZONTAL
		endOrient = doc_models.ORIENTATION_HORIZONTAL
		startRatio = 0.30
		endRatio = 0.72
		cornerRatio = -loopOutPx / bx.Width
	case "right":
		startOrient = doc_models.ORIENTATION_HORIZONTAL
		endOrient = doc_models.ORIENTATION_HORIZONTAL
		startRatio = 0.30
		endRatio = 0.72
		cornerRatio = 1.0 + loopOutPx/bx.Width
	case "top":
		startOrient = doc_models.ORIENTATION_VERTICAL
		endOrient = doc_models.ORIENTATION_VERTICAL
		startRatio = 0.28
		endRatio = 0.72
		cornerRatio = -loopOutPx / bx.Height
	case "bottom":
		startOrient = doc_models.ORIENTATION_VERTICAL
		endOrient = doc_models.ORIENTATION_VERTICAL
		startRatio = 0.28
		endRatio = 0.72
		cornerRatio = 1.0 + loopOutPx/bx.Height
	default:
		b.t.Fatalf("unsupported self-link side %q", side)
	}

	ls := (&doc_models.LinkShape{
		Name:                    fieldName,
		IdentifierMeta:          srcMeta + "." + fieldName,
		FieldTypeIdentifierMeta: srcMeta,
		SourceMultiplicity:      doc_models.MANY,
		TargetMultiplicity:      mult,
		StartOrientation:        startOrient,
		StartRatio:              startRatio,
		EndOrientation:          endOrient,
		EndRatio:                endRatio,
		CornerOffsetRatio:       cornerRatio,
	}).Stage(b.stage)
	src.LinkShapes = append(src.LinkShapes, ls)

	id := fmt.Sprintf("self-%d-%s-%s", len(b.fixedLinks), srcID, fieldName)
	spec := linklayout.LinkSpec{
		ID:                id,
		SourceID:          srcID,
		TargetID:          srcID,
		StartOrientation:  linklayout.Orientation(startOrient),
		StartRatio:        startRatio,
		EndOrientation:    linklayout.Orientation(endOrient),
		EndRatio:          endRatio,
		CornerOffsetRatio: cornerRatio,
		HasStartLabel:     true,
		HasEndLabel:       true,
	}
	b.fixedLinks = append(b.fixedLinks, spec)
	b.checkedRoutes = append(b.checkedRoutes, checkedRoute{
		id:       id,
		sourceID: srcID,
		targetID: srcID,
		getRoute: func() linklayout.LinkRoute {
			return linklayout.LinkRoute{
				ID:                id,
				StartOrientation:  linklayout.Orientation(ls.StartOrientation),
				EndOrientation:    linklayout.Orientation(ls.EndOrientation),
				StartRatio:        ls.StartRatio,
				EndRatio:          ls.EndRatio,
				CornerOffsetRatio: ls.CornerOffsetRatio,
			}
		},
	})
	return ls
}

func (b *diagramBuilder) addInterfaceFieldLink(
	src *doc_models.GongStructShape,
	fieldName string,
	dst *doc_models.GongInterfaceShape,
	isSlice bool,
) *doc_models.LinkShape {
	mult := doc_models.ZERO_ONE
	if isSlice {
		mult = doc_models.MANY
	}
	return b.addLink(src, fieldName, dst.IdentifierMeta.(string), mult)
}

func segmentPiercesBox(seg linklayout.Segment, bx linklayout.Box) bool {
	const eps = 2.0
	minX := math.Min(seg.Start.X, seg.End.X)
	maxX := math.Max(seg.Start.X, seg.End.X)
	minY := math.Min(seg.Start.Y, seg.End.Y)
	maxY := math.Max(seg.Start.Y, seg.End.Y)

	if seg.Orientation == linklayout.OrientationHorizontal {
		y := seg.Start.Y
		if y <= bx.Y+eps || y >= bx.Bottom()-eps {
			return false
		}
		return maxX > bx.X+eps && minX < bx.Right()-eps
	}
	x := seg.Start.X
	if x <= bx.X+eps || x >= bx.Right()-eps {
		return false
	}
	return maxY > bx.Y+eps && minY < bx.Bottom()-eps
}

func (b *diagramBuilder) finalizeRoutesAndCheckGeometry() {
	const minGap = 24.0
	for i := 0; i < len(b.boxes); i++ {
		for j := i + 1; j < len(b.boxes); j++ {
			a, c := b.boxes[i], b.boxes[j]
			overlapX := a.X-minGap < c.X+c.Width && a.X+a.Width+minGap > c.X
			overlapY := a.Y-minGap < c.Y+c.Height && a.Y+a.Height+minGap > c.Y
			if overlapX && overlapY {
				b.t.Fatalf("diagram %q: boxes %q (%v,%v %vx%v) and %q (%v,%v %vx%v) overlap or violate %vpx margin",
					b.diag.Name, a.ID, a.X, a.Y, a.Width, a.Height, c.ID, c.X, c.Y, c.Width, c.Height, minGap)
			}
		}
	}

	if len(b.links) > 0 {
		specs := make([]linklayout.LinkSpec, len(b.links))
		for i, l := range b.links {
			specs[i] = l.spec
		}
		routes := linklayout.OptimizeLinks(linklayout.Problem{
			Boxes:      b.boxes,
			FixedLinks: b.fixedLinks,
			Links:      specs,
		})
		for i, r := range routes {
			b.links[i].apply(r)
		}
	}

	for _, cr := range b.checkedRoutes {
		src := b.boxByID[cr.sourceID]
		dst := b.boxByID[cr.targetID]
		segs, _, _, _ := linklayout.SimulateRoute(src, dst, cr.getRoute(), 8.0)
		for _, seg := range segs {
			for _, bx := range b.boxes {
				if bx.ID == cr.sourceID || bx.ID == cr.targetID {
					if cr.sourceID == cr.targetID && segmentPiercesBox(seg, bx) {
						b.t.Fatalf("diagram %q: self-link %q pierces its own box %q", b.diag.Name, cr.id, bx.ID)
					}
					continue
				}
				if segmentPiercesBox(seg, bx) {
					b.t.Fatalf("diagram %q: link %q pierces non-endpoint box %q (seg=%+v, box=%+v)",
						b.diag.Name, cr.id, bx.ID, seg, bx)
				}
			}
		}
	}
}

func loadParsedGongNotes(t *testing.T) map[string]*gong.GongNote {
	t.Helper()
	gongStage := gong.NewStage("book-notes-loader")
	gong.LoadEmbedded(gongStage, embed_book.GoModelsDir)
	notes := make(map[string]*gong.GongNote)
	for gn := range *gongStage.GetInstancesSet[*gong.GongNote]() {
		notes[gn.Name] = gn
	}
	return notes
}

func TestGenerateBookClassDiagrams(t *testing.T) {
	if os.Getenv("GENERATE_BOOK_DIAGRAMS") != "1" {
		t.Skip("set GENERATE_BOOK_DIAGRAMS=1 to regenerate diagrams_set.go")
	}

	notes := loadParsedGongNotes(t)

	docStage := doc_models.NewStage("book-doc-gen")
	docStage.MetaPackageImports = bookMetaPackageImports()

	pkg := (&doc_models.DiagramPackage{
		Name: "Book DSM Class Diagrams",
	}).Stage(docStage)

	// =========================================================================
	// 01. Book Publication Hierarchy (Overview) — Default Selected View
	// =========================================================================
	d1 := newDiagramBuilder(
		t, docStage, notes,
		"01. Book Publication Hierarchy (Overview)",
		"High-level domain map of dsm/book: Library, DiagramBook, Book, recursive Chapters, Paragraphs, and Images.",
	)
	d1.diag.IsExpanded = true

	d1.addNote("Note01BookHierarchy", 450, 24, 540, 168, "Library", "Book", "Chapter")

	lib1 := d1.addStruct("Library", 88, 240, 290,
		attrDef{"Name", "string"},
		attrDef{"Description", "string"},
		attrDef{"IsRootLibrary", "bool"},
	)
	diag1 := d1.addStruct("DiagramBook", 88, 450, 290,
		attrDef{"Name", "string"},
		attrDef{"IsChecked", "bool"},
		attrDef{"IsEditable_", "bool"},
		attrDef{"IsShowPrefix", "bool"},
	)

	book1 := d1.addStruct("Book", 488, 240, 290,
		attrDef{"Name", "string"},
		attrDef{"Subtitle", "string"},
		attrDef{"Authors", "string"},
		attrDef{"VersionInfo", "string"},
	)

	chap1 := d1.addStruct("Chapter", 888, 290, 300,
		attrDef{"Name", "string"},
		attrDef{"PrefixCode", "string"},
		attrDef{"Summary", "string"},
		attrDef{"ComputedPrefix", "string"},
	)

	para1 := d1.addStruct("Paragraph", 1310, 220, 320,
		attrDef{"Name", "string"},
		attrDef{"Style", "ParagraphStyle"},
		attrDef{"MarkdownText", "string"},
	)
	img1 := d1.addStruct("Image", 1310, 440, 320,
		attrDef{"Name", "string"},
		attrDef{"Caption", "string"},
		attrDef{"Format", "ImageFormat"},
	)

	d1.addNote("Note02NumberingAndViews", 520, 500, 540, 168, "Chapter", "DiagramBook", "Paragraph", "Image")

	d1.addSelfLink(lib1, "SubLibraries", "left", true)
	d1.addStructLink(lib1, "Diagrams", diag1, true)
	d1.addStructLink(lib1, "Books", book1, true)
	d1.addStructLink(lib1, "Images", img1, true)
	d1.addStructLink(book1, "Chapters", chap1, true)
	d1.addSelfLink(chap1, "SubChapters", "top", true)
	d1.addStructLink(chap1, "Paragraphs", para1, true)
	d1.addStructLink(chap1, "Images", img1, true)
	d1.addStructLink(para1, "Images", img1, true)

	d1.finalizeRoutesAndCheckGeometry()

	// =========================================================================
	// 02. Content Authoring, Enums & Publishing
	// =========================================================================
	d2 := newDiagramBuilder(
		t, docStage, notes,
		"02. Content Authoring, Enums & Publishing",
		"Detailed authoring fields of Book, Chapter, Paragraph, and Image alongside ParagraphStyle, ImageFormat, and Markdown/SSG export semantics.",
	)

	d2.addNote("Note04MarkdownAndSSGExport", 88, 24, 540, 168, "Book", "Chapter")
	d2.addNote("Note03ParagraphAndImagePayloads", 820, 24, 540, 168, "Paragraph", "ParagraphStyle", "Image", "ImageFormat")

	book2 := d2.addStruct("Book", 96, 236, 330,
		attrDef{"Name", "string"},
		attrDef{"Subtitle", "string"},
		attrDef{"Authors", "string"},
		attrDef{"VersionInfo", "string"},
		attrDef{"Introduction", "string"},
		attrDef{"LogoSVG", "string"},
	)
	chap2 := d2.addStruct("Chapter", 96, 510, 330,
		attrDef{"Name", "string"},
		attrDef{"PrefixCode", "string"},
		attrDef{"Summary", "string"},
		attrDef{"ComputedPrefix", "string"},
	)

	para2 := d2.addStruct("Paragraph", 570, 236, 360,
		attrDef{"Name", "string"},
		attrDef{"IsShowNameInMarkdown", "bool"},
		attrDef{"Style", "ParagraphStyle"},
		attrDef{"MarkdownText", "string"},
		attrDef{"ComputedPrefix", "string"},
	)
	img2 := d2.addStruct("Image", 570, 500, 360,
		attrDef{"Name", "string"},
		attrDef{"Caption", "string"},
		attrDef{"Format", "ImageFormat"},
		attrDef{"SvgContent", "string"},
		attrDef{"Base64Content", "string"},
		attrDef{"ComputedPrefix", "string"},
	)

	d2.addEnum("ParagraphStyle", 1050, 246, 330,
		"PARA_NORMAL",
		"PARA_CALLOUT_NOTE",
		"PARA_CALLOUT_IMPORTANT",
		"PARA_TABLE",
	)
	d2.addEnum("ImageFormat", 1050, 520, 330,
		"IMAGE_SVG",
		"IMAGE_PNG",
		"IMAGE_JPG",
	)

	d2.addStructLink(book2, "Chapters", chap2, true)
	d2.addSelfLink(chap2, "SubChapters", "left", true)
	d2.addStructLink(chap2, "Paragraphs", para2, true)
	d2.addStructLink(chap2, "Images", img2, true)
	d2.addStructLink(para2, "Images", img2, true)

	d2.finalizeRoutesAndCheckGeometry()

	// =========================================================================
	// 03. Multi-DSM Reverse Interface (IF_to_source)
	// =========================================================================
	d3 := newDiagramBuilder(
		t, docStage, notes,
		"03. Multi-DSM Reverse Interface (IF_to_source)",
		"How Book, Chapter, Paragraph, and Image expose zero-import IF_to_source hooks for composing Multi-DSMs (e.g. dsm/mmp).",
	)

	book3 := d3.addStruct("Book", 96, 40, 350,
		attrDef{"Name", "string"},
		attrDef{"Subtitle", "string"},
		attrDef{"Introduction", "string"},
	)
	chap3 := d3.addStruct("Chapter", 96, 244, 350,
		attrDef{"Name", "string"},
		attrDef{"PrefixCode", "string"},
		attrDef{"Summary", "string"},
	)
	para3 := d3.addStruct("Paragraph", 96, 448, 350,
		attrDef{"Name", "string"},
		attrDef{"Style", "ParagraphStyle"},
		attrDef{"MarkdownText", "string"},
	)
	img3 := d3.addStruct("Image", 96, 652, 350,
		attrDef{"Name", "string"},
		attrDef{"Caption", "string"},
		attrDef{"Format", "ImageFormat"},
		attrDef{"SvgContent", "string"},
	)

	d3.addNote("Note05ZeroImportWeaving", 680, 40, 540, 168, "IF_to_source", "Book", "Chapter")

	ifSrc3 := d3.addInterface("IF_to_source", 760, 336, 380,
		methodDef{"GetName", "GetName() string"},
		methodDef{"GetSourceCounterpartLabel", "GetSourceCounterpartLabel() string"},
		methodDef{"GetRenderedMarkdown", "GetRenderedMarkdown() string"},
		methodDef{"GetRenderedSVG", "GetRenderedSVG() string"},
	)

	d3.addNote("Note06WovenContentAndBadges", 680, 612, 540, 176, "IF_to_source", "Paragraph", "Image")

	d3.addStructLink(book3, "Chapters", chap3, true)
	d3.addStructLink(chap3, "Paragraphs", para3, true)
	d3.addStructLink(para3, "Images", img3, true)
	d3.addStructLink(chap3, "Images", img3, true)

	d3.addInterfaceFieldLink(book3, "IF_to_sources", ifSrc3, true)
	d3.addInterfaceFieldLink(chap3, "IF_to_sources", ifSrc3, true)
	d3.addInterfaceFieldLink(para3, "IF_to_sources", ifSrc3, true)
	d3.addInterfaceFieldLink(img3, "IF_to_sources", ifSrc3, true)

	d3.finalizeRoutesAndCheckGeometry()

	// =========================================================================
	// 04. DiagramBook & Concrete Visual Shapes
	// =========================================================================
	d4 := newDiagramBuilder(
		t, docStage, notes,
		"04. DiagramBook & Concrete Visual Shapes",
		"Concrete DiagramBook SVG canvas, RectShape-backed BookShape/ChapterShape/ParagraphShape/ImageShape wrappers, and their abstract targets.",
	)

	d4.addNote("Note07DiagramBookCanvas", 480, 24, 560, 168,
		"DiagramBook", "BookShape", "ChapterShape", "ParagraphShape", "ImageShape")

	lib4 := d4.addStruct("Library", 48, 228, 360,
		attrDef{"Name", "string"},
		attrDef{"IsRootLibrary", "bool"},
	)
	diag4 := d4.addStruct("DiagramBook", 48, 420, 360,
		attrDef{"Name", "string"},
		attrDef{"IsChecked", "bool"},
		attrDef{"IsEditable_", "bool"},
		attrDef{"IsShowPrefix", "bool"},
		attrDef{"IsShowPivotCorrespondences", "bool"},
		attrDef{"Width", "float64"},
		attrDef{"Height", "float64"},
		attrDef{"DefaultBoxWidth", "float64"},
	)

	bs4 := d4.addStruct("BookShape", 580, 228, 360,
		attrDef{"Name", "string"},
		attrDef{"X", "float64"},
		attrDef{"Y", "float64"},
		attrDef{"Width", "float64"},
		attrDef{"Height", "float64"},
		attrDef{"IsPresentationOverridden", "bool"},
	)
	cs4 := d4.addStruct("ChapterShape", 580, 452, 360,
		attrDef{"Name", "string"},
		attrDef{"X", "float64"},
		attrDef{"Y", "float64"},
		attrDef{"Width", "float64"},
		attrDef{"Height", "float64"},
		attrDef{"IsPresentationOverridden", "bool"},
	)
	ps4 := d4.addStruct("ParagraphShape", 580, 676, 360,
		attrDef{"Name", "string"},
		attrDef{"X", "float64"},
		attrDef{"Y", "float64"},
		attrDef{"Width", "float64"},
		attrDef{"Height", "float64"},
		attrDef{"IsPresentationOverridden", "bool"},
	)
	is4 := d4.addStruct("ImageShape", 580, 900, 360,
		attrDef{"Name", "string"},
		attrDef{"X", "float64"},
		attrDef{"Y", "float64"},
		attrDef{"Width", "float64"},
		attrDef{"Height", "float64"},
		attrDef{"IsPresentationOverridden", "bool"},
	)

	book4 := d4.addStruct("Book", 1100, 260, 320,
		attrDef{"Name", "string"},
		attrDef{"Subtitle", "string"},
	)
	chap4 := d4.addStruct("Chapter", 1100, 484, 320,
		attrDef{"Name", "string"},
		attrDef{"ComputedPrefix", "string"},
	)
	para4 := d4.addStruct("Paragraph", 1100, 708, 320,
		attrDef{"Name", "string"},
		attrDef{"Style", "ParagraphStyle"},
	)
	img4 := d4.addStruct("Image", 1100, 932, 320,
		attrDef{"Name", "string"},
		attrDef{"Format", "ImageFormat"},
	)

	d4.addStructLink(lib4, "Diagrams", diag4, true)
	d4.addStructLink(diag4, "Book_Shapes", bs4, true)
	d4.addStructLink(diag4, "Chapter_Shapes", cs4, true)
	d4.addStructLink(diag4, "Paragraph_Shapes", ps4, true)
	d4.addStructLink(diag4, "Image_Shapes", is4, true)

	d4.addStructLink(bs4, "Book", book4, false)
	d4.addStructLink(cs4, "Chapter", chap4, false)
	d4.addStructLink(ps4, "Paragraph", para4, false)
	d4.addStructLink(is4, "Image", img4, false)

	d4.finalizeRoutesAndCheckGeometry()

	// =========================================================================
	// 05. DiagramBook Inclusion Slices & Semantic Sync
	// =========================================================================
	d5 := newDiagramBuilder(
		t, docStage, notes,
		"05. DiagramBook Inclusion Slices & Semantic Sync",
		"Abstract inclusion slices on DiagramBook synchronized with staged concrete shapes and UX tree checkboxes during enforceSemantic.",
	)

	d5.addNote("Note08SemanticConsistency", 360, 24, 560, 168,
		"DiagramBook", "Book", "Chapter", "Paragraph", "Image")

	lib5 := d5.addStruct("Library", 80, 232, 370,
		attrDef{"Name", "string"},
		attrDef{"Description", "string"},
		attrDef{"IsRootLibrary", "bool"},
	)
	diag5 := d5.addStruct("DiagramBook", 80, 460, 370,
		attrDef{"Name", "string"},
		attrDef{"IsChecked", "bool"},
		attrDef{"IsEditable_", "bool"},
		attrDef{"IsShowPrefix", "bool"},
		attrDef{"IsShowPivotCorrespondences", "bool"},
		attrDef{"IsInAutoLayoutMode", "bool"},
	)

	book5 := d5.addStruct("Book", 700, 232, 340,
		attrDef{"Name", "string"},
		attrDef{"ComputedPrefix", "string"},
	)
	chap5 := d5.addStruct("Chapter", 700, 384, 340,
		attrDef{"Name", "string"},
		attrDef{"ComputedPrefix", "string"},
	)
	para5 := d5.addStruct("Paragraph", 700, 536, 340,
		attrDef{"Name", "string"},
		attrDef{"ComputedPrefix", "string"},
	)
	img5 := d5.addStruct("Image", 700, 688, 340,
		attrDef{"Name", "string"},
		attrDef{"ComputedPrefix", "string"},
	)

	d5.addStructLink(lib5, "Books", book5, true)
	d5.addStructLink(lib5, "Diagrams", diag5, true)
	d5.addStructLink(diag5, "Books", book5, true)
	d5.addStructLink(diag5, "Chapters", chap5, true)
	d5.addStructLink(diag5, "Paragraphs", para5, true)
	d5.addStructLink(diag5, "Images", img5, true)

	d5.finalizeRoutesAndCheckGeometry()

	pkg.Classdiagrams = []*doc_models.Classdiagram{
		d1.diag,
		d2.diag,
		d3.diag,
		d4.diag,
		d5.diag,
	}
	pkg.SelectedClassdiagram = d1.diag

	f, err := os.Create("diagrams_set.go")
	if err != nil {
		t.Fatalf("create diagrams_set.go: %v", err)
	}
	defer f.Close()

	docStage.Marshall(f, "github.com/fullstack-lang/gong/lib/doc/go/models", "diagrams")
}

func TestBookClassDiagramsIntegrity(t *testing.T) {
	mux := http.NewServeMux()
	area := &split.AsSplitArea{Name: "Bottom", Size: 50}

	docStager := prepare.Prepare(
		mux,
		true,
		"github.com/fullstack-lang/gong/dsm/book/go:book-test",
		embed_book.GoModelsDir,
		embed_book.GoDiagramsDir,
		area,
		map[string]int{},
	)
	if docStager == nil {
		t.Fatal("expected non-nil docStager")
	}

	docStage := docStager.GetStage()
	diags := docStage.GetInstancesSorted[*doc_models.Classdiagram]()
	if len(diags) != 5 {
		t.Fatalf("expected 5 class diagrams in book, got %d", len(diags))
	}

	pkgs := docStage.GetInstancesSorted[*doc_models.DiagramPackage]()
	if len(pkgs) != 1 || pkgs[0].SelectedClassdiagram == nil {
		t.Fatalf("expected SelectedClassdiagram to be set")
	}
	if pkgs[0].SelectedClassdiagram.Name != "01. Book Publication Hierarchy (Overview)" {
		t.Fatalf("expected 01 diagram selected by default, got %q", pkgs[0].SelectedClassdiagram.Name)
	}

	totalNotes := 0
	totalEnums := 0
	totalIfaceShapes := 0
	for _, cd := range diags {
		if len(cd.GongStructShapes) == 0 {
			t.Fatalf("diagram %q has 0 GongStructShapes", cd.Name)
		}
		if len(cd.GongNoteShapes) == 0 {
			t.Fatalf("diagram %q has 0 GongNoteShapes", cd.Name)
		}
		totalNotes += len(cd.GongNoteShapes)
		totalEnums += len(cd.GongEnumShapes)
		totalIfaceShapes += len(cd.GongInterfaceShapes)

		// Render each diagram to SVG and verify non-empty rects & links
		pkgs[0].SelectedClassdiagram = cd
		docStage.Commit()
		svgStage := docStager.GetSvgStage()
		if len(*svgStage.GetInstancesSet[*svg.Rect]()) < 5 {
			t.Fatalf("diagram %q rendered too few SVG rects", cd.Name)
		}
		if len(*svgStage.GetInstancesSet[*svg.Link]()) < 5 {
			t.Fatalf("diagram %q rendered too few SVG links", cd.Name)
		}
	}

	if totalNotes != 8 {
		t.Fatalf("expected all 8 GongNoteShapes across the 5 diagrams, got %d", totalNotes)
	}
	if totalEnums != 2 {
		t.Fatalf("expected 2 GongEnumShapes (ParagraphStyle and ImageFormat), got %d", totalEnums)
	}
	if totalIfaceShapes != 1 {
		t.Fatalf("expected 1 GongInterfaceShape (IF_to_source), got %d", totalIfaceShapes)
	}

	// Verify editable mode (embeddedDiagrams=false, which triggers stager.enforceSemantic())
	// preserves every single GongStructShape, AttributeShape, LinkShape, GongInterfaceShape,
	// GongInterfaceMethodShape, GongEnumShape, GongEnumValueShape, GongNoteShape, and GongNoteLinkShape.
	rawStage := doc_models.NewStage("book-raw-count")
	rawStage.MetaPackageImports = bookMetaPackageImports()
	if err := rawStage.ParseAstFile("diagrams_set.go", true); err != nil {
		t.Fatalf("raw ParseAstFile: %v", err)
	}

	rawBytes, err := os.ReadFile("diagrams_set.go")
	if err != nil {
		t.Fatalf("read diagrams_set.go: %v", err)
	}
	tmpDir := t.TempDir()
	if err := os.MkdirAll(tmpDir+"/diagrams", 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(tmpDir+"/diagrams/diagrams_set.go", rawBytes, 0644); err != nil {
		t.Fatalf("write temp diagrams_set.go: %v", err)
	}
	origWD, _ := os.Getwd()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	editMux := http.NewServeMux()
	editArea := &split.AsSplitArea{Name: "BottomEdit", Size: 50}
	editDocStager := prepare.Prepare(
		editMux,
		false,
		"github.com/fullstack-lang/gong/dsm/book/go:book-edit-test",
		embed_book.GoModelsDir,
		embed_book.GoDiagramsDir,
		editArea,
		map[string]int{},
	)
	editStage := editDocStager.GetStage()

	if got, want := len(*editStage.GetInstancesSet[*doc_models.GongStructShape]()), len(*rawStage.GetInstancesSet[*doc_models.GongStructShape]()); got != want || want == 0 {
		t.Fatalf("GongStructShapes after enforceSemantic = %d, want %d", got, want)
	}
	if got, want := len(*editStage.GetInstancesSet[*doc_models.AttributeShape]()), len(*rawStage.GetInstancesSet[*doc_models.AttributeShape]()); got != want || want == 0 {
		t.Fatalf("AttributeShapes after enforceSemantic = %d, want %d", got, want)
	}
	if got, want := len(*editStage.GetInstancesSet[*doc_models.LinkShape]()), len(*rawStage.GetInstancesSet[*doc_models.LinkShape]()); got != want || want == 0 {
		t.Fatalf("LinkShapes after enforceSemantic = %d, want %d", got, want)
	}
	if got, want := len(*editStage.GetInstancesSet[*doc_models.GongInterfaceShape]()), len(*rawStage.GetInstancesSet[*doc_models.GongInterfaceShape]()); got != want || want == 0 {
		t.Fatalf("GongInterfaceShapes after enforceSemantic = %d, want %d", got, want)
	}
	if got, want := len(*editStage.GetInstancesSet[*doc_models.GongInterfaceMethodShape]()), len(*rawStage.GetInstancesSet[*doc_models.GongInterfaceMethodShape]()); got != want || want == 0 {
		t.Fatalf("GongInterfaceMethodShapes after enforceSemantic = %d, want %d", got, want)
	}
	if got, want := len(*editStage.GetInstancesSet[*doc_models.GongEnumShape]()), len(*rawStage.GetInstancesSet[*doc_models.GongEnumShape]()); got != want || want == 0 {
		t.Fatalf("GongEnumShapes after enforceSemantic = %d, want %d", got, want)
	}
	if got, want := len(*editStage.GetInstancesSet[*doc_models.GongEnumValueShape]()), len(*rawStage.GetInstancesSet[*doc_models.GongEnumValueShape]()); got != want || want == 0 {
		t.Fatalf("GongEnumValueShapes after enforceSemantic = %d, want %d", got, want)
	}
	if got, want := len(*editStage.GetInstancesSet[*doc_models.GongNoteShape]()), len(*rawStage.GetInstancesSet[*doc_models.GongNoteShape]()); got != want || want == 0 {
		t.Fatalf("GongNoteShapes after enforceSemantic = %d, want %d", got, want)
	}
	if got, want := len(*editStage.GetInstancesSet[*doc_models.GongNoteLinkShape]()), len(*rawStage.GetInstancesSet[*doc_models.GongNoteLinkShape]()); got != want || want == 0 {
		t.Fatalf("GongNoteLinkShapes after enforceSemantic = %d, want %d", got, want)
	}
}
