package models

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type testProbe struct {
	formStage *form.Stage
}

func newTestProbe() *testProbe {
	return &testProbe{formStage: form.NewStage("testForm")}
}

func (p *testProbe) Refresh()                                                       {}
func (p *testProbe) GetFormStage() *form.Stage                                      { return p.formStage }
func (p *testProbe) GetDataEditor() *split.AsSplit                                  { return &split.AsSplit{} }
func (p *testProbe) GetDiagramEditor() *split.AsSplitArea                           { return &split.AsSplitArea{} }
func (p *testProbe) FillUpFormFromGongstruct(instance any, formName string)         {}
func (p *testProbe) AddNotification(date time.Time, message string)                 {}
func (p *testProbe) CommitNotificationTable()                                       {}
func (p *testProbe) ResetNotifications()                                            {}
func (p *testProbe) SetMaxElementsNbPerGongStructNode(nb int)                       {}
func (p *testProbe) GetMaxElementsNbPerGongStructNode() int                         { return 100 }
func (p *testProbe) AddCommitNavigationNode(appendChildrenNodeFunc func(GongNodeIF)) {}
func (p *testProbe) SetCommitMode(bool)                                             {}
func (p *testProbe) RefreshNavigationTree()                                         {}
func (p *testProbe) GetProbeLoadStageName() string                                  { return "probeLoad" }
func (p *testProbe) UpdateSliceOfPointersCallback(instance any, fieldName string, slicePtr any) {
}
func (p *testProbe) SetUpdateSliceOfPointersCallback(cb func(instance any, fieldName string, slicePtr any)) {
}

func setupCaptureTestStager(t *testing.T) (*Stage, *Stager, *Diagram, *Note, *View, *Concept) {
	t.Helper()
	stage := NewStage("testCapture")
	mux := http.NewServeMux()
	stager := NewStager(mux, stage, newTestProbe())

	rootLib := stager.GetRootLibrary()
	var diag *Diagram
	for _, d := range rootLib.Diagrams {
		diag = d
		break
	}
	if diag == nil {
		diag = (&Diagram{Name: "Main Diagram", IsChecked: true, IsEditable_: true}).Stage(stage)
		rootLib.Diagrams = append(rootLib.Diagrams, diag)
	}
	diag.IsChecked = true
	diag.IsEditable_ = true
	diag.IsExpanded = true
	diag.IsNotesNodeExpanded = true
	diag.IsViewsNodeExpanded = true
	diag.IsConceptsNodeExpanded = true

	note := (&Note{Name: "Architecture Rationale Note"}).Stage(stage)
	rootLib.Notes = append(rootLib.Notes, note)
	noteShape := (&NoteShape{
		Name:      "Architecture Rationale Note-Main Diagram",
		Note:      note,
		RectShape: RectShape{X: 50, Y: 50, Width: 220, Height: 80},
	}).Stage(stage)
	diag.Note_Shapes = append(diag.Note_Shapes, noteShape)

	view := (&View{Name: "Operational View"}).Stage(stage)
	rootLib.RootViews = append(rootLib.RootViews, view)
	viewShape := (&ViewShape{
		Name:      "Operational View-Main Diagram",
		View:      view,
		RectShape: RectShape{X: 350, Y: 50, Width: 220, Height: 80},
	}).Stage(stage)
	diag.View_Shapes = append(diag.View_Shapes, viewShape)

	concept := (&Concept{Name: "Mission Thread"}).Stage(stage)
	rootLib.RootConcepts = append(rootLib.RootConcepts, concept)
	conceptShape := (&ConceptShape{
		Name:      "Mission Thread-Main Diagram",
		Concept:   concept,
		RectShape: RectShape{X: 350, Y: 200, Width: 220, Height: 80},
	}).Stage(stage)
	diag.Concept_Shapes = append(diag.Concept_Shapes, conceptShape)

	stage.Commit()
	return stage, stager, diag, note, view, concept
}

func findRectByName(svgObj *svg.SVG, name string) *svg.Rect {
	for _, layer := range svgObj.Layers {
		for _, r := range layer.Rects {
			if r.Name == name {
				return r
			}
		}
	}
	return nil
}

