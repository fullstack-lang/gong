package models

import (
	"slices"

	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func isCaptureContentEndpoint(v any) bool {
	switch x := v.(type) {
	case *CaptureConceptSet:
		return x != nil && x.Kind != CONCEPT_DIAGRAMS
	case *capture.Stakeholder, *capture.Concern, *capture.Deliverable,
		*capture.Requirement, *capture.View, *capture.Concept, *capture.Note:
		return true
	default:
		return false
	}
}

func isBookContentEndpoint(v any) bool {
	switch v.(type) {
	case *book.Book, *book.Chapter, *book.Paragraph:
		return true
	default:
		return false
	}
}

func isCaptureDiagramEndpoint(v any) bool {
	switch x := v.(type) {
	case *capture.Diagram:
		return x != nil
	case *CaptureConceptSet:
		return x != nil && x.Kind == CONCEPT_DIAGRAMS
	default:
		return false
	}
}

func isBookDiagramTargetEndpoint(v any) bool {
	switch v.(type) {
	case *book.Image, *book.Chapter:
		return true
	default:
		return false
	}
}

func endpointDisplayName(v any) string {
	switch x := v.(type) {
	case *CaptureConceptSet:
		if x == nil {
			return ""
		}
		if x.Name != "" {
			return x.Name
		}
		return ConceptSetCanonicalName(x.Kind)
	case *capture.Stakeholder:
		return x.Name
	case *capture.Concern:
		return x.Name
	case *capture.Deliverable:
		return x.Name
	case *capture.Requirement:
		return x.Name
	case *capture.View:
		return x.Name
	case *capture.Concept:
		return x.Name
	case *capture.Note:
		return x.Name
	case *capture.Diagram:
		return x.Name
	case *book.Book:
		return x.Name
	case *book.Chapter:
		return x.Name
	case *book.Paragraph:
		return x.Name
	case *book.Image:
		return x.Name
	default:
		return ""
	}
}

func defaultRoleForCaptureEndpoint(ep any) InclusionRole {
	if cs, ok := ep.(*CaptureConceptSet); ok && cs != nil {
		switch cs.Kind {
		case CONCEPT_VIEWS, CONCEPT_CONCEPTS:
			return ROLE_DEFINES_VIEWPOINT
		case CONCEPT_NOTES:
			return ROLE_SUMMARIZES
		default:
			return ROLE_SPECIFIES_TABLE
		}
	}
	return ROLE_ADDRESSES
}

func contentCorrContainsEndpoint(c *ContentCorrespondence, ep any) bool {
	if c == nil || ep == nil {
		return false
	}
	switch x := ep.(type) {
	case *CaptureConceptSet:
		return x != nil && x.Kind != CONCEPT_DIAGRAMS && slices.Contains(c.CaptureConceptSets, x)
	case *capture.Stakeholder:
		return slices.Contains(c.CaptureStakeholders, x)
	case *capture.Concern:
		return slices.Contains(c.CaptureConcerns, x)
	case *capture.Deliverable:
		return slices.Contains(c.CaptureDeliverables, x)
	case *capture.Requirement:
		return slices.Contains(c.CaptureRequirements, x)
	case *capture.View:
		return slices.Contains(c.CaptureViews, x)
	case *capture.Concept:
		return slices.Contains(c.CaptureConcepts, x)
	case *capture.Note:
		return slices.Contains(c.CaptureNotes, x)
	case *book.Book:
		return slices.Contains(c.TargetBooks, x)
	case *book.Chapter:
		return slices.Contains(c.TargetChapters, x)
	case *book.Paragraph:
		return slices.Contains(c.TargetParagraphs, x)
	default:
		return false
	}
}

func addEndpointToContentCorr(c *ContentCorrespondence, ep any) bool {
	if c == nil || ep == nil || contentCorrContainsEndpoint(c, ep) {
		return false
	}
	switch x := ep.(type) {
	case *CaptureConceptSet:
		if x == nil || x.Kind == CONCEPT_DIAGRAMS {
			return false
		}
		c.CaptureConceptSets = append(c.CaptureConceptSets, x)
		return true
	case *capture.Stakeholder:
		c.CaptureStakeholders = append(c.CaptureStakeholders, x)
		return true
	case *capture.Concern:
		c.CaptureConcerns = append(c.CaptureConcerns, x)
		return true
	case *capture.Deliverable:
		c.CaptureDeliverables = append(c.CaptureDeliverables, x)
		return true
	case *capture.Requirement:
		c.CaptureRequirements = append(c.CaptureRequirements, x)
		return true
	case *capture.View:
		c.CaptureViews = append(c.CaptureViews, x)
		return true
	case *capture.Concept:
		c.CaptureConcepts = append(c.CaptureConcepts, x)
		return true
	case *capture.Note:
		c.CaptureNotes = append(c.CaptureNotes, x)
		return true
	case *book.Book:
		c.TargetBooks = append(c.TargetBooks, x)
		return true
	case *book.Chapter:
		c.TargetChapters = append(c.TargetChapters, x)
		return true
	case *book.Paragraph:
		c.TargetParagraphs = append(c.TargetParagraphs, x)
		return true
	default:
		return false
	}
}

func removeEndpointFromContentCorr(c *ContentCorrespondence, ep any) bool {
	if c == nil || ep == nil || !contentCorrContainsEndpoint(c, ep) {
		return false
	}
	switch x := ep.(type) {
	case *CaptureConceptSet:
		c.CaptureConceptSets = slices.DeleteFunc(c.CaptureConceptSets, func(cand *CaptureConceptSet) bool { return cand == x })
		return true
	case *capture.Stakeholder:
		c.CaptureStakeholders = slices.DeleteFunc(c.CaptureStakeholders, func(cand *capture.Stakeholder) bool { return cand == x })
		return true
	case *capture.Concern:
		c.CaptureConcerns = slices.DeleteFunc(c.CaptureConcerns, func(cand *capture.Concern) bool { return cand == x })
		return true
	case *capture.Deliverable:
		c.CaptureDeliverables = slices.DeleteFunc(c.CaptureDeliverables, func(cand *capture.Deliverable) bool { return cand == x })
		return true
	case *capture.Requirement:
		c.CaptureRequirements = slices.DeleteFunc(c.CaptureRequirements, func(cand *capture.Requirement) bool { return cand == x })
		return true
	case *capture.View:
		c.CaptureViews = slices.DeleteFunc(c.CaptureViews, func(cand *capture.View) bool { return cand == x })
		return true
	case *capture.Concept:
		c.CaptureConcepts = slices.DeleteFunc(c.CaptureConcepts, func(cand *capture.Concept) bool { return cand == x })
		return true
	case *capture.Note:
		c.CaptureNotes = slices.DeleteFunc(c.CaptureNotes, func(cand *capture.Note) bool { return cand == x })
		return true
	case *book.Book:
		c.TargetBooks = slices.DeleteFunc(c.TargetBooks, func(cand *book.Book) bool { return cand == x })
		return true
	case *book.Chapter:
		c.TargetChapters = slices.DeleteFunc(c.TargetChapters, func(cand *book.Chapter) bool { return cand == x })
		return true
	case *book.Paragraph:
		c.TargetParagraphs = slices.DeleteFunc(c.TargetParagraphs, func(cand *book.Paragraph) bool { return cand == x })
		return true
	default:
		return false
	}
}

func diagCorrContainsEndpoint(d *DiagramCorrespondence, ep any) bool {
	if d == nil || ep == nil {
		return false
	}
	switch x := ep.(type) {
	case *CaptureConceptSet:
		return x != nil && x.Kind == CONCEPT_DIAGRAMS && slices.Contains(d.CaptureConceptSets, x)
	case *capture.Diagram:
		return slices.Contains(d.CaptureDiagrams, x)
	case *book.Image:
		return slices.Contains(d.TargetImages, x)
	case *book.Chapter:
		return slices.Contains(d.TargetChapters, x)
	default:
		return false
	}
}

func addEndpointToDiagCorr(d *DiagramCorrespondence, ep any) bool {
	if d == nil || ep == nil || diagCorrContainsEndpoint(d, ep) {
		return false
	}
	switch x := ep.(type) {
	case *CaptureConceptSet:
		if x == nil || x.Kind != CONCEPT_DIAGRAMS {
			return false
		}
		d.CaptureConceptSets = append(d.CaptureConceptSets, x)
		return true
	case *capture.Diagram:
		d.CaptureDiagrams = append(d.CaptureDiagrams, x)
		return true
	case *book.Image:
		d.TargetImages = append(d.TargetImages, x)
		return true
	case *book.Chapter:
		d.TargetChapters = append(d.TargetChapters, x)
		return true
	default:
		return false
	}
}

func removeEndpointFromDiagCorr(d *DiagramCorrespondence, ep any) bool {
	if d == nil || ep == nil || !diagCorrContainsEndpoint(d, ep) {
		return false
	}
	switch x := ep.(type) {
	case *CaptureConceptSet:
		d.CaptureConceptSets = slices.DeleteFunc(d.CaptureConceptSets, func(cand *CaptureConceptSet) bool { return cand == x })
		return true
	case *capture.Diagram:
		d.CaptureDiagrams = slices.DeleteFunc(d.CaptureDiagrams, func(cand *capture.Diagram) bool { return cand == x })
		return true
	case *book.Image:
		d.TargetImages = slices.DeleteFunc(d.TargetImages, func(cand *book.Image) bool { return cand == x })
		return true
	case *book.Chapter:
		d.TargetChapters = slices.DeleteFunc(d.TargetChapters, func(cand *book.Chapter) bool { return cand == x })
		return true
	default:
		return false
	}
}

func unhideEndpointShapeOnDiagram(diag *DiagramMmp, ep any) {
	if diag == nil || ep == nil {
		return
	}
	switch x := ep.(type) {
	case *CaptureConceptSet:
		for _, sh := range diag.CaptureConceptSet_Shapes {
			if sh != nil && sh.CaptureConceptSet == x {
				sh.SetIsHidden(false)
			}
		}
	case *capture.Stakeholder:
		for _, sh := range diag.CaptureStakeholder_Shapes {
			if sh != nil && sh.Stakeholder == x {
				sh.SetIsHidden(false)
			}
		}
	case *capture.Concern:
		for _, sh := range diag.CaptureConcern_Shapes {
			if sh != nil && sh.Concern == x {
				sh.SetIsHidden(false)
			}
		}
	case *capture.Deliverable:
		for _, sh := range diag.CaptureDeliverable_Shapes {
			if sh != nil && sh.Deliverable == x {
				sh.SetIsHidden(false)
			}
		}
	case *capture.Requirement:
		for _, sh := range diag.CaptureRequirement_Shapes {
			if sh != nil && sh.Requirement == x {
				sh.SetIsHidden(false)
			}
		}
	case *capture.View:
		for _, sh := range diag.CaptureView_Shapes {
			if sh != nil && sh.View == x {
				sh.SetIsHidden(false)
			}
		}
	case *capture.Concept:
		for _, sh := range diag.CaptureConcept_Shapes {
			if sh != nil && sh.Concept == x {
				sh.SetIsHidden(false)
			}
		}
	case *capture.Note:
		for _, sh := range diag.CaptureNote_Shapes {
			if sh != nil && sh.Note == x {
				sh.SetIsHidden(false)
			}
		}
	case *capture.Diagram:
		for _, sh := range diag.CaptureDiagram_Shapes {
			if sh != nil && sh.Diagram == x {
				sh.SetIsHidden(false)
			}
		}
	case *book.Book:
		for _, sh := range diag.BookTargetBook_Shapes {
			if sh != nil && sh.Book == x {
				sh.SetIsHidden(false)
			}
		}
	case *book.Chapter:
		for _, sh := range diag.BookTargetChapter_Shapes {
			if sh != nil && sh.Chapter == x {
				sh.SetIsHidden(false)
			}
		}
	case *book.Paragraph:
		for _, sh := range diag.BookTargetParagraph_Shapes {
			if sh != nil && sh.Paragraph == x {
				sh.SetIsHidden(false)
			}
		}
	case *book.Image:
		for _, sh := range diag.BookTargetImage_Shapes {
			if sh != nil && sh.Image == x {
				sh.SetIsHidden(false)
			}
		}
	}
}

func (stager *Stager) ensureContentCorrShapeOnActiveDiagram(c *ContentCorrespondence, preferredY float64) {
	diag := stager.getCurrentDiagram()
	if diag == nil || c == nil {
		return
	}
	for _, sh := range diag.ContentCorrespondence_Shapes {
		if sh != nil && sh.ContentCorrespondence == c {
			sh.SetIsHidden(false)
			return
		}
	}
	y := preferredY
	if y <= 0 {
		y = 92.0 + float64(len(diag.ContentCorrespondence_Shapes)+len(diag.DiagramCorrespondence_Shapes))*112.0
	}
	sh := (&ContentCorrespondenceShape{
		Name:                  c.Name + "-" + diag.Name,
		ContentCorrespondence: c,
	}).Stage(stager.stage)
	sh.SetReceiver(sh)
	sh.SetX(485)
	sh.SetY(y)
	sh.SetWidth(diag.GetDefaultBoxWidth())
	sh.SetHeight(diag.GetDefaultBoxHeigth())
	diag.ContentCorrespondence_Shapes = append(diag.ContentCorrespondence_Shapes, sh)
}

func (stager *Stager) ensureDiagramCorrShapeOnActiveDiagram(d *DiagramCorrespondence, preferredY float64) {
	diag := stager.getCurrentDiagram()
	if diag == nil || d == nil {
		return
	}
	for _, sh := range diag.DiagramCorrespondence_Shapes {
		if sh != nil && sh.DiagramCorrespondence == d {
			sh.SetIsHidden(false)
			return
		}
	}
	y := preferredY
	if y <= 0 {
		y = 92.0 + float64(len(diag.ContentCorrespondence_Shapes)+len(diag.DiagramCorrespondence_Shapes))*112.0
	}
	sh := (&DiagramCorrespondenceShape{
		Name:                  d.Name + "-" + diag.Name,
		DiagramCorrespondence: d,
	}).Stage(stager.stage)
	sh.SetReceiver(sh)
	sh.SetX(485)
	sh.SetY(y)
	sh.SetWidth(diag.GetDefaultBoxWidth())
	sh.SetHeight(diag.GetDefaultBoxHeigth())
	diag.DiagramCorrespondence_Shapes = append(diag.DiagramCorrespondence_Shapes, sh)
}

func (stager *Stager) mapCaptureAndBookContent(capItem any, bookItem any, preferredY float64) *ContentCorrespondence {
	for _, existing := range stager.stage.GetInstancesByOrder[*ContentCorrespondence]() {
		if contentCorrContainsEndpoint(existing, capItem) && contentCorrContainsEndpoint(existing, bookItem) {
			stager.ensureContentCorrShapeOnActiveDiagram(existing, preferredY)
			unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), capItem)
			unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), bookItem)
			return existing
		}
	}

	cName := endpointDisplayName(capItem)
	bName := endpointDisplayName(bookItem)
	corrName := cName + " ⇄ " + bName
	if cName == "" {
		corrName = bName
	} else if bName == "" {
		corrName = cName
	}

	corr := (&ContentCorrespondence{
		Name: corrName,
		Role: defaultRoleForCaptureEndpoint(capItem),
	}).Stage(stager.stage)
	addEndpointToContentCorr(corr, capItem)
	addEndpointToContentCorr(corr, bookItem)

	if root := stager.getRootLibrary(); root != nil {
		corr.SetOwningLibrary(root)
		root.ContentCorrespondences = append(root.ContentCorrespondences, corr)
	}

	stager.ensureContentCorrShapeOnActiveDiagram(corr, preferredY)
	unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), capItem)
	unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), bookItem)
	return corr
}

