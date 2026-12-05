package main

import (
	"testing"

	"github.com/fullstack-lang/gong/dsm/project/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/project/go/models"
)

func TestAutoLayoutOnSubItemsReorder(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test", "", "", true, false, false)
	stager := models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
		"",
	)
	_ = stager

	stage := stack.Stage

	lib := (&models.Library{
		Name:          "RootLib",
		IsRootLibrary: true,
	}).Stage(stage)

	pA := (&models.Product{
		Name: "A",
	}).Stage(stage)

	pA1 := (&models.Product{
		Name: "A.1",
	}).Stage(stage)

	pA2 := (&models.Product{
		Name: "A.2",
	}).Stage(stage)

	pA.SubProducts = []*models.Product{pA1, pA2}
	lib.RootProducts = []*models.Product{pA}

	diag := (&models.Diagram{
		Name:               "TestDiagram",
		IsInAutoLayoutMode: true,
		IsChecked:          true,
		IsEditable_:        true,
	}).Stage(stage)
	lib.Diagrams = []*models.Diagram{diag}

	pAShape := (&models.ProductShape{
		Name:    "Shape-A",
		Product: pA,
		Width:   250,
		Height:  70,
	}).Stage(stage)

	pA1Shape := (&models.ProductShape{
		Name:    "Shape-A1",
		Product: pA1,
		Width:   250,
		Height:  70,
	}).Stage(stage)

	pA2Shape := (&models.ProductShape{
		Name:    "Shape-A2",
		Product: pA2,
		Width:   250,
		Height:  70,
	}).Stage(stage)

	diag.Product_Shapes = []*models.ProductShape{pAShape, pA1Shape, pA2Shape}

	comp1 := (&models.ProductCompositionShape{
		Name:    "Comp-A-A1",
		Product: pA1,
	}).Stage(stage)
	comp2 := (&models.ProductCompositionShape{
		Name:    "Comp-A-A2",
		Product: pA2,
	}).Stage(stage)
	diag.ProductComposition_Shapes = []*models.ProductCompositionShape{comp1, comp2}

	// First pass commit (triggers enforceSemantic including enforceAutoLayout)
	stage.Commit()

	initialA1X, initialA1Y := pA1Shape.X, pA1Shape.Y
	initialA2X, initialA2Y := pA2Shape.X, pA2Shape.Y

	t.Logf("Initial: A1=(%f, %f), A2=(%f, %f)", initialA1X, initialA1Y, initialA2X, initialA2Y)

	if initialA1X == initialA2X && initialA1Y == initialA2Y {
		t.Fatalf("Shapes should have distinct positions")
	}

	// Now reorder sub items: swap A1 and A2
	pA.SubProducts = []*models.Product{pA2, pA1}

	// Re-commit stage (as happens on probe form save or code update)
	stage.Commit()

	newA1X, newA1Y := pA1Shape.X, pA1Shape.Y
	newA2X, newA2Y := pA2Shape.X, pA2Shape.Y

	t.Logf("Reordered: A1=(%f, %f), A2=(%f, %f)", newA1X, newA1Y, newA2X, newA2Y)

	// Since A2 is now the first child and A1 is the second child,
	// A2 should take A1's old position and A1 should take A2's old position!
	if newA2X != initialA1X || newA2Y != initialA1Y {
		t.Errorf("Expected A2 to take A1's initial position (%f, %f), got (%f, %f)",
			initialA1X, initialA1Y, newA2X, newA2Y)
	}
	if newA1X != initialA2X || newA1Y != initialA2Y {
		t.Errorf("Expected A1 to take A2's initial position (%f, %f), got (%f, %f)",
			initialA2X, initialA2Y, newA1X, newA1Y)
	}

	// Now disable auto layout mode
	diag.IsInAutoLayoutMode = false
	stage.Commit()

	// Swap back
	pA.SubProducts = []*models.Product{pA1, pA2}
	stage.Commit()

	// Since auto layout mode is false, positions should NOT change
	if pA1Shape.X != newA1X || pA1Shape.Y != newA1Y {
		t.Errorf("When IsInAutoLayoutMode is false, A1 position should not change")
	}
	if pA2Shape.X != newA2X || pA2Shape.Y != newA2Y {
		t.Errorf("When IsInAutoLayoutMode is false, A2 position should not change")
	}

	// Test Task SubTasks reordering
	diag.IsInAutoLayoutMode = true

	tT := (&models.Task{Name: "T"}).Stage(stage)
	tT1 := (&models.Task{Name: "T.1"}).Stage(stage)
	tT2 := (&models.Task{Name: "T.2"}).Stage(stage)
	tT.SubTasks = []*models.Task{tT1, tT2}
	lib.RootTasks = []*models.Task{tT}

	tTShape := (&models.TaskShape{Name: "Shape-T", Task: tT, Width: 250, Height: 70}).Stage(stage)
	tT1Shape := (&models.TaskShape{Name: "Shape-T1", Task: tT1, Width: 250, Height: 70}).Stage(stage)
	tT2Shape := (&models.TaskShape{Name: "Shape-T2", Task: tT2, Width: 250, Height: 70}).Stage(stage)
	diag.Task_Shapes = []*models.TaskShape{tTShape, tT1Shape, tT2Shape}

	compT1 := (&models.TaskCompositionShape{Name: "Comp-T-T1", Task: tT1}).Stage(stage)
	compT2 := (&models.TaskCompositionShape{Name: "Comp-T-T2", Task: tT2}).Stage(stage)
	diag.TaskComposition_Shapes = []*models.TaskCompositionShape{compT1, compT2}

	stage.Commit()

	initialT1X := tT1Shape.X
	initialT2X := tT2Shape.X

	// Swap SubTasks
	tT.SubTasks = []*models.Task{tT2, tT1}
	stage.Commit()

	if tT2Shape.X != initialT1X || tT1Shape.X != initialT2X {
		t.Errorf("Expected T2 to take T1's initial X position and vice-versa")
	}
}