func findTreeNode(nodes []*tree.Node, name string) *tree.Node {
	for _, n := range nodes {
		if n.Name == name {
			return n
		}
		if found := findTreeNode(n.Children, name); found != nil {
			return found
		}
	}
	return nil
}

func simulateDrawLink(t *testing.T, stager *Stager, fromName, toName string) {
	t.Helper()
	svgObj := stager.GetSvgObject()
	startRect := findRectByName(svgObj, fromName)
	endRect := findRectByName(svgObj, toName)
	if startRect == nil || endRect == nil {
		t.Fatalf("missing rects for link %q -> %q (start=%v, end=%v)", fromName, toName, startRect, endRect)
	}
	frontSVG := *svgObj
	frontSVG.DrawingState = svg.NOT_DRAWING_LINK
	svgObj.DrawingState = svg.DRAWING_LINK
	frontSVG.StartRect = startRect
	frontSVG.EndRect = endRect
	stager.onUpdateSVG(&frontSVG)
}

func TestInteractiveLinksBetweenNotesConceptsAndViews(t *testing.T) {
	t.Run("forward drag Note->View, Note->Concept, View->Concept", func(t *testing.T) {
		_, stager, diag, note, view, concept := setupCaptureTestStager(t)

		simulateDrawLink(t, stager, note.Name, view.Name)
		if !slices.Contains(note.Views, view) {
			t.Fatalf("expected note.Views to contain view")
		}
		if len(diag.NoteViewShapes) != 1 {
			t.Fatalf("expected 1 NoteViewShape, got %d", len(diag.NoteViewShapes))
		}

		simulateDrawLink(t, stager, note.Name, concept.Name)
		if !slices.Contains(note.Concepts, concept) {
			t.Fatalf("expected note.Concepts to contain concept")
		}
		if len(diag.NoteConceptShapes) != 1 {
			t.Fatalf("expected 1 NoteConceptShape, got %d", len(diag.NoteConceptShapes))
		}

		simulateDrawLink(t, stager, view.Name, concept.Name)
		if !slices.Contains(view.Concepts, concept) {
			t.Fatalf("expected view.Concepts to contain concept")
		}
		if len(diag.ViewConceptShapes) != 1 {
			t.Fatalf("expected 1 ViewConceptShape, got %d", len(diag.ViewConceptShapes))
		}

		svgObj := stager.GetSvgObject()
		links := svgObj.Layers[0].Links
		if len(links) != 3 {
			t.Fatalf("expected 3 SVG links rendered, got %d", len(links))
		}

		var noteViewLink, noteConceptLink, viewConceptLink *svg.Link
		for _, l := range links {
			switch l.Name {
			case note.Name + " to " + view.Name:
				noteViewLink = l
			case note.Name + " to " + concept.Name:
				noteConceptLink = l
			case view.Name + " to " + concept.Name:
				viewConceptLink = l
			}
		}
		if noteViewLink == nil || noteViewLink.HasEndArrow || noteViewLink.StrokeDashArray == "" || noteViewLink.StrokeOpacity != 1 {
			t.Errorf("unexpected NoteView SVG link attributes: %+v", noteViewLink)
		}
		if noteConceptLink == nil || noteConceptLink.HasEndArrow || noteConceptLink.StrokeDashArray == "" || noteConceptLink.StrokeOpacity != 1 {
			t.Errorf("unexpected NoteConcept SVG link attributes: %+v", noteConceptLink)
		}
		if viewConceptLink == nil || !viewConceptLink.HasEndArrow {
			t.Errorf("unexpected ViewConcept SVG link attributes: %+v", viewConceptLink)
		}
	})

	t.Run("reverse drag View->Note, Concept->Note, Concept->View", func(t *testing.T) {
		_, stager, diag, note, view, concept := setupCaptureTestStager(t)

		simulateDrawLink(t, stager, view.Name, note.Name)
		if !slices.Contains(note.Views, view) || len(diag.NoteViewShapes) != 1 {
			t.Fatalf("reverse drag View->Note failed: note.Views=%v, shapes=%d", note.Views, len(diag.NoteViewShapes))
		}

		simulateDrawLink(t, stager, concept.Name, note.Name)
		if !slices.Contains(note.Concepts, concept) || len(diag.NoteConceptShapes) != 1 {
			t.Fatalf("reverse drag Concept->Note failed: note.Concepts=%v, shapes=%d", note.Concepts, len(diag.NoteConceptShapes))
		}

		simulateDrawLink(t, stager, concept.Name, view.Name)
		if !slices.Contains(view.Concepts, concept) || len(diag.ViewConceptShapes) != 1 {
			t.Fatalf("reverse drag Concept->View failed: view.Concepts=%v, shapes=%d", view.Concepts, len(diag.ViewConceptShapes))
		}
	})
}

