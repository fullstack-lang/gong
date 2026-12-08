package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/process/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/process/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func selectFormEnumOption(t *testing.T, fg *form.FormGroup, fieldName, optionCode string) {
	t.Helper()
	for _, div := range fg.FormDivs {
		if div.Name != fieldName {
			continue
		}
		if len(div.FormFields) == 0 || div.FormFields[0].FormFieldSelect == nil {
			t.Fatalf("expected FormFieldSelect on %q", fieldName)
		}
		sel := div.FormFields[0].FormFieldSelect
		for _, opt := range sel.Options {
			if opt.Name == optionCode {
				sel.Value = opt
				return
			}
		}
		t.Fatalf("option %q not found on field %q", optionCode, fieldName)
	}
	t.Fatalf("form div %q not found", fieldName)
}

func TestIssue1590_DataFlowDirectionBothWaysProbeSvgAndPersistence(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_data_flow_direction_1590", "", "", true, true, false)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe)
	stage := stack.Stage

	rootLib := stager.GetRootLibrary()
	rootLib.Name = "RootLib"

	orderData := (&models.Data{Name: "Customer Order"}).Stage(stage)
	rootLib.RootDatas = append(rootLib.RootDatas, orderData)

	ordersDB := (&models.DataStore{
		Name:  "Orders DB",
		Datas: []*models.Data{orderData},
	}).Stage(stage)
	rootLib.RootDataStores = append(rootLib.RootDataStores, ordersDB)

	proc := (&models.Process{Name: "Order Management"}).Stage(stage)
	rootLib.RootProcesses = append(rootLib.RootProcesses, proc)

	operator := (&models.ExternalParticipant{Name: "Order Clerk"}).Stage(stage)
	proc.ExternalParticipants = append(proc.ExternalParticipants, operator)

	lane := (&models.Participant{Name: "Backoffice"}).Stage(stage)
	proc.Participants = append(proc.Participants, lane)

	editTask := (&models.Task{Name: "Edit Customer Order"}).Stage(stage)
	lane.Tasks = append(lane.Tasks, editTask)

	// Stage a DataFlow with empty Direction to verify semantic defaulting to Forward
	legacyDF := (&models.DataFlow{
		Name:           "Order Clerk to Edit Customer Order",
		Type:           models.DataFlow_ExternalParticipant2Task,
		StartParticipant: operator,
		EndTask:        editTask,
		Datas:          []*models.Data{orderData},
	}).Stage(stage)
	rootLib.RootDataFlows = append(rootLib.RootDataFlows, legacyDF)
	proc.DataFlows = append(proc.DataFlows, legacyDF)

	diag := (&models.DiagramProcess{
		Name:             "EditView",
		IsChecked:        true,
		IsEditable_:      true,
		DefaultBoxWidth:  220,
		DefaultBoxHeigth: 65,
		Width:            1200,
		Height:           800,
	}).Stage(stage)
	proc.DiagramProcesss = append(proc.DiagramProcesss, diag)

	diag.Process_Shapes = append(diag.Process_Shapes, (&models.ProcessShape{
		Name:      "Order Management-EditView",
		Process:   proc,
		RectShape: models.RectShape{X: 250, Y: 50, Width: 600, Height: 550},
	}).Stage(stage))
	diag.Participant_Shapes = append(diag.Participant_Shapes, (&models.ParticipantShape{
		Name:        "Backoffice-EditView",
		Participant: lane,
		WidthWeight: 1.0,
	}).Stage(stage))
	diag.ExternalParticipant_Shapes = append(diag.ExternalParticipant_Shapes, (&models.ExternalParticipantShape{
		Name:                "Order Clerk-EditView",
		ExternalParticipant: operator,
		RectShape:           models.RectShape{X: 40, Y: 140, Width: 160, Height: 65},
		TailHeigth:          360,
	}).Stage(stage))
	diag.Task_Shapes = append(diag.Task_Shapes, (&models.TaskShape{
		Name:      "Edit Customer Order-EditView",
		Task:      editTask,
		RectShape: models.RectShape{X: 310, Y: 240, Width: 220, Height: 65},
	}).Stage(stage))
	diag.DataStore_Shapes = append(diag.DataStore_Shapes, (&models.DataStoreShape{
		Name:      "Orders DB-EditView",
		DataStore: ordersDB,
		RectShape: models.RectShape{X: 900, Y: 230, Width: 140, Height: 80},
	}).Stage(stage))
	diag.DataFlow_Shapes = append(diag.DataFlow_Shapes, (&models.DataFlowShape{
		Name:     legacyDF.Name,
		DataFlow: legacyDF,
		LinkShape: models.LinkShape{
			StartOrientation: models.ORIENTATION_HORIZONTAL,
			EndOrientation:   models.ORIENTATION_HORIZONTAL,
			StartRatio:       0.5,
			EndRatio:         0.5,
		},
	}).Stage(stage))

	stage.Commit()

	// 1. Empty Direction on legacy/programmatic DataFlow defaults to Forward
	if legacyDF.Direction != models.Forward {
		t.Fatalf("expected empty DataFlow.Direction to default to Forward, got %q", legacyDF.Direction)
	}

	// 2. Interactive SVG link drawing from Task -> DataStore initializes Direction to Forward
	svgObj := stager.GetSvgObject()
	var taskRect, dbRect *svg.Rect
	for _, r := range svgObj.Layers[0].Rects {
		switch r.Name {
		case "Edit Customer Order":
			taskRect = r
		case "Orders DB":
			dbRect = r
		}
	}
	if taskRect == nil || dbRect == nil {
		t.Fatalf("expected taskRect and dbRect in SVG")
	}

	svgObj.DrawingState = svg.DRAWING_LINK
	svgObj.OnUpdate(&svg.SVG{
		DrawingState: svg.NOT_DRAWING_LINK,
		StartRect:    taskRect,
		EndRect:      dbRect,
	})

	var storeDF *models.DataFlow
	for _, df := range stage.GetInstancesSorted[*models.DataFlow]() {
		if df.Type == models.DataFlow_Task2DataStore && df.StartTask == editTask && df.EndDataStore == ordersDB {
			storeDF = df
			break
		}
	}
	if storeDF == nil {
		t.Fatalf("expected Task2DataStore DataFlow to be created")
	}
	if storeDF.Direction != models.Forward {
		t.Fatalf("expected newly drawn Task2DataStore DataFlow.Direction == Forward, got %q", storeDF.Direction)
	}

	findStoreSvgLink := func() *svg.Link {
		for _, l := range stager.GetSvgObject().Layers[0].Links {
			if l.Start != nil && l.End != nil && l.Start.Name == "Edit Customer Order" && l.End.Name == "Orders DB" {
				return l
			}
		}
		t.Fatalf("expected rendered svg.Link between Edit Customer Order and Orders DB")
		return nil
	}

	link := findStoreSvgLink()
	if !link.HasEndArrow || link.HasStartArrow {
		t.Fatalf("Forward direction: expected HasEndArrow=true HasStartArrow=false, got end=%v start=%v", link.HasEndArrow, link.HasStartArrow)
	}

	svgForwardStr, _, _ := stager.GetSvgObject().GenerateString()

	// 3. Switch Task <-> DataStore DataFlow Direction via Probe Form through BothWays, Backward, Unspecified
	formStage := stack.Probe.GetFormStage()
	setDirectionViaProbe := func(df *models.DataFlow, dir models.DataFlowDirection) {
		stack.Probe.FillUpFormFromGongstruct(df, "DataFlow")
		fg := formStage.GetInstancesSorted[*form.FormGroup]()[0]
		selectFormEnumOption(t, fg, "Direction", string(dir))
		formStage.Commit()
		fg.OnSave.OnSave()
	}

	setDirectionViaProbe(storeDF, models.BothWays)
	if storeDF.Direction != models.BothWays {
		t.Fatalf("expected storeDF.Direction == BothWays after probe save, got %q", storeDF.Direction)
	}
	link = findStoreSvgLink()
	if !link.HasEndArrow || !link.HasStartArrow || link.StartArrowSize != link.EndArrowSize || link.StartArrowSize <= 0 {
		t.Fatalf("BothWays direction: expected HasStartArrow=true HasEndArrow=true StartArrowSize==EndArrowSize>0, got start=%v(%g) end=%v(%g)",
			link.HasStartArrow, link.StartArrowSize, link.HasEndArrow, link.EndArrowSize)
	}

	svgBothWaysStr, _, _ := stager.GetSvgObject().GenerateString()
	// Static SVG export adds one <path> element per arrowhead in WriteSVGEndArrow, so BothWays emits +1 <path> over Forward
	if strings.Count(svgBothWaysStr, "<path ") != strings.Count(svgForwardStr, "<path ")+1 {
		t.Fatalf("expected static SVG export for BothWays to render 1 additional start arrowhead <path> (%d vs %d)",
			strings.Count(svgBothWaysStr, "<path "), strings.Count(svgForwardStr, "<path "))
	}

	// Also verify ExternalParticipant <-> Task DataFlow supports BothWays without needing a separate return flow
	setDirectionViaProbe(legacyDF, models.BothWays)
	for _, l := range stager.GetSvgObject().Layers[0].Links {
		if l.End != nil && l.End.Name == "Edit Customer Order" && strings.HasPrefix(l.Start.Name, "TailOrder Clerk") {
			if !l.HasStartArrow || !l.HasEndArrow {
				t.Fatalf("expected ExternalParticipant<->Task BothWays link to have both arrows, got start=%v end=%v", l.HasStartArrow, l.HasEndArrow)
			}
		}
	}

	setDirectionViaProbe(storeDF, models.Backward)
	link = findStoreSvgLink()
	if link.HasEndArrow || !link.HasStartArrow {
		t.Fatalf("Backward direction: expected HasEndArrow=false HasStartArrow=true, got end=%v start=%v", link.HasEndArrow, link.HasStartArrow)
	}

	setDirectionViaProbe(storeDF, models.Unspecified)
	link = findStoreSvgLink()
	if link.HasEndArrow || link.HasStartArrow {
		t.Fatalf("Unspecified direction: expected HasEndArrow=false HasStartArrow=false, got end=%v start=%v", link.HasEndArrow, link.HasStartArrow)
	}

	// Set back to BothWays and verify AST Marshall / Unmarshall round-trip
	setDirectionViaProbe(storeDF, models.BothWays)
	outFile := filepath.Join(t.TempDir(), "stage_1590.go")
	stage.MarshallFile(outFile, "models", "main")

	reloaded := models.NewStage("reloaded_1590")
	if err := reloaded.ParseAstFile(outFile, false); err != nil {
		t.Fatalf("ParseAstFile failed: %v", err)
	}
	reloadedFlows := reloaded.GetInstancesMapByName[*models.DataFlow]()
	if reloadedFlows[storeDF.Name] == nil || reloadedFlows[storeDF.Name].Direction != models.BothWays {
		t.Fatalf("expected persisted DataFlow %q Direction == BothWays after reload, got %+v", storeDF.Name, reloadedFlows[storeDF.Name])
	}
}
