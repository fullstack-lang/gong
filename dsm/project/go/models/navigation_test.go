package models

import (
	"net/http"
	"slices"
	"testing"
	"time"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func findMenuItemByName(items []*svg.MenuItem, name string) *svg.MenuItem {
	for _, it := range items {
		if it.Name == name {
			return it
		}
	}
	return nil
}

func findTreeButtonByName(buttons []*tree.Button, name string) *tree.Button {
	for _, b := range buttons {
		if b.Name == name {
			return b
		}
	}
	return nil
}

func findTreeNodeByPath(roots []*tree.Node, names ...string) *tree.Node {
	curList := roots
	var cur *tree.Node
	for _, target := range names {
		cur = nil
		for _, candidate := range curList {
			if candidate.Name == target {
				cur = candidate
				break
			}
		}
		if cur == nil {
			return nil
		}
		curList = cur.Children
	}
	return cur
}

func TestBidirectionalDiagramTreeNavigation(t *testing.T) {
	mux := http.NewServeMux()
	stage := NewStage("nav_test")
	probe := &stubProbe{formStage: form.NewStage("nav_test-form")}

	rootLib := (&Library{
		Name:              "Program Library",
		IsRootLibrary:     true,
		NbPixPerCharacter: 8,
	}).Stage(stage)

	prod := (&Product{Name: "Flight Sensor Spec"}).Stage(stage)
	rootLib.RootProducts = append(rootLib.RootProducts, prod)

	parentTask := (&Task{
		Name:  "Subsystem Integration",
		Start: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC),
	}).Stage(stage)
	childTask := (&Task{
		Name:   "Calibrate IMU",
		Start:  time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC),
		End:    time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC),
		Inputs: []*Product{prod},
	}).Stage(stage)
	parentTask.SubTasks = append(parentTask.SubTasks, childTask)
	rootLib.RootTasks = append(rootLib.RootTasks, parentTask)

	tg := (&TaskGroup{
		Name:  "Phase 1",
		Tasks: []*Task{childTask},
	}).Stage(stage)
	childTask.TaskGroups = append(childTask.TaskGroups, tg)
	rootLib.RootTaskGroups = append(rootLib.RootTaskGroups, tg)

	alice := (&Resource{Name: "Alice"}).Stage(stage)
	rootLib.RootResources = append(rootLib.RootResources, alice)
	rt := (&ResourceTask{
		Name:     "Alice -> Calibrate IMU",
		Resource: alice,
		Task:     childTask,
		RACI:     RACI_RESPONSIBLE,
	}).Stage(stage)
	rootLib.ResourceTasks = append(rootLib.ResourceTasks, rt)

	diag1 := (&Diagram{
		Name:             "WBS Diagram",
		IsChecked:        true,
		IsEditable_:      true,
		DefaultBoxWidth:  180,
		DefaultBoxHeigth: 70,
		Width:            2000,
		Height:           1500,
	}).Stage(stage)
	diag2 := (&Diagram{
		Name:                 "Gantt View",
		IsChecked:            false,
		IsEditable_:          true,
		IsTimeDiagram:        true,
		LaneHeight:           60,
		RatioBarToLaneHeight: 0.6,
		XLeftLanes:           200,
		XLeftText:            16,
		TextHeight:           14,
		DefaultBoxWidth:      180,
		DefaultBoxHeigth:     70,
		Width:                2400,
		Height:               1200,
	}).Stage(stage)
	rootLib.Diagrams = append(rootLib.Diagrams, diag1, diag2)

	prodShape1 := (&ProductShape{Name: "Flight Sensor Spec-WBS Diagram", Product: prod, RectShape: RectShape{X: 80, Y: 80, Width: 180, Height: 70}}).Stage(stage)
	parentShape1 := (&TaskShape{Name: "Subsystem Integration-WBS Diagram", Task: parentTask, RectShape: RectShape{X: 350, Y: 80, Width: 180, Height: 70}}).Stage(stage)
	childShape1 := (&TaskShape{Name: "Calibrate IMU-WBS Diagram", Task: childTask, RectShape: RectShape{X: 350, Y: 240, Width: 180, Height: 70}}).Stage(stage)
	inputLink1 := (&TaskInputShape{Name: "Flight Sensor Spec to Calibrate IMU", Product: prod, Task: childTask}).Stage(stage)
	diag1.Product_Shapes = append(diag1.Product_Shapes, prodShape1)
	diag1.Task_Shapes = append(diag1.Task_Shapes, parentShape1, childShape1)
	diag1.TaskInputShapes = append(diag1.TaskInputShapes, inputLink1)

	tgShape2 := (&TaskGroupShape{Name: "Phase 1-Gantt View", TaskGroup: tg}).Stage(stage)
	childShape2 := (&TaskShape{Name: "Calibrate IMU-Gantt View", Task: childTask}).Stage(stage)
	diag2.TaskGroupShapes = append(diag2.TaskGroupShapes, tgShape2)
	diag2.Task_Shapes = append(diag2.Task_Shapes, childShape2)

	stager := NewStager(mux, stage, probe, "")

	// Collapse tree branches to verify "Show in tree" expands only the required ancestor path
	rootLib.IsExpanded = false
	diag1.IsExpanded = false
	diag1.IsWBSNodeExpanded = false
	diag1.IsTaskGroupsNodeExpanded = true
	diag1.TaskGroupsWhoseNodeIsExpanded = []*TaskGroup{tg}
	diag1.TasksWhoseNodeIsExpanded = nil
	stager.RefreshViews()

	childRect := diag1.map_Task_Rect[childTask]
	if childRect == nil {
		t.Fatal("expected svg.Rect for childTask on diag1")
	}

	// 1. Verify RMB MenuItems on diagram shape
	showInTree := findMenuItemByName(childRect.MenuItems, "Show in tree")
	if showInTree == nil || showInTree.OnClick == nil {
		t.Fatalf("expected 'Show in tree' menu item on childRect, got %+v", childRect.MenuItems)
	}
	showInTreeAs := findMenuItemByName(childRect.MenuItems, "Show in tree as")
	if showInTreeAs == nil || len(showInTreeAs.SubItems) != 2 {
		t.Fatalf("expected 'Show in tree as' with 2 secondary roles (TaskGroup & Resource), got %+v", showInTreeAs)
	}
	showInOtherDiag := findMenuItemByName(childRect.MenuItems, "Show in other diagram (1)")
	if showInOtherDiag == nil || len(showInOtherDiag.SubItems) != 1 || showInOtherDiag.SubItems[0].Name != "Gantt View" {
		t.Fatalf("expected 'Show in other diagram (1)' -> 'Gantt View', got %+v", showInOtherDiag)
	}

	// 2. Execute Diagram -> Tree ("Show in tree")
	showInTree.OnClick()

	if !rootLib.IsExpanded || !diag1.IsExpanded || !diag1.IsWBSNodeExpanded {
		t.Fatalf("expected rootLib, diag1, and WBS folder to be expanded")
	}
	if !slices.Contains(diag1.TasksWhoseNodeIsExpanded, parentTask) {
		t.Fatalf("expected parentTask to be expanded in diag1.TasksWhoseNodeIsExpanded")
	}

	trees := stager.treeStage.GetInstancesSorted[*tree.Tree]()
	if len(trees) != 1 {
		t.Fatalf("expected 1 staged tree, got %d", len(trees))
	}
	canonicalNode := findTreeNodeByPath(trees[0].RootNodes, "Program Library", "WBS Diagram", "Tasks", "Subsystem Integration", "Calibrate IMU")
	if canonicalNode == nil {
		t.Fatal("failed to find canonical WBS node for 'Calibrate IMU'")
	}
	if !canonicalNode.IsFocused || canonicalNode.BackgroundColor != "#E3F2FD" {
		t.Fatalf("expected canonical node IsFocused=true & BackgroundColor=#E3F2FD, got IsFocused=%v bg=%q", canonicalNode.IsFocused, canonicalNode.BackgroundColor)
	}

	secondaryTGNode := findTreeNodeByPath(trees[0].RootNodes, "Program Library", "WBS Diagram", "Tasks", "TaskGroups", "Phase 1", "Calibrate IMU")
	if secondaryTGNode == nil {
		t.Fatal("failed to find secondary TaskGroup node for 'Calibrate IMU'")
	}
	if secondaryTGNode.IsFocused || secondaryTGNode.BackgroundColor != "#F3F8FE" {
		t.Fatalf("expected secondary TaskGroup node IsFocused=false & BackgroundColor=#F3F8FE, got IsFocused=%v bg=%q", secondaryTGNode.IsFocused, secondaryTGNode.BackgroundColor)
	}

	// 3. Execute secondary role jump ("Show in tree as" -> "TaskGroup: Phase 1")
	tgRoleItem := findMenuItemByName(showInTreeAs.SubItems, "TaskGroup: Phase 1")
	if tgRoleItem == nil {
		t.Fatal("missing 'TaskGroup: Phase 1' submenu item")
	}
	tgRoleItem.OnClick()

	trees = stager.treeStage.GetInstancesSorted[*tree.Tree]()
	secondaryTGNode = findTreeNodeByPath(trees[0].RootNodes, "Program Library", "WBS Diagram", "Tasks", "TaskGroups", "Phase 1", "Calibrate IMU")
	canonicalNode = findTreeNodeByPath(trees[0].RootNodes, "Program Library", "WBS Diagram", "Tasks", "Subsystem Integration", "Calibrate IMU")
	if !secondaryTGNode.IsFocused || secondaryTGNode.BackgroundColor != "#E3F2FD" {
		t.Fatalf("expected TaskGroup role node to receive primary focus, got IsFocused=%v bg=%q", secondaryTGNode.IsFocused, secondaryTGNode.BackgroundColor)
	}
	if canonicalNode.IsFocused || canonicalNode.BackgroundColor != "#F3F8FE" {
		t.Fatalf("expected WBS node to receive secondary tint when TaskGroup role is focused")
	}

	// 4. Verify Tree -> Diagram RMB / menu actions & EnsureRenameIsFirst invariant
	if canonicalNode.Menu == nil || len(canonicalNode.Menu.Buttons) == 0 || canonicalNode.Menu.Buttons[0].Name != "Rename" {
		t.Fatalf("expected 'Rename' to remain first button in node.Menu, got %+v", canonicalNode.Menu)
	}
	locateBtn := findTreeButtonByName(canonicalNode.Menu.Buttons, "Locate on diagram")
	if locateBtn == nil || locateBtn.IsDisabled {
		t.Fatalf("expected enabled 'Locate on diagram' button in node menu, got %+v", locateBtn)
	}
	locateOtherBtn := findTreeButtonByName(canonicalNode.Menu.Buttons, "Locate in other diagram (1)")
	if locateOtherBtn == nil || len(locateOtherBtn.SubButtons) != 1 || locateOtherBtn.SubButtons[0].Name != "Gantt View" {
		t.Fatalf("expected 'Locate in other diagram (1)' -> 'Gantt View' submenu, got %+v", locateOtherBtn)
	}

	commitsBeforeLocate := len(stage.GetForwardCommits())
	locateBtn.OnClick()
	if len(stage.GetForwardCommits()) != commitsBeforeLocate {
		t.Fatalf("pure 'Locate on diagram' should not create a stage delta commit")
	}
	locatedRect := diag1.map_Task_Rect[childTask]
	if locatedRect == nil || !locatedRect.IsHighlighted || !locatedRect.IsFocused {
		t.Fatalf("expected located svg.Rect to have IsHighlighted=true and IsFocused=true, got %+v", locatedRect)
	}

	// 5. Hidden shape -> "Unhide & locate on diagram"
	childShape1.SetIsHidden(true)
	stage.Commit()
	trees = stager.treeStage.GetInstancesSorted[*tree.Tree]()
	canonicalNode = findTreeNodeByPath(trees[0].RootNodes, "Program Library", "WBS Diagram", "Tasks", "Subsystem Integration", "Calibrate IMU")
	unhideBtn := findTreeButtonByName(canonicalNode.Menu.Buttons, "Unhide & locate on diagram")
	if unhideBtn == nil {
		t.Fatalf("expected 'Unhide & locate on diagram' when shape is hidden")
	}
	unhideBtn.OnClick()
	if childShape1.GetIsHidden() {
		t.Fatal("expected shape to be unhidden after 'Unhide & locate on diagram'")
	}
	if r := diag1.map_Task_Rect[childTask]; r == nil || !r.IsHighlighted || !r.IsFocused {
		t.Fatalf("expected unhidden shape to be highlighted and focused")
	}

	// 6. Link RMB -> "Show link in tree" & Tree -> "Locate link on diagram"
	var inputSvgLink *svg.Link
	for _, layer := range stager.svgObject.Layers {
		for _, l := range layer.Links {
			if l.Start == diag1.map_Product_Rect[prod] && l.End == diag1.map_Task_Rect[childTask] {
				inputSvgLink = l
				break
			}
		}
	}
	if inputSvgLink == nil {
		t.Fatal("expected svg.Link for TaskInputShape")
	}
	showLinkInTree := findMenuItemByName(inputSvgLink.MenuItems, "Show link in tree")
	if showLinkInTree == nil {
		t.Fatal("expected 'Show link in tree' on inputSvgLink.MenuItems")
	}
	diag1.TasksWhoseInputNodeIsExpanded = nil
	showLinkInTree.OnClick()

	if !slices.Contains(diag1.TasksWhoseInputNodeIsExpanded, childTask) {
		t.Fatal("expected childTask In folder to expand on 'Show link in tree'")
	}
	trees = stager.treeStage.GetInstancesSorted[*tree.Tree]()
	inProdNode := findTreeNodeByPath(trees[0].RootNodes, "Program Library", "WBS Diagram", "Tasks", "Subsystem Integration", "Calibrate IMU", "In (1)", "Flight Sensor Spec")
	if inProdNode == nil || !inProdNode.IsFocused || inProdNode.BackgroundColor != "#E3F2FD" {
		t.Fatalf("expected In (1) -> Flight Sensor Spec node to be focused and highlighted, got %+v", inProdNode)
	}
	locateLinkBtn := findTreeButtonByName(inProdNode.Menu.Buttons, "Locate link on diagram")
	if locateLinkBtn == nil {
		t.Fatal("expected 'Locate link on diagram' on In (1) -> Flight Sensor Spec node")
	}
	locateLinkBtn.OnClick()
	var refreshedLink *svg.Link
	for _, layer := range stager.svgObject.Layers {
		for _, l := range layer.Links {
			if l.Start == diag1.map_Product_Rect[prod] && l.End == diag1.map_Task_Rect[childTask] {
				refreshedLink = l
				break
			}
		}
	}
	if refreshedLink == nil || !refreshedLink.IsHighlighted || !refreshedLink.IsFocused {
		t.Fatalf("expected svg.Link to be highlighted and focused after 'Locate link on diagram'")
	}

	// 7. Cross-diagram jump to Gantt Time Diagram ("Show in other diagram (1)" -> "Gantt View")
	childRect = diag1.map_Task_Rect[childTask]
	showInOtherDiag = findMenuItemByName(childRect.MenuItems, "Show in other diagram (1)")
	showInOtherDiag.SubItems[0].OnClick()

	if diag1.IsChecked || !diag2.IsChecked {
		t.Fatalf("expected active diagram to switch from diag1 to diag2")
	}
	ganttBarRect := diag2.map_Task_Rect[childTask]
	if ganttBarRect == nil || !ganttBarRect.IsHighlighted || !ganttBarRect.IsFocused {
		t.Fatalf("expected Gantt bar on diag2 to be highlighted and focused after cross-diagram jump, got %+v", ganttBarRect)
	}
}