func TestTreeUXAndDiagramCopyForNoteConceptViewLinks(t *testing.T) {
	stage, stager, diag, note, view, concept := setupCaptureTestStager(t)

	note.Views = append(note.Views, view)
	note.Concepts = append(note.Concepts, concept)
	diag.NotesWhoseNodeIsExpanded = append(diag.NotesWhoseNodeIsExpanded, note)
	diag.ViewsWhoseNodeIsExpanded = append(diag.ViewsWhoseNodeIsExpanded, view)
	diag.ViewsWhoseNotesNodeIsExpanded = append(diag.ViewsWhoseNotesNodeIsExpanded, view)
	diag.ConceptsWhoseNodeIsExpanded = append(diag.ConceptsWhoseNodeIsExpanded, concept)
	diag.ConceptsWhoseNotesNodeIsExpanded = append(diag.ConceptsWhoseNotesNodeIsExpanded, concept)
	stage.Commit()

	trees := stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
	if len(trees) == 0 {
		t.Fatalf("expected tree instance")
	}
	rootNodes := trees[0].RootNodes

	// 1. Check Views -> Operational View -> Notes (1) -> Architecture Rationale Note checkbox adds NoteViewShape
	viewsFolder := findTreeNode(rootNodes, "Views")
	viewTreeNode := findTreeNode(viewsFolder.Children, view.Name)
	notesInView := findTreeNode(viewTreeNode.Children, "Notes (1)")
	if notesInView == nil || len(notesInView.Children) != 1 {
		t.Fatalf("expected Notes (1) under View node")
	}
	noteUnderView := notesInView.Children[0]
	if !noteUnderView.HasCheckboxButton || noteUnderView.IsChecked {
		t.Fatalf("expected unchecked checkbox on Note under View")
	}
	noteUnderView.OnIsCheckedChanged(true)
	if len(diag.NoteViewShapes) != 1 {
		t.Fatalf("expected 1 NoteViewShape after checking checkbox under View, got %d", len(diag.NoteViewShapes))
	}

	// 2. Check Concepts -> Mission Thread -> Notes (1) -> Architecture Rationale Note checkbox adds NoteConceptShape
	trees = stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
	conceptsFolder := findTreeNode(trees[0].RootNodes, "Concepts")
	conceptTreeNode := findTreeNode(conceptsFolder.Children, concept.Name)
	notesInConcept := findTreeNode(conceptTreeNode.Children, "Notes (1)")
	if notesInConcept == nil || len(notesInConcept.Children) != 1 {
		t.Fatalf("expected Notes (1) under Concept node")
	}
	noteUnderConcept := notesInConcept.Children[0]
	noteUnderConcept.OnIsCheckedChanged(true)
	if len(diag.NoteConceptShapes) != 1 {
		t.Fatalf("expected 1 NoteConceptShape after checking checkbox under Concept, got %d", len(diag.NoteConceptShapes))
	}

	// 3. Check Notes -> Architecture Rationale Note shows View and Concept child nodes with show/hide buttons
	trees = stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
	notesFolder := findTreeNode(trees[0].RootNodes, "Notes")
	noteTreeNode := findTreeNode(notesFolder.Children, note.Name)
	viewUnderNote := findTreeNode(noteTreeNode.Children, view.Name)
	conceptUnderNote := findTreeNode(noteTreeNode.Children, concept.Name)
	if viewUnderNote == nil || conceptUnderNote == nil {
		t.Fatalf("expected View and Concept child nodes under Note node")
	}

	// 4. Test onCopyDiagram copies NoteViewShapes and NoteConceptShapes
	onCopyDiagram(stager, diag)()
	diagrams := stage.GetInstancesSorted[*Diagram]()
	if len(diagrams) != 2 {
		t.Fatalf("expected 2 diagrams after copy, got %d", len(diagrams))
	}
	var copiedDiag *Diagram
	for _, d := range diagrams {
		if d != diag {
			copiedDiag = d
		}
	}
	if len(copiedDiag.NoteViewShapes) != 1 || len(copiedDiag.NoteConceptShapes) != 1 {
		t.Fatalf("expected copied diagram to preserve NoteViewShapes and NoteConceptShapes, got %d and %d",
			len(copiedDiag.NoteViewShapes), len(copiedDiag.NoteConceptShapes))
	}
}

