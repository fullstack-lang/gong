package models

import (
	"slices"

	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
)

const (
	defaultEndpointWidth  = 285.0
	defaultEndpointHeight = 66.0
	defaultEndpointGap    = 18.0
	defaultLeftEndpointX  = 48.0
)

func defaultRightEndpointX(canvasW float64) float64 {
	if canvasW <= 0 {
		canvasW = 1320
	}
	rightX := canvasW - defaultEndpointWidth - 48.0
	if rightX < 900 {
		rightX = 900
	}
	return rightX
}

func nextLeftSlotY(diag *DiagramMmp) float64 {
	count := len(diag.CaptureConceptSet_Shapes) +
		len(diag.CaptureStakeholder_Shapes) +
		len(diag.CaptureConcern_Shapes) +
		len(diag.CaptureDeliverable_Shapes) +
		len(diag.CaptureRequirement_Shapes) +
		len(diag.CaptureView_Shapes) +
		len(diag.CaptureConcept_Shapes) +
		len(diag.CaptureNote_Shapes) +
		len(diag.CaptureDiagram_Shapes)
	return 92.0 + float64(count)*(defaultEndpointHeight+defaultEndpointGap)
}

func nextRightSlotY(diag *DiagramMmp) float64 {
	count := len(diag.BookTargetBook_Shapes) +
		len(diag.BookTargetChapter_Shapes) +
		len(diag.BookTargetParagraph_Shapes) +
		len(diag.BookTargetImage_Shapes)
	return 92.0 + float64(count)*(defaultEndpointHeight+defaultEndpointGap)
}

// GetConceptSet returns the canonical CaptureConceptSet for kind on stage, creating it if absent.
func (stage *Stage) GetConceptSet(kind CaptureConceptKind) *CaptureConceptSet {
	if stage == nil {
		return nil
	}
	for _, cs := range stage.GetInstancesByOrder[*CaptureConceptSet]() {
		if cs != nil && cs.Kind == kind {
			return cs
		}
	}
	cs := (&CaptureConceptSet{
		Name: ConceptSetDisplayName(kind, stage.ActiveLanguage()),
		Kind: kind,
	}).Stage(stage)
	return cs
}

// EnsureCanonicalConceptSets guarantees exactly one canonical CaptureConceptSet per CaptureConceptKind,
// owned in order on root.CaptureConceptSets, and rewires/unstages any duplicates.
func (stage *Stage) EnsureCanonicalConceptSets(root *Library) (changed bool) {
	if stage == nil || root == nil {
		return false
	}
	lang := root.Language
	if lang == "" {
		lang = LANG_EN
	}

	canonicalByKind := make(map[CaptureConceptKind]*CaptureConceptSet)
	remap := make(map[*CaptureConceptSet]*CaptureConceptSet)

	for _, cs := range stage.GetInstancesByOrder[*CaptureConceptSet]() {
		if cs == nil {
			continue
		}
		if !slices.Contains(AllCaptureConceptKinds(), cs.Kind) {
			cs.Unstage(stage)
			changed = true
			continue
		}
		if existing, exists := canonicalByKind[cs.Kind]; exists {
			remap[cs] = existing
			cs.Unstage(stage)
			changed = true
			continue
		}
		expectedName := ConceptSetDisplayName(cs.Kind, lang)
		if cs.Name != expectedName {
			cs.Name = expectedName
			changed = true
		}
		cs.SetOwningLibrary(root)
		canonicalByKind[cs.Kind] = cs
	}

	ordered := make([]*CaptureConceptSet, 0, len(AllCaptureConceptKinds()))
	for _, kind := range AllCaptureConceptKinds() {
		cs, ok := canonicalByKind[kind]
		if !ok {
			cs = (&CaptureConceptSet{
				Name: ConceptSetDisplayName(kind, lang),
				Kind: kind,
			}).Stage(stage)
			cs.SetOwningLibrary(root)
			canonicalByKind[kind] = cs
			changed = true
		}
		ordered = append(ordered, cs)
	}

	if len(remap) > 0 {
		for _, c := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
			for i, ref := range c.CaptureConceptSets {
				if repl, ok := remap[ref]; ok {
					c.CaptureConceptSets[i] = repl
				}
			}
		}
		for _, d := range stage.GetInstancesByOrder[*DiagramCorrespondence]() {
			for i, ref := range d.CaptureConceptSets {
				if repl, ok := remap[ref]; ok {
					d.CaptureConceptSets[i] = repl
				}
			}
		}
		for _, sh := range stage.GetInstancesByOrder[*CaptureConceptSetShape]() {
			if repl, ok := remap[sh.CaptureConceptSet]; ok {
				sh.CaptureConceptSet = repl
			}
		}
	}

	if !slices.Equal(root.CaptureConceptSets, ordered) {
		root.CaptureConceptSets = ordered
		changed = true
	}

	for _, lib := range stage.GetInstancesSorted[*Library]() {
		if lib != root && len(lib.CaptureConceptSets) > 0 {
			lib.CaptureConceptSets = nil
			changed = true
		}
	}

	return changed
}