func contentCorrCaptureCount(c *ContentCorrespondence) int {
	return len(c.CaptureConceptSets) +
		len(c.CaptureStakeholders) + len(c.CaptureConcerns) + len(c.CaptureDeliverables) +
		len(c.CaptureRequirements) + len(c.CaptureViews) + len(c.CaptureConcepts) + len(c.CaptureNotes)
}

func contentCorrBookCount(c *ContentCorrespondence) int {
	return len(c.TargetBooks) + len(c.TargetChapters) + len(c.TargetParagraphs)
}

func (stager *Stager) unmapCaptureAndBookContent(capItem any, bookItem any, removeCapSide bool) {
	for _, c := range stager.stage.GetInstancesByOrder[*ContentCorrespondence]() {
		if !contentCorrContainsEndpoint(c, capItem) || !contentCorrContainsEndpoint(c, bookItem) {
			continue
		}
		capCount := contentCorrCaptureCount(c)
		bookCount := contentCorrBookCount(c)
		if capCount <= 1 && bookCount <= 1 {
			if root := stager.getRootLibrary(); root != nil {
				root.ContentCorrespondences = slices.DeleteFunc(root.ContentCorrespondences, func(cand *ContentCorrespondence) bool { return cand == c })
			}
			c.Unstage(stager.stage)
			stager.stage.Clean()
			continue
		}
		if removeCapSide {
			removeEndpointFromContentCorr(c, capItem)
		} else {
			removeEndpointFromContentCorr(c, bookItem)
		}
	}
}

