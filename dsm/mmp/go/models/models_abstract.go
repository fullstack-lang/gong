package models

import (
	"fmt"
	"slices"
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

// MmpLanguage selects the language used for generic MMP Book generation and rendered Markdown tables.
type MmpLanguage string

const (
	LANG_EN MmpLanguage = "English"
	LANG_FR MmpLanguage = "Français"
)

// CaptureConceptKind enumerates every Capture domain concept whose staged instances
// can be selected collectively as a dynamic set in MMP correspondences.
type CaptureConceptKind string

const (
	CONCEPT_STAKEHOLDERS CaptureConceptKind = "Stakeholders"
	CONCEPT_CONCERNS     CaptureConceptKind = "Concerns"
	CONCEPT_DELIVERABLES CaptureConceptKind = "Deliverables"
	CONCEPT_VIEWS        CaptureConceptKind = "Views"
	CONCEPT_CONCEPTS     CaptureConceptKind = "Concepts"
	CONCEPT_REQUIREMENTS CaptureConceptKind = "Requirements"
	CONCEPT_NOTES        CaptureConceptKind = "Notes"
	CONCEPT_DIAGRAMS     CaptureConceptKind = "Diagrams"
)

// AllCaptureConceptKinds returns all CaptureConceptKind values in canonical MMP order.
func AllCaptureConceptKinds() []CaptureConceptKind {
	return []CaptureConceptKind{
		CONCEPT_STAKEHOLDERS,
		CONCEPT_CONCERNS,
		CONCEPT_DELIVERABLES,
		CONCEPT_VIEWS,
		CONCEPT_CONCEPTS,
		CONCEPT_REQUIREMENTS,
		CONCEPT_NOTES,
		CONCEPT_DIAGRAMS,
	}
}

func ConceptSetCanonicalName(kind CaptureConceptKind) string {
	return ConceptSetDisplayName(kind, LANG_EN)
}

func ConceptSetDisplayName(kind CaptureConceptKind, lang MmpLanguage) string {
	if lang == LANG_FR {
		switch kind {
		case CONCEPT_STAKEHOLDERS:
			return "Toutes les parties prenantes"
		case CONCEPT_CONCERNS:
			return "Toutes les préoccupations"
		case CONCEPT_DELIVERABLES:
			return "Tous les livrables"
		case CONCEPT_VIEWS:
			return "Tous les points de vue"
		case CONCEPT_CONCEPTS:
			return "Tous les concepts"
		case CONCEPT_REQUIREMENTS:
			return "Toutes les exigences"
		case CONCEPT_NOTES:
			return "Toutes les notes"
		case CONCEPT_DIAGRAMS:
			return "Tous les diagrammes"
		}
	}
	return "All " + string(kind)
}

// CaptureConceptSet represents the dynamic collection of all staged instances of a
// given Capture concept (e.g. "All Stakeholders", "All Concerns", "All Views", "All Diagrams").
type CaptureConceptSet struct {
	Name string

	Kind CaptureConceptKind

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*CaptureConceptSet)(nil)

// ContentCorrespondence establishes a typed Multi-DSM correspondence between Capture
// stakeholder/modelling need elements (individually or as whole concept sets) and
// Book publication targets (Book, Chapter, Paragraph).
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

	// Concept-wide selections: automatically include all staged elements of each selected Capture concept
	CaptureConceptSets []*CaptureConceptSet

	// Individual Capture-side pivot elements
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

	captureStage *capture.Stage
	language     MmpLanguage

	LibraryAbstractFields
	AbstractTypeFields
}

var (
	_ AbstractType                      = (*ContentCorrespondence)(nil)
	_ capture.IF_to_book_correspondence = (*ContentCorrespondence)(nil)
	_ book.IF_to_source                 = (*ContentCorrespondence)(nil)
)

func (c *ContentCorrespondence) HasConceptKind(kind CaptureConceptKind) bool {
	if c == nil {
		return false
	}
	for _, cs := range c.CaptureConceptSets {
		if cs != nil && cs.Kind == kind {
			return true
		}
	}
	return false
}

