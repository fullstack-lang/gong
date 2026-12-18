package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/process/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/process/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func hasSubProcessMarkerPaths(r *svg.Rect) (hasBox bool, hasPlus bool) {
	if r == nil {
		return false, false
	}
	for _, p := range r.RectAnchoredPaths {
		if strings.HasSuffix(p.Name, "_subprocess_box") {
			if p.RectAnchorType == svg.RECT_BOTTOM &&
				!p.ScalePropotionnally &&
				p.StrokeOpacity == 1.0 &&
				p.X_Offset == -7.0 &&
				p.Y_Offset == -18.0 {
				hasBox = true
			}
		}
		if strings.HasSuffix(p.Name, "_subprocess_plus") {
			if p.RectAnchorType == svg.RECT_BOTTOM &&
				!p.ScalePropotionnally &&
				p.StrokeOpacity == 1.0 &&
				p.Color == "none" &&
				p.X_Offset == -7.0 &&
				p.Y_Offset == -18.0 {
				hasPlus = true
			}
		}
	}
	return hasBox, hasPlus
}

func TestIssue1613_TypedTaskSubProcessVisualCueAndSemantics(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_issue1613_typed_task", "", "", true, true, false)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe)
	stage := stack.Stage

	rootLib := stager.GetRootLibrary()
	rootLib.Name = "RootLib"
	rootLib.IsExpandedTmp = true
	rootLib.IsProcessesNodeExpanded = true

	subProc := (&models.Process{
		Name: "Credit Evaluation",
	}).Stage(stage)
	mainProc := (&models.Process{
		Name: "Order Intake",
	}).Stage(stage)
	rootLib.RootProcesses = append(rootLib.RootProcesses, mainProc, subProc)

	lane := (&models.Participant{Name: "Sales Desk"}).Stage(stage)
	mainProc.Participants = append(mainProc.Participants, lane)

	typedDiffTask := (&models.Task{
		Name:                     "Check Credit",
		Type:                     subProc,
		IsTaskNameNotProcessName: true,
	}).Stage(stage)
	typedSameTask := (&models.Task{
		Name:                     "",
		Type:                     subProc,
		IsTaskNameNotProcessName: false,
	}).Stage(stage)
	untypedTask := (&models.Task{
		Name: "Confirm Order",
	}).Stage(stage)

	// Pseudo-nodes mistakenly assigned a Type must have Type cleared by semantic enforcement
	pseudoStart := (&models.Task{Name: "Start", IsStartTask: true, Type: subProc}).Stage(stage)
	pseudoEnd := (&models.Task{Name: "End", IsEndTask: true, Type: subProc}).Stage(stage)
	pseudoFork := (&models.Task{Name: "Fork", IsForkJoin: true, Type: subProc}).Stage(stage)
	pseudoDecision := (&models.Task{Name: "Decide", IsDecisionNode: true, Type: subProc}).Stage(stage)

	lane.Tasks = append(lane.Tasks, typedDiffTask, typedSameTask, untypedTask, pseudoStart, pseudoEnd, pseudoFork, pseudoDecision)

	diag := (&models.DiagramProcess{
		Name:        "IntakeView",
		IsChecked:   true,
		IsEditable_: true,
		Width:       1200,
		Height:      900,
	}).Stage(stage)
	mainProc.DiagramProcesss = append(mainProc.DiagramProcesss, diag)

	pShape := (&models.ProcessShape{
		Name:      "Order Intake-IntakeView",
		Process:   mainProc,
		RectShape: models.RectShape{X: 50, Y: 40, Width: 700, Height: 700},
	}).Stage(stage)
	diag.Process_Shapes = append(diag.Process_Shapes, pShape)

	lShape := (&models.ParticipantShape{
		Name:        "Sales Desk-IntakeView",
		Participant: lane,
		WidthWeight: 1.0,
	}).Stage(stage)
	diag.Participant_Shapes = append(diag.Participant_Shapes, lShape)

	addTS := func(task *models.Task, x, y, w, h float64) {
		ts := (&models.TaskShape{
			Name:      task.Name + "-IntakeView",
			Task:      task,
			RectShape: models.RectShape{X: x, Y: y, Width: w, Height: h},
		}).Stage(stage)
		diag.Task_Shapes = append(diag.Task_Shapes, ts)
	}
	addTS(typedDiffTask, 120, 200, 240, 72)
	addTS(typedSameTask, 120, 310, 240, 72)
	addTS(untypedTask, 120, 420, 240, 65)
	addTS(pseudoStart, 120, 520, 120, 20)
	addTS(pseudoEnd, 120, 570, 120, 36)
	addTS(pseudoFork, 120, 630, 200, 8)
	addTS(pseudoDecision, 120, 660, 50, 50)

	stage.Commit()

	// 1. Semantic enforcement on pseudo-nodes & name sync on typedSameTask
	for _, pseudo := range []*models.Task{pseudoStart, pseudoEnd, pseudoFork, pseudoDecision} {
		if pseudo.Type != nil {
			t.Fatalf("expected pseudo-node %q Type to be cleared by semantic enforcement, got %v", pseudo.Name, pseudo.Type)
		}
	}
	if typedSameTask.Name != "Credit Evaluation" {
		t.Fatalf("expected typedSameTask Name synced to %q, got %q", "Credit Evaluation", typedSameTask.Name)
	}

	// 2. SVG rendering: BPMN Call-Activity border, [+] marker, ": TypeName" label, and drill-down URLPath
	svgObj := stager.GetSvgObject()
	if svgObj == nil || len(svgObj.Layers) == 0 {
		t.Fatalf("expected rendered SVG layer")
	}
	layer := svgObj.Layers[0]

	diffRect := findSvgRectByName(layer, "Check Credit")
	sameRect := findSvgRectByName(layer, "Credit Evaluation")
	untypedRect := findSvgRectByName(layer, "Confirm Order")
	if diffRect == nil || sameRect == nil || untypedRect == nil {
		t.Fatalf("expected SVG rects for typed and untyped tasks; got diff=%v same=%v untyped=%v", diffRect, sameRect, untypedRect)
	}

	for _, r := range []*svg.Rect{diffRect, sameRect} {
		if r.Stroke != "#42A5F5" || r.StrokeWidth != 3.0 || r.StrokeOpacity != 1.0 {
			t.Fatalf("typed task %q: expected Stroke=#42A5F5 StrokeWidth=3.0 StrokeOpacity=1.0, got %q %.1f %.1f",
				r.Name, r.Stroke, r.StrokeWidth, r.StrokeOpacity)
		}
		hasBox, hasPlus := hasSubProcessMarkerPaths(r)
		if !hasBox || !hasPlus {
			t.Fatalf("typed task %q: expected bottom-center [+] sub-process marker paths (hasBox=%v hasPlus=%v)",
				r.Name, hasBox, hasPlus)
		}
		if !strings.Contains(r.URLPath, "References/Processes/") {
			t.Fatalf("typed task %q: expected URLPath pointing to References/Processes/..., got %q", r.Name, r.URLPath)
		}
	}

	normText := func(r *svg.Rect) string {
		if len(r.RectAnchoredTexts) == 0 {
			return ""
		}
		return strings.Join(strings.Fields(r.RectAnchoredTexts[0].Content), " ")
	}
	if got := normText(diffRect); got != "Check Credit : Credit Evaluation" {
		t.Fatalf("expected typedDiffTask label %q, got %q", "Check Credit : Credit Evaluation", got)
	}
	if diffRect.RectAnchoredTexts[0].Y_Offset != -6.0 {
		t.Fatalf("expected typed task title Y_Offset=-6.0, got %v", diffRect.RectAnchoredTexts[0].Y_Offset)
	}
	if got := normText(sameRect); got != "Credit Evaluation" {
		t.Fatalf("expected typedSameTask label %q without duplicate type suffix, got %q", "Credit Evaluation", got)
	}

	if untypedRect.Stroke != "#90CAF9" || untypedRect.StrokeWidth != 1.5 || untypedRect.StrokeOpacity != 1.0 {
		t.Fatalf("untyped task: expected Stroke=#90CAF9 StrokeWidth=1.5 StrokeOpacity=1.0, got %q %.1f %.1f",
			untypedRect.Stroke, untypedRect.StrokeWidth, untypedRect.StrokeOpacity)
	}
	if hasBox, hasPlus := hasSubProcessMarkerPaths(untypedRect); hasBox || hasPlus {
		t.Fatalf("untyped task must not have sub-process [+] marker paths")
	}
	if !strings.Contains(untypedRect.URLPath, "References/Tasks/") {
		t.Fatalf("untyped task: expected URLPath pointing to References/Tasks/..., got %q", untypedRect.URLPath)
	}

	// 3. UX Tree: preceding icon, tooltip, label, and inline rename behavior
	trees := stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
	if len(trees) == 0 {
		t.Fatalf("expected UX tree")
	}
	roots := trees[0].RootNodes
	tasksNodePath := []string{"RootLib", "Processes", "Order Intake", "IntakeView", "Participants", "Sales Desk", "Tasks"}

	typedDiffNode := findTreeNodeByPath(roots, append(tasksNodePath, "Check Credit : Credit Evaluation")...)
	if typedDiffNode == nil {
		t.Fatalf("expected tree node 'Check Credit : Credit Evaluation' under %v", tasksNodePath)
	}
	if !typedDiffNode.IsWithPreceedingIcon || typedDiffNode.PreceedingIcon != "add_box" {
		t.Fatalf("expected typed task tree node to have preceding icon 'add_box', got icon=%v/%q",
			typedDiffNode.IsWithPreceedingIcon, typedDiffNode.PreceedingIcon)
	}
	if !typedDiffNode.HasToolTip || !strings.Contains(typedDiffNode.ToolTipText, "Credit Evaluation") {
		t.Fatalf("expected typed task tooltip mentioning 'Credit Evaluation', got %v/%q",
			typedDiffNode.HasToolTip, typedDiffNode.ToolTipText)
	}

	untypedNode := findTreeNodeByPath(roots, append(tasksNodePath, "Confirm Order")...)
	if untypedNode == nil {
		t.Fatalf("expected tree node 'Confirm Order'")
	}
	if untypedNode.IsWithPreceedingIcon {
		t.Fatalf("did not expect preceding sub-process icon on untyped task node")
	}

	// Renaming typed task in tree to match its Type name clears IsTaskNameNotProcessName
	typedDiffNode.OnNameChange("Credit Evaluation")
	if typedDiffTask.Name != "Credit Evaluation" || typedDiffTask.IsTaskNameNotProcessName {
		t.Fatalf("expected IsTaskNameNotProcessName=false when renamed to Type.Name, got Name=%q flag=%v",
			typedDiffTask.Name, typedDiffTask.IsTaskNameNotProcessName)
	}
}