func TestAutoLayoutIgnoreFlags(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_ignore", "", "", true, false, false)
	stager := models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
		"",
	)

	stage := stack.Stage

	lib := (&models.Library{
		Name:          "RootLib",
		IsRootLibrary: true,
	}).Stage(stage)

	pIn := (&models.Product{Name: "InputProduct"}).Stage(stage)
	pOut := (&models.Product{Name: "OutputProduct"}).Stage(stage)
	lib.RootProducts = []*models.Product{pIn, pOut}

	tRoot := (&models.Task{
		Name:    "WBS Root",
		Inputs:  []*models.Product{pIn},
		Outputs: []*models.Product{pOut},
	}).Stage(stage)
	tChild1 := (&models.Task{Name: "SubTask 1"}).Stage(stage)
	tChild2 := (&models.Task{Name: "SubTask 2"}).Stage(stage)
	tRoot.SubTasks = []*models.Task{tChild1, tChild2}
	lib.RootTasks = []*models.Task{tRoot}

	res := (&models.Resource{
		Name: "Lead Engineer",
	}).Stage(stage)
	lib.RootResources = []*models.Resource{res}
	rt := (&models.ResourceTask{
		Resource: res,
		Task:     tChild1,
	}).Stage(stage)
	lib.ResourceTasks = []*models.ResourceTask{rt}

	diag := (&models.Diagram{
		Name:                  "WBSMixedDiagram",
		IsInAutoLayoutMode:    true,
		LayoutIgnoreProducts:  true,
		LayoutIgnoreResources: true,
		IsChecked:             true,
		IsEditable_:           true,
	}).Stage(stage)
	lib.Diagrams = []*models.Diagram{diag}

	pInShape := (&models.ProductShape{Name: "Shape-PIn", Product: pIn, X: 420, Y: 310, Width: 250, Height: 70}).Stage(stage)
	pOutShape := (&models.ProductShape{Name: "Shape-POut", Product: pOut, X: 780, Y: 490, Width: 250, Height: 70}).Stage(stage)
	diag.Product_Shapes = []*models.ProductShape{pInShape, pOutShape}

	tRootShape := (&models.TaskShape{Name: "Shape-TRoot", Task: tRoot, Width: 250, Height: 70}).Stage(stage)
	tChild1Shape := (&models.TaskShape{Name: "Shape-T1", Task: tChild1, Width: 250, Height: 70}).Stage(stage)
	tChild2Shape := (&models.TaskShape{Name: "Shape-T2", Task: tChild2, Width: 250, Height: 70}).Stage(stage)
	diag.Task_Shapes = []*models.TaskShape{tRootShape, tChild1Shape, tChild2Shape}

	compT1 := (&models.TaskCompositionShape{Name: "Comp-T1", Task: tChild1}).Stage(stage)
	compT2 := (&models.TaskCompositionShape{Name: "Comp-T2", Task: tChild2}).Stage(stage)
	diag.TaskComposition_Shapes = []*models.TaskCompositionShape{compT1, compT2}

	resShape := (&models.ResourceShape{Name: "Shape-Res", Resource: res, X: 600, Y: 650, Width: 250, Height: 70}).Stage(stage)
	diag.Resource_Shapes = []*models.ResourceShape{resShape}

	stage.Commit()

	// Ignored Products and Resources keep their manual coordinates
	if pInShape.X != 420 || pInShape.Y != 310 {
		t.Errorf("Expected ignored InputProduct shape at (420, 310), got (%f, %f)", pInShape.X, pInShape.Y)
	}
	if pOutShape.X != 780 || pOutShape.Y != 490 {
		t.Errorf("Expected ignored OutputProduct shape at (780, 490), got (%f, %f)", pOutShape.X, pOutShape.Y)
	}
	if resShape.X != 600 || resShape.Y != 650 {
		t.Errorf("Expected ignored Resource shape at (600, 650), got (%f, %f)", resShape.X, resShape.Y)
	}

	// Non-ignored Tasks start at X=50 (not shifted right by ignored Product shapes)
	if tRootShape.X != 50 || tRootShape.Y != 50 {
		t.Errorf("Expected WBS root task shape at (50, 50), got (%f, %f)", tRootShape.X, tRootShape.Y)
	}

	// Explicit Layout() call also respects ignore flags
	diag.Layout(stager)
	if pInShape.X != 420 || pInShape.Y != 310 {
		t.Errorf("Expected explicit Layout() to preserve ignored InputProduct at (420, 310), got (%f, %f)", pInShape.X, pInShape.Y)
	}

	// Test LayoutIgnoreTasks: lock tasks at manual position and enable product auto-layout
	tRootShape.X, tRootShape.Y = 900, 220
	diag.LayoutIgnoreTasks = true
	diag.LayoutIgnoreProducts = false
	stage.Commit()

	if tRootShape.X != 900 || tRootShape.Y != 220 {
		t.Errorf("Expected ignored Task shape to stay at (900, 220), got (%f, %f)", tRootShape.X, tRootShape.Y)
	}
	if pInShape.X != 50 || pInShape.Y != 50 {
		t.Errorf("Expected un-ignored Product shape to be auto-laid out at (50, 50), got (%f, %f)", pInShape.X, pInShape.Y)
	}
}

