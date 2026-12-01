package main

import (
	"testing"

	"github.com/fullstack-lang/gong/dsm/structure/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/structure/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func findButtonByName(node *tree.Node, name string) *tree.Button {
	if node == nil {
		return nil
	}
	for _, b := range node.Buttons {
		if b != nil && b.Name == name {
			return b
		}
	}
	return nil
}

func TestTypedPartShortcutCreatesPartAndShapeAndFiltersCycles(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_part_type_shortcut", "", "", true, true, false)
	stager := models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
	)
	stage := stack.Stage
	rootLib := stager.GetRootLibrary()

	// Single-system stage check: only En-Route ATC Center exists initially -> button must be disabled
	sysATCC := (&models.System{Name: "En-Route ATC Center"}).Stage(stage)
	rootLib.RootSystemes = append(rootLib.RootSystemes, sysATCC)

	diag := (&models.DiagramStructure{
		Name:             "ATCC Overview",
		IsChecked:        true,
		IsEditable_:      true,
		DefaultBoxWidth:  240,
		DefaultBoxHeigth: 70,
		Width:            1200,
		Height:           900,
	}).Stage(stage)
	sysATCC.DiagramStructures = append(sysATCC.DiagramStructures, diag)

	sysATCCShape := (&models.SystemShape{
		Name:      "En-Route ATC Center-ATCC Overview",
		System:    sysATCC,
		RectShape: models.RectShape{X: 40, Y: 40, Width: 1000, Height: 750},
	}).Stage(stage)
	diag.System_Shapes = append(diag.System_Shapes, sysATCCShape)
	stage.Commit()

	getTopPartsNode := func() *tree.Node {
		t.Helper()
		trees := stager.GetTreeStage().GetInstancesSorted[*tree.Tree]()
		if len(trees) == 0 {
			t.Fatalf("expected UX tree")
		}
		if !trees[0].HaveSearch {
			t.Fatalf("expected HaveSearch=true on Library Tree")
		}
		diagNode := findTreeNodeByName(trees[0].RootNodes, "ATCC Overview")
		if diagNode == nil {
			t.Fatalf("expected ATCC Overview diagram node")
		}
		partsNode := findDirectChildByName(diagNode, "Parts")
		if partsNode == nil {
			t.Fatalf("expected Parts node under ATCC Overview")
		}
		return partsNode
	}

	// 1. With only sysATCC staged, self-typing is forbidden so "Add Typed Part" is disabled
	initialPartsNode := getTopPartsNode()
	disabledBtn := findButtonByName(initialPartsNode, "Add Typed Part")
	if disabledBtn == nil || !disabledBtn.IsDisabled {
		t.Fatalf("expected disabled 'Add Typed Part' button when no other non-cyclic System exists, got %+v", disabledBtn)
	}

	// 2. Add Radar Station (in a SubLibrary) and SSR Signal Processor
	subLibSensors := (&models.Library{Name: "Sensors Library"}).Stage(stage)
	rootLib.SubLibraries = append(rootLib.SubLibraries, subLibSensors)

	sysRadarStation := (&models.System{Name: "Radar Station"}).Stage(stage)
	sysSSRProcessor := (&models.System{Name: "SSR Signal Processor"}).Stage(stage)
	subLibSensors.RootSystemes = append(subLibSensors.RootSystemes, sysRadarStation, sysSSRProcessor)
	stage.Commit()

	partsNode := getTopPartsNode()
	toggleBtn := findButtonByName(partsNode, "Add Typed Part")
	if toggleBtn == nil || toggleBtn.IsDisabled {
		t.Fatalf("expected enabled 'Add Typed Part' button once candidate Systems exist, got %+v", toggleBtn)
	}

	// 3. Toggle open the in-tree System picker on Parts
	toggleBtn.OnClick()

	partsNode = getTopPartsNode()
	if !partsNode.IsExpanded {
		t.Fatalf("expected Parts node to expand when System picker is opened")
	}
	if findButtonByName(partsNode, "Hide System Types") == nil {
		t.Fatalf("expected toggle button to switch to 'Hide System Types' while open")
	}
	if len(partsNode.Children) == 0 || partsNode.Children[0].Name != "Add Part of Type" {
		t.Fatalf("expected 'Add Part of Type' at index 0 of Parts children, got %+v", partsNode.Children)
	}
	pickerFolder := partsNode.Children[0]
	if !pickerFolder.IsExpanded {
		t.Fatalf("expected 'Add Part of Type' node to be expanded")
	}

	// Must list Radar Station and SSR Signal Processor, and MUST NOT list En-Route ATC Center (owning system)
	if findDirectChildByName(pickerFolder, "En-Route ATC Center") != nil {
		t.Fatalf("expected owning System 'En-Route ATC Center' to be excluded from picker")
	}
	radarOption := findDirectChildByName(pickerFolder, "Radar Station")
	ssrOption := findDirectChildByName(pickerFolder, "SSR Signal Processor")
	if radarOption == nil || ssrOption == nil {
		t.Fatalf("expected both 'Radar Station' and 'SSR Signal Processor' in picker, got radar=%v ssr=%v", radarOption, ssrOption)
	}

	// 4. Click "Radar Station" -> creates abstract Part (Type=Radar Station, in rename mode) + concrete PartShape, closes picker
	radarOption.OnClick(&tree.Node{ClientOnY: 220})

	if len(sysATCC.Parts) != 1 {
		t.Fatalf("expected 1 Part on En-Route ATC Center, got %d", len(sysATCC.Parts))
	}
	southRadar := sysATCC.Parts[0]
	if southRadar.Type != sysRadarStation {
		t.Fatalf("expected created Part.Type == Radar Station, got %v", southRadar.Type)
	}
	if !southRadar.GetIsInRenameMode() {
		t.Fatalf("expected newly created typed Part to enter inline rename mode")
	}
	if len(diag.Part_Shapes) != 1 || diag.Part_Shapes[0].Part != southRadar {
		t.Fatalf("expected concrete PartShape automatically added to diagram, got %+v", diag.Part_Shapes)
	}

	partsNode = getTopPartsNode()
	if findDirectChildByName(partsNode, "Add Part of Type") != nil {
		t.Fatalf("expected 'Add Part of Type' picker to close after selecting a System")
	}
	editingPartNode := findDirectChildByName(partsNode, "")
	if editingPartNode == nil || !editingPartNode.IsInEditMode {
		t.Fatalf("expected unnamed Part node in edit mode under Parts, got %+v", editingPartNode)
	}

	// 5. Inline rename to "South Radar" -> updates Part.Name, tree label, PartShape.Name, and SVG rect
	editingPartNode.OnNameChange("South Radar")

	if southRadar.Name != "South Radar" || southRadar.GetIsInRenameMode() {
		t.Fatalf("expected Part renamed to 'South Radar' and out of rename mode, got Name=%q rename=%v",
			southRadar.Name, southRadar.GetIsInRenameMode())
	}
	if diag.Part_Shapes[0].Name != "South Radar-ATCC Overview" {
		t.Fatalf("expected PartShape name synced to 'South Radar-ATCC Overview', got %q", diag.Part_Shapes[0].Name)
	}

	partsNode = getTopPartsNode()
	southRadarNode := findDirectChildByName(partsNode, "South Radar : Radar Station")
	if southRadarNode == nil || !southRadarNode.IsChecked {
		t.Fatalf("expected checked 'South Radar : Radar Station' node under Parts, got %+v", southRadarNode)
	}

	svgObj := stager.GetSvgObject()
	var southRadarRect *svg.Rect
	for _, r := range svgObj.Layers[0].Rects {
		if r.Name == "South Radar-ATCC Overview" {
			southRadarRect = r
			break
		}
	}
	if southRadarRect == nil || len(southRadarRect.RectAnchoredTexts) == 0 ||
		southRadarRect.RectAnchoredTexts[0].Content != "South Radar : Radar Station" {
		t.Fatalf("expected SVG rect 'South Radar-ATCC Overview' titled 'South Radar : Radar Station', got %+v", southRadarRect)
	}

	// 6. Nested Parts under "South Radar : Radar Station" -> must exclude BOTH "Radar Station" (direct self-cycle)
	// AND "En-Route ATC Center" (indirect cycle via En-Route ATC Center -> South Radar : Radar Station)!
	nestedPartsNode := findDirectChildByName(southRadarNode, "Parts")
	if nestedPartsNode == nil {
		t.Fatalf("expected nested 'Parts' node under typed Part 'South Radar : Radar Station'")
	}
	nestedToggleBtn := findButtonByName(nestedPartsNode, "Add Typed Part")
	if nestedToggleBtn == nil || nestedToggleBtn.IsDisabled {
		t.Fatalf("expected enabled 'Add Typed Part' button on nested Parts node")
	}
	nestedToggleBtn.OnClick()

	southRadarNode = findDirectChildByName(getTopPartsNode(), "South Radar : Radar Station")
	nestedPartsNode = findDirectChildByName(southRadarNode, "Parts")
	nestedPicker := findDirectChildByName(nestedPartsNode, "Add Part of Type")
	if nestedPicker == nil {
		t.Fatalf("expected 'Add Part of Type' open under nested Parts")
	}
	if findDirectChildByName(nestedPicker, "Radar Station") != nil {
		t.Fatalf("expected 'Radar Station' excluded from its own Parts picker (direct cycle)")
	}
	if findDirectChildByName(nestedPicker, "En-Route ATC Center") != nil {
		t.Fatalf("expected 'En-Route ATC Center' excluded from Radar Station's Parts picker (indirect cycle)")
	}
	nestedSSROption := findDirectChildByName(nestedPicker, "SSR Signal Processor")
	if nestedSSROption == nil {
		t.Fatalf("expected 'SSR Signal Processor' available in nested Parts picker")
	}

	// Trigger via the "+" button on the candidate System row and rename via model/form commit
	addSSRBtn := findButtonByName(nestedSSROption, "Add Part : SSR Signal Processor")
	if addSSRBtn == nil {
		t.Fatalf("expected 'Add Part : SSR Signal Processor' button on candidate System row")
	}
	addSSRBtn.OnClick()

	if len(sysRadarStation.Parts) != 1 || sysRadarStation.Parts[0].Type != sysSSRProcessor {
		t.Fatalf("expected nested Part of type 'SSR Signal Processor' created on Radar Station, got %+v", sysRadarStation.Parts)
	}
	if len(diag.Part_Shapes) != 2 {
		t.Fatalf("expected 2 Part_Shapes (South Radar + nested part) on diagram, got %d", len(diag.Part_Shapes))
	}

	rxProcPart := sysRadarStation.Parts[0]
	rxProcPart.Name = "RxProcessor"
	rxProcPart.SetIsInRenameMode(false)
	stage.Commit()

	var nestedShape *models.PartShape
	for _, ps := range diag.Part_Shapes {
		if ps.Part == rxProcPart {
			nestedShape = ps
			break
		}
	}
	if nestedShape == nil || nestedShape.ParentPartShape != diag.Part_Shapes[0] {
		t.Fatalf("expected nested PartShape parented to South Radar shape, got %+v", nestedShape)
	}
	if nestedShape.Name != "South Radar-RxProcessor-ATCC Overview" {
		t.Fatalf("expected nested PartShape name synced to 'South Radar-RxProcessor-ATCC Overview', got %q", nestedShape.Name)
	}
}