func TestIssue1613_OrderToCashExampleLayoutAndSubProcess(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_issue1613_o2c", "data/order_to_cash.go", "", true, false, false)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe)
	stage := stack.Stage

	processes := stage.GetInstancesSorted[*models.Process]()
	if len(processes) != 2 {
		t.Fatalf("expected 2 processes in data/order_to_cash.go (main + sub-process), got %d", len(processes))
	}

	var validateTask *models.Task
	for _, task := range stage.GetInstancesSorted[*models.Task]() {
		if task.Name == "Receive & Validate Order" {
			validateTask = task
			break
		}
	}
	if validateTask == nil || validateTask.Type == nil || validateTask.Type.Name != "Order & Credit Check" {
		t.Fatalf("expected 'Receive & Validate Order' to be typed by 'Order & Credit Check', got %v", validateTask)
	}

	diags := stage.GetInstancesSorted[*models.DiagramProcess]()
	if len(diags) != 4 {
		t.Fatalf("expected 4 diagrams in data/order_to_cash.go, got %d", len(diags))
	}

	type box struct {
		label      string
		x, y, w, h float64
	}
	boxesOverlap := func(a, b box) bool {
		const eps = 0.5
		return a.x+eps < b.x+b.w && a.x+a.w-eps > b.x &&
			a.y+eps < b.y+b.h && a.y+a.h-eps > b.y
	}

	for _, d := range diags {
		for _, other := range diags {
			other.IsChecked = (other == d)
		}
		stage.Commit()

		svgObj := stager.GetSvgObject()
		if svgObj == nil || len(svgObj.Layers) == 0 {
			t.Fatalf("diagram %q: expected rendered SVG layer", d.Name)
		}
		layer := svgObj.Layers[0]

		taskNames := make(map[string]bool)
		hasValidateInDiag := false
		for _, ts := range d.Task_Shapes {
			if !ts.IsHidden && ts.Task != nil {
				taskNames[ts.Task.Name] = true
				if ts.Task == validateTask {
					hasValidateInDiag = true
				}
			}
		}
		dataNames := make(map[string]bool)
		for _, ds := range d.Data_Shapes {
			if !ds.IsHidden && ds.Data != nil {
				dataNames[ds.Data.Name] = true
			}
		}
		extNames := make(map[string]bool)
		for _, eps := range d.ExternalParticipant_Shapes {
			if !eps.IsHidden {
				extNames[eps.Name] = true
			}
		}
		laneNames := make(map[string]bool)
		for _, ps := range d.Participant_Shapes {
			if !ps.IsHidden {
				laneNames[ps.Name] = true
			}
		}

		var foreground []box
		var laneResourceBands []box
		for _, r := range layer.Rects {
			switch {
			case taskNames[r.Name]:
				foreground = append(foreground, box{label: "Task:" + r.Name, x: r.X, y: r.Y, w: r.Width, h: r.Height})
				if r.Name == "Receive & Validate Order" {
					hasBox, hasPlus := hasSubProcessMarkerPaths(r)
					if r.StrokeWidth != 3.0 || !hasBox || !hasPlus {
						t.Errorf("diagram %q: expected 'Receive & Validate Order' to render BPMN [+] sub-process cues", d.Name)
					}
				}
			case dataNames[r.Name]:
				foreground = append(foreground, box{label: "Data:" + r.Name, x: r.X, y: r.Y, w: r.Width, h: r.Height})
			case extNames[r.Name]:
				foreground = append(foreground, box{label: "ExtParticipant:" + r.Name, x: r.X, y: r.Y, w: r.Width, h: r.Height})
			case laneNames[r.Name]:
				maxResBottom := 0.0
				for _, ar := range r.RectAnchoredRects {
					if ar.Y_Offset >= 0 && ar.Y_Offset+ar.Height > maxResBottom {
						maxResBottom = ar.Y_Offset + ar.Height
					}
				}
				if maxResBottom > 0 {
					laneResourceBands = append(laneResourceBands, box{
						label: "LaneResources:" + r.Name,
						x:     r.X,
						y:     r.Y,
						w:     r.Width,
						h:     maxResBottom,
					})
				}
			}
		}

		if hasValidateInDiag && findSvgRectByName(layer, "Receive & Validate Order") == nil {
			t.Errorf("diagram %q: missing SVG rect for 'Receive & Validate Order'", d.Name)
		}

		// Verify zero pairwise overlaps among foreground Task, Data, and ExternalParticipant boxes
		for i := 0; i < len(foreground); i++ {
			for j := i + 1; j < len(foreground); j++ {
				if boxesOverlap(foreground[i], foreground[j]) {
					t.Errorf("diagram %q: foreground boxes overlap: %s (%.1f,%.1f %.1fx%.1f) vs %s (%.1f,%.1f %.1fx%.1f)",
						d.Name,
						foreground[i].label, foreground[i].x, foreground[i].y, foreground[i].w, foreground[i].h,
						foreground[j].label, foreground[j].x, foreground[j].y, foreground[j].w, foreground[j].h)
				}
			}
			// Verify no Task/Data overlaps swimlane allocated resource header boxes
			for _, band := range laneResourceBands {
				if boxesOverlap(foreground[i], band) {
					t.Errorf("diagram %q: %s (%.1f,%.1f %.1fx%.1f) overlaps %s (%.1f,%.1f %.1fx%.1f)",
						d.Name,
						foreground[i].label, foreground[i].x, foreground[i].y, foreground[i].w, foreground[i].h,
						band.label, band.x, band.y, band.w, band.h)
				}
			}
		}
	}
}