func (c *ContentCorrespondence) effectiveStakeholders() []*capture.Stakeholder {
	if c == nil {
		return nil
	}
	var res []*capture.Stakeholder
	seen := make(map[*capture.Stakeholder]bool)
	if c.HasConceptKind(CONCEPT_STAKEHOLDERS) && c.captureStage != nil {
		for _, s := range c.captureStage.GetInstancesByOrder[*capture.Stakeholder]() {
			if s != nil && c.captureStage.IsStaged(s) && !seen[s] {
				seen[s] = true
				res = append(res, s)
			}
		}
	}
	for _, s := range c.CaptureStakeholders {
		if s != nil && (c.captureStage == nil || c.captureStage.IsStaged(s)) && !seen[s] {
			seen[s] = true
			res = append(res, s)
		}
	}
	return res
}

func (c *ContentCorrespondence) effectiveConcerns() []*capture.Concern {
	if c == nil {
		return nil
	}
	var res []*capture.Concern
	seen := make(map[*capture.Concern]bool)
	if c.HasConceptKind(CONCEPT_CONCERNS) && c.captureStage != nil {
		for _, x := range c.captureStage.GetInstancesByOrder[*capture.Concern]() {
			if x != nil && c.captureStage.IsStaged(x) && !seen[x] {
				seen[x] = true
				res = append(res, x)
			}
		}
	}
	for _, x := range c.CaptureConcerns {
		if x != nil && (c.captureStage == nil || c.captureStage.IsStaged(x)) && !seen[x] {
			seen[x] = true
			res = append(res, x)
		}
	}
	return res
}

func (c *ContentCorrespondence) effectiveDeliverables() []*capture.Deliverable {
	if c == nil {
		return nil
	}
	var res []*capture.Deliverable
	seen := make(map[*capture.Deliverable]bool)
	if c.HasConceptKind(CONCEPT_DELIVERABLES) && c.captureStage != nil {
		for _, x := range c.captureStage.GetInstancesByOrder[*capture.Deliverable]() {
			if x != nil && c.captureStage.IsStaged(x) && !seen[x] {
				seen[x] = true
				res = append(res, x)
			}
		}
	}
	for _, x := range c.CaptureDeliverables {
		if x != nil && (c.captureStage == nil || c.captureStage.IsStaged(x)) && !seen[x] {
			seen[x] = true
			res = append(res, x)
		}
	}
	return res
}

func (c *ContentCorrespondence) effectiveViews() []*capture.View {
	if c == nil {
		return nil
	}
	var res []*capture.View
	seen := make(map[*capture.View]bool)
	if c.HasConceptKind(CONCEPT_VIEWS) && c.captureStage != nil {
		for _, x := range c.captureStage.GetInstancesByOrder[*capture.View]() {
			if x != nil && c.captureStage.IsStaged(x) && !seen[x] {
				seen[x] = true
				res = append(res, x)
			}
		}
	}
	for _, x := range c.CaptureViews {
		if x != nil && (c.captureStage == nil || c.captureStage.IsStaged(x)) && !seen[x] {
			seen[x] = true
			res = append(res, x)
		}
	}
	return res
}

func (c *ContentCorrespondence) effectiveConcepts() []*capture.Concept {
	if c == nil {
		return nil
	}
	var res []*capture.Concept
	seen := make(map[*capture.Concept]bool)
	if c.HasConceptKind(CONCEPT_CONCEPTS) && c.captureStage != nil {
		for _, x := range c.captureStage.GetInstancesByOrder[*capture.Concept]() {
			if x != nil && c.captureStage.IsStaged(x) && !seen[x] {
				seen[x] = true
				res = append(res, x)
			}
		}
	}
	for _, x := range c.CaptureConcepts {
		if x != nil && (c.captureStage == nil || c.captureStage.IsStaged(x)) && !seen[x] {
			seen[x] = true
			res = append(res, x)
		}
	}
	return res
}

