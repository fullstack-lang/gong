package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/process/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/process/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func TestIssue1592_SVG48x48InDiagrams(t *testing.T) {
	stack := level1stack.NewLevel1Stack("process_svg48", "", "", true, false)
	stage := stack.Stage

	const icon48 = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48"><rect x="4" y="4" width="40" height="40" rx="4"/></svg>`
	const icon24 = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/></svg>`

	rootLib := (&models.Library{
		Name:              "RootLib",
		IsRootLibrary:     true,
		NbPixPerCharacter: 8.0,
	}).Stage(stage)

	mainProc := (&models.Process{
		Name:       "Main Process",
		SVG:        icon48,
		IsSVG48x48: true,
	}).Stage(stage)
	subProc := (&models.Process{
		Name:       "Partner Process",
		SVG:        icon24,
		IsSVG48x48: true,
	}).Stage(stage)
	rootLib.RootProcesses = append(rootLib.RootProcesses, mainProc, subProc)

	parentRes := (&models.Resource{
		Name:       "Core Platform",
		SVG:        icon48,
		IsSVG48x48: true,
	}).Stage(stage)
	childRes := (&models.Resource{
		Name:       "Billing Module",
		SVG:        icon24,
		IsSVG48x48: true,
	}).Stage(stage)
	parentRes.SubResources = append(parentRes.SubResources, childRes)
	rootLib.RootResources = append(rootLib.RootResources, parentRes)

	participant := (&models.Participant{
		Name: "Operations",
		ParticipantAbstractFields: models.ParticipantAbstractFields{
			SVG:        icon24,
			IsSVG48x48: true,
			Resources:  []*models.Resource{parentRes},
		},
	}).Stage(stage)
	participant2 := (&models.Participant{
		Name: "Logistics",
		ParticipantAbstractFields: models.ParticipantAbstractFields{
			SVG:        icon24,
			IsSVG48x48: true,
		},
	}).Stage(stage)
	mainProc.Participants = append(mainProc.Participants, participant, participant2)

	extParticipant := (&models.ExternalParticipant{
		Name: "External Partner",
		ParticipantAbstractFields: models.ParticipantAbstractFields{
			SVG:        icon48,
			IsSVG48x48: true,
		},
		Processes: []*models.Process{subProc},
	}).Stage(stage)
	mainProc.ExternalParticipants = append(mainProc.ExternalParticipants, extParticipant)

	task1 := (&models.Task{Name: "Prepare"}).Stage(stage)
	task2 := (&models.Task{Name: "Dispatch"}).Stage(stage)
	participant.Tasks = append(participant.Tasks, task1)
	participant2.Tasks = append(participant2.Tasks, task2)

	payloadData := (&models.Data{
		Name:       "Manifest Payload",
		SVG:        icon48,
		IsSVG48x48: true,
	}).Stage(stage)
	rootLib.RootDatas = append(rootLib.RootDatas, payloadData)

	dataStore := (&models.DataStore{
		Name:       "Archive DB",
		SVG:        icon24,
		IsSVG48x48: false, // will toggle to true via Probe form below
	}).Stage(stage)
	rootLib.RootDataStores = append(rootLib.RootDataStores, dataStore)

	df := (&models.DataFlow{
		Name:      "Prepare to Dispatch",
		Type:      models.DataFlow_Task2Task,
		Direction: models.Forward,
		StartTask: task1,
		EndTask:   task2,
		Datas:     []*models.Data{payloadData},
	}).Stage(stage)
	rootLib.RootDataFlows = append(rootLib.RootDataFlows, df)
	mainProc.DataFlows = append(mainProc.DataFlows, df)

	diag := (&models.DiagramProcess{
		Name:        "MainView",
		IsChecked:   true,
		IsEditable_: true,
	}).Stage(stage)
	mainProc.DiagramProcesss = append(mainProc.DiagramProcesss, diag)

	procShape := (&models.ProcessShape{
		Name:    "Main Process-MainView",
		Process: mainProc,
	}).Stage(stage)
	procShape.SetX(50)
	procShape.SetY(50)
	procShape.SetWidth(700)
	procShape.SetHeight(500)
	diag.Process_Shapes = append(diag.Process_Shapes, procShape)

	pShape := (&models.ParticipantShape{
		Name:        "Operations-MainView",
		Participant: participant,
		WidthWeight: 1.0,
	}).Stage(stage)
	p2Shape := (&models.ParticipantShape{
		Name:        "Logistics-MainView",
		Participant: participant2,
		WidthWeight: 1.0,
	}).Stage(stage)
	diag.Participant_Shapes = append(diag.Participant_Shapes, pShape, p2Shape)

	arParent := (&models.AllocatedResourceShape{
		Name:        "MainView-Operations-Core Platform",
		Participant: participant,
		Resource:    parentRes,
	}).Stage(stage)
	arChild := (&models.AllocatedResourceShape{
		Name:        "MainView-Operations-Billing Module",
		Participant: participant,
		Resource:    childRes,
	}).Stage(stage)
	diag.AllocatedResourceShapes = append(diag.AllocatedResourceShapes, arParent, arChild)

	extShape := (&models.ExternalParticipantShape{
		Name:                "External Partner-MainView",
		ExternalParticipant: extParticipant,
		TailHeigth:          120,
	}).Stage(stage)
	extShape.SetX(820)
	extShape.SetY(80)
	extShape.SetWidth(260)
	extShape.SetHeight(40) // deliberately shorter than 56px to verify 48x48 min-height expansion
	diag.ExternalParticipant_Shapes = append(diag.ExternalParticipant_Shapes, extShape)

	apShape := (&models.AllocatedProcessShape{
		Name:                "MainView-External Partner-Partner Process",
		ExternalParticipant: extParticipant,
		Process:             subProc,
	}).Stage(stage)
	diag.AllocatedProcessShapes = append(diag.AllocatedProcessShapes, apShape)

	t1Shape := (&models.TaskShape{Name: "Prepare-MainView", Task: task1}).Stage(stage)
	t1Shape.SetX(100)
	t1Shape.SetY(260)
	t1Shape.SetWidth(140)
	t1Shape.SetHeight(60)

	t2Shape := (&models.TaskShape{Name: "Dispatch-MainView", Task: task2}).Stage(stage)
	t2Shape.SetX(420)
	t2Shape.SetY(260)
	t2Shape.SetWidth(140)
	t2Shape.SetHeight(60)
	diag.Task_Shapes = append(diag.Task_Shapes, t1Shape, t2Shape)

	dfShape := (&models.DataFlowShape{
		Name:     "Prepare to Dispatch-MainView",
		DataFlow: df,
	}).Stage(stage)
	dfShape.SetStartOrientation(models.ORIENTATION_HORIZONTAL)
	dfShape.SetStartRatio(0.5)
	dfShape.SetEndOrientation(models.ORIENTATION_HORIZONTAL)
	dfShape.SetEndRatio(0.5)
	dfShape.SetCornerOffsetRatio(1.3)
	diag.DataFlow_Shapes = append(diag.DataFlow_Shapes, dfShape)

	dShape := (&models.DataShape{
		Name:     "Manifest Payload",
		Data:     payloadData,
		DataFlow: df,
	}).Stage(stage)
	diag.Data_Shapes = append(diag.Data_Shapes, dShape)

	dsShape := (&models.DataStoreShape{
		Name:      "Archive DB-MainView",
		DataStore: dataStore,
	}).Stage(stage)
	dsShape.SetX(820)
	dsShape.SetY(320)
	dsShape.SetWidth(70)  // shorter/narrower than 48x48 cylinder minimums (100x92)
	dsShape.SetHeight(60) // to verify semantic & SVG expansion once IsSVG48x48 is enabled
	diag.DataStore_Shapes = append(diag.DataStore_Shapes, dsShape)

	stager := models.NewStager(stack.R, stage, stack.Probe)

	// Toggle DataStore.IsSVG48x48 to true through the generated Probe form to verify form wiring
	stack.Probe.FillUpFormFromGongstruct(dataStore, "DataStore")
	formStage := stack.Probe.GetFormStage()
	fg := formStage.GetInstancesSorted[*form.FormGroup]()[0]
	foundCheck := false
	for _, div := range fg.FormDivs {
		if div.Name == "IsSVG48x48" && len(div.CheckBoxs) > 0 {
			div.CheckBoxs[0].Value = true
			foundCheck = true
		}
	}
	if !foundCheck {
		t.Fatalf("expected IsSVG48x48 checkbox in DataStore probe form")
	}
	formStage.Commit()
	fg.OnSave.OnSave()

	if !dataStore.IsSVG48x48 {
		t.Fatalf("expected DataStore.IsSVG48x48 to be saved as true via probe form")
	}
	if dsShape.Width < models.DataStoreSVG48MinWidth || dsShape.Height < models.DataStoreSVG48MinHeight {
		t.Errorf("expected DataStoreShape dimensions >= %gx%g for 48x48 SVG, got %gx%g",
			models.DataStoreSVG48MinWidth, models.DataStoreSVG48MinHeight, dsShape.Width, dsShape.Height)
	}

	svgObj := stager.GetSvgObject()
	if svgObj == nil || len(svgObj.Layers) == 0 {
		t.Fatalf("expected generated SVG with at least 1 layer")
	}
	rectByName := make(map[string]*svg.Rect)
	for _, r := range svgObj.Layers[0].Rects {
		rectByName[r.Name] = r
	}

	// 1. Process header 48x48 icon & expanded 60px top header band
	procRect := rectByName[mainProc.GetName()]
	if procRect == nil {
		t.Fatalf("missing process rect %q", mainProc.GetName())
	}
	if len(procRect.RectAnchoredPaths) != 1 || math.Abs(procRect.RectAnchoredPaths[0].AppliedScaling-1.0) > 1e-6 {
		t.Errorf("expected process 48x48 icon AppliedScaling=1.0, got %+v", procRect.RectAnchoredPaths)
	}
	if len(procRect.RectAnchoredTexts) == 0 || math.Abs(procRect.RectAnchoredTexts[0].X_Offset-34.0) > 1e-6 {
		t.Errorf("expected process title X_Offset=34.0 (leftMargin=68), got %+v", procRect.RectAnchoredTexts)
	}

	// 2. Participant swimlane header 48x48 icon + 2 hierarchical 48x48 allocated resources
	laneRect := rectByName[pShape.GetName()]
	if laneRect == nil {
		t.Fatalf("missing participant rect %q", pShape.GetName())
	}
	// Process 60px header + 60px swimlane title band => laneRect.Y == procRect.Y + 120
	if math.Abs(laneRect.Y-(procRect.Y+120.0)) > 1e-6 {
		t.Errorf("expected laneRect.Y = %v (60px process header + 60px title box), got %v", procRect.Y+120.0, laneRect.Y)
	}
	var foundHeader48, foundParentRes48, foundChildRes48, foundConnector bool
	for _, p := range laneRect.RectAnchoredPaths {
		switch {
		case strings.HasPrefix(p.Name, "Operations_icon_"):
			foundHeader48 = true
			// 24x24 viewBox scaled to 48x48 => AppliedScaling = 2.0, Y_Offset = -(60+48)/2 = -54
			if math.Abs(p.AppliedScaling-2.0) > 1e-6 || math.Abs(p.Y_Offset-(-54.0)) > 1e-6 {
				t.Errorf("participant 48x48 icon got scale=%v Y_Offset=%v, want scale=2.0 Y_Offset=-54", p.AppliedScaling, p.Y_Offset)
			}
		case strings.HasPrefix(p.Name, "Core Platform_icon_"):
			foundParentRes48 = true
			// 48x48 viewBox scaled to 2x allocated size (36x36) => AppliedScaling = 36/48 = 0.75
			if math.Abs(p.AppliedScaling-0.75) > 1e-6 {
				t.Errorf("parent resource 48->36 icon AppliedScaling=%v, want 0.75", p.AppliedScaling)
			}
		case strings.HasPrefix(p.Name, "Billing Module_icon_"):
			foundChildRes48 = true
			// 24x24 viewBox scaled to 2x allocated size (36x36) => AppliedScaling = 36/24 = 1.5
			if math.Abs(p.AppliedScaling-1.5) > 1e-6 {
				t.Errorf("child resource 24->36 icon AppliedScaling=%v, want 1.5", p.AppliedScaling)
			}
		case strings.HasSuffix(p.Name, "_hierarchy_connector"):
			foundConnector = true
		}
	}
	if !foundHeader48 || !foundParentRes48 || !foundChildRes48 || !foundConnector {
		t.Errorf("missing expected participant/resource 48x48 paths: header=%v parent=%v child=%v connector=%v",
			foundHeader48, foundParentRes48, foundChildRes48, foundConnector)
	}
	// Allocated box height for two 36x36 (2x) rows: 6 + 40 + 40 + 6 = 92 (rect height = 90)
	if len(laneRect.RectAnchoredRects) < 2 || laneRect.RectAnchoredRects[1].Height < 88.0 {
		t.Errorf("expected allocated resources box height to expand for two 2x (36x36) icons, got %+v", laneRect.RectAnchoredRects)
	}

	// 3. ExternalParticipant 48x48 icon + min height >= 56 + 48x48 allocated process
	extRect := rectByName[extShape.GetName()]
	if extRect == nil {
		t.Fatalf("missing external participant rect %q", extShape.GetName())
	}
	if extRect.Height < 56.0 {
		t.Errorf("expected external participant rect height >= 56 for 48x48 icon, got %v", extRect.Height)
	}
	if len(extRect.RectAnchoredTexts) < 2 || math.Abs(extRect.RectAnchoredTexts[0].X_Offset-33.0) > 1e-6 {
		t.Errorf("expected external participant title X_Offset=33.0, got %+v", extRect.RectAnchoredTexts)
	}
	if extRect.RectAnchoredTexts[1].X_Offset < 54.0 {
		t.Errorf("expected allocated process text X_Offset >= 54.0 for 2x (36x36) icon, got %v", extRect.RectAnchoredTexts[1].X_Offset)
	}

	// 4. DataStore 2x (40x40) icon
	dsRect := rectByName[dataStore.GetName()]
	if dsRect == nil {
		t.Fatalf("missing data store rect %q", dataStore.GetName())
	}
	var foundDSIcon bool
	for _, p := range dsRect.RectAnchoredPaths {
		if strings.HasPrefix(p.Name, "Archive DB_icon_") {
			foundDSIcon = true
			// 24x24 viewBox scaled to 40x40 (2x of 20x20) => AppliedScaling = 40/24
			if math.Abs(p.AppliedScaling-(40.0/24.0)) > 1e-6 {
				t.Errorf("expected DataStore 24->40 icon AppliedScaling=%v, want %v", p.AppliedScaling, 40.0/24.0)
			}
		}
	}
	if !foundDSIcon {
		t.Errorf("missing DataStore 2x icon path")
	}
	if len(dsRect.RectAnchoredTexts) == 0 || math.Abs(dsRect.RectAnchoredTexts[0].X_Offset-23.0) > 1e-6 {
		t.Errorf("expected DataStore title X_Offset=23.0 ((56-10)/2), got %+v", dsRect.RectAnchoredTexts)
	}

	// 5. Data on flow 2x (32x32) icon + expanded card height >= 40 & leftMargin = 44
	dataRect := rectByName[payloadData.GetName()]
	if dataRect == nil {
		t.Fatalf("missing flow data rect %q", payloadData.GetName())
	}
	if dataRect.Height < 40.0 || dataRect.Width != 215.0 {
		t.Errorf("expected flow data rect Width=215 Height>=40 for 2x (32x32) icon, got %gx%g", dataRect.Width, dataRect.Height)
	}
	if len(dataRect.RectAnchoredTexts) == 0 || math.Abs(dataRect.RectAnchoredTexts[0].X_Offset-44.0) > 1e-6 {
		t.Errorf("expected flow data title X_Offset=44.0, got %+v", dataRect.RectAnchoredTexts)
	}

	// 6. Marshall / Unmarshall round-trip preserves IsSVG48x48 on all 6 model types
	outFile := filepath.Join(t.TempDir(), "stage_svg48.go")
	stage.MarshallFile(outFile, "github.com/fullstack-lang/gong/dsm/process/go/models", "main")

	reloaded := models.NewStage("reloaded_svg48")
	fset := token.NewFileSet()
	astFile, err := parser.ParseFile(fset, outFile, nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("failed to parse marshalled file: %v", err)
	}
	reloaded.ParseAstFileFromAst(astFile, fset, true)

	for _, p := range reloaded.GetInstancesSorted[*models.Process]() {
		if !p.IsSVG48x48 {
			t.Errorf("reloaded Process %q lost IsSVG48x48=true", p.Name)
		}
	}
	for _, p := range reloaded.GetInstancesSorted[*models.Participant]() {
		if !p.IsSVG48x48 {
			t.Errorf("reloaded Participant %q lost IsSVG48x48=true", p.Name)
		}
	}
	for _, ep := range reloaded.GetInstancesSorted[*models.ExternalParticipant]() {
		if !ep.IsSVG48x48 {
			t.Errorf("reloaded ExternalParticipant %q lost IsSVG48x48=true", ep.Name)
		}
	}
	for _, r := range reloaded.GetInstancesSorted[*models.Resource]() {
		if !r.IsSVG48x48 {
			t.Errorf("reloaded Resource %q lost IsSVG48x48=true", r.Name)
		}
	}
	for _, d := range reloaded.GetInstancesSorted[*models.Data]() {
		if !d.IsSVG48x48 {
			t.Errorf("reloaded Data %q lost IsSVG48x48=true", d.Name)
		}
	}
	for _, ds := range reloaded.GetInstancesSorted[*models.DataStore]() {
		if !ds.IsSVG48x48 {
			t.Errorf("reloaded DataStore %q lost IsSVG48x48=true", ds.Name)
		}
	}

	svgOut, _, _ := svgObj.GenerateString()
	if !strings.Contains(svgOut, "<svg") || !strings.Contains(svgOut, "scale(2 2)") || !strings.Contains(svgOut, "scale(1 1)") {
		t.Errorf("expected static SVG export to contain both 2x-scaled and native 1x 48x48 icon paths")
	}
}

func TestIssue1592_Lara2xStage(t *testing.T) {
	if os.Getenv("GENERATE_LARA_2X") == "true" {
		genStack := level1stack.NewLevel1StackDelta("lara_2x_gen", "data/lara.go", "", true, true, false)
		genStage := genStack.Stage

		for _, p := range genStage.GetInstancesSorted[*models.Process]() {
			if strings.TrimSpace(p.SVG) != "" {
				p.IsSVG48x48 = true
			}
		}
		for _, p := range genStage.GetInstancesSorted[*models.Participant]() {
			if strings.TrimSpace(p.SVG) != "" {
				p.IsSVG48x48 = true
			}
		}
		for _, ep := range genStage.GetInstancesSorted[*models.ExternalParticipant]() {
			if strings.TrimSpace(ep.SVG) != "" {
				ep.IsSVG48x48 = true
			}
		}
		for _, r := range genStage.GetInstancesSorted[*models.Resource]() {
			if strings.TrimSpace(r.SVG) != "" {
				r.IsSVG48x48 = true
			}
		}
		for _, d := range genStage.GetInstancesSorted[*models.Data]() {
			if strings.TrimSpace(d.SVG) != "" {
				d.IsSVG48x48 = true
			}
		}
		for _, ds := range genStage.GetInstancesSorted[*models.DataStore]() {
			if strings.TrimSpace(ds.SVG) != "" {
				ds.IsSVG48x48 = true
			}
		}

		const verticalShift = 50.0
		for _, ps := range genStage.GetInstancesSorted[*models.ProcessShape]() {
			ps.SetWidth(ps.GetWidth() + 90.0)
			ps.SetHeight(ps.GetHeight() + verticalShift + 10.0)
		}
		for _, ts := range genStage.GetInstancesSorted[*models.TaskShape]() {
			if ts.GetX() > 1000.0 {
				ts.SetX(ts.GetX() + 60.0)
			} else if ts.GetX() > 600.0 {
				ts.SetX(ts.GetX() + 30.0)
			}
			ts.SetY(ts.GetY() + verticalShift)
		}
		for _, ns := range genStage.GetInstancesSorted[*models.NoteShape]() {
			ns.SetY(ns.GetY() + verticalShift)
		}
		for _, eps := range genStage.GetInstancesSorted[*models.ExternalParticipantShape]() {
			eps.SetY(eps.GetY() + verticalShift)
			if eps.GetX() < 200.0 {
				eps.SetX(16.0)
				eps.SetWidth(eps.GetWidth() + 25.0)
			} else {
				eps.SetX(eps.GetX() + 90.0)
				eps.SetWidth(eps.GetWidth() + 25.0)
			}
		}
		for _, ds := range genStage.GetInstancesSorted[*models.DataShape]() {
			if ds.GetWidth() > 0 && ds.GetWidth() < 150.0 {
				ds.SetWidth(ds.GetWidth() + 20.0)
			} else if ds.Name == "DS-CDM Proposal" {
				ds.SetWidth(175.0)
			}
		}

		genStager := models.NewStager(genStack.R, genStage, genStack.Probe)
		genStage.Commit()
		genStage.MarshallFile("testdata/lara_2x.go", "github.com/fullstack-lang/gong/dsm/process/go/models", "main")

		svgStr, maxX, maxY := genStager.GetSvgObject().GenerateString()
		svgStr = strings.Replace(svgStr, `width="100%"`, fmt.Sprintf(`width="%.0f"`, maxX), 1)
		svgStr = strings.Replace(svgStr, `height="100%"`, fmt.Sprintf(`height="%.0f"`, maxY), 1)
		_ = os.WriteFile("/tmp/lara_2x.svg", []byte(svgStr), 0644)
	}

	// Verify testdata/lara_2x.go loads cleanly and renders 2x icons across Participants, ExternalParticipants, Resources, and Datas
	stack := level1stack.NewLevel1StackDelta("lara_2x_verify", "testdata/lara_2x.go", "", true, true, false)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe)

	participant2xCount := 0
	for _, p := range stack.Stage.GetInstancesSorted[*models.Participant]() {
		if p.SVG != "" && p.IsSVG48x48 {
			participant2xCount++
		}
	}
	if participant2xCount != 3 {
		t.Errorf("expected 3 Participants with IsSVG48x48=true in testdata/lara_2x.go, got %d", participant2xCount)
	}

	resource2xCount := 0
	for _, r := range stack.Stage.GetInstancesSorted[*models.Resource]() {
		if r.SVG != "" && r.IsSVG48x48 {
			resource2xCount++
		}
	}
	if resource2xCount != 4 {
		t.Errorf("expected 4 Resources with IsSVG48x48=true in testdata/lara_2x.go, got %d", resource2xCount)
	}

	data2xCount := 0
	for _, d := range stack.Stage.GetInstancesSorted[*models.Data]() {
		if d.SVG != "" && d.IsSVG48x48 {
			data2xCount++
		}
	}
	if data2xCount != 7 {
		t.Errorf("expected 7 Datas with IsSVG48x48=true in testdata/lara_2x.go, got %d", data2xCount)
	}

	svgObj := stager.GetSvgObject()
	if svgObj == nil || len(svgObj.Layers) == 0 {
		t.Fatalf("expected generated SVG object for testdata/lara_2x.go")
	}
	svgOut, _, _ := svgObj.GenerateString()
	if !strings.Contains(svgOut, "scale(2 2)") || !strings.Contains(svgOut, "scale(1.5 1.5)") {
		t.Errorf("expected lara_2x SVG output to contain 2x participant/external-participant icons (scale 2) and 2x resource icons (scale 1.5)")
	}
}