func TestIssue1613_ProbeDataFlowDropdownAlphabeticalOrder(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_issue1613_probe_sort", "", "", true, true, false)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe)
	stage := stack.Stage

	rootLib := stager.GetRootLibrary()
	proc := (&models.Process{Name: "Sort Test Process"}).Stage(stage)
	rootLib.RootProcesses = append(rootLib.RootProcesses, proc)
	lane := (&models.Participant{Name: "Operations"}).Stage(stage)
	proc.Participants = append(proc.Participants, lane)

	// Stage tasks deliberately out of alphabetical order
	tZebra := (&models.Task{Name: "Zebra Task"}).Stage(stage)
	tCharlie := (&models.Task{Name: "charlie task"}).Stage(stage)
	tAlpha := (&models.Task{Name: "Alpha Task"}).Stage(stage)
	tMiddle := (&models.Task{Name: "Middle Task"}).Stage(stage)
	lane.Tasks = append(lane.Tasks, tZebra, tCharlie, tAlpha, tMiddle)

	df := (&models.DataFlow{
		Name:      "Sample Flow",
		Type:      models.DataFlow_Task2Task,
		StartTask: tZebra,
		EndTask:   tMiddle,
	}).Stage(stage)
	rootLib.RootDataFlows = append(rootLib.RootDataFlows, df)
	proc.DataFlows = append(proc.DataFlows, df)
	stage.Commit()

	stack.Probe.FillUpFormFromGongstruct(df, "DataFlow")
	formStage := stack.Probe.GetFormStage()
	fgs := formStage.GetInstancesSorted[*form.FormGroup]()
	if len(fgs) == 0 {
		t.Fatalf("expected FormGroup for DataFlow")
	}
	fg := fgs[0]

	findSelect := func(divName string) *form.FormFieldSelect {
		for _, fd := range fg.FormDivs {
			if fd.Name == divName && len(fd.FormFields) > 0 {
				return fd.FormFields[0].FormFieldSelect
			}
		}
		return nil
	}

	wantOrder := []string{"Alpha Task", "charlie task", "Middle Task", "Zebra Task"}
	for _, fieldName := range []string{"StartTask", "EndTask"} {
		sel := findSelect(fieldName)
		if sel == nil {
			t.Fatalf("expected FormFieldSelect for %q", fieldName)
		}
		if sel.PreserveInitialOrder {
			t.Fatalf("%s: expected PreserveInitialOrder=false so dropdown options stay sorted alphabetically", fieldName)
		}
		var got []string
		for _, opt := range sel.Options {
			got = append(got, opt.Name)
		}
		if !slices.Equal(got, wantOrder) {
			t.Fatalf("%s: expected alphabetical options %v, got %v", fieldName, wantOrder, got)
		}
	}

	endSel := findSelect("EndTask")
	if endSel.Value == nil || endSel.Value.Name != "Middle Task" {
		t.Fatalf("expected initial EndTask Value 'Middle Task', got %v", endSel.Value)
	}

	// Select "Alpha Task" from sorted options and save form
	var alphaOpt *form.Option
	for _, opt := range endSel.Options {
		if opt.Name == "Alpha Task" {
			alphaOpt = opt
			break
		}
	}
	if alphaOpt == nil {
		t.Fatalf("missing 'Alpha Task' option")
	}
	endSel.Value = alphaOpt
	formStage.Commit()
	fg.OnSave.OnSave()

	if df.EndTask != tAlpha {
		t.Fatalf("expected DataFlow.EndTask updated to %q, got %v", tAlpha.Name, df.EndTask)
	}
	_ = tCharlie
}