func TestSemanticEnforcementAndPersistenceForNoteConceptViewLinks(t *testing.T) {
	stage, stager, diag, note, view, concept := setupCaptureTestStager(t)

	// Duplicate abstract & concrete links should be deduplicated on Commit
	note.Views = append(note.Views, view, view)
	note.Concepts = append(note.Concepts, concept, concept)
	addAssociationShapeToDiagram(stager, note, view, &diag.NoteViewShapes)
	addAssociationShapeToDiagram(stager, note, view, &diag.NoteViewShapes)
	addAssociationShapeToDiagram(stager, note, concept, &diag.NoteConceptShapes)
	addAssociationShapeToDiagram(stager, note, concept, &diag.NoteConceptShapes)

	// Orphan NoteViewShape not attached to any diagram should be unstaged
	_ = (&NoteViewShape{Name: "OrphanNoteView", Note: note, View: view}).Stage(stage)
	_ = (&NoteConceptShape{Name: "OrphanNoteConcept", Note: note, Concept: concept}).Stage(stage)

	stage.Commit()

	if len(note.Views) != 1 || len(note.Concepts) != 1 {
		t.Fatalf("expected duplicate abstract slices removed, got views=%d concepts=%d", len(note.Views), len(note.Concepts))
	}
	if len(stage.GetInstancesSorted[*NoteViewShape]()) != 1 || len(stage.GetInstancesSorted[*NoteConceptShape]()) != 1 {
		t.Fatalf("expected 1 staged NoteViewShape and 1 NoteConceptShape after orphan/duplicate cleanup, got %d and %d",
			len(stage.GetInstancesSorted[*NoteViewShape]()), len(stage.GetInstancesSorted[*NoteConceptShape]()))
	}

	// Test persistence round-trip via MarshallFile + ParseAstFromBytes
	tmpFile := filepath.Join(t.TempDir(), "stage_roundtrip.go")
	stage.MarshallFile(tmpFile, "main")
	rawBytes, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("failed reading marshalled stage: %v", err)
	}

	reloadedStage := NewStage("reloaded")
	if err := ParseAstFromBytes(reloadedStage, rawBytes); err != nil {
		t.Fatalf("failed parsing marshalled stage: %v", err)
	}
	reloadedNotes := reloadedStage.GetInstancesSorted[*Note]()
	if len(reloadedNotes) != 1 || len(reloadedNotes[0].Views) != 1 || len(reloadedNotes[0].Concepts) != 1 {
		t.Fatalf("reloaded Note lost Views/Concepts links: %+v", reloadedNotes)
	}
	if len(reloadedStage.GetInstancesSorted[*NoteViewShape]()) != 1 || len(reloadedStage.GetInstancesSorted[*NoteConceptShape]()) != 1 {
		t.Fatalf("reloaded stage lost NoteViewShape/NoteConceptShape")
	}

	// Removing abstract relation should unstage association shapes via enforceAssociationShapeConsistency
	note.Views = nil
	note.Concepts = nil
	stage.Commit()
	if len(stage.GetInstancesSorted[*NoteViewShape]()) != 0 || len(stage.GetInstancesSorted[*NoteConceptShape]()) != 0 {
		t.Fatalf("expected NoteViewShape and NoteConceptShape unstaged when abstract relation is removed")
	}
}
