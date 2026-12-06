package diagrams_test

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	embed_book "github.com/fullstack-lang/gong/dsm/book/go"
	embed_capture "github.com/fullstack-lang/gong/dsm/capture/go"
	embed_mmp "github.com/fullstack-lang/gong/dsm/mmp/go"
	_ "github.com/fullstack-lang/gong/dsm/mmp/go/models/diagrams"
	gong "github.com/fullstack-lang/gong/go/models"
	doc_models "github.com/fullstack-lang/gong/lib/doc/go/models"
	"github.com/fullstack-lang/gong/lib/doc/go/prepare"
	"github.com/fullstack-lang/gong/lib/svg/go/linklayout"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func mmpMetaPackageImports() []*doc_models.MetaPackageImport {
	return []*doc_models.MetaPackageImport{
		{Alias: "ref_models", Path: "\"github.com/fullstack-lang/gong/dsm/mmp/go/models\""},
		{Alias: "ref_capture", Path: "\"github.com/fullstack-lang/gong/dsm/capture/go/models\""},
		{Alias: "ref_book", Path: "\"github.com/fullstack-lang/gong/dsm/book/go/models\""},
	}
}

type routedLinkUpdater struct {
	spec  linklayout.LinkSpec
	apply func(r linklayout.LinkRoute)
}

type diagramBuilder struct {
	t      *testing.T
	stage  *doc_models.Stage
	diag   *doc_models.Classdiagram
	notes  map[string]*gong.GongNote
	boxes  []linklayout.Box
	boxIDs map[string]bool
	links  []routedLinkUpdater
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
		NodeGongEnumsIsExpanded:      false,
		NodeGongNotesIsExpanded:      true,
	}).Stage(stage)

	return &diagramBuilder{
		t:      t,
		stage:  stage,
		diag:   diag,
		notes:  notes,
		boxIDs: make(map[string]bool),
	}
}

type attrDef struct {
	name     string
	typeName string
}

func (b *diagramBuilder) registerBox(id string, x, y, w, h float64) {
	if b.boxIDs[id] {
		b.t.Fatalf("diagram %q: duplicate box id %q", b.diag.Name, id)
	}
	b.boxIDs[id] = true
	b.boxes = append(b.boxes, linklayout.Box{
		ID:     id,
		X:      x,
		Y:      y,
		Width:  w,
		Height: h,
	})
}

func (b *diagramBuilder) addStruct(pkg, structName string, x, y, w float64, attrs ...attrDef) *doc_models.GongStructShape {
	if pkg == "" {
		pkg = "models"
	}
	h := 64.0 + float64(len(attrs))*20.0
	meta := doc_models.GongStructNameToIdentifierWithPackage(pkg, structName) + "{}"
	sh := (&doc_models.GongStructShape{
		Name:           b.diag.Name + "-" + structName,
		IdentifierMeta: meta,
	}).Stage(b.stage)
	sh.X = x
	sh.Y = y
	sh.Width = w
	sh.Height = h

	for _, a := range attrs {
		attrSh := (&doc_models.AttributeShape{
			Name:           a.name,
			IdentifierMeta: meta + "." + a.name,
			Structname:     structName,
			Fieldtypename:  a.typeName,
		}).Stage(b.stage)
		sh.AttributeShapes = append(sh.AttributeShapes, attrSh)
	}

	b.diag.GongStructShapes = append(b.diag.GongStructShapes, sh)
	b.registerBox(pkg+"."+structName, x, y, w, h)
	return sh
}

type methodDef struct {
	name string
	sig  string
}

func (b *diagramBuilder) addInterface(pkg, ifaceName string, x, y, w float64, methods ...methodDef) *doc_models.GongInterfaceShape {
	if pkg == "" {
		pkg = "models"
	}
	h := 68.0 + float64(len(methods))*20.0
	meta := "new(" + doc_models.GongStructNameToIdentifierWithPackage(pkg, ifaceName) + ")"
	sh := (&doc_models.GongInterfaceShape{
		Name:           b.diag.Name + "-" + ifaceName,
		IdentifierMeta: meta,
	}).Stage(b.stage)
	sh.X = x
	sh.Y = y
	sh.Width = w
	sh.Height = h

	for _, m := range methods {
		ms := (&doc_models.GongInterfaceMethodShape{
			Name:      m.name,
			Signature: m.sig,
		}).Stage(b.stage)
		sh.GongInterfaceMethodShapes = append(sh.GongInterfaceMethodShapes, ms)
	}

	b.diag.GongInterfaceShapes = append(b.diag.GongInterfaceShapes, sh)
	b.registerBox(pkg+"."+ifaceName, x, y, w, h)
	return sh
}