func (stager *Stager) enforceSemantic() (needCommit bool) {
	stage := stager.stage

	for pass := 0; pass < 6; pass++ {
		changed := false

		if stager.enforceThereIsARootLibrary() {
			changed = true
		}

		stager.enforceOwningLibraryAndObjects()

		if stager.enforceDefaultMetadataAndCollections() {
			changed = true
		}

		if stager.enforceAtLeastOneDiagram() {
			changed = true
		}

		if stager.enforceDiagramSliceConsistency() {
			changed = true
		}

		if stager.enforceShapeOrphans() {
			changed = true
		}

		if stager.enforceShapeNames() {
			changed = true
		}

		stager.enforceStagerMaps()

		if changed {
			needCommit = true
		} else {
			break
		}
		stage.ComputeReverseMaps()
	}

	if stager.stage != nil {
		stager.stage.SyncContentCorrespondences()
	}
	stager.syncDiagramCorrespondenceSVGs()

	return needCommit
}

func (stager *Stager) enforceDefaultMetadataAndCollections() (changed bool) {
	stage := stager.stage
	root := stager.getRootLibrary()
	if root == nil {
		return false
	}

	if root.Name == "" || root.Name == "Root Library" {
		if root.Language == LANG_FR {
			root.Name = "Correspondances du Plan de Management de la Modélisation"
		} else {
			root.Name = "Modelling Management Plan Correspondences"
		}
		changed = true
	}
	if root.Language == "" {
		root.Language = LANG_EN
		changed = true
	}
	if root.NbPixPerCharacter <= 0 {
		root.NbPixPerCharacter = 8.0
		changed = true
	}

	if stage.EnsureCanonicalConceptSets(root) {
		changed = true
	}

	ownedContent := make(map[*ContentCorrespondence]bool)
	ownedDiagram := make(map[*DiagramCorrespondence]bool)
	for _, lib := range stage.GetInstancesSorted[*Library]() {
		validContent := lib.ContentCorrespondences[:0]
		for _, c := range lib.ContentCorrespondences {
			if c != nil && stage.IsStaged(c) && !ownedContent[c] {
				validContent = append(validContent, c)
				ownedContent[c] = true
			} else {
				changed = true
			}
		}
		lib.ContentCorrespondences = validContent

		validDiagram := lib.DiagramCorrespondences[:0]
		for _, d := range lib.DiagramCorrespondences {
			if d != nil && stage.IsStaged(d) && !ownedDiagram[d] {
				validDiagram = append(validDiagram, d)
				ownedDiagram[d] = true
			} else {
				changed = true
			}
		}
		lib.DiagramCorrespondences = validDiagram
	}

	for _, c := range stage.GetInstancesByOrder[*ContentCorrespondence]() {
		if c.Role == "" {
			c.Role = ROLE_ADDRESSES
			changed = true
		}
		if c.Name == "" {
			c.Name = "Content Correspondence"
			changed = true
		}
		// Clean CaptureConceptSets on ContentCorrespondence (content concepts only, deduplicated)
		seenCS := make(map[*CaptureConceptSet]bool)
		validCS := c.CaptureConceptSets[:0]
		for _, cs := range c.CaptureConceptSets {
			if cs != nil && stage.IsStaged(cs) && cs.Kind != CONCEPT_DIAGRAMS && !seenCS[cs] {
				seenCS[cs] = true
				validCS = append(validCS, cs)
			} else {
				changed = true
			}
		}
		c.CaptureConceptSets = validCS

		if !ownedContent[c] {
			root.ContentCorrespondences = append(root.ContentCorrespondences, c)
			ownedContent[c] = true
			changed = true
		}
	}

	for _, d := range stage.GetInstancesByOrder[*DiagramCorrespondence]() {
		if d.Name == "" {
			d.Name = "Diagram Correspondence"
			changed = true
		}
		// Clean CaptureConceptSets on DiagramCorrespondence (CONCEPT_DIAGRAMS only, deduplicated)
		seenCS := make(map[*CaptureConceptSet]bool)
		validCS := d.CaptureConceptSets[:0]
		for _, cs := range d.CaptureConceptSets {
			if cs != nil && stage.IsStaged(cs) && cs.Kind == CONCEPT_DIAGRAMS && !seenCS[cs] {
				seenCS[cs] = true
				validCS = append(validCS, cs)
			} else {
				changed = true
			}
		}
		d.CaptureConceptSets = validCS

		if !ownedDiagram[d] {
			root.DiagramCorrespondences = append(root.DiagramCorrespondences, d)
			ownedDiagram[d] = true
			changed = true
		}
	}

	return changed
}

