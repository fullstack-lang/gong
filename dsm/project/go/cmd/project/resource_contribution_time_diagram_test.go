package main

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/fullstack-lang/gong/dsm/project/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/project/go/models"
	svg_models "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree_models "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func TestResourceContributionTimeDiagramStackingAndOverload(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_res_contrib_time_diagram", "", "", true, false, false)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe, "")
	stage := stack.Stage

	lib := stager.GetRootLibrary()
	lib.Name = "Resource Contribution Test Lib"
	lib.IsExpanded = true

	for _, d := range stage.GetInstancesSorted[*models.Diagram]() {
		d.IsChecked = false
	}

	rAlice := (&models.Resource{Name: "Alice"}).Stage(stage)
	rBob := (&models.Resource{Name: "Bob"}).Stage(stage)
	lib.RootResources = []*models.Resource{rAlice, rBob}

	// Week 1 (May 4-8): t1 & t2 run in parallel
	t1 := (&models.Task{
		Name:     "Backend API",
		Start:    utcDate(2026, time.May, 4),
		End:      utcDate(2026, time.May, 8),
		IsAllDay: true,
	}).Stage(stage)
	t2 := (&models.Task{
		Name:     "Event Bus",
		Start:    utcDate(2026, time.May, 4),
		End:      utcDate(2026, time.May, 8),
		IsAllDay: true,
	}).Stage(stage)
	// Week 2 (May 11-15): t3 (100%) & t4 (50%) overlap on Alice -> 150% overload
	t3 := (&models.Task{
		Name:     "Load Tuning",
		Start:    utcDate(2026, time.May, 11),
		End:      utcDate(2026, time.May, 15),
		IsAllDay: true,
	}).Stage(stage)
	t4 := (&models.Task{
		Name:     "Hotfix Support",
		Start:    utcDate(2026, time.May, 11),
		End:      utcDate(2026, time.May, 15),
		IsAllDay: true,
	}).Stage(stage)
	lib.RootTasks = []*models.Task{t1, t2, t3, t4}

	// Alice: Week 1 = 50% + 50% (100% balanced stack); Week 2 = 100% + 50% (150% overload)
	// Bob: Week 1 = 50% (spare capacity); Week 2 = 100% (full capacity)
	lib.ResourceTasks = []*models.ResourceTask{
		(&models.ResourceTask{Resource: rAlice, Task: t1, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rAlice, Task: t2, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rAlice, Task: t3, RACI: models.RACI_RESPONSIBLE_ACCOUNTABLE, ContributionPercentage: 100}).Stage(stage),
		(&models.ResourceTask{Resource: rAlice, Task: t4, RACI: models.RACI_CONSULTED, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rBob, Task: t1, RACI: models.RACI_CONSULTED, ContributionPercentage: 50}).Stage(stage),
		(&models.ResourceTask{Resource: rBob, Task: t3, RACI: models.RACI_RESPONSIBLE, ContributionPercentage: 100}).Stage(stage),
	}

	diag := (&models.Diagram{
		Name:                   "Resource Contribution View",
		IsTimeDiagram:          true,
		TimeDiagramType:        models.TIME_DIAGRAM_RESOURCE_CONTRIBUTION,
		IsChecked:              true,
		IsEditable_:            true,
		IsExpanded:             true,
		HideWeekendsPeriod:     true,
		TimeStep:               1,
		TimeStepScale:          models.WEEKS,
		LaneHeight:             100.0,
		RatioBarToLaneHeight:   0.80,
		YTopMargin:             40.0,
		XLeftText:              10.0,
		TextHeight:             15.0,
		XLeftLanes:             240.0,
		XRightMargin:           1040.0,
		DateYOffset:            15.0,
		IsResourcesNodeExpanded: true,
		IsWBSNodeExpanded:       true,
	}).Stage(stage)
	lib.Diagrams = append(lib.Diagrams, diag)

	for _, res := range []*models.Resource{rAlice, rBob} {
		diag.Resource_Shapes = append(diag.Resource_Shapes, (&models.ResourceShape{
			Name:     diag.Name + "-" + res.Name,
			Resource: res,
		}).Stage(stage))
	}
	for _, task := range []*models.Task{t1, t2, t3, t4} {
		diag.Task_Shapes = append(diag.Task_Shapes, (&models.TaskShape{
			Name: diag.Name + "-" + task.Name,
			Task: task,
		}).Stage(stage))
	}

	stage.Commit()

	// 1. Verify timeline dates were computed from resource task allocations (without TaskGroupShapes)
	if !diag.ComputedStart.Equal(utcDate(2026, time.May, 4)) {
		t.Fatalf("expected ComputedStart 2026-05-04, got %v", diag.ComputedStart)
	}
	if !diag.ComputedEnd.Equal(utcDate(2026, time.May, 16)) {
		t.Fatalf("expected ComputedEnd 2026-05-16 (all-day exclusive end), got %v", diag.ComputedEnd)
	}

	svgObj := stager.GetSvgObject()
	if svgObj == nil || len(svgObj.Layers) == 0 {
		t.Fatal("expected rendered SVG object with layers")
	}
	layer0 := svgObj.Layers[0]

	rectsByName := make(map[string]*svg_models.Rect)
	for _, r := range layer0.Rects {
		rectsByName[r.Name] = r
	}

	// 2. Verify default DisplayOverload is false: Alice's lane expands for 150% stacked bars (100 + 40 = 140, without 20px badge headroom)
	if diag.DisplayOverload {
		t.Fatal("expected DisplayOverload to default to false")
	}
	aliceLane := rectsByName["Alice"]
	bobLane := rectsByName["Bob"]
	if aliceLane == nil || bobLane == nil {
		t.Fatalf("expected Alice and Bob lane rects, got alice=%v bob=%v", aliceLane, bobLane)
	}
	if math.Abs(bobLane.Height-100.0) > 0.01 {
		t.Errorf("expected Bob lane height 100.0 (peak <= 100%%), got %.2f", bobLane.Height)
	}
	// Base 100 + 50% of capacityHeight (0.5 * 80 = 40) = 140 when DisplayOverload is false
	if math.Abs(aliceLane.Height-140.0) > 0.01 {
		t.Errorf("expected Alice lane height 140.0 when DisplayOverload is false, got %.2f", aliceLane.Height)
	}

	// 3. Verify two concurrent 50% bars on Alice stack without vertical overlap and sum to 100% capacityHeight (80px)
	aliceT1 := rectsByName["Alice - Backend API (50%)"]
	aliceT2 := rectsByName["Alice - Event Bus (50%)"]
	if aliceT1 == nil || aliceT2 == nil {
		t.Fatalf("expected Alice 50%% bars for Backend API and Event Bus")
	}
	if math.Abs(aliceT1.X-aliceT2.X) > 0.01 || math.Abs(aliceT1.Width-aliceT2.Width) > 0.01 {
		t.Errorf("expected parallel Week 1 bars to share X and Width, got (%.1f, %.1f) vs (%.1f, %.1f)",
			aliceT1.X, aliceT1.Width, aliceT2.X, aliceT2.Width)
	}
	upperBar, lowerBar := aliceT1, aliceT2
	if lowerBar.Y < upperBar.Y {
		upperBar, lowerBar = lowerBar, upperBar
	}
	if upperBar.Y+upperBar.Height > lowerBar.Y+0.01 {
		t.Errorf("expected stacked 50%% bars not to overlap vertically: upper [%.1f..%.1f], lower [%.1f..%.1f]",
			upperBar.Y, upperBar.Y+upperBar.Height, lowerBar.Y, lowerBar.Y+lowerBar.Height)
	}
	if math.Abs(lowerBar.Height-40.0) > 0.01 {
		t.Errorf("expected lower 50%% bar height = 40.0, got %.2f", lowerBar.Height)
	}

	// 4. Verify 100% bar height == 80.0 (full capacityHeight)
	bobT3 := rectsByName["Bob - Load Tuning (100%)"]
	if bobT3 == nil {
		t.Fatal("expected Bob 100% bar for Load Tuning")
	}
	if math.Abs(bobT3.Height-80.0) > 0.01 {
		t.Errorf("expected 100%% bar height = 80.0, got %.2f", bobT3.Height)
	}

	// 5. Verify overload indicators are NOT displayed when DisplayOverload is false
	if rectsByName["Alice Overload Window 1"] != nil {
		t.Error("did not expect 'Alice Overload Window 1' highlight rect when DisplayOverload is false")
	}
	for _, txt := range layer0.Texts {
		if strings.Contains(txt.Content, "OVERLOAD") || strings.Contains(txt.Content, "150%") {
			t.Errorf("did not expect overload callout text when DisplayOverload is false, got %q", txt.Content)
		}
	}
	foundNeutralAlicePeakHeader := false
	for _, rat := range aliceLane.RectAnchoredTexts {
		if strings.Contains(rat.Content, "Overload") {
			t.Errorf("did not expect '(Overload)' in Alice lane header when DisplayOverload is false, got %q", rat.Content)
		}
		if rat.Content == "Peak load: 150%" && rat.Color == "#455A64" {
			foundNeutralAlicePeakHeader = true
		}
	}
	if !foundNeutralAlicePeakHeader {
		t.Error("expected Alice lane header to display neutral 'Peak load: 150%' when DisplayOverload is false")
	}
	aliceHotfixBar := rectsByName["Alice - Hotfix Support (50%)"]
	if aliceHotfixBar == nil {
		t.Fatal("expected 'Alice - Hotfix Support (50%)' bar")
	}
	if aliceHotfixBar.Color == "#EF5350" {
		t.Errorf("did not expect red overload bar color #EF5350 when DisplayOverload is false, got %s", aliceHotfixBar.Color)
	}
	for _, ln := range layer0.Lines {
		if ln.Name == "Alice 100% Capacity" && ln.Stroke != "#78909C" {
			t.Errorf("expected neutral 100%% capacity line stroke #78909C when DisplayOverload is false, got %s", ln.Stroke)
		}
	}

	// 6. Toggle DisplayOverload ON via diagram tree menu button and verify all overload indicators appear
	findMenuBtn := func(diagName, btnName string) *tree_models.Button {
		ts := stager.GetTreeStage()
		for node := range *ts.GetInstancesSet[*tree_models.Node]() {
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

	displayOverloadBtn := findMenuBtn(diag.Name, "Display Overload")
	if displayOverloadBtn == nil || displayOverloadBtn.OnClick == nil {
		t.Fatal("expected 'Display Overload' button on Resource Contribution Time Diagram tree node")
	}
	displayOverloadBtn.OnClick()
	if !diag.DisplayOverload {
		t.Fatal("expected clicking 'Display Overload' to set DisplayOverload = true")
	}

	layer0 = stager.GetSvgObject().Layers[0]
	rectsByName = make(map[string]*svg_models.Rect)
	for _, r := range layer0.Rects {
		rectsByName[r.Name] = r
	}
	aliceLane = rectsByName["Alice"]
	// Base 100 + 50% of capacityHeight (40) + 20 badge headroom = 160
	if math.Abs(aliceLane.Height-160.0) > 0.01 {
		t.Errorf("expected Alice overloaded lane height 160.0 when DisplayOverload is true, got %.2f", aliceLane.Height)
	}
	if rectsByName["Alice Overload Window 1"] == nil {
		t.Error("expected 'Alice Overload Window 1' highlight rect in SVG when DisplayOverload is true")
	}
	foundOverloadText := false
	for _, txt := range layer0.Texts {
		if strings.Contains(txt.Content, "150%") {
			foundOverloadText = true
			break
		}
	}
	if !foundOverloadText {
		t.Error("expected 150% overload callout text in SVG layer when DisplayOverload is true")
	}
	foundAlicePeakHeader := false
	for _, rat := range aliceLane.RectAnchoredTexts {
		if strings.Contains(rat.Content, "150%") && strings.Contains(rat.Content, "Overload") && rat.Color == "#C62828" {
			foundAlicePeakHeader = true
			break
		}
	}
	if !foundAlicePeakHeader {
		t.Error("expected Alice lane header to display red 'Peak: 150% (Overload)' when DisplayOverload is true")
	}
	if rectsByName["Alice - Hotfix Support (50%)"].Color != "#EF5350" {
		t.Errorf("expected red overload bar color #EF5350 when DisplayOverload is true, got %s", rectsByName["Alice - Hotfix Support (50%)"].Color)
	}
	for _, ln := range layer0.Lines {
		if ln.Name == "Alice 100% Capacity" && ln.Stroke != "#D32F2F" {
			t.Errorf("expected red 100%% capacity line stroke #D32F2F when DisplayOverload is true, got %s", ln.Stroke)
		}
	}

	// Verify Copy Diagram preserves DisplayOverload
	copyBtn := findMenuBtn(diag.Name, "Copy Diagram")
	if copyBtn == nil || copyBtn.OnClick == nil {
		t.Fatal("expected 'Copy Diagram' button on diagram tree node")
	}
	copyBtn.OnClick()
	var copiedDiag *models.Diagram
	for _, d := range stage.GetInstancesSorted[*models.Diagram]() {
		if d.Name == diag.Name+" copy" {
			copiedDiag = d
			break
		}
	}
	if copiedDiag == nil || !copiedDiag.DisplayOverload {
		t.Errorf("expected copied diagram to preserve DisplayOverload = true, got %v", copiedDiag)
	}

	// Toggle DisplayOverload back OFF via 'Hide Overload' button
	hideOverloadBtn := findMenuBtn(diag.Name, "Hide Overload")
	if hideOverloadBtn == nil || hideOverloadBtn.OnClick == nil {
		t.Fatal("expected 'Hide Overload' button on diagram tree node when DisplayOverload is true")
	}
	hideOverloadBtn.OnClick()
	if diag.DisplayOverload {
		t.Error("expected clicking 'Hide Overload' to set DisplayOverload = false")
	}

	// 7. Verify diagram tree menu button can toggle Resource Contribution Time Diagram mode
	unsetBtn := findMenuBtn(diag.Name, "Unset Resource Contribution Time Diagram")
	if unsetBtn == nil || unsetBtn.OnClick == nil {
		t.Fatal("expected 'Unset Resource Contribution Time Diagram' button on diagram tree node")
	}
	unsetBtn.OnClick()
	if diag.IsTimeDiagram {
		t.Error("expected clicking Unset Resource Contribution Time Diagram to set IsTimeDiagram = false")
	}
}