func (b *diagramBuilder) addEnum(pkg, enumName string, x, y, w float64, values ...string) *doc_models.GongEnumShape {
	if pkg == "" {
		pkg = "models"
	}
	h := 64.0 + float64(len(values))*20.0
	meta := "new(" + doc_models.GongStructNameToIdentifierWithPackage(pkg, enumName) + ")"
	sh := (&doc_models.GongEnumShape{
		Name:           b.diag.Name + "-" + enumName,
		IdentifierMeta: meta,
	}).Stage(b.stage)
	sh.X = x
	sh.Y = y
	sh.Width = w
	sh.Height = h

	for _, v := range values {
		vs := (&doc_models.GongEnumValueShape{
			Name:           v,
			IdentifierMeta: doc_models.GongEnumValueToIdentifierMetaWithPackage(pkg, v),
		}).Stage(b.stage)
		sh.GongEnumValueShapes = append(sh.GongEnumValueShapes, vs)
	}

	b.diag.GongEnumShapes = append(b.diag.GongEnumShapes, sh)
	b.registerBox(pkg+"."+enumName, x, y, w, h)
	return sh
}

func (b *diagramBuilder) addNote(noteName string, x, y, w, h float64, targetNames ...string) *doc_models.GongNoteShape {
	gn, ok := b.notes[noteName]
	if !ok {
		b.t.Fatalf("GongNote %q not found in parsed models", noteName)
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
		},
		apply: func(r linklayout.LinkRoute) {
			ls.StartOrientation = doc_models.OrientationType(r.StartOrientation)
			ls.StartRatio = r.StartRatio
			ls.EndOrientation = doc_models.OrientationType(r.EndOrientation)
			ls.EndRatio = r.EndRatio
			ls.CornerOffsetRatio = r.CornerOffsetRatio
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

func (b *diagramBuilder) addImplements(
	src *doc_models.GongStructShape,
	dst *doc_models.GongInterfaceShape,
) *doc_models.ImplementsLinkShape {
	srcName := doc_models.IdentifierMetaToGongStructName(src.IdentifierMeta)
	ifaceName := doc_models.GongInterfaceIdentifierMetaToInterfaceName(dst.IdentifierMeta)

	il := (&doc_models.ImplementsLinkShape{
		Name:                    srcName + " implements " + ifaceName,
		IdentifierMeta:          src.IdentifierMeta,
		InterfaceIdentifierMeta: dst.IdentifierMeta,
		StartOrientation:        doc_models.ORIENTATION_HORIZONTAL,
		StartRatio:              0.5,
		EndOrientation:          doc_models.ORIENTATION_HORIZONTAL,
		EndRatio:                0.5,
		CornerOffsetRatio:       0.5,
	}).Stage(b.stage)
	src.ImplementsLinkShapes = append(src.ImplementsLinkShapes, il)

	srcID := boxKeyFromMeta(src.IdentifierMeta)
	dstID := boxKeyFromMeta(dst.IdentifierMeta)
	id := fmt.Sprintf("impl-%d-%s-%s", len(b.links), srcID, dstID)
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
		},
		apply: func(r linklayout.LinkRoute) {
			il.StartOrientation = doc_models.OrientationType(r.StartOrientation)
			il.StartRatio = r.StartRatio
			il.EndOrientation = doc_models.OrientationType(r.EndOrientation)
			il.EndRatio = r.EndRatio
			il.CornerOffsetRatio = r.CornerOffsetRatio
		},
	})
	return il
}

func (b *diagramBuilder) finalizeRoutesAndCheckGeometry() {
	const minGap = 14.0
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

	if len(b.links) == 0 {
		return
	}
	specs := make([]linklayout.LinkSpec, len(b.links))
	for i, l := range b.links {
		specs[i] = l.spec
	}
	routes := linklayout.OptimizeLinks(linklayout.Problem{
		Boxes: b.boxes,
		Links: specs,
	})
	for i, r := range routes {
		b.links[i].apply(r)
	}
}

func loadParsedGongNotes(t *testing.T) map[string]*gong.GongNote {
	t.Helper()
	gongStage := gong.NewStage("mmp-notes-loader")
	gong.LoadEmbedded(gongStage, embed_mmp.GoModelsDir)
	notes := make(map[string]*gong.GongNote)
	for gn := range *gongStage.GetInstancesSet[*gong.GongNote]() {
		notes[gn.Name] = gn
	}
	return notes
}