func (stager *Stager) mapCaptureDiagramEndpointAndBookTarget(capDiagEp any, bookTarget any, preferredY float64) *DiagramCorrespondence {
	if capDiagEp == nil || bookTarget == nil || !isCaptureDiagramEndpoint(capDiagEp) {
		return nil
	}
	for _, existing := range stager.stage.GetInstancesByOrder[*DiagramCorrespondence]() {
		if diagCorrContainsEndpoint(existing, capDiagEp) && diagCorrContainsEndpoint(existing, bookTarget) {
			stager.ensureDiagramCorrShapeOnActiveDiagram(existing, preferredY)
			unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), capDiagEp)
			unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), bookTarget)
			return existing
		}
	}

	corrName := endpointDisplayName(capDiagEp) + " ⇄ " + endpointDisplayName(bookTarget)
	dc := (&DiagramCorrespondence{
		Name: corrName,
	}).Stage(stager.stage)
	addEndpointToDiagCorr(dc, capDiagEp)
	addEndpointToDiagCorr(dc, bookTarget)

	if root := stager.getRootLibrary(); root != nil {
		dc.SetOwningLibrary(root)
		root.DiagramCorrespondences = append(root.DiagramCorrespondences, dc)
	}

	stager.ensureDiagramCorrShapeOnActiveDiagram(dc, preferredY)
	unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), capDiagEp)
	unhideEndpointShapeOnDiagram(stager.getCurrentDiagram(), bookTarget)
	return dc
}