func TestIssue1613_LibraryDataFolderExcludesFlowsAndSubDatasWrapper(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_issue1613_data_tree", "", "", true, true, false)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe)
	stage := stack.Stage

	rootLib := stager.GetRootLibrary()
	rootLib.Name = "RootLib"
	rootLib.IsExpandedTmp = true
	rootLib.IsDatasNodeExpanded = true

	subA := (&models.Data{Name: "Order Line"}).Stage(stage)
	subB := (&models.Data{Name: "Shipping Address"}).Stage(stage)
	parentData := (&models.Data{
		Name:     "Sales Order",
		SubDatas: []*models.Data{subA, subB},
	}).Stage(stage)
	rootLib.RootDatas = append(rootLib.RootDatas, parentData)
	rootLib.DatasWhoseNodeIsExpanded = append(rootLib.DatasWhoseNodeIsExpanded, parentData)

	proc := (&models.Process{Name: "Sample Proc"}).Stage(stage)
	rootLib.RootProcesses = append(rootLib.RootProcesses, proc)
	lane := (&models.Participant{Name: "Desk"}).Stage(stage)
	proc.Participants = append(proc.Participants, lane)
	t1 := (&models.Task{Name: "Task 1"}).Stage(stage)
	t2 := (&models.Task{Name: "Task 2"}).Stage(stage)
	lane.Tasks = append(lane.Tasks, t1, t2)

	df := (&models.DataFlow{
		Name:      "Order DataFlow",
		Type:      models.DataFlow_Task2Task,
		StartTask: t1,
		EndTask:   t2,
		Datas:     []*models.Data{parentData},
	}).Stage(stage)
	rootLib.RootDataFlows = append(rootLib.RootDataFlows, df)
	proc.DataFlows = append(proc.DataFlows, df)

	cf := (&models.ControlFlow{
		Name:  "Order ControlFlow",
		Start: t1,
		End:   t2,
		Datas: []*models.Data{parentData},
	}).Stage(stage)
	lane.ControlFlows = append(lane.ControlFlows, cf)

	stage.Commit()

	trees := stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
	if len(trees) == 0 {
		t.Fatalf("expected UX tree")
	}
	roots := trees[0].RootNodes

	dataFolder := findTreeNodeByPath(roots, "RootLib", "Data")
	if dataFolder == nil {
		t.Fatalf("expected 'Data' folder under RootLib")
	}
	if len(dataFolder.Children) != 1 || dataFolder.Children[0].Name != "Sales Order" {
		t.Fatalf("expected only top-level Data 'Sales Order' under RootLib -> Data, got %d children", len(dataFolder.Children))
	}

	salesOrderNode := dataFolder.Children[0]
	var childNames []string
	for _, ch := range salesOrderNode.Children {
		if ch.Name == "Sub Datas" || ch.Name == df.Name || ch.Name == cf.Name {
			t.Fatalf("unexpected child %q under Library -> Data -> Sales Order", ch.Name)
		}
		childNames = append(childNames, ch.Name)
	}
	wantChildren := []string{"Order Line", "Shipping Address"}
	if !slices.Equal(childNames, wantChildren) {
		t.Fatalf("expected direct SubData children %v under Sales Order, got %v", wantChildren, childNames)
	}
}
