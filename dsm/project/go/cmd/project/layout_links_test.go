package main

import (
	"math"
	"testing"

	"github.com/fullstack-lang/gong/dsm/project/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/project/go/models"
	"github.com/fullstack-lang/gong/lib/svg/go/linklayout"
	tree_models "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func findDiagramMenuButton(treeStage *tree_models.Stage, diagName, btnName string) *tree_models.Button {
	for node := range *treeStage.GetInstancesSet[*tree_models.Node]() {
		if node.Name == diagName && node.Menu != nil {
			for _, btn := range node.Menu.Buttons {
				if btn.Name == btnName {
					return btn
				}
			}
		}
	}
	return nil
}

func TestIssue1586_LayoutLinksButtonEndToEnd(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_issue_1586", "", "", true, false, false)
	stager := models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
		"",
	)
	stage := stack.Stage
	treeStage := stager.GetTreeStage()

	lib := (&models.Library{
		Name:          "RootLib",
		IsRootLibrary: true,
		IsExpanded:    true,
	}).Stage(stage)

	// PBS: P1 -> P1.1, P1.2 (Horizontal indented tree as in Issue #1586 screenshot)
	p1 := (&models.Product{Name: "P1", LayoutDirection: models.Horizontal}).Stage(stage)
	p11 := (&models.Product{Name: "P1.1"}).Stage(stage)
	p12 := (&models.Product{Name: "P1.2"}).Stage(stage)
	p1.SubProducts = []*models.Product{p11, p12}
	lib.RootProducts = []*models.Product{p1}

	// WBS: T1 -> T1.1, T1.2 (Horizontal indented tree)
	t1 := (&models.Task{Name: "T1", LayoutDirection: models.Horizontal}).Stage(stage)
	t11 := (&models.Task{Name: "T1.1"}).Stage(stage)
	t12 := (&models.Task{Name: "T1.2"}).Stage(stage)
	t1.SubTasks = []*models.Task{t11, t12}
	lib.RootTasks = []*models.Task{t1}

	// RBS: R1 assigned to T1.2
	r1 := (&models.Resource{Name: "R1"}).Stage(stage)
	lib.RootResources = []*models.Resource{r1}

	rt := (&models.ResourceTask{
		Name:     "R1-T1.2",
		Resource: r1,
		Task:     t12,
	}).Stage(stage)
	lib.ResourceTasks = []*models.ResourceTask{rt}

	diag := (&models.Diagram{
		Name:             "Issue1586Diagram",
		IsChecked:        true,
		IsEditable_:      true,
		DefaultBoxWidth:  250,
		DefaultBoxHeigth: 70,
	}).Stage(stage)
	lib.Diagrams = []*models.Diagram{diag}

	sp1 := (&models.ProductShape{Name: "P1", Product: p1, RectShape: models.RectShape{Width: 250, Height: 70}}).Stage(stage)
	sp11 := (&models.ProductShape{Name: "P1.1", Product: p11, RectShape: models.RectShape{Width: 250, Height: 70}}).Stage(stage)
	sp12 := (&models.ProductShape{Name: "P1.2", Product: p12, RectShape: models.RectShape{Width: 400, Height: 70}}).Stage(stage)
	diag.Product_Shapes = []*models.ProductShape{sp1, sp11, sp12}

	cp11 := (&models.ProductCompositionShape{Name: "P1->P1.1", Product: p11}).Stage(stage)
	cp12 := (&models.ProductCompositionShape{Name: "P1->P1.2", Product: p12}).Stage(stage)
	diag.ProductComposition_Shapes = []*models.ProductCompositionShape{cp11, cp12}

	st1 := (&models.TaskShape{Name: "T1", Task: t1, RectShape: models.RectShape{Width: 250, Height: 70}}).Stage(stage)
	st11 := (&models.TaskShape{Name: "T1.1", Task: t11, RectShape: models.RectShape{Width: 280, Height: 70}}).Stage(stage)
	st12 := (&models.TaskShape{Name: "T1.2", Task: t12, RectShape: models.RectShape{Width: 250, Height: 70}}).Stage(stage)
	diag.Task_Shapes = []*models.TaskShape{st1, st11, st12}

	ct11 := (&models.TaskCompositionShape{Name: "T1->T1.1", Task: t11}).Stage(stage)
	ct12 := (&models.TaskCompositionShape{Name: "T1->T1.2", Task: t12}).Stage(stage)
	diag.TaskComposition_Shapes = []*models.TaskCompositionShape{ct11, ct12}

	sr1 := (&models.ResourceShape{Name: "R1", Resource: r1, RectShape: models.RectShape{Width: 250, Height: 70}}).Stage(stage)
	diag.Resource_Shapes = []*models.ResourceShape{sr1}

	// Default V->V link with CornerOffsetRatio 1.68 (slicing across T1.1 in the "Before" screenshot)
	rtShape := (&models.ResourceTaskShape{
		Name:         "R1 to T1.2",
		ResourceTask: rt,
		LinkShape: models.LinkShape{
			StartOrientation:  models.ORIENTATION_VERTICAL,
			EndOrientation:    models.ORIENTATION_VERTICAL,
			CornerOffsetRatio: 1.68,
			StartRatio:        0.5,
			EndRatio:          0.5,
		},
	}).Stage(stage)
	diag.ResourceTaskShapes = []*models.ResourceTaskShape{rtShape}

	stage.Commit()

	// Run standard Layout first to place boxes exactly as in Issue #1586
	layoutBtn := findDiagramMenuButton(treeStage, "Issue1586Diagram", "Layout")
	if layoutBtn == nil || layoutBtn.OnClick == nil {
		t.Fatal("expected 'Layout' button on diagram menu")
	}
	layoutBtn.OnClick()

	// Verify Layout alone did NOT touch ResourceTaskShape (still V->V, piercing T1.1)
	if rtShape.EndOrientation != models.ORIENTATION_VERTICAL {
		t.Fatalf("expected standard Layout not to alter ResourceTaskShape EndOrientation, got %s", rtShape.EndOrientation)
	}

	origR1X, origR1Y := sr1.X, sr1.Y
	origT12X, origT12Y := st12.X, st12.Y

	// Now click the new "Layout Links" button
	layoutLinksBtn := findDiagramMenuButton(treeStage, "Issue1586Diagram", "Layout Links")
	if layoutLinksBtn == nil || layoutLinksBtn.OnClick == nil {
		t.Fatal("expected 'Layout Links' button on diagram menu")
	}
	layoutLinksBtn.OnClick()

	// 1. Box coordinates must remain untouched
	if sr1.X != origR1X || sr1.Y != origR1Y || st12.X != origT12X || st12.Y != origT12Y {
		t.Errorf("expected box coordinates to stay unchanged after Layout Links")
	}

	// 2. Composition spine must remain untouched
	if ct12.StartOrientation != models.ORIENTATION_VERTICAL || ct12.EndOrientation != models.ORIENTATION_HORIZONTAL ||
		math.Abs(ct12.StartRatio-0.5) > 1e-4 || math.Abs(ct12.EndRatio-0.5) > 1e-4 {
		t.Errorf("expected TaskCompositionShape spine to remain untouched, got %+v", ct12.LinkShape)
	}

	// 3. R1 -> T1.2 must be routed as V -> H (Bottom of R1 to Right of T1.2) centered at 0.5 / 0.5
	if rtShape.StartOrientation != models.ORIENTATION_VERTICAL || rtShape.EndOrientation != models.ORIENTATION_HORIZONTAL {
		t.Errorf("expected V->H route on R1->T1.2, got %s -> %s", rtShape.StartOrientation, rtShape.EndOrientation)
	}
	if math.Abs(rtShape.StartRatio-0.5) > 1e-4 || math.Abs(rtShape.EndRatio-0.5) > 1e-4 {
		t.Errorf("expected (0.5, 0.5) ratios on R1->T1.2, got (%f, %f)", rtShape.StartRatio, rtShape.EndRatio)
	}

	// Verify simulated segments do not intersect T1.1
	segs, sf, ef, bends := linklayout.SimulateRoute(
		linklayout.Box{ID: "R1", X: sr1.X, Y: sr1.Y, Width: sr1.Width, Height: sr1.Height},
		linklayout.Box{ID: "T1.2", X: st12.X, Y: st12.Y, Width: st12.Width, Height: st12.Height},
		linklayout.LinkRoute{
			StartOrientation:  linklayout.Orientation(rtShape.StartOrientation),
			EndOrientation:    linklayout.Orientation(rtShape.EndOrientation),
			StartRatio:        rtShape.StartRatio,
			EndRatio:          rtShape.EndRatio,
			CornerOffsetRatio: rtShape.CornerOffsetRatio,
		},
		5.0,
	)
	if sf != linklayout.SideBottom || ef != linklayout.SideRight || bends != 1 || len(segs) != 2 {
		t.Errorf("expected 1-bend Bottom->Right route, got sf=%v ef=%v bends=%d", sf, ef, bends)
	}
}