func (stager *Stager) enforceAtLeastOneDiagram() (changed bool) {
	stage := stager.stage
	root := stager.getRootLibrary()
	if root == nil {
		return false
	}

	diagrams := stage.GetInstancesByOrder[*DiagramMmp]()
	if len(diagrams) == 0 {
		diagramName := root.Name
		if diagramName == "" {
			diagramName = "Capture-Book MMP Correspondence View"
		}
		diag := (&DiagramMmp{
			Name:                                 diagramName,
			IsChecked:                            true,
			IsEditable_:                          true,
			Width:                                1320,
			Height:                               880,
			DefaultBoxWidth:                      310,
			DefaultBoxHeigth:                     92,
			IsCaptureElementsNodeExpanded:        true,
			IsContentCorrespondencesNodeExpanded: true,
			IsDiagramCorrespondencesNodeExpanded: true,
			IsBookElementsNodeExpanded:           true,
		}).Stage(stage)
		root.Diagrams = append(root.Diagrams, diag)
		root.DiagramsWhoseNodeIsExpanded = append(root.DiagramsWhoseNodeIsExpanded, diag)
		return true
	}

	validRootDiags := root.Diagrams[:0]
	inLib := make(map[*DiagramMmp]bool)
	for _, d := range root.Diagrams {
		if d != nil && stage.IsStaged(d) && !inLib[d] {
			validRootDiags = append(validRootDiags, d)
			inLib[d] = true
		} else {
			changed = true
		}
	}
	root.Diagrams = validRootDiags

	anyChecked := false
	for _, d := range diagrams {
		if d.Width <= 0 {
			d.Width = 1320
			changed = true
		}
		if d.Height <= 0 {
			d.Height = 880
			changed = true
		}
		if d.DefaultBoxWidth <= 0 {
			d.DefaultBoxWidth = 310
			changed = true
		}
		if d.DefaultBoxHeigth <= 0 {
			d.DefaultBoxHeigth = 92
			changed = true
		}
		if !inLib[d] {
			root.Diagrams = append(root.Diagrams, d)
			inLib[d] = true
			changed = true
		}
		if d.IsChecked {
			anyChecked = true
		}
	}
	if !anyChecked && len(diagrams) > 0 {
		diagrams[0].IsChecked = true
		changed = true
	}

	return changed
}

func cleanEndpointSlice[
	T comparable,
	S interface {
		*S_
		RectShapeInterface
		ConcreteType
	},
	S_ Gongstruct,
](
	slice *[]S,
	stagedShapes map[S]struct{},
	getTarget func(S) T,
	isValidTarget func(T) bool,
	seen map[T]bool,
	changed *bool,
) {
	valid := (*slice)[:0]
	var zero T
	for _, sh := range *slice {
		if sh == nil {
			*changed = true
			continue
		}
		_, shOk := stagedShapes[sh]
		target := getTarget(sh)
		if !shOk || target == zero || !isValidTarget(target) || seen[target] {
			*changed = true
			continue
		}
		seen[target] = true
		sh.SetReceiver(sh)
		if sh.GetWidth() <= 0 {
			sh.SetWidth(defaultEndpointWidth)
			*changed = true
		}
		if sh.GetHeight() <= 0 {
			sh.SetHeight(defaultEndpointHeight)
			*changed = true
		}
		valid = append(valid, sh)
	}
	*slice = valid
}