func (c *ContentCorrespondence) effectiveRequirements() []*capture.Requirement {
	if c == nil {
		return nil
	}
	var res []*capture.Requirement
	seen := make(map[*capture.Requirement]bool)
	if c.HasConceptKind(CONCEPT_REQUIREMENTS) && c.captureStage != nil {
		for _, x := range c.captureStage.GetInstancesByOrder[*capture.Requirement]() {
			if x != nil && c.captureStage.IsStaged(x) && !seen[x] {
				seen[x] = true
				res = append(res, x)
			}
		}
	}
	for _, x := range c.CaptureRequirements {
		if x != nil && (c.captureStage == nil || c.captureStage.IsStaged(x)) && !seen[x] {
			seen[x] = true
			res = append(res, x)
		}
	}
	return res
}

func (c *ContentCorrespondence) effectiveNotes() []*capture.Note {
	if c == nil {
		return nil
	}
	var res []*capture.Note
	seen := make(map[*capture.Note]bool)
	if c.HasConceptKind(CONCEPT_NOTES) && c.captureStage != nil {
		for _, x := range c.captureStage.GetInstancesByOrder[*capture.Note]() {
			if x != nil && c.captureStage.IsStaged(x) && !seen[x] {
				seen[x] = true
				res = append(res, x)
			}
		}
	}
	for _, x := range c.CaptureNotes {
		if x != nil && (c.captureStage == nil || c.captureStage.IsStaged(x)) && !seen[x] {
			seen[x] = true
			res = append(res, x)
		}
	}
	return res
}

func (stage *Stage) ActiveLanguage() MmpLanguage {
	if stage != nil {
		for _, lib := range stage.GetInstancesByOrder[*Library]() {
			if lib != nil && lib.IsRootLibrary && lib.Language != "" {
				return lib.Language
			}
		}
		for _, lib := range stage.GetInstancesByOrder[*Library]() {
			if lib != nil && lib.Language != "" {
				return lib.Language
			}
		}
	}
	return LANG_EN
}

