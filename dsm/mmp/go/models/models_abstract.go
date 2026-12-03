package models

import (
	"fmt"
	"strings"

	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
)

// InclusionRole characterizes how Capture stakeholder/architecture needs are woven into Book sections.
type InclusionRole string

const (
	ROLE_ADDRESSES         InclusionRole = "Addresses"
	ROLE_SPECIFIES_TABLE   InclusionRole = "SpecifiesTable"
	ROLE_DEFINES_VIEWPOINT InclusionRole = "DefinesViewpoint"
	ROLE_SUMMARIZES        InclusionRole = "Summarizes"
)

// ContentCorrespondence establishes a typed Multi-DSM correspondence between Capture
// stakeholder/modelling need elements and Book publication targets (Book, Chapter, Paragraph).
//
// It satisfies both capture.IF_to_book_correspondence and book.IF_to_source without circular imports.
//
// gong:export
type ContentCorrespondence struct {
	//gong:text width:350 height:80
	Name string

	Role InclusionRole

	//gong:text width:400 height:110
	Rationale string

	// Capture-side pivot concepts
	CaptureStakeholders []*capture.Stakeholder
	CaptureConcerns     []*capture.Concern
	CaptureDeliverables []*capture.Deliverable
	CaptureRequirements []*capture.Requirement
	CaptureViews        []*capture.View
	CaptureConcepts     []*capture.Concept
	CaptureNotes        []*capture.Note

	// Book-side pivot concepts
	TargetBooks      []*book.Book
	TargetChapters   []*book.Chapter
	TargetParagraphs []*book.Paragraph

	LibraryAbstractFields
	AbstractTypeFields
}

var (
	_ AbstractType                      = (*ContentCorrespondence)(nil)
	_ capture.IF_to_book_correspondence = (*ContentCorrespondence)(nil)
	_ book.IF_to_source                 = (*ContentCorrespondence)(nil)
)

func (c *ContentCorrespondence) GetBookCounterpartLabel() string {
	if c == nil {
		return ""
	}
	var names []string
	for _, p := range c.TargetParagraphs {
		if p != nil && p.Name != "" {
			names = append(names, p.Name)
		}
	}
	for _, ch := range c.TargetChapters {
		if ch != nil && ch.Name != "" {
			lbl := ch.Name
			if ch.GetComputedPrefix() != "" {
				lbl = "Ch " + ch.GetComputedPrefix() + " " + ch.Name
			}
			names = append(names, lbl)
		}
	}
	if len(names) == 0 {
		for _, b := range c.TargetBooks {
			if b != nil && b.Name != "" {
				names = append(names, b.Name)
			}
		}
	}
	if len(names) > 0 {
		return strings.Join(names, ", ")
	}
	return c.Name
}

func (c *ContentCorrespondence) GetSourceCounterpartLabel() string {
	if c == nil {
		return ""
	}
	var names []string
	appendUnique := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		for _, existing := range names {
			if existing == s {
				return
			}
		}
		names = append(names, s)
	}
	for _, st := range c.CaptureStakeholders {
		if st != nil {
			appendUnique(st.Name)
		}
	}
	for _, cn := range c.CaptureConcerns {
		if cn != nil {
			appendUnique(cn.Name)
		}
	}
	for _, dl := range c.CaptureDeliverables {
		if dl != nil {
			appendUnique(dl.Name)
		}
	}
	for _, vw := range c.CaptureViews {
		if vw != nil {
			appendUnique(vw.Name)
		}
	}
	for _, cp := range c.CaptureConcepts {
		if cp != nil {
			appendUnique(cp.Name)
		}
	}
	for _, rq := range c.CaptureRequirements {
		if rq != nil {
			appendUnique(rq.Name)
		}
	}
	for _, nt := range c.CaptureNotes {
		if nt != nil {
			appendUnique(nt.Name)
		}
	}
	if len(names) > 0 {
		return strings.Join(names, ", ")
	}
	return c.Name
}

func escapeMDTableCell(s string) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\n", " ")
	return strings.ReplaceAll(s, "|", "\\|")
}