func (stager *Stager) enforceDiagramSliceConsistency() (changed bool) {
	stage := stager.stage

	stagedContentShapes := *stage.GetInstancesSet[*ContentCorrespondenceShape]()
	stagedContents := *stage.GetInstancesSet[*ContentCorrespondence]()
	stagedDiagramShapes := *stage.GetInstancesSet[*DiagramCorrespondenceShape]()
	stagedDiagCorrs := *stage.GetInstancesSet[*DiagramCorrespondence]()

	stagedConceptSetShapes := *stage.GetInstancesSet[*CaptureConceptSetShape]()
	stagedStakeholderShapes := *stage.GetInstancesSet[*CaptureStakeholderShape]()
	stagedConcernShapes := *stage.GetInstancesSet[*CaptureConcernShape]()
	stagedDeliverableShapes := *stage.GetInstancesSet[*CaptureDeliverableShape]()
	stagedRequirementShapes := *stage.GetInstancesSet[*CaptureRequirementShape]()
	stagedViewShapes := *stage.GetInstancesSet[*CaptureViewShape]()
	stagedConceptShapes := *stage.GetInstancesSet[*CaptureConceptShape]()
	stagedNoteShapes := *stage.GetInstancesSet[*CaptureNoteShape]()
	stagedCaptureDiagShapes := *stage.GetInstancesSet[*CaptureDiagramShape]()

	stagedBookShapes := *stage.GetInstancesSet[*BookTargetBookShape]()
	stagedChapterShapes := *stage.GetInstancesSet[*BookTargetChapterShape]()
	stagedParaShapes := *stage.GetInstancesSet[*BookTargetParagraphShape]()
	stagedImgShapes := *stage.GetInstancesSet[*BookTargetImageShape]()

	isConceptSetValid := func(x *CaptureConceptSet) bool {
		return x != nil && stage.IsStaged(x)
	}
	isStakeholderValid := func(x *capture.Stakeholder) bool {
		return x != nil && (stage.CaptureStage == nil || stage.CaptureStage.IsStaged(x))
	}
	isConcernValid := func(x *capture.Concern) bool {
		return x != nil && (stage.CaptureStage == nil || stage.CaptureStage.IsStaged(x))
	}
	isDeliverableValid := func(x *capture.Deliverable) bool {
		return x != nil && (stage.CaptureStage == nil || stage.CaptureStage.IsStaged(x))
	}
	isRequirementValid := func(x *capture.Requirement) bool {
		return x != nil && (stage.CaptureStage == nil || stage.CaptureStage.IsStaged(x))
	}
	isViewValid := func(x *capture.View) bool {
		return x != nil && (stage.CaptureStage == nil || stage.CaptureStage.IsStaged(x))
	}
	isConceptValid := func(x *capture.Concept) bool {
		return x != nil && (stage.CaptureStage == nil || stage.CaptureStage.IsStaged(x))
	}
	isNoteValid := func(x *capture.Note) bool {
		return x != nil && (stage.CaptureStage == nil || stage.CaptureStage.IsStaged(x))
	}
	isCapDiagramValid := func(x *capture.Diagram) bool {
		return x != nil && (stage.CaptureStage == nil || stage.CaptureStage.IsStaged(x))
	}

	isBookValid := func(x *book.Book) bool {
		return x != nil && (stage.BookStage == nil || stage.BookStage.IsStaged(x))
	}
	isChapterValid := func(x *book.Chapter) bool {
		return x != nil && (stage.BookStage == nil || stage.BookStage.IsStaged(x))
	}
	isParaValid := func(x *book.Paragraph) bool {
		return x != nil && (stage.BookStage == nil || stage.BookStage.IsStaged(x))
	}
	isImgValid := func(x *book.Image) bool {
		return x != nil && (stage.BookStage == nil || stage.BookStage.IsStaged(x))
	}

	for _, diag := range stage.GetInstancesSorted[*DiagramMmp]() {
		validContentShapes := diag.ContentCorrespondence_Shapes[:0]
		for _, sh := range diag.ContentCorrespondence_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shOk := stagedContentShapes[sh]
			_, cOk := stagedContents[sh.ContentCorrespondence]
			if !shOk || sh.ContentCorrespondence == nil || !cOk {
				changed = true
				continue
			}
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = diag.GetDefaultBoxWidth()
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = diag.GetDefaultBoxHeigth()
				changed = true
			}
			validContentShapes = append(validContentShapes, sh)
		}
		diag.ContentCorrespondence_Shapes = validContentShapes

		newContents := make([]*ContentCorrespondence, 0, len(validContentShapes))
		for _, sh := range validContentShapes {
			if !slices.Contains(newContents, sh.ContentCorrespondence) {
				newContents = append(newContents, sh.ContentCorrespondence)
			}
		}
		if !slices.Equal(diag.ContentCorrespondences, newContents) {
			diag.ContentCorrespondences = newContents
			changed = true
		}

		validDiagShapes := diag.DiagramCorrespondence_Shapes[:0]
		for _, sh := range diag.DiagramCorrespondence_Shapes {
			if sh == nil {
				changed = true
				continue
			}
			_, shOk := stagedDiagramShapes[sh]
			_, dOk := stagedDiagCorrs[sh.DiagramCorrespondence]
			if !shOk || sh.DiagramCorrespondence == nil || !dOk {
				changed = true
				continue
			}
			sh.SetReceiver(sh)
			if sh.Width <= 0 {
				sh.Width = diag.GetDefaultBoxWidth()
				changed = true
			}
			if sh.Height <= 0 {
				sh.Height = diag.GetDefaultBoxHeigth()
				changed = true
			}
			validDiagShapes = append(validDiagShapes, sh)
		}
		diag.DiagramCorrespondence_Shapes = validDiagShapes

		newDiagCorrs := make([]*DiagramCorrespondence, 0, len(validDiagShapes))
		for _, sh := range validDiagShapes {
			if !slices.Contains(newDiagCorrs, sh.DiagramCorrespondence) {
				newDiagCorrs = append(newDiagCorrs, sh.DiagramCorrespondence)
			}
		}
		if !slices.Equal(diag.DiagramCorrespondences, newDiagCorrs) {
			diag.DiagramCorrespondences = newDiagCorrs
			changed = true
		}

		seenConceptSet := make(map[*CaptureConceptSet]bool)
		seenStakeholder := make(map[*capture.Stakeholder]bool)
		seenConcern := make(map[*capture.Concern]bool)
		seenDeliverable := make(map[*capture.Deliverable]bool)
		seenRequirement := make(map[*capture.Requirement]bool)
		seenView := make(map[*capture.View]bool)
		seenConcept := make(map[*capture.Concept]bool)
		seenNote := make(map[*capture.Note]bool)
		seenCapDiag := make(map[*capture.Diagram]bool)

		seenBook := make(map[*book.Book]bool)
		seenChapter := make(map[*book.Chapter]bool)
		seenPara := make(map[*book.Paragraph]bool)
		seenImg := make(map[*book.Image]bool)

		cleanEndpointSlice(&diag.CaptureConceptSet_Shapes, stagedConceptSetShapes, func(s *CaptureConceptSetShape) *CaptureConceptSet { return s.CaptureConceptSet }, isConceptSetValid, seenConceptSet, &changed)
		cleanEndpointSlice(&diag.CaptureStakeholder_Shapes, stagedStakeholderShapes, func(s *CaptureStakeholderShape) *capture.Stakeholder { return s.Stakeholder }, isStakeholderValid, seenStakeholder, &changed)
		cleanEndpointSlice(&diag.CaptureConcern_Shapes, stagedConcernShapes, func(s *CaptureConcernShape) *capture.Concern { return s.Concern }, isConcernValid, seenConcern, &changed)
		cleanEndpointSlice(&diag.CaptureDeliverable_Shapes, stagedDeliverableShapes, func(s *CaptureDeliverableShape) *capture.Deliverable { return s.Deliverable }, isDeliverableValid, seenDeliverable, &changed)
		cleanEndpointSlice(&diag.CaptureRequirement_Shapes, stagedRequirementShapes, func(s *CaptureRequirementShape) *capture.Requirement { return s.Requirement }, isRequirementValid, seenRequirement, &changed)
		cleanEndpointSlice(&diag.CaptureView_Shapes, stagedViewShapes, func(s *CaptureViewShape) *capture.View { return s.View }, isViewValid, seenView, &changed)
		cleanEndpointSlice(&diag.CaptureConcept_Shapes, stagedConceptShapes, func(s *CaptureConceptShape) *capture.Concept { return s.Concept }, isConceptValid, seenConcept, &changed)
		cleanEndpointSlice(&diag.CaptureNote_Shapes, stagedNoteShapes, func(s *CaptureNoteShape) *capture.Note { return s.Note }, isNoteValid, seenNote, &changed)
		cleanEndpointSlice(&diag.CaptureDiagram_Shapes, stagedCaptureDiagShapes, func(s *CaptureDiagramShape) *capture.Diagram { return s.Diagram }, isCapDiagramValid, seenCapDiag, &changed)

		cleanEndpointSlice(&diag.BookTargetBook_Shapes, stagedBookShapes, func(s *BookTargetBookShape) *book.Book { return s.Book }, isBookValid, seenBook, &changed)
		cleanEndpointSlice(&diag.BookTargetChapter_Shapes, stagedChapterShapes, func(s *BookTargetChapterShape) *book.Chapter { return s.Chapter }, isChapterValid, seenChapter, &changed)
		cleanEndpointSlice(&diag.BookTargetParagraph_Shapes, stagedParaShapes, func(s *BookTargetParagraphShape) *book.Paragraph { return s.Paragraph }, isParaValid, seenPara, &changed)
		cleanEndpointSlice(&diag.BookTargetImage_Shapes, stagedImgShapes, func(s *BookTargetImageShape) *book.Image { return s.Image }, isImgValid, seenImg, &changed)

		rightX := defaultRightEndpointX(diag.Width)

		// Auto-materialize endpoint shapes referenced by visible correspondences on diag
		for _, sh := range diag.ContentCorrespondence_Shapes {
			if sh == nil || sh.ContentCorrespondence == nil || sh.GetIsHidden() {
				continue
			}
			c := sh.ContentCorrespondence
			for _, cs := range c.CaptureConceptSets {
				if isConceptSetValid(cs) && !seenConceptSet[cs] {
					ep := (&CaptureConceptSetShape{Name: cs.Name + "-" + diag.Name, CaptureConceptSet: cs}).Stage(stage)
					initEndpointRect(ep, defaultLeftEndpointX, nextLeftSlotY(diag))
					diag.CaptureConceptSet_Shapes = append(diag.CaptureConceptSet_Shapes, ep)
					seenConceptSet[cs] = true
					changed = true
				}
			}
			for _, x := range c.CaptureStakeholders {
				if isStakeholderValid(x) && !seenStakeholder[x] {
					ep := (&CaptureStakeholderShape{Name: x.Name + "-" + diag.Name, Stakeholder: x}).Stage(stage)
					initEndpointRect(ep, defaultLeftEndpointX, nextLeftSlotY(diag))
					diag.CaptureStakeholder_Shapes = append(diag.CaptureStakeholder_Shapes, ep)
					seenStakeholder[x] = true
					changed = true
				}
			}
			for _, x := range c.CaptureConcerns {
				if isConcernValid(x) && !seenConcern[x] {
					ep := (&CaptureConcernShape{Name: x.Name + "-" + diag.Name, Concern: x}).Stage(stage)
					initEndpointRect(ep, defaultLeftEndpointX, nextLeftSlotY(diag))
					diag.CaptureConcern_Shapes = append(diag.CaptureConcern_Shapes, ep)
					seenConcern[x] = true
					changed = true
				}
			}
			for _, x := range c.CaptureDeliverables {
				if isDeliverableValid(x) && !seenDeliverable[x] {
					ep := (&CaptureDeliverableShape{Name: x.Name + "-" + diag.Name, Deliverable: x}).Stage(stage)
					initEndpointRect(ep, defaultLeftEndpointX, nextLeftSlotY(diag))
					diag.CaptureDeliverable_Shapes = append(diag.CaptureDeliverable_Shapes, ep)
					seenDeliverable[x] = true
					changed = true
				}
			}
			for _, x := range c.CaptureRequirements {
				if isRequirementValid(x) && !seenRequirement[x] {
					ep := (&CaptureRequirementShape{Name: x.Name + "-" + diag.Name, Requirement: x}).Stage(stage)
					initEndpointRect(ep, defaultLeftEndpointX, nextLeftSlotY(diag))
					diag.CaptureRequirement_Shapes = append(diag.CaptureRequirement_Shapes, ep)
					seenRequirement[x] = true
					changed = true
				}
			}
			for _, x := range c.CaptureViews {
				if isViewValid(x) && !seenView[x] {
					ep := (&CaptureViewShape{Name: x.Name + "-" + diag.Name, View: x}).Stage(stage)
					initEndpointRect(ep, defaultLeftEndpointX, nextLeftSlotY(diag))
					diag.CaptureView_Shapes = append(diag.CaptureView_Shapes, ep)
					seenView[x] = true
					changed = true
				}
			}
			for _, x := range c.CaptureConcepts {
				if isConceptValid(x) && !seenConcept[x] {
					ep := (&CaptureConceptShape{Name: x.Name + "-" + diag.Name, Concept: x}).Stage(stage)
					initEndpointRect(ep, defaultLeftEndpointX, nextLeftSlotY(diag))
					diag.CaptureConcept_Shapes = append(diag.CaptureConcept_Shapes, ep)
					seenConcept[x] = true
					changed = true
				}
			}
			for _, x := range c.CaptureNotes {
				if isNoteValid(x) && !seenNote[x] {
					ep := (&CaptureNoteShape{Name: x.Name + "-" + diag.Name, Note: x}).Stage(stage)
					initEndpointRect(ep, defaultLeftEndpointX, nextLeftSlotY(diag))
					diag.CaptureNote_Shapes = append(diag.CaptureNote_Shapes, ep)
					seenNote[x] = true
					changed = true
				}
			}
			for _, x := range c.TargetBooks {
				if isBookValid(x) && !seenBook[x] {
					ep := (&BookTargetBookShape{Name: x.Name + "-" + diag.Name, Book: x}).Stage(stage)
					initEndpointRect(ep, rightX, nextRightSlotY(diag))
					diag.BookTargetBook_Shapes = append(diag.BookTargetBook_Shapes, ep)
					seenBook[x] = true
					changed = true
				}
			}
			for _, x := range c.TargetChapters {
				if isChapterValid(x) && !seenChapter[x] {
					ep := (&BookTargetChapterShape{Name: x.Name + "-" + diag.Name, Chapter: x}).Stage(stage)
					initEndpointRect(ep, rightX, nextRightSlotY(diag))
					diag.BookTargetChapter_Shapes = append(diag.BookTargetChapter_Shapes, ep)
					seenChapter[x] = true
					changed = true
				}
			}
			for _, x := range c.TargetParagraphs {
				if isParaValid(x) && !seenPara[x] {
					ep := (&BookTargetParagraphShape{Name: x.Name + "-" + diag.Name, Paragraph: x}).Stage(stage)
					initEndpointRect(ep, rightX, nextRightSlotY(diag))
					diag.BookTargetParagraph_Shapes = append(diag.BookTargetParagraph_Shapes, ep)
					seenPara[x] = true
					changed = true
				}
			}
		}

		for _, sh := range diag.DiagramCorrespondence_Shapes {
			if sh == nil || sh.DiagramCorrespondence == nil || sh.GetIsHidden() {
				continue
			}
			d := sh.DiagramCorrespondence
			for _, cs := range d.CaptureConceptSets {
				if isConceptSetValid(cs) && !seenConceptSet[cs] {
					ep := (&CaptureConceptSetShape{Name: cs.Name + "-" + diag.Name, CaptureConceptSet: cs}).Stage(stage)
					initEndpointRect(ep, defaultLeftEndpointX, nextLeftSlotY(diag))
					diag.CaptureConceptSet_Shapes = append(diag.CaptureConceptSet_Shapes, ep)
					seenConceptSet[cs] = true
					changed = true
				}
			}
			for _, x := range d.CaptureDiagrams {
				if isCapDiagramValid(x) && !seenCapDiag[x] {
					ep := (&CaptureDiagramShape{Name: x.Name + "-" + diag.Name, Diagram: x}).Stage(stage)
					initEndpointRect(ep, defaultLeftEndpointX, nextLeftSlotY(diag))
					diag.CaptureDiagram_Shapes = append(diag.CaptureDiagram_Shapes, ep)
					seenCapDiag[x] = true
					changed = true
				}
			}
			for _, x := range d.TargetImages {
				if isImgValid(x) && !seenImg[x] {
					ep := (&BookTargetImageShape{Name: x.Name + "-" + diag.Name, Image: x}).Stage(stage)
					initEndpointRect(ep, rightX, nextRightSlotY(diag))
					diag.BookTargetImage_Shapes = append(diag.BookTargetImage_Shapes, ep)
					seenImg[x] = true
					changed = true
				}
			}
			for _, x := range d.TargetChapters {
				if isChapterValid(x) && !seenChapter[x] {
					ep := (&BookTargetChapterShape{Name: x.Name + "-" + diag.Name, Chapter: x}).Stage(stage)
					initEndpointRect(ep, rightX, nextRightSlotY(diag))
					diag.BookTargetChapter_Shapes = append(diag.BookTargetChapter_Shapes, ep)
					seenChapter[x] = true
					changed = true
				}
			}
		}

		maxBottom := 880.0
		checkBottom := func(rs RectShapeInterface) {
			if rs != nil && !rs.GetIsHidden() && rs.GetY()+rs.GetHeight()+48 > maxBottom {
				maxBottom = rs.GetY() + rs.GetHeight() + 48
			}
		}
		for _, sh := range diag.ContentCorrespondence_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.DiagramCorrespondence_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.CaptureConceptSet_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.CaptureStakeholder_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.CaptureConcern_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.CaptureDeliverable_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.CaptureRequirement_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.CaptureView_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.CaptureConcept_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.CaptureNote_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.CaptureDiagram_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.BookTargetBook_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.BookTargetChapter_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.BookTargetParagraph_Shapes {
			checkBottom(sh)
		}
		for _, sh := range diag.BookTargetImage_Shapes {
			checkBottom(sh)
		}
		if diag.Height < maxBottom {
			diag.Height = maxBottom
			changed = true
		}
	}

	return changed
}

