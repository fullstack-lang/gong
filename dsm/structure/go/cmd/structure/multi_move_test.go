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

	"github.com/fullstack-lang/gong/dsm/structure/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/structure/go/models"
	svg_controllers "github.com/fullstack-lang/gong/lib/svg/go/controllers"
	svg_orm "github.com/fullstack-lang/gong/lib/svg/go/orm"
)

func putRectAPIStructure(t *testing.T, svgStageName string, rectAPI *svg_orm.RectAPI) {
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

func TestMultiMoveStructureShapesWithDataAndProtocolPeers(t *testing.T) {
	models.DataFS = &dataFS

	stack := level1stack.NewLevel1StackDelta("structure_multi_move_test", "data/stage.go", "", true, false, false, true)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe)

	var activeDiagram *models.DiagramStructure
	for _, diag := range stack.Stage.GetInstancesSorted[*models.DiagramStructure]() {
		if diag.IsChecked {
			activeDiagram = diag
			break
		}
	}
	if activeDiagram == nil {
		t.Fatal("expected an active checked DiagramStructure in data/stage.go")
	}
	if !activeDiagram.IsEditable_ {
		activeDiagram.IsEditable_ = true
		stack.Stage.Commit()
	}

	var topLevelParts []*models.PartShape
	for _, ps := range activeDiagram.Part_Shapes {
		if !ps.IsHidden && ps.ParentPartShape == nil {
			topLevelParts = append(topLevelParts, ps)
		}
	}
	if len(topLevelParts) < 2 {
		t.Fatalf("expected at least 2 visible top-level PartShapes in active diagram, got %d", len(topLevelParts))
	}
	partShapeA := topLevelParts[0]
	partShapeB := topLevelParts[1]
	origAX, origAY := partShapeA.X, partShapeA.Y
	origBX, origBY := partShapeB.X, partShapeB.Y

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

	rectA := byName[partShapeA.GetName()]
	rectB := byName[partShapeB.GetName()]
	if rectA == nil || rectB == nil {
		t.Fatalf("expected SVG rects for part shapes %q and %q, got %v and %v",
			partShapeA.GetName(), partShapeB.GetName(), rectA, rectB)
	}
	if len(rectA.RectPointersEncoding.Peers) == 0 {
		t.Fatalf("expected part rect %q to have peers (ports / DataShape / ProtocolShape), got 0", rectA.Name)
	}

	// Step 1: Select both PartShapes (Click + Shift-Click)
	rectA.IsSelected = true
	putRectAPIStructure(t, svgStageName, rectA)

	rectB.IsSelected = true
	putRectAPIStructure(t, svgStageName, rectB)

	// Step 2: Drag the multi-selection by (+dx, +dy), sending updates for draggedRect,
	// peers (ports, DataShape, ProtocolShape, ProtocolLayerShape), and all selected rects.
	const dx = 20.0
	const dy = 15.0

	orderedIDs := make([]uint, 0, 16)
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
		putRectAPIStructure(t, svgStageName, r)
	}

	if math.Abs((partShapeA.X-origAX)-dx) > 1e-6 || math.Abs((partShapeA.Y-origAY)-dy) > 1e-6 {
		t.Errorf("partShapeA %q moved by (%f, %f), want (%f, %f)",
			partShapeA.Part.Name, partShapeA.X-origAX, partShapeA.Y-origAY, dx, dy)
	}
	if math.Abs((partShapeB.X-origBX)-dx) > 1e-6 || math.Abs((partShapeB.Y-origBY)-dy) > 1e-6 {
		t.Errorf("partShapeB %q moved by (%f, %f), want (%f, %f)",
			partShapeB.Part.Name, partShapeB.X-origBX, partShapeB.Y-origBY, dx, dy)
	}
}