func TestAutoLayoutEnforcesCompositionLinkRatios(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_link_ratios", "", "", true, false, false)
	stager := models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
		"",
	)
	_ = stager

	stage := stack.Stage

	lib := (&models.Library{
		Name:          "EUROCONTROL",
		IsRootLibrary: true,
	}).Stage(stage)

	rOps := (&models.Resource{
		Name:            "Operations",
		LayoutDirection: models.Vertical,
	}).Stage(stage)
	rNMOC := (&models.Resource{
		Name:            "NMOC",
		LayoutDirection: models.Horizontal,
	}).Stage(stage)
	rCell := (&models.Resource{
		Name: "Tactical ATFCM Cell",
	}).Stage(stage)

	rOps.SubResources = []*models.Resource{rNMOC}
	rNMOC.SubResources = []*models.Resource{rCell}
	lib.RootResources = []*models.Resource{rOps}

	diag := (&models.Diagram{
		Name:               "NMD Directorate & Units 3/3",
		IsInAutoLayoutMode: true,
		IsChecked:          true,
		IsEditable_:        true,
	}).Stage(stage)
	lib.Diagrams = []*models.Diagram{diag}

	sOps := (&models.ResourceShape{Name: "Ops", Resource: rOps, Width: 270, Height: 70}).Stage(stage)
	sNMOC := (&models.ResourceShape{Name: "NMOC", Resource: rNMOC, Width: 270, Height: 70}).Stage(stage)
	sCell := (&models.ResourceShape{Name: "Cell", Resource: rCell, Width: 270, Height: 70}).Stage(stage)
	diag.Resource_Shapes = []*models.ResourceShape{sOps, sNMOC, sCell}

	// Zero-initialized StartRatio/EndRatio (0.0) and manually offset ratios (0.557)
	compOpsNMOC := (&models.ResourceCompositionShape{
		Name:     "Ops-NMOC",
		Resource: rNMOC,
		LinkShape: models.LinkShape{
			StartRatio: 0.556937,
			EndRatio:   0.571752,
		},
	}).Stage(stage)
	compNMOCCell := (&models.ResourceCompositionShape{
		Name:     "NMOC-Cell",
		Resource: rCell,
	}).Stage(stage)
	diag.ResourceComposition_Shapes = []*models.ResourceCompositionShape{compOpsNMOC, compNMOCCell}

	stage.Commit()

	if compOpsNMOC.StartRatio != 0.5 || compOpsNMOC.EndRatio != 0.5 {
		t.Errorf("Expected Ops-NMOC ratios (0.5, 0.5), got (%f, %f)", compOpsNMOC.StartRatio, compOpsNMOC.EndRatio)
	}
	if compOpsNMOC.StartOrientation != models.ORIENTATION_VERTICAL || compOpsNMOC.EndOrientation != models.ORIENTATION_VERTICAL {
		t.Errorf("Expected Ops-NMOC orientations VERTICAL->VERTICAL, got %s->%s", compOpsNMOC.StartOrientation, compOpsNMOC.EndOrientation)
	}
	if compNMOCCell.StartRatio != 0.5 || compNMOCCell.EndRatio != 0.5 {
		t.Errorf("Expected NMOC-Cell ratios (0.5, 0.5), got (%f, %f)", compNMOCCell.StartRatio, compNMOCCell.EndRatio)
	}
	if compNMOCCell.StartOrientation != models.ORIENTATION_VERTICAL || compNMOCCell.EndOrientation != models.ORIENTATION_HORIZONTAL {
		t.Errorf("Expected NMOC-Cell orientations VERTICAL->HORIZONTAL, got %s->%s", compNMOCCell.StartOrientation, compNMOCCell.EndOrientation)
	}
	if compNMOCCell.CornerOffsetRatio != 1.5 {
		t.Errorf("Expected NMOC-Cell CornerOffsetRatio 1.5, got %f", compNMOCCell.CornerOffsetRatio)
	}
}