func initEndpointRect[S interface {
	GongstructIF
	RectShapeInterface
}](ep S, x, y float64) {
	ep.SetReceiver(ep)
	ep.SetX(x)
	ep.SetY(y)
	ep.SetWidth(defaultEndpointWidth)
	ep.SetHeight(defaultEndpointHeight)
}

func syncExpectedShapeName(sh interface {
	GetName() string
	SetName(string)
}, elemName, diagName string, changed *bool) {
	expected := elemName + "-" + diagName
	if sh.GetName() != expected {
		sh.SetName(expected)
		*changed = true
	}
}

func (stager *Stager) enforceShapeNames() (changed bool) {
	for _, diag := range stager.stage.GetInstancesSorted[*DiagramMmp]() {
		for _, sh := range diag.ContentCorrespondence_Shapes {
			if sh != nil && sh.ContentCorrespondence != nil {
				syncExpectedShapeName(sh, sh.ContentCorrespondence.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.DiagramCorrespondence_Shapes {
			if sh != nil && sh.DiagramCorrespondence != nil {
				syncExpectedShapeName(sh, sh.DiagramCorrespondence.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.CaptureConceptSet_Shapes {
			if sh != nil && sh.CaptureConceptSet != nil {
				syncExpectedShapeName(sh, sh.CaptureConceptSet.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.CaptureStakeholder_Shapes {
			if sh != nil && sh.Stakeholder != nil {
				syncExpectedShapeName(sh, sh.Stakeholder.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.CaptureConcern_Shapes {
			if sh != nil && sh.Concern != nil {
				syncExpectedShapeName(sh, sh.Concern.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.CaptureDeliverable_Shapes {
			if sh != nil && sh.Deliverable != nil {
				syncExpectedShapeName(sh, sh.Deliverable.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.CaptureRequirement_Shapes {
			if sh != nil && sh.Requirement != nil {
				syncExpectedShapeName(sh, sh.Requirement.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.CaptureView_Shapes {
			if sh != nil && sh.View != nil {
				syncExpectedShapeName(sh, sh.View.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.CaptureConcept_Shapes {
			if sh != nil && sh.Concept != nil {
				syncExpectedShapeName(sh, sh.Concept.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.CaptureNote_Shapes {
			if sh != nil && sh.Note != nil {
				syncExpectedShapeName(sh, sh.Note.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.CaptureDiagram_Shapes {
			if sh != nil && sh.Diagram != nil {
				syncExpectedShapeName(sh, sh.Diagram.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.BookTargetBook_Shapes {
			if sh != nil && sh.Book != nil {
				syncExpectedShapeName(sh, sh.Book.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.BookTargetChapter_Shapes {
			if sh != nil && sh.Chapter != nil {
				syncExpectedShapeName(sh, sh.Chapter.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.BookTargetParagraph_Shapes {
			if sh != nil && sh.Paragraph != nil {
				syncExpectedShapeName(sh, sh.Paragraph.Name, diag.Name, &changed)
			}
		}
		for _, sh := range diag.BookTargetImage_Shapes {
			if sh != nil && sh.Image != nil {
				syncExpectedShapeName(sh, sh.Image.Name, diag.Name, &changed)
			}
		}
	}
	return changed
}

func (stager *Stager) enforceStagerMaps() {
	stager.map_Element_Diagrams = make(map[AbstractType][]DiagramIF)
	for _, diag := range stager.stage.GetInstancesSorted[*DiagramMmp]() {
		for _, c := range diag.ContentCorrespondences {
			stager.map_Element_Diagrams[c] = append(stager.map_Element_Diagrams[c], diag)
		}
		for _, d := range diag.DiagramCorrespondences {
			stager.map_Element_Diagrams[d] = append(stager.map_Element_Diagrams[d], diag)
		}
	}
}