func TestLayoutLinksAllDependencyTypesAndTimeDiagramExclusion(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_all_dep_links", "", "", true, false, false)
	stager := models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
		"",
	)
	stage := stack.Stage
	treeStage := stager.GetTreeStage()

	lib := (&models.Library{
		Name:          "RootLib",
		IsRootLibrary: true,
	}).Stage(stage)

	pType := (&models.Product{Name: "SpecType"}).Stage(stage)
	pIn := (&models.Product{Name: "InputSpec", ReferencedProduct: pType}).Stage(stage)
	pMid := (&models.Product{Name: "BlockerProd"}).Stage(stage)
	pOut := (&models.Product{Name: "OutputArtifact"}).Stage(stage)
	lib.RootProducts = []*models.Product{pType, pIn, pMid, pOut}

	t1 := (&models.Task{Name: "Task1", Inputs: []*models.Product{pIn}}).Stage(stage)
	t2 := (&models.Task{Name: "Task2-Obstacle"}).Stage(stage)
	t3 := (&models.Task{Name: "Task3", Predecessors: []*models.Task{t1}, Outputs: []*models.Product{pOut}}).Stage(stage)
	lib.RootTasks = []*models.Task{t1, t2, t3}

	r1 := (&models.Resource{Name: "Lead"}).Stage(stage)
	lib.RootResources = []*models.Resource{r1}
	rt2 := (&models.ResourceTask{Name: "Lead-T2", Resource: r1, Task: t2, RACI: models.RACI_RESPONSIBLE}).Stage(stage)
	rt3 := (&models.ResourceTask{Name: "Lead-T3", Resource: r1, Task: t3, RACI: models.RACI_ACCOUNTABLE}).Stage(stage)
	lib.ResourceTasks = []*models.ResourceTask{rt2, rt3}

	diag := (&models.Diagram{
		Name:        "MixedDepsDiagram",
		IsChecked:   true,
		IsEditable_: true,
	}).Stage(stage)
	timeDiag := (&models.Diagram{
		Name:          "GanttDiagram",
		IsTimeDiagram: true,
		IsEditable_:   true,
	}).Stage(stage)
	lib.Diagrams = []*models.Diagram{diag, timeDiag}

	// Place shapes in 3 columns with intermediate obstacles
	spType := (&models.ProductShape{Name: "PType", Product: pType, RectShape: models.RectShape{X: 60, Y: 60, Width: 240, Height: 70}}).Stage(stage)
	spMid := (&models.ProductShape{Name: "PMid", Product: pMid, RectShape: models.RectShape{X: 60, Y: 160, Width: 240, Height: 70}}).Stage(stage)
	spIn := (&models.ProductShape{Name: "PIn", Product: pIn, RectShape: models.RectShape{X: 60, Y: 260, Width: 240, Height: 70}}).Stage(stage)
	spOut := (&models.ProductShape{Name: "POut", Product: pOut, RectShape: models.RectShape{X: 60, Y: 360, Width: 240, Height: 70}}).Stage(stage)
	diag.Product_Shapes = []*models.ProductShape{spType, spMid, spIn, spOut}

	st1 := (&models.TaskShape{Name: "T1", Task: t1, RectShape: models.RectShape{X: 420, Y: 120, Width: 240, Height: 70}}).Stage(stage)
	st2 := (&models.TaskShape{Name: "T2", Task: t2, RectShape: models.RectShape{X: 420, Y: 220, Width: 240, Height: 70}}).Stage(stage)
	st3 := (&models.TaskShape{Name: "T3", Task: t3, RectShape: models.RectShape{X: 420, Y: 320, Width: 240, Height: 70}}).Stage(stage)
	diag.Task_Shapes = []*models.TaskShape{st1, st2, st3}

	sr1 := (&models.ResourceShape{Name: "R1", Resource: r1, RectShape: models.RectShape{X: 780, Y: 60, Width: 240, Height: 70}}).Stage(stage)
	diag.Resource_Shapes = []*models.ResourceShape{sr1}

	prefShape := (&models.ProductReferenceShape{Name: "PIn->PType", Product: pIn, ReferencedProduct: pType}).Stage(stage)
	diag.ProductReference_Shapes = []*models.ProductReferenceShape{prefShape}

	tinShape := (&models.TaskInputShape{Name: "PIn->T1", Product: pIn, Task: t1}).Stage(stage)
	diag.TaskInputShapes = []*models.TaskInputShape{tinShape}

	toutShape := (&models.TaskOutputShape{Name: "T3->POut", Task: t3, Product: pOut}).Stage(stage)
	diag.TaskOutputShapes = []*models.TaskOutputShape{toutShape}

	tpredShape := (&models.TaskPredecessorShape{Name: "T1->T3", Predecessor: t1, Task: t3}).Stage(stage)
	diag.TaskPredecessorShapes = []*models.TaskPredecessorShape{tpredShape}

	rt2Shape := (&models.ResourceTaskShape{Name: "R1->T2", ResourceTask: rt2}).Stage(stage)
	rt3Shape := (&models.ResourceTaskShape{Name: "R1->T3", ResourceTask: rt3}).Stage(stage)
	diag.ResourceTaskShapes = []*models.ResourceTaskShape{rt2Shape, rt3Shape}

	stage.Commit()

	// Time diagram should NOT expose "Layout Links" button
	if btn := findDiagramMenuButton(treeStage, "GanttDiagram", "Layout Links"); btn != nil {
		t.Errorf("did not expect 'Layout Links' button on Time Diagram menu")
	}
	if timeDiag.LayoutLinks(stager) {
		t.Errorf("expected LayoutLinks on Time Diagram to be a no-op")
	}

	// Regular diagram should optimize all 5 dependency link types cleanly
	btn := findDiagramMenuButton(treeStage, "MixedDepsDiagram", "Layout Links")
	if btn == nil || btn.OnClick == nil {
		t.Fatal("expected 'Layout Links' button on MixedDepsDiagram")
	}
	btn.OnClick()

	// R1->T2 and R1->T3 both exit R1's bottom face (since T1 blocks top entry to T2) with RACI labels -> StartRatios must be separated
	if rt2Shape.StartOrientation != models.ORIENTATION_VERTICAL || rt3Shape.StartOrientation != models.ORIENTATION_VERTICAL {
		t.Errorf("expected R1->T2 and R1->T3 to exit R1 vertically, got %s and %s", rt2Shape.StartOrientation, rt3Shape.StartOrientation)
	}
	if !(rt2Shape.StartRatio < rt3Shape.StartRatio-0.08) {
		t.Errorf("expected labeled R1->T2 StartRatio (%f) < R1->T3 StartRatio (%f) for non-crossing nested L-bends",
			rt2Shape.StartRatio, rt3Shape.StartRatio)
	}

	// PIn->PType skips over PMid in left column -> must not stay on default vertical straight piercing PMid
	if prefShape.StartOrientation == models.ORIENTATION_VERTICAL && prefShape.EndOrientation == models.ORIENTATION_VERTICAL &&
		math.Abs(prefShape.StartRatio-prefShape.EndRatio) < 0.05 {
		t.Errorf("expected PIn->PType to detour around PMid rather than piercing it vertically")
	}

	// T1->T3 skips over T2 in middle column -> must detour around T2
	if tpredShape.StartOrientation == models.ORIENTATION_VERTICAL && tpredShape.EndOrientation == models.ORIENTATION_VERTICAL &&
		math.Abs(tpredShape.StartRatio-tpredShape.EndRatio) < 0.05 {
		t.Errorf("expected T1->T3 predecessor link to detour around T2")
	}
}