// GetRenderedMarkdown formats the linked Capture elements as structured Markdown tables/lists
// for automatic inclusion when dsm/book publishes its static website via lib/ssg.
func (c *ContentCorrespondence) GetRenderedMarkdown() string {
	if c == nil {
		return ""
	}
	var md strings.Builder

	if len(c.CaptureStakeholders) > 0 {
		md.WriteString("#### Stakeholders\n\n")
		md.WriteString("| ID | Stakeholder | Description |\n|---|---|---|\n")
		for _, s := range c.CaptureStakeholders {
			if s == nil {
				continue
			}
			md.WriteString(fmt.Sprintf("| %s | **%s** | %s |\n",
				escapeMDTableCell(s.IDAirbus),
				escapeMDTableCell(s.Name),
				escapeMDTableCell(s.Description),
			))
		}
		md.WriteString("\n")
	}

	if len(c.CaptureConcerns) > 0 {
		md.WriteString("#### Stakeholder Concerns\n\n")
		md.WriteString("| ID | Priority | Concern | Description |\n|---|---|---|---|\n")
		for _, cn := range c.CaptureConcerns {
			if cn == nil {
				continue
			}
			md.WriteString(fmt.Sprintf("| %s | %s | **%s** | %s |\n",
				escapeMDTableCell(cn.IDAirbus),
				escapeMDTableCell(string(cn.Priority)),
				escapeMDTableCell(cn.Name),
				escapeMDTableCell(cn.Description),
			))
		}
		md.WriteString("\n")
	}

	if len(c.CaptureViews) > 0 {
		md.WriteString("#### Modelling Views\n\n")
		md.WriteString("| View | Description | Concepts |\n|---|---|---|\n")
		for _, vw := range c.CaptureViews {
			if vw == nil {
				continue
			}
			var cpts []string
			for _, cp := range vw.Concepts {
				if cp != nil && cp.Name != "" {
					cpts = append(cpts, cp.Name)
				}
			}
			md.WriteString(fmt.Sprintf("| **%s** | %s | %s |\n",
				escapeMDTableCell(vw.Name),
				escapeMDTableCell(vw.Description),
				escapeMDTableCell(strings.Join(cpts, ", ")),
			))
		}
		md.WriteString("\n")
	}

	if len(c.CaptureConcepts) > 0 {
		md.WriteString("#### Modelling Concepts\n\n")
		for _, cp := range c.CaptureConcepts {
			if cp == nil {
				continue
			}
			md.WriteString("- **" + strings.TrimSpace(cp.Name) + "**\n")
		}
		md.WriteString("\n")
	}

	if len(c.CaptureDeliverables) > 0 {
		md.WriteString("#### Deliverables\n\n")
		md.WriteString("| Deliverable | Description |\n|---|---|\n")
		for _, dl := range c.CaptureDeliverables {
			if dl == nil {
				continue
			}
			md.WriteString(fmt.Sprintf("| **%s** | %s |\n",
				escapeMDTableCell(dl.Name),
				escapeMDTableCell(dl.Description),
			))
		}
		md.WriteString("\n")
	}

	if len(c.CaptureRequirements) > 0 {
		md.WriteString("#### Tooling & Methodological Requirements\n\n")
		for _, rq := range c.CaptureRequirements {
			if rq == nil {
				continue
			}
			md.WriteString("- **" + strings.TrimSpace(rq.Name) + "**\n")
		}
		md.WriteString("\n")
	}

	if len(c.CaptureNotes) > 0 {
		for _, nt := range c.CaptureNotes {
			if nt == nil || strings.TrimSpace(nt.Name) == "" {
				continue
			}
			md.WriteString("> " + strings.ReplaceAll(strings.TrimSpace(nt.Name), "\n", "\n> ") + "\n\n")
		}
	}

	return strings.TrimSpace(md.String())
}

func (c *ContentCorrespondence) GetRenderedSVG() string {
	return ""
}

// DiagramCorrespondence weaves Capture Diagrams as rendered SVG figures into Book Images or Chapters.
//
// It satisfies both capture.IF_to_book_correspondence and book.IF_to_source.
//
// gong:export
type DiagramCorrespondence struct {
	//gong:text width:350 height:80
	Name string

	//gong:text width:400 height:90
	CaptionOverride string

	CaptureDiagrams []*capture.Diagram

	TargetImages   []*book.Image
	TargetChapters []*book.Chapter

	renderedSVG string

	LibraryAbstractFields
	AbstractTypeFields
}

var (
	_ AbstractType                      = (*DiagramCorrespondence)(nil)
	_ capture.IF_to_book_correspondence = (*DiagramCorrespondence)(nil)
	_ book.IF_to_source                 = (*DiagramCorrespondence)(nil)
)

func (d *DiagramCorrespondence) GetBookCounterpartLabel() string {
	if d == nil {
		return ""
	}
	var names []string
	for _, img := range d.TargetImages {
		if img != nil && img.Name != "" {
			names = append(names, img.Name)
		}
	}
	for _, ch := range d.TargetChapters {
		if ch != nil && ch.Name != "" {
			names = append(names, ch.Name)
		}
	}
	if len(names) > 0 {
		return strings.Join(names, ", ")
	}
	return d.Name
}

func (d *DiagramCorrespondence) GetSourceCounterpartLabel() string {
	if d == nil {
		return ""
	}
	var names []string
	for _, diag := range d.CaptureDiagrams {
		if diag != nil && diag.Name != "" {
			names = append(names, diag.Name)
		}
	}
	if len(names) > 0 {
		return strings.Join(names, ", ")
	}
	return d.Name
}

func (d *DiagramCorrespondence) GetRenderedMarkdown() string {
	if d == nil || strings.TrimSpace(d.CaptionOverride) == "" {
		return ""
	}
	return "*" + strings.TrimSpace(d.CaptionOverride) + "*"
}

func (d *DiagramCorrespondence) GetRenderedSVG() string {
	if d == nil {
		return ""
	}
	return d.renderedSVG
}