// SyncContentCorrespondences binds each staged ContentCorrespondence and DiagramCorrespondence
// to stage.CaptureStage (and active language) and wires reverse IF_to_book_correspondences on
// all Capture elements covered by any selected CaptureConceptSet.
func (stage *Stage) SyncContentCorrespondences() {
	if stage == nil {
		return
	}
	activeLang := stage.ActiveLanguage()
	appendCorrHook := func(hooks *[]capture.IF_to_book_correspondence, corr capture.IF_to_book_correspondence) {
		if !slices.ContainsFunc(*hooks, func(v capture.IF_to_book_correspondence) bool { return any(v) == any(corr) }) {
			*hooks = append(*hooks, corr)
		}
	}

	for _, c := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
		if c == nil {
			continue
		}
		c.captureStage = stage.CaptureStage
		c.language = activeLang
		if stage.CaptureStage == nil {
			continue
		}
		if c.HasConceptKind(CONCEPT_STAKEHOLDERS) {
			for _, x := range stage.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() {
				if x != nil && stage.CaptureStage.IsStaged(x) {
					appendCorrHook(&x.IF_to_book_correspondences, c)
				}
			}
		}
		if c.HasConceptKind(CONCEPT_CONCERNS) {
			for _, x := range stage.CaptureStage.GetInstancesByOrder[*capture.Concern]() {
				if x != nil && stage.CaptureStage.IsStaged(x) {
					appendCorrHook(&x.IF_to_book_correspondences, c)
				}
			}
		}
		if c.HasConceptKind(CONCEPT_DELIVERABLES) {
			for _, x := range stage.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() {
				if x != nil && stage.CaptureStage.IsStaged(x) {
					appendCorrHook(&x.IF_to_book_correspondences, c)
				}
			}
		}
		if c.HasConceptKind(CONCEPT_VIEWS) {
			for _, x := range stage.CaptureStage.GetInstancesByOrder[*capture.View]() {
				if x != nil && stage.CaptureStage.IsStaged(x) {
					appendCorrHook(&x.IF_to_book_correspondences, c)
				}
			}
		}
		if c.HasConceptKind(CONCEPT_CONCEPTS) {
			for _, x := range stage.CaptureStage.GetInstancesByOrder[*capture.Concept]() {
				if x != nil && stage.CaptureStage.IsStaged(x) {
					appendCorrHook(&x.IF_to_book_correspondences, c)
				}
			}
		}
		if c.HasConceptKind(CONCEPT_REQUIREMENTS) {
			for _, x := range stage.CaptureStage.GetInstancesByOrder[*capture.Requirement]() {
				if x != nil && stage.CaptureStage.IsStaged(x) {
					appendCorrHook(&x.IF_to_book_correspondences, c)
				}
			}
		}
		if c.HasConceptKind(CONCEPT_NOTES) {
			for _, x := range stage.CaptureStage.GetInstancesByOrder[*capture.Note]() {
				if x != nil && stage.CaptureStage.IsStaged(x) {
					appendCorrHook(&x.IF_to_book_correspondences, c)
				}
			}
		}
	}

	for _, d := range stage.GetInstancesByOrder[*DiagramCorrespondence]() {
		if d == nil {
			continue
		}
		d.captureStage = stage.CaptureStage
		d.language = activeLang
		if stage.CaptureStage != nil && d.HasConceptKind(CONCEPT_DIAGRAMS) {
			for _, diag := range stage.CaptureStage.GetInstancesByOrder[*capture.Diagram]() {
				if diag != nil && stage.CaptureStage.IsStaged(diag) {
					appendCorrHook(&diag.IF_to_book_correspondences, d)
				}
			}
		}
	}
}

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
	for _, cs := range c.CaptureConceptSets {
		if cs != nil {
			if strings.TrimSpace(cs.Name) != "" {
				appendUnique(cs.Name)
			} else if cs.Kind != "" {
				appendUnique(ConceptSetCanonicalName(cs.Kind))
			}
		}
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

func (c *ContentCorrespondence) effectiveLanguage() MmpLanguage {
	if c != nil {
		if c.language != "" {
			return c.language
		}
		if lib := c.GetOwningLibrary(); lib != nil && lib.Language != "" {
			return lib.Language
		}
	}
	return LANG_EN
}

// GetRenderedMarkdown formats the linked Capture elements (and selected concept sets)
// as structured Markdown tables/lists for live preview and static website export.
func (c *ContentCorrespondence) GetRenderedMarkdown() string {
	if c == nil {
		return ""
	}
	isFR := c.effectiveLanguage() == LANG_FR
	var md strings.Builder

	stakeholders := c.effectiveStakeholders()
	if len(stakeholders) > 0 {
		if isFR {
			md.WriteString("#### Parties prenantes\n\n")
			md.WriteString("| ID | Partie prenante | Description |\n|---|---|---|\n")
		} else {
			md.WriteString("#### Stakeholders\n\n")
			md.WriteString("| ID | Stakeholder | Description |\n|---|---|---|\n")
		}
		for _, s := range stakeholders {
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
	} else if c.HasConceptKind(CONCEPT_STAKEHOLDERS) {
		if isFR {
			md.WriteString("#### Parties prenantes\n\n*Aucune partie prenante définie dans Capture pour le moment.*\n\n")
		} else {
			md.WriteString("#### Stakeholders\n\n*No stakeholders defined in Capture yet.*\n\n")
		}
	}

	concerns := c.effectiveConcerns()
	if len(concerns) > 0 {
		if isFR {
			md.WriteString("#### Préoccupations des parties prenantes\n\n")
			md.WriteString("| ID | Priorité | Préoccupation | Description |\n|---|---|---|---|\n")
		} else {
			md.WriteString("#### Stakeholder Concerns\n\n")
			md.WriteString("| ID | Priority | Concern | Description |\n|---|---|---|---|\n")
		}
		for _, cn := range concerns {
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
	} else if c.HasConceptKind(CONCEPT_CONCERNS) {
		if isFR {
			md.WriteString("#### Préoccupations des parties prenantes\n\n*Aucune préoccupation définie dans Capture pour le moment.*\n\n")
		} else {
			md.WriteString("#### Stakeholder Concerns\n\n*No concerns defined in Capture yet.*\n\n")
		}
	}

	views := c.effectiveViews()
	if len(views) > 0 {
		if isFR {
			md.WriteString("#### Points de vue de modélisation\n\n")
			md.WriteString("| Point de vue | Description | Concepts |\n|---|---|---|\n")
		} else {
			md.WriteString("#### Modelling Views\n\n")
			md.WriteString("| View | Description | Concepts |\n|---|---|---|\n")
		}
		for _, vw := range views {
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
	} else if c.HasConceptKind(CONCEPT_VIEWS) {
		if isFR {
			md.WriteString("#### Points de vue de modélisation\n\n*Aucun point de vue de modélisation défini dans Capture pour le moment.*\n\n")
		} else {
			md.WriteString("#### Modelling Views\n\n*No modelling views defined in Capture yet.*\n\n")
		}
	}

	concepts := c.effectiveConcepts()
	if len(concepts) > 0 {
		if isFR {
			md.WriteString("#### Concepts de modélisation\n\n")
			md.WriteString("| Concept | Outils associés |\n|---|---|\n")
		} else {
			md.WriteString("#### Modelling Concepts\n\n")
			md.WriteString("| Concept | Supporting Tools |\n|---|---|\n")
		}
		for _, cp := range concepts {
			if cp == nil {
				continue
			}
			var tools []string
			for _, tl := range cp.Tools {
				if tl != nil && strings.TrimSpace(tl.Name) != "" {
					tools = append(tools, strings.TrimSpace(tl.Name))
				}
			}
			md.WriteString(fmt.Sprintf("| **%s** | %s |\n",
				escapeMDTableCell(cp.Name),
				escapeMDTableCell(strings.Join(tools, ", ")),
			))
		}
		md.WriteString("\n")
	} else if c.HasConceptKind(CONCEPT_CONCEPTS) {
		if isFR {
			md.WriteString("#### Concepts de modélisation\n\n*Aucun concept de modélisation défini dans Capture pour le moment.*\n\n")
		} else {
			md.WriteString("#### Modelling Concepts\n\n*No modelling concepts defined in Capture yet.*\n\n")
		}
	}

	deliverables := c.effectiveDeliverables()
	if len(deliverables) > 0 {
		if isFR {
			md.WriteString("#### Livrables\n\n")
			md.WriteString("| Livrable | Description |\n|---|---|\n")
		} else {
			md.WriteString("#### Deliverables\n\n")
			md.WriteString("| Deliverable | Description |\n|---|---|\n")
		}
		for _, dl := range deliverables {
			if dl == nil {
				continue
			}
			md.WriteString(fmt.Sprintf("| **%s** | %s |\n",
				escapeMDTableCell(dl.Name),
				escapeMDTableCell(dl.Description),
			))
		}
		md.WriteString("\n")
	} else if c.HasConceptKind(CONCEPT_DELIVERABLES) {
		if isFR {
			md.WriteString("#### Livrables\n\n*Aucun livrable défini dans Capture pour le moment.*\n\n")
		} else {
			md.WriteString("#### Deliverables\n\n*No deliverables defined in Capture yet.*\n\n")
		}
	}

	requirements := c.effectiveRequirements()
	if len(requirements) > 0 {
		if isFR {
			md.WriteString("#### Exigences méthodologiques et d'outillage\n\n")
			md.WriteString("| Exigence | Préoccupations couvertes | Points de vue et concepts |\n|---|---|---|\n")
		} else {
			md.WriteString("#### Tooling & Methodological Requirements\n\n")
			md.WriteString("| Requirement | Addressed Concerns | Views & Concepts |\n|---|---|---|\n")
		}
		for _, rq := range requirements {
			if rq == nil {
				continue
			}
			var cns []string
			for _, cn := range rq.Concerns {
				if cn != nil && strings.TrimSpace(cn.Name) != "" {
					cns = append(cns, strings.TrimSpace(cn.Name))
				}
			}
			var vcs []string
			for _, vw := range rq.Views {
				if vw != nil && strings.TrimSpace(vw.Name) != "" {
					vcs = append(vcs, strings.TrimSpace(vw.Name))
				}
			}
			for _, cp := range rq.Concepts {
				if cp != nil && strings.TrimSpace(cp.Name) != "" {
					vcs = append(vcs, strings.TrimSpace(cp.Name))
				}
			}
			md.WriteString(fmt.Sprintf("| **%s** | %s | %s |\n",
				escapeMDTableCell(rq.Name),
				escapeMDTableCell(strings.Join(cns, ", ")),
				escapeMDTableCell(strings.Join(vcs, ", ")),
			))
		}
		md.WriteString("\n")
	} else if c.HasConceptKind(CONCEPT_REQUIREMENTS) {
		if isFR {
			md.WriteString("#### Exigences méthodologiques et d'outillage\n\n*Aucune exigence définie dans Capture pour le moment.*\n\n")
		} else {
			md.WriteString("#### Tooling & Methodological Requirements\n\n*No requirements defined in Capture yet.*\n\n")
		}
	}

	notes := c.effectiveNotes()
	if len(notes) > 0 {
		for _, nt := range notes {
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

// DiagramCorrespondence weaves Capture Diagrams (individually or via CONCEPT_DIAGRAMS)
// as rendered SVG figures into Book Images or Chapters.
//
// It satisfies both capture.IF_to_book_correspondence and book.IF_to_source.
//
// gong:export
type DiagramCorrespondence struct {
	//gong:text width:350 height:80
	Name string

	//gong:text width:400 height:90
	CaptionOverride string

	// Concept-wide diagram selection (All Diagrams)
	CaptureConceptSets []*CaptureConceptSet

	CaptureDiagrams []*capture.Diagram

	TargetImages   []*book.Image
	TargetChapters []*book.Chapter

	captureStage *capture.Stage
	language     MmpLanguage
	renderedSVG  string

	LibraryAbstractFields
	AbstractTypeFields
}

var (
	_ AbstractType                      = (*DiagramCorrespondence)(nil)
	_ capture.IF_to_book_correspondence = (*DiagramCorrespondence)(nil)
	_ book.IF_to_source                 = (*DiagramCorrespondence)(nil)
)

func (d *DiagramCorrespondence) HasConceptKind(kind CaptureConceptKind) bool {
	if d == nil {
		return false
	}
	for _, cs := range d.CaptureConceptSets {
		if cs != nil && cs.Kind == kind {
			return true
		}
	}
	return false
}

func (d *DiagramCorrespondence) effectiveDiagrams() []*capture.Diagram {
	if d == nil {
		return nil
	}
	var res []*capture.Diagram
	seen := make(map[*capture.Diagram]bool)
	if d.HasConceptKind(CONCEPT_DIAGRAMS) && d.captureStage != nil {
		for _, diag := range d.captureStage.GetInstancesByOrder[*capture.Diagram]() {
			if diag != nil && d.captureStage.IsStaged(diag) && !seen[diag] {
				seen[diag] = true
				res = append(res, diag)
			}
		}
	}
	for _, diag := range d.CaptureDiagrams {
		if diag != nil && (d.captureStage == nil || d.captureStage.IsStaged(diag)) && !seen[diag] {
			seen[diag] = true
			res = append(res, diag)
		}
	}
	return res
}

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
	for _, cs := range d.CaptureConceptSets {
		if cs != nil && cs.Kind == CONCEPT_DIAGRAMS {
			if strings.TrimSpace(cs.Name) != "" {
				names = append(names, cs.Name)
			} else {
				names = append(names, ConceptSetDisplayName(CONCEPT_DIAGRAMS, d.language))
			}
		}
	}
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