func TestGenerateMMPClassDiagrams(t *testing.T) {
	if os.Getenv("GENERATE_MMP_DIAGRAMS") != "1" {
		t.Skip("set GENERATE_MMP_DIAGRAMS=1 to regenerate diagrams_set.go")
	}

	notes := loadParsedGongNotes(t)

	docStage := doc_models.NewStage("mmp-doc-gen")
	docStage.MetaPackageImports = mmpMetaPackageImports()

	pkg := (&doc_models.DiagramPackage{
		Name: "MMP Multi-DSM Class Diagrams",
	}).Stage(docStage)

	// =========================================================================
	// 01. Multi-DSM Architecture & Reverse Interfaces (Default Selected View)
	// =========================================================================
	d1 := newDiagramBuilder(
		t, docStage, notes,
		"01. Multi-DSM Architecture & Reverse Interfaces",
		"Overview of how dsm/mmp composes autonomous dsm/capture and dsm/book models via forward typed pointers and zero-import reverse interfaces.",
	)
	d1.diag.IsExpanded = true

	d1.addNote("Note01MultiDSMPivot", 530, 24, 520, 156, "Library", "ContentCorrespondence", "DiagramCorrespondence")

	lib1 := d1.addStruct("models", "Library", 630, 214, 320,
		attrDef{"Name", "string"},
		attrDef{"IsRootLibrary", "bool"},
	)
	cc1 := d1.addStruct("models", "ContentCorrespondence", 605, 376, 370,
		attrDef{"Name", "string"},
		attrDef{"Role", "InclusionRole"},
		attrDef{"Rationale", "string"},
	)
	dc1 := d1.addStruct("models", "DiagramCorrespondence", 605, 560, 370,
		attrDef{"Name", "string"},
		attrDef{"CaptionOverride", "string"},
	)

	// Left column: dsm/capture autonomous domain & reverse interface
	capSt1 := d1.addStruct("capture", "Stakeholder", 48, 214, 340,
		attrDef{"Name", "string"},
		attrDef{"IDAirbus", "string"},
	)
	capCn1 := d1.addStruct("capture", "Concern", 48, 376, 340,
		attrDef{"Name", "string"},
		attrDef{"Priority", "Priority"},
	)
	capDiag1 := d1.addStruct("capture", "Diagram", 48, 560, 340,
		attrDef{"Name", "string"},
		attrDef{"IsShowPivotCorrespondences", "bool"},
	)
	ifCap1 := d1.addInterface("capture", "IF_to_book_correspondence", 48, 750, 340,
		methodDef{"GetName", "GetName() string"},
		methodDef{"GetBookCounterpartLabel", "GetBookCounterpartLabel() string"},
	)

	// Right column: dsm/book autonomous publication & reverse interface
	bkBook1 := d1.addStruct("book", "Book", 1190, 170, 350,
		attrDef{"Name", "string"},
		attrDef{"Subtitle", "string"},
	)
	bkChap1 := d1.addStruct("book", "Chapter", 1190, 315, 350,
		attrDef{"Name", "string"},
		attrDef{"PrefixCode", "string"},
	)
	bkPara1 := d1.addStruct("book", "Paragraph", 1190, 460, 350,
		attrDef{"Name", "string"},
		attrDef{"Style", "ParagraphStyle"},
	)
	bkImg1 := d1.addStruct("book", "Image", 1190, 605, 350,
		attrDef{"Name", "string"},
		attrDef{"Format", "ImageFormat"},
	)
	ifBook1 := d1.addInterface("book", "IF_to_source", 1190, 750, 350,
		methodDef{"GetName", "GetName() string"},
		methodDef{"GetSourceCounterpartLabel", "GetSourceCounterpartLabel() string"},
		methodDef{"GetRenderedMarkdown", "GetRenderedMarkdown() string"},
		methodDef{"GetRenderedSVG", "GetRenderedSVG() string"},
	)

	d1.addNote("Note02ReverseInterfaces", 530, 750, 520, 156, "IF_to_book_correspondence", "IF_to_source")

	d1.addStructLink(lib1, "ContentCorrespondences", cc1, true)
	d1.addStructLink(lib1, "DiagramCorrespondences", dc1, true)

	d1.addStructLink(cc1, "CaptureStakeholders", capSt1, true)
	d1.addStructLink(cc1, "CaptureConcerns", capCn1, true)
	d1.addStructLink(dc1, "CaptureDiagrams", capDiag1, true)

	d1.addStructLink(cc1, "TargetBooks", bkBook1, true)
	d1.addStructLink(cc1, "TargetChapters", bkChap1, true)
	d1.addStructLink(cc1, "TargetParagraphs", bkPara1, true)
	d1.addStructLink(dc1, "TargetChapters", bkChap1, true)
	d1.addStructLink(dc1, "TargetImages", bkImg1, true)

	d1.addImplements(cc1, ifCap1)
	d1.addImplements(dc1, ifCap1)
	d1.addImplements(cc1, ifBook1)
	d1.addImplements(dc1, ifBook1)

	d1.addInterfaceFieldLink(capSt1, "IF_to_book_correspondences", ifCap1, true)
	d1.addInterfaceFieldLink(capCn1, "IF_to_book_correspondences", ifCap1, true)
	d1.addInterfaceFieldLink(capDiag1, "IF_to_book_correspondences", ifCap1, true)

	d1.addInterfaceFieldLink(bkPara1, "IF_to_sources", ifBook1, true)
	d1.addInterfaceFieldLink(bkImg1, "IF_to_sources", ifBook1, true)

	d1.finalizeRoutesAndCheckGeometry()

	// =========================================================================
	// 02. ContentCorrespondence & Capture-to-Book Weaving
	// =========================================================================
	d2 := newDiagramBuilder(
		t, docStage, notes,
		"02. ContentCorrespondence & Capture-to-Book Weaving",
		"Detailed domain model of ContentCorrespondence, InclusionRole, all seven Capture input concepts, and structured Markdown weaving into Book targets.",
	)

	// Left column: all 7 Capture pivot concepts
	capSt2 := d2.addStruct("capture", "Stakeholder", 48, 36, 310,
		attrDef{"Name", "string"},
		attrDef{"IDAirbus", "string"},
	)
	capCn2 := d2.addStruct("capture", "Concern", 48, 170, 310,
		attrDef{"Name", "string"},
		attrDef{"Priority", "Priority"},
	)
	capDl2 := d2.addStruct("capture", "Deliverable", 48, 304, 310,
		attrDef{"Name", "string"},
		attrDef{"Description", "string"},
	)
	capRq2 := d2.addStruct("capture", "Requirement", 48, 438, 310,
		attrDef{"Name", "string"},
	)
	capVw2 := d2.addStruct("capture", "View", 48, 552, 310,
		attrDef{"Name", "string"},
		attrDef{"Description", "string"},
	)
	capCp2 := d2.addStruct("capture", "Concept", 48, 686, 310,
		attrDef{"Name", "string"},
	)
	capNt2 := d2.addStruct("capture", "Note", 48, 800, 310,
		attrDef{"Name", "string"},
	)
	d2.addEnum("models", "MmpLanguage", 48, 930, 310,
		"LANG_EN",
		"LANG_FR",
	)

	// Center column: Library, CaptureConceptSet, ContentCorrespondence, InclusionRole, CaptureConceptKind, Note03
	lib2 := d2.addStruct("models", "Library", 570, 36, 360,
		attrDef{"Name", "string"},
		attrDef{"Description", "string"},
		attrDef{"Language", "MmpLanguage"},
	)
	cs2 := d2.addStruct("models", "CaptureConceptSet", 570, 196, 360,
		attrDef{"Name", "string"},
		attrDef{"Kind", "CaptureConceptKind"},
	)
	cc2 := d2.addStruct("models", "ContentCorrespondence", 570, 348, 360,
		attrDef{"Name", "string"},
		attrDef{"Role", "InclusionRole"},
		attrDef{"Rationale", "string"},
	)
	d2.addEnum("models", "InclusionRole", 570, 538, 360,
		"ROLE_ADDRESSES",
		"ROLE_SPECIFIES_TABLE",
		"ROLE_DEFINES_VIEWPOINT",
		"ROLE_SUMMARIZES",
	)
	d2.addEnum("models", "CaptureConceptKind", 570, 732, 360,
		"CONCEPT_STAKEHOLDERS",
		"CONCEPT_CONCERNS",
		"CONCEPT_DELIVERABLES",
		"CONCEPT_VIEWS",
		"CONCEPT_CONCEPTS",
		"CONCEPT_REQUIREMENTS",
		"CONCEPT_NOTES",
		"CONCEPT_DIAGRAMS",
	)
	d2.addNote("Note03ContentWeaving", 510, 1040, 480, 170, "ContentCorrespondence", "CaptureConceptSet", "CaptureConceptKind", "InclusionRole")

	// Right column: Book, Chapter, Paragraph, Note04
	bkBook2 := d2.addStruct("book", "Book", 1150, 120, 350,
		attrDef{"Name", "string"},
		attrDef{"Subtitle", "string"},
	)
	bkChap2 := d2.addStruct("book", "Chapter", 1150, 304, 350,
		attrDef{"Name", "string"},
		attrDef{"PrefixCode", "string"},
	)
	bkPara2 := d2.addStruct("book", "Paragraph", 1150, 488, 350,
		attrDef{"Name", "string"},
		attrDef{"Style", "ParagraphStyle"},
	)
	d2.addNote("Note04MarkdownProjection", 1080, 686, 490, 178, "ContentCorrespondence", "Paragraph", "Chapter")

	d2.addStructLink(lib2, "CaptureConceptSets", cs2, true)
	d2.addStructLink(lib2, "ContentCorrespondences", cc2, true)
	d2.addStructLink(cc2, "CaptureConceptSets", cs2, true)
	d2.addStructLink(cc2, "CaptureStakeholders", capSt2, true)
	d2.addStructLink(cc2, "CaptureConcerns", capCn2, true)
	d2.addStructLink(cc2, "CaptureDeliverables", capDl2, true)
	d2.addStructLink(cc2, "CaptureRequirements", capRq2, true)
	d2.addStructLink(cc2, "CaptureViews", capVw2, true)
	d2.addStructLink(cc2, "CaptureConcepts", capCp2, true)
	d2.addStructLink(cc2, "CaptureNotes", capNt2, true)

	d2.addStructLink(cc2, "TargetBooks", bkBook2, true)
	d2.addStructLink(cc2, "TargetChapters", bkChap2, true)
	d2.addStructLink(cc2, "TargetParagraphs", bkPara2, true)
	d2.addStructLink(bkBook2, "Chapters", bkChap2, true)
	d2.addStructLink(bkChap2, "Paragraphs", bkPara2, true)

	d2.finalizeRoutesAndCheckGeometry()

	// =========================================================================
	// 03. DiagramCorrespondence & Live SVG Figures
	// =========================================================================
	d3 := newDiagramBuilder(
		t, docStage, notes,
		"03. DiagramCorrespondence & Live SVG Figures",
		"How DiagramCorrespondence renders live Capture SVG views into Book Images and Chapters during RefreshViews and ExportBookWebsite.",
	)

	d3.addNote("Note05DiagramSVGWeaving", 500, 28, 520, 162, "DiagramCorrespondence", "Diagram", "Image")

	capDiag3 := d3.addStruct("capture", "Diagram", 56, 250, 340,
		attrDef{"Name", "string"},
		attrDef{"Width", "float64"},
		attrDef{"Height", "float64"},
	)
	ifCap3 := d3.addInterface("capture", "IF_to_book_correspondence", 56, 480, 340,
		methodDef{"GetName", "GetName() string"},
		methodDef{"GetBookCounterpartLabel", "GetBookCounterpartLabel() string"},
	)

	lib3 := d3.addStruct("models", "Library", 580, 224, 360,
		attrDef{"Name", "string"},
	)
	dc3 := d3.addStruct("models", "DiagramCorrespondence", 580, 366, 360,
		attrDef{"Name", "string"},
		attrDef{"CaptionOverride", "string"},
	)
	d3.addEnum("book", "ImageFormat", 580, 540, 360,
		"IMAGE_SVG",
		"IMAGE_PNG",
		"IMAGE_JPG",
	)

	bkChap3 := d3.addStruct("book", "Chapter", 1140, 190, 350,
		attrDef{"Name", "string"},
		attrDef{"PrefixCode", "string"},
	)
	bkImg3 := d3.addStruct("book", "Image", 1140, 352, 350,
		attrDef{"Name", "string"},
		attrDef{"Caption", "string"},
		attrDef{"Format", "ImageFormat"},
		attrDef{"SvgContent", "string"},
	)
	ifBook3 := d3.addInterface("book", "IF_to_source", 1140, 560, 350,
		methodDef{"GetName", "GetName() string"},
		methodDef{"GetSourceCounterpartLabel", "GetSourceCounterpartLabel() string"},
		methodDef{"GetRenderedMarkdown", "GetRenderedMarkdown() string"},
		methodDef{"GetRenderedSVG", "GetRenderedSVG() string"},
	)

	d3.addStructLink(lib3, "DiagramCorrespondences", dc3, true)
	d3.addStructLink(dc3, "CaptureDiagrams", capDiag3, true)
	d3.addStructLink(dc3, "TargetChapters", bkChap3, true)
	d3.addStructLink(dc3, "TargetImages", bkImg3, true)
	d3.addStructLink(bkChap3, "Images", bkImg3, true)

	d3.addImplements(dc3, ifCap3)
	d3.addImplements(dc3, ifBook3)
	d3.addInterfaceFieldLink(capDiag3, "IF_to_book_correspondences", ifCap3, true)
	d3.addInterfaceFieldLink(bkImg3, "IF_to_sources", ifBook3, true)

	d3.finalizeRoutesAndCheckGeometry()

	// =========================================================================
	// 04. DiagramMmp & Capture Endpoint Shapes
	// =========================================================================
	d4 := newDiagramBuilder(
		t, docStage, notes,
		"04. DiagramMmp & Capture Endpoint Shapes",
		"Concrete DiagramMmp correspondence canvas, center correspondence shapes, and the eight left-column Capture endpoint proxy shapes.",
	)

	d4.addNote("Note06DiagramMmpCaptureShapes", 480, 24, 540, 162,
		"DiagramMmp", "ContentCorrespondenceShape", "DiagramCorrespondenceShape", "CaptureConceptSetShape", "CaptureStakeholderShape", "CaptureDiagramShape")

	lib4 := d4.addStruct("models", "Library", 48, 214, 330,
		attrDef{"Name", "string"},
	)
	dm4 := d4.addStruct("models", "DiagramMmp", 48, 356, 330,
		attrDef{"Name", "string"},
		attrDef{"IsChecked", "bool"},
		attrDef{"IsEditable_", "bool"},
		attrDef{"Width", "float64"},
		attrDef{"Height", "float64"},
	)
	ccs4 := d4.addStruct("models", "ContentCorrespondenceShape", 48, 1186, 330,
		attrDef{"X", "float64"},
		attrDef{"Y", "float64"},
	)
	dcs4 := d4.addStruct("models", "DiagramCorrespondenceShape", 48, 1324, 330,
		attrDef{"X", "float64"},
		attrDef{"Y", "float64"},
	)

	shCS4 := d4.addStruct("models", "CaptureConceptSetShape", 580, 214, 330, attrDef{"X", "float64"})
	shSt4 := d4.addStruct("models", "CaptureStakeholderShape", 580, 320, 330, attrDef{"X", "float64"})
	shCn4 := d4.addStruct("models", "CaptureConcernShape", 580, 426, 330, attrDef{"X", "float64"})
	shDl4 := d4.addStruct("models", "CaptureDeliverableShape", 580, 532, 330, attrDef{"X", "float64"})
	shRq4 := d4.addStruct("models", "CaptureRequirementShape", 580, 638, 330, attrDef{"X", "float64"})
	shVw4 := d4.addStruct("models", "CaptureViewShape", 580, 744, 330, attrDef{"X", "float64"})
	shCp4 := d4.addStruct("models", "CaptureConceptShape", 580, 850, 330, attrDef{"X", "float64"})
	shNt4 := d4.addStruct("models", "CaptureNoteShape", 580, 956, 330, attrDef{"X", "float64"})
	shDg4 := d4.addStruct("models", "CaptureDiagramShape", 580, 1062, 330, attrDef{"X", "float64"})

	cc4 := d4.addStruct("models", "ContentCorrespondence", 580, 1186, 330, attrDef{"Name", "string"}, attrDef{"Role", "InclusionRole"})
	dc4 := d4.addStruct("models", "DiagramCorrespondence", 580, 1324, 330, attrDef{"Name", "string"}, attrDef{"CaptionOverride", "string"})

	cs4 := d4.addStruct("models", "CaptureConceptSet", 1110, 200, 310, attrDef{"Name", "string"}, attrDef{"Kind", "CaptureConceptKind"})
	capSt4 := d4.addStruct("capture", "Stakeholder", 1110, 320, 310, attrDef{"Name", "string"})
	capCn4 := d4.addStruct("capture", "Concern", 1110, 426, 310, attrDef{"Name", "string"})
	capDl4 := d4.addStruct("capture", "Deliverable", 1110, 532, 310, attrDef{"Name", "string"})
	capRq4 := d4.addStruct("capture", "Requirement", 1110, 638, 310, attrDef{"Name", "string"})
	capVw4 := d4.addStruct("capture", "View", 1110, 744, 310, attrDef{"Name", "string"})
	capCp4 := d4.addStruct("capture", "Concept", 1110, 850, 310, attrDef{"Name", "string"})
	capNt4 := d4.addStruct("capture", "Note", 1110, 956, 310, attrDef{"Name", "string"})
	capDg4 := d4.addStruct("capture", "Diagram", 1110, 1062, 310, attrDef{"Name", "string"})

	d4.addStructLink(lib4, "Diagrams", dm4, true)
	d4.addStructLink(dm4, "ContentCorrespondence_Shapes", ccs4, true)
	d4.addStructLink(dm4, "DiagramCorrespondence_Shapes", dcs4, true)
	d4.addStructLink(ccs4, "ContentCorrespondence", cc4, false)
	d4.addStructLink(dcs4, "DiagramCorrespondence", dc4, false)

	d4.addStructLink(dm4, "CaptureConceptSet_Shapes", shCS4, true)
	d4.addStructLink(dm4, "CaptureStakeholder_Shapes", shSt4, true)
	d4.addStructLink(dm4, "CaptureConcern_Shapes", shCn4, true)
	d4.addStructLink(dm4, "CaptureDeliverable_Shapes", shDl4, true)
	d4.addStructLink(dm4, "CaptureRequirement_Shapes", shRq4, true)
	d4.addStructLink(dm4, "CaptureView_Shapes", shVw4, true)
	d4.addStructLink(dm4, "CaptureConcept_Shapes", shCp4, true)
	d4.addStructLink(dm4, "CaptureNote_Shapes", shNt4, true)
	d4.addStructLink(dm4, "CaptureDiagram_Shapes", shDg4, true)

	d4.addStructLink(shCS4, "CaptureConceptSet", cs4, false)
	d4.addStructLink(shSt4, "Stakeholder", capSt4, false)
	d4.addStructLink(shCn4, "Concern", capCn4, false)
	d4.addStructLink(shDl4, "Deliverable", capDl4, false)
	d4.addStructLink(shRq4, "Requirement", capRq4, false)
	d4.addStructLink(shVw4, "View", capVw4, false)
	d4.addStructLink(shCp4, "Concept", capCp4, false)
	d4.addStructLink(shNt4, "Note", capNt4, false)
	d4.addStructLink(shDg4, "Diagram", capDg4, false)

	d4.finalizeRoutesAndCheckGeometry()

	// =========================================================================
	// 05. DiagramMmp & Book Endpoint Shapes
	// =========================================================================
	d5 := newDiagramBuilder(
		t, docStage, notes,
		"05. DiagramMmp & Book Endpoint Shapes",
		"Concrete DiagramMmp right-column Book target proxy shapes (Book, Chapter, Paragraph, Image) alongside center correspondence shapes.",
	)

	d5.addNote("Note07DiagramMmpBookShapes", 480, 24, 540, 162,
		"DiagramMmp", "BookTargetBookShape", "BookTargetChapterShape", "BookTargetParagraphShape", "BookTargetImageShape")

	dm5 := d5.addStruct("models", "DiagramMmp", 48, 224, 340,
		attrDef{"Name", "string"},
		attrDef{"IsChecked", "bool"},
		attrDef{"Width", "float64"},
		attrDef{"Height", "float64"},
		attrDef{"DefaultBoxWidth", "float64"},
	)
	ccs5 := d5.addStruct("models", "ContentCorrespondenceShape", 48, 784, 340,
		attrDef{"X", "float64"},
		attrDef{"Y", "float64"},
	)
	dcs5 := d5.addStruct("models", "DiagramCorrespondenceShape", 48, 922, 340,
		attrDef{"X", "float64"},
		attrDef{"Y", "float64"},
	)

	shBk5 := d5.addStruct("models", "BookTargetBookShape", 580, 224, 340,
		attrDef{"X", "float64"},
		attrDef{"Y", "float64"},
	)
	shCh5 := d5.addStruct("models", "BookTargetChapterShape", 580, 362, 340,
		attrDef{"X", "float64"},
		attrDef{"Y", "float64"},
	)
	shPa5 := d5.addStruct("models", "BookTargetParagraphShape", 580, 500, 340,
		attrDef{"X", "float64"},
		attrDef{"Y", "float64"},
	)
	shIm5 := d5.addStruct("models", "BookTargetImageShape", 580, 638, 340,
		attrDef{"X", "float64"},
		attrDef{"Y", "float64"},
	)
	cc5 := d5.addStruct("models", "ContentCorrespondence", 580, 784, 340,
		attrDef{"Name", "string"},
		attrDef{"Role", "InclusionRole"},
	)
	dc5 := d5.addStruct("models", "DiagramCorrespondence", 580, 922, 340,
		attrDef{"Name", "string"},
		attrDef{"CaptionOverride", "string"},
	)

	bkBook5 := d5.addStruct("book", "Book", 1120, 224, 340,
		attrDef{"Name", "string"},
		attrDef{"Subtitle", "string"},
	)
	bkChap5 := d5.addStruct("book", "Chapter", 1120, 362, 340,
		attrDef{"Name", "string"},
		attrDef{"PrefixCode", "string"},
	)
	bkPara5 := d5.addStruct("book", "Paragraph", 1120, 500, 340,
		attrDef{"Name", "string"},
		attrDef{"Style", "ParagraphStyle"},
	)
	bkImg5 := d5.addStruct("book", "Image", 1120, 638, 340,
		attrDef{"Name", "string"},
		attrDef{"Format", "ImageFormat"},
	)

	d5.addStructLink(dm5, "BookTargetBook_Shapes", shBk5, true)
	d5.addStructLink(dm5, "BookTargetChapter_Shapes", shCh5, true)
	d5.addStructLink(dm5, "BookTargetParagraph_Shapes", shPa5, true)
	d5.addStructLink(dm5, "BookTargetImage_Shapes", shIm5, true)
	d5.addStructLink(dm5, "ContentCorrespondence_Shapes", ccs5, true)
	d5.addStructLink(dm5, "DiagramCorrespondence_Shapes", dcs5, true)

	d5.addStructLink(shBk5, "Book", bkBook5, false)
	d5.addStructLink(shCh5, "Chapter", bkChap5, false)
	d5.addStructLink(shPa5, "Paragraph", bkPara5, false)
	d5.addStructLink(shIm5, "Image", bkImg5, false)
	d5.addStructLink(ccs5, "ContentCorrespondence", cc5, false)
	d5.addStructLink(dcs5, "DiagramCorrespondence", dc5, false)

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

func TestMMPClassDiagramsIntegrity(t *testing.T) {
	mux := http.NewServeMux()
	area := &split.AsSplitArea{Name: "Bottom", Size: 50}

	docStager := prepare.PrepareStageSet(
		mux,
		true,
		"github.com/fullstack-lang/gong/dsm/mmp/go:mmp-test",
		mmpMetaPackageImports(),
		embed_mmp.GoModelsDir,
		embed_mmp.GoDiagramsDir,
		area,
		map[string]int{},
		prepare.EmbeddedModelPackage{PkgPath: "github.com/fullstack-lang/gong/dsm/capture/go/models", GoModelsDir: embed_capture.GoModelsDir},
		prepare.EmbeddedModelPackage{PkgPath: "github.com/fullstack-lang/gong/dsm/book/go/models", GoModelsDir: embed_book.GoModelsDir},
	)
	if docStager == nil {
		t.Fatal("expected non-nil docStager")
	}

	docStage := docStager.GetStage()
	diags := docStage.GetInstancesSorted[*doc_models.Classdiagram]()
	if len(diags) != 5 {
		t.Fatalf("expected 5 class diagrams in mmp, got %d", len(diags))
	}

	pkgs := docStage.GetInstancesSorted[*doc_models.DiagramPackage]()
	if len(pkgs) != 1 || pkgs[0].SelectedClassdiagram == nil {
		t.Fatalf("expected SelectedClassdiagram to be set")
	}
	if pkgs[0].SelectedClassdiagram.Name != "01. Multi-DSM Architecture & Reverse Interfaces" {
		t.Fatalf("expected 01 diagram selected by default, got %q", pkgs[0].SelectedClassdiagram.Name)
	}

	totalNotes := 0
	totalIfaceShapes := 0
	totalImplLinks := 0
	for _, cd := range diags {
		if len(cd.GongStructShapes) == 0 {
			t.Fatalf("diagram %q has 0 GongStructShapes", cd.Name)
		}
		if len(cd.GongNoteShapes) == 0 {
			t.Fatalf("diagram %q has 0 GongNoteShapes", cd.Name)
		}
		totalNotes += len(cd.GongNoteShapes)
		totalIfaceShapes += len(cd.GongInterfaceShapes)
		for _, gs := range cd.GongStructShapes {
			totalImplLinks += len(gs.ImplementsLinkShapes)
		}

		// Render each diagram to SVG and verify non-empty rects & links
		pkgs[0].SelectedClassdiagram = cd
		docStage.Commit()
		svgStage := docStager.GetSvgStage()
		if len(*svgStage.GetInstancesSet[*svg.Rect]()) < 5 {
			t.Fatalf("diagram %q rendered too few SVG rects", cd.Name)
		}
		if len(*svgStage.GetInstancesSet[*svg.Link]()) < 4 {
			t.Fatalf("diagram %q rendered too few SVG links", cd.Name)
		}
	}

	if totalNotes != 7 {
		t.Fatalf("expected all 7 GongNoteShapes across the 5 diagrams, got %d", totalNotes)
	}
	if totalIfaceShapes != 4 {
		t.Fatalf("expected 4 GongInterfaceShapes across diagrams 01 and 03, got %d", totalIfaceShapes)
	}
	if totalImplLinks != 6 {
		t.Fatalf("expected 6 ImplementsLinkShapes across diagrams 01 and 03, got %d", totalImplLinks)
	}

	// Verify editable mode (embeddedDiagrams=false, which triggers stager.enforceSemantic())
	// preserves every single LinkShape, AttributeShape, GongInterfaceShape, ImplementsLinkShape, and GongNoteShape
	rawStage := doc_models.NewStage("mmp-raw-count")
	rawStage.MetaPackageImports = mmpMetaPackageImports()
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
	editDocStager := prepare.PrepareStageSet(
		editMux,
		false,
		"github.com/fullstack-lang/gong/dsm/mmp/go:mmp-edit-test",
		mmpMetaPackageImports(),
		embed_mmp.GoModelsDir,
		embed_mmp.GoDiagramsDir,
		editArea,
		map[string]int{},
		prepare.EmbeddedModelPackage{PkgPath: "github.com/fullstack-lang/gong/dsm/capture/go/models", GoModelsDir: embed_capture.GoModelsDir},
		prepare.EmbeddedModelPackage{PkgPath: "github.com/fullstack-lang/gong/dsm/book/go/models", GoModelsDir: embed_book.GoModelsDir},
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
	if got, want := len(*editStage.GetInstancesSet[*doc_models.ImplementsLinkShape]()), len(*rawStage.GetInstancesSet[*doc_models.ImplementsLinkShape]()); got != want || want == 0 {
		t.Fatalf("ImplementsLinkShapes after enforceSemantic = %d, want %d", got, want)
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