func (stager *Stager) unmapCaptureDiagramEndpointAndBookTarget(capDiagEp any, bookTarget any, removeCapSide bool) {
	for _, dc := range stager.stage.GetInstancesByOrder[*DiagramCorrespondence]() {
		if !diagCorrContainsEndpoint(dc, capDiagEp) || !diagCorrContainsEndpoint(dc, bookTarget) {
			continue
		}
		capCount := len(dc.CaptureConceptSets) + len(dc.CaptureDiagrams)
		bookCount := len(dc.TargetImages) + len(dc.TargetChapters)
		if capCount <= 1 && bookCount <= 1 {
			if root := stager.getRootLibrary(); root != nil {
				root.DiagramCorrespondences = slices.DeleteFunc(root.DiagramCorrespondences, func(cand *DiagramCorrespondence) bool { return cand == dc })
			}
			dc.Unstage(stager.stage)
			stager.stage.Clean()
			continue
		}
		if removeCapSide {
			removeEndpointFromDiagCorr(dc, capDiagEp)
		} else {
			removeEndpointFromDiagCorr(dc, bookTarget)
		}
	}
}

// onUpdateSVG handles Alt+drag link drawing in DiagramMmp to create or extend
// Capture <-> Book correspondences (for both concept sets and individual elements) in either direction.
func (stager *Stager) onUpdateSVG(frontSVG *svg.SVG) {
	if stager.svgObject == nil || stager.diagramMmp == nil || frontSVG == nil {
		return
	}

	if stager.svgObject.DrawingState == frontSVG.DrawingState {
		if stager.probeForm != nil {
			stager.probeForm.FillUpFormFromGongstruct(stager.diagramMmp, "DiagramMmp")
		}
		return
	}

	if frontSVG.DrawingState == svg.DRAWING_LINK {
		return
	}

	startTarget := stager.map_SvgRect_Target[frontSVG.StartRect]
	endTarget := stager.map_SvgRect_Target[frontSVG.EndRect]
	if startTarget == nil || endTarget == nil || startTarget == endTarget {
		return
	}

	var midY float64
	if frontSVG.StartRect != nil && frontSVG.EndRect != nil {
		midY = (frontSVG.StartRect.Y + frontSVG.EndRect.Y) / 2.0
	}

	// 1. Direct Capture content (or ConceptSet) <-> Book content mapping (either direction)
	if isCaptureContentEndpoint(startTarget) && isBookContentEndpoint(endTarget) {
		corr := stager.mapCaptureAndBookContent(startTarget, endTarget, midY)
		stager.stage.Commit()
		if stager.probeForm != nil && corr != nil {
			stager.probeForm.FillUpFormFromGongstruct(corr, "ContentCorrespondence")
		}
		return
	}
	if isBookContentEndpoint(startTarget) && isCaptureContentEndpoint(endTarget) {
		corr := stager.mapCaptureAndBookContent(endTarget, startTarget, midY)
		stager.stage.Commit()
		if stager.probeForm != nil && corr != nil {
			stager.probeForm.FillUpFormFromGongstruct(corr, "ContentCorrespondence")
		}
		return
	}

	// 2. Direct Capture Diagram (or All Diagrams ConceptSet) <-> Book Image/Chapter mapping (either direction)
	if isCaptureDiagramEndpoint(startTarget) && isBookDiagramTargetEndpoint(endTarget) {
		dc := stager.mapCaptureDiagramEndpointAndBookTarget(startTarget, endTarget, midY)
		stager.stage.Commit()
		if stager.probeForm != nil && dc != nil {
			stager.probeForm.FillUpFormFromGongstruct(dc, "DiagramCorrespondence")
		}
		return
	}
	if isCaptureDiagramEndpoint(endTarget) && isBookDiagramTargetEndpoint(startTarget) {
		dc := stager.mapCaptureDiagramEndpointAndBookTarget(endTarget, startTarget, midY)
		stager.stage.Commit()
		if stager.probeForm != nil && dc != nil {
			stager.probeForm.FillUpFormFromGongstruct(dc, "DiagramCorrespondence")
		}
		return
	}

	// 3. Attach endpoint to existing ContentCorrespondence
	if corr, ok := startTarget.(*ContentCorrespondence); ok {
		if addEndpointToContentCorr(corr, endTarget) {
			unhideEndpointShapeOnDiagram(stager.diagramMmp, endTarget)
			stager.stage.Commit()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(corr, "ContentCorrespondence")
			}
		}
		return
	}
	if corr, ok := endTarget.(*ContentCorrespondence); ok {
		if addEndpointToContentCorr(corr, startTarget) {
			unhideEndpointShapeOnDiagram(stager.diagramMmp, startTarget)
			stager.stage.Commit()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(corr, "ContentCorrespondence")
			}
		}
		return
	}

	// 4. Attach endpoint to existing DiagramCorrespondence
	if dc, ok := startTarget.(*DiagramCorrespondence); ok {
		if addEndpointToDiagCorr(dc, endTarget) {
			unhideEndpointShapeOnDiagram(stager.diagramMmp, endTarget)
			stager.stage.Commit()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(dc, "DiagramCorrespondence")
			}
		}
		return
	}
	if dc, ok := endTarget.(*DiagramCorrespondence); ok {
		if addEndpointToDiagCorr(dc, startTarget) {
			unhideEndpointShapeOnDiagram(stager.diagramMmp, startTarget)
			stager.stage.Commit()
			if stager.probeForm != nil {
				stager.probeForm.FillUpFormFromGongstruct(dc, "DiagramCorrespondence")
			}
		}
		return
	}
}
