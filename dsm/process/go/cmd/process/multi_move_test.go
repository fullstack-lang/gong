package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/fullstack-lang/gong/dsm/process/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/process/go/models"
	svg_controllers "github.com/fullstack-lang/gong/lib/svg/go/controllers"
	svg_orm "github.com/fullstack-lang/gong/lib/svg/go/orm"
)

func putRectAPIProcess(t *testing.T, svgStageName string, rectAPI *svg_orm.RectAPI) {
	t.Helper()

	payload, err := json.Marshal(rectAPI)
	if err != nil {
		t.Fatalf("marshal RectAPI %q (ID=%d): %v", rectAPI.Name, rectAPI.ID, err)
	}

	target := fmt.Sprintf(
		"/api/github.com/fullstack-lang/gong/lib/svg/go/v1/rects/%d?Name=%s",
		rectAPI.ID,
		url.QueryEscape(svgStageName),
	)
	req := httptest.NewRequest(http.MethodPut, target, bytes.NewReader(payload))
	req.SetPathValue("id", fmt.Sprintf("%d", rectAPI.ID))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	svg_controllers.GetController().UpdateRect(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("PUT %s for rect %q returned HTTP %d: %s", target, rectAPI.Name, rec.Code, rec.Body.String())
	}
}

func TestMultiMoveProcessShapesWithFlowDataPeers(t *testing.T) {
	models.DataFS = &dataFS

	stack := level1stack.NewLevel1StackDelta("process_multi_move_test", "data/simple.go", "", true, false, false, true)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe)

	var activeDiagram *models.DiagramProcess
	for _, diag := range stack.Stage.GetInstancesSorted[*models.DiagramProcess]() {
		if diag.IsChecked {
			activeDiagram = diag
			break
		}
	}
	if activeDiagram == nil {
		t.Fatal("expected an active checked DiagramProcess in data/simple.go")
	}
	if !activeDiagram.IsEditable_ {
		activeDiagram.IsEditable_ = true
	}

	// Ensure TaskShapes in the active diagram also carry DataFlow and ControlFlow DataShape peers.
	dFlowData := (&models.Data{Name: "FlightPlanPayload"}).Stage(stack.Stage)
	cFlowData := (&models.Data{Name: "ClearanceToken"}).Stage(stack.Stage)
	for _, lib := range stack.Stage.GetInstancesSorted[*models.Library]() {
		lib.RootDatas = append(lib.RootDatas, dFlowData, cFlowData)
		break
	}
	for _, dfShape := range activeDiagram.DataFlow_Shapes {
		if dfShape.DataFlow != nil && dfShape.DataFlow.StartTask != nil {
			dfShape.DataFlow.Datas = append(dfShape.DataFlow.Datas, dFlowData)
			ds := (&models.DataShape{
				Name:     dFlowData.Name,
				Data:     dFlowData,
				DataFlow: dfShape.DataFlow,
			}).Stage(stack.Stage)
			activeDiagram.Data_Shapes = append(activeDiagram.Data_Shapes, ds)
			break
		}
	}
	for _, cfShape := range activeDiagram.ControlFlow_Shapes {
		if cfShape.ControlFlow != nil && cfShape.ControlFlow.Start != nil {
			cfShape.ControlFlow.Datas = append(cfShape.ControlFlow.Datas, cFlowData)
			ds := (&models.DataShape{
				Name:        cFlowData.Name,
				Data:        cFlowData,
				ControlFlow: cfShape.ControlFlow,
			}).Stage(stack.Stage)
			activeDiagram.Data_Shapes = append(activeDiagram.Data_Shapes, ds)
			break
		}
	}
	stack.Stage.Commit()

	if len(activeDiagram.Task_Shapes) < 2 {
		t.Fatalf("expected at least 2 TaskShapes in active diagram, got %d", len(activeDiagram.Task_Shapes))
	}
	taskShapeA := activeDiagram.Task_Shapes[0]
	taskShapeB := activeDiagram.Task_Shapes[1]
	origAX, origAY := taskShapeA.X, taskShapeA.Y
	origBX, origBY := taskShapeB.X, taskShapeB.Y

	svgStageName := stager.GetSvgStage().GetName()
	backRepo := svg_controllers.GetController().Map_BackRepos[svgStageName]
	if backRepo == nil {
		t.Fatalf("missing SVG backRepo for stack %q", svgStageName)
	}

	var snapshot svg_orm.BackRepoData
	svg_orm.CopyBackRepoToBackRepoData(backRepo, &snapshot)

	byID := make(map[uint]*svg_orm.RectAPI, len(snapshot.RectAPIs))
	byName := make(map[string]*svg_orm.RectAPI, len(snapshot.RectAPIs))
	for _, r := range snapshot.RectAPIs {
		byID[r.ID] = r
		byName[r.Name] = r
	}

	rectA := byName[taskShapeA.Task.Name]
	rectB := byName[taskShapeB.Task.Name]
	if rectA == nil || rectB == nil {
		t.Fatalf("expected SVG rects for tasks %q and %q, got %v and %v",
			taskShapeA.Task.Name, taskShapeB.Task.Name, rectA, rectB)
	}
	if len(rectA.RectPointersEncoding.Peers) == 0 {
		t.Fatalf("expected task rect %q to have at least one peer (DataShape box), got 0", rectA.Name)
	}

	// Step 1: Select both TaskShapes (Click + Shift-Click)
	rectA.IsSelected = true
	putRectAPIProcess(t, svgStageName, rectA)

	rectB.IsSelected = true
	putRectAPIProcess(t, svgStageName, rectB)

	// Step 2: Drag the multi-selection by (+dx, +dy), sending updates for draggedRect,
	// peers (including DataShape midpoint boxes), and all selected rects.
	const dx = 25.0
	const dy = 15.0

	orderedIDs := make([]uint, 0, 8)
	seen := make(map[uint]bool)
	addID := func(id uint) {
		if !seen[id] {
			seen[id] = true
			orderedIDs = append(orderedIDs, id)
		}
	}

	// Deliberately place peers between rectA and rectB as well so backend suspended-callback
	// safety is verified regardless of frontend request arrival order.
	addID(rectA.ID)
	for _, peerID := range rectA.RectPointersEncoding.Peers {
		addID(uint(peerID))
	}
	for _, peerID := range rectB.RectPointersEncoding.Peers {
		addID(uint(peerID))
	}
	addID(rectB.ID)

	for _, id := range orderedIDs {
		r := byID[id]
		if r == nil {
			t.Fatalf("missing peer RectAPI ID=%d in snapshot", id)
		}
		if r.CanMoveHorizontaly {
			r.X += dx
		}
		if r.CanMoveVerticaly {
			r.Y += dy
		}
		putRectAPIProcess(t, svgStageName, r)
	}

	if math.Abs((taskShapeA.X-origAX)-dx) > 1e-6 || math.Abs((taskShapeA.Y-origAY)-dy) > 1e-6 {
		t.Errorf("taskShapeA %q moved by (%f, %f), want (%f, %f)",
			taskShapeA.Task.Name, taskShapeA.X-origAX, taskShapeA.Y-origAY, dx, dy)
	}
	if math.Abs((taskShapeB.X-origBX)-dx) > 1e-6 || math.Abs((taskShapeB.Y-origBY)-dy) > 1e-6 {
		t.Errorf("taskShapeB %q moved by (%f, %f), want (%f, %f)",
			taskShapeB.Task.Name, taskShapeB.X-origBX, taskShapeB.Y-origBY, dx, dy)
	}
}
