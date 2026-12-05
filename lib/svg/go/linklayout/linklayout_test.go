package linklayout

import (
	"math"
	"testing"
)

func assertZeroPiercings(t *testing.T, boxes []Box, spec LinkSpec, route LinkRoute) {
	t.Helper()
	boxByID := make(map[string]Box)
	for _, b := range boxes {
		boxByID[b.ID] = b
	}
	src := boxByID[spec.SourceID]
	dst := boxByID[spec.TargetID]
	segs, _, _, _ := SimulateRoute(src, dst, route, 5.0)
	for _, b := range boxes {
		if b.ID == spec.SourceID || b.ID == spec.TargetID {
			continue
		}
		for _, seg := range segs {
			if ok, _ := segmentPiercesBox(seg, b, 6.0); ok {
				t.Errorf("link %s (%s->%s) segment %+v pierces box %s (%+v)", spec.ID, spec.SourceID, spec.TargetID, seg, b.ID, b)
			}
		}
	}
}

func TestIssue1586_ResourceToStackedTask(t *testing.T) {
	// Exact layout geometry matching Issue #1586:
	// Left: P1 -> P1.1, P1.2 (indented horizontal tree)
	// Middle: T1 -> T1.1, T1.2 (indented horizontal tree, 15px vertical gap)
	// Right: R1 at top right
	boxes := []Box{
		{ID: "P1", X: 50, Y: 50, Width: 250, Height: 70},
		{ID: "P1.1", X: 225, Y: 135, Width: 250, Height: 70},
		{ID: "P1.2", X: 225, Y: 220, Width: 400, Height: 70},
		{ID: "T1", X: 675, Y: 50, Width: 250, Height: 70},
		{ID: "T1.1", X: 850, Y: 135, Width: 280, Height: 70},
		{ID: "T1.2", X: 850, Y: 220, Width: 250, Height: 70},
		{ID: "R1", X: 1180, Y: 50, Width: 250, Height: 70},
	}

	fixedLinks := []LinkSpec{
		{ID: "comp-P1.1", SourceID: "P1", TargetID: "P1.1", StartOrientation: OrientationVertical, EndOrientation: OrientationHorizontal, StartRatio: 0.5, EndRatio: 0.5, CornerOffsetRatio: 1.5},
		{ID: "comp-P1.2", SourceID: "P1", TargetID: "P1.2", StartOrientation: OrientationVertical, EndOrientation: OrientationHorizontal, StartRatio: 0.5, EndRatio: 0.5, CornerOffsetRatio: 1.5},
		{ID: "comp-T1.1", SourceID: "T1", TargetID: "T1.1", StartOrientation: OrientationVertical, EndOrientation: OrientationHorizontal, StartRatio: 0.5, EndRatio: 0.5, CornerOffsetRatio: 1.5},
		{ID: "comp-T1.2", SourceID: "T1", TargetID: "T1.2", StartOrientation: OrientationVertical, EndOrientation: OrientationHorizontal, StartRatio: 0.5, EndRatio: 0.5, CornerOffsetRatio: 1.5},
	}

	depLinks := []LinkSpec{
		{
			ID:                "R1->T1.2",
			SourceID:          "R1",
			TargetID:          "T1.2",
			StartOrientation:  OrientationVertical,
			EndOrientation:    OrientationVertical,
			StartRatio:        0.5,
			EndRatio:          0.5,
			CornerOffsetRatio: 1.68,
		},
	}

	routes := OptimizeLinks(Problem{
		Boxes:      boxes,
		FixedLinks: fixedLinks,
		Links:      depLinks,
	})

	if len(routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(routes))
	}
	r := routes[0]
	assertZeroPiercings(t, boxes, depLinks[0], r)

	// Expect exact Issue #1586 "after" route: V -> H (Bottom of R1 to Right of T1.2), centered at 0.5 / 0.5
	if r.StartOrientation != OrientationVertical || r.EndOrientation != OrientationHorizontal {
		t.Errorf("expected V->H L-route for R1->T1.2, got %s -> %s", r.StartOrientation, r.EndOrientation)
	}
	if math.Abs(r.StartRatio-0.5) > 1e-4 || math.Abs(r.EndRatio-0.5) > 1e-4 {
		t.Errorf("expected centered ratios (0.5, 0.5), got (%f, %f)", r.StartRatio, r.EndRatio)
	}

	_, sf, ef, bends := SimulateRoute(boxes[6], boxes[5], r, 5.0)
	if sf != SideBottom || ef != SideRight || bends != 1 {
		t.Errorf("expected SideBottom -> SideRight with 1 bend, got sf=%v ef=%v bends=%d", sf, ef, bends)
	}
}

func TestNestedFanOutWithoutCrossings(t *testing.T) {
	// R1 assigned to both T1.1 and T1.2 (with RACI start labels).
	// Both exit R1 bottom and enter T1.1 / T1.2 right; R1->T1.1 must use a smaller X (left track)
	// than R1->T1.2 (outer right track) so the two L-bends nest cleanly with zero crossings.
	boxes := []Box{
		{ID: "T1", X: 675, Y: 50, Width: 250, Height: 70},
		{ID: "T1.1", X: 850, Y: 135, Width: 250, Height: 70},
		{ID: "T1.2", X: 850, Y: 220, Width: 250, Height: 70},
		{ID: "R1", X: 1180, Y: 50, Width: 250, Height: 70},
	}

	depLinks := []LinkSpec{
		{ID: "R1->T1.2", SourceID: "R1", TargetID: "T1.2", HasStartLabel: true},
		{ID: "R1->T1.1", SourceID: "R1", TargetID: "T1.1", HasStartLabel: true},
	}

	routes := OptimizeLinks(Problem{
		Boxes: boxes,
		Links: depLinks,
	})
	if len(routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(routes))
	}

	rToT12 := routes[0]
	rToT11 := routes[1]

	assertZeroPiercings(t, boxes, depLinks[0], rToT12)
	assertZeroPiercings(t, boxes, depLinks[1], rToT11)

	if rToT11.StartOrientation != OrientationVertical || rToT12.StartOrientation != OrientationVertical {
		t.Fatalf("expected both links to exit R1 vertically, got %s and %s", rToT11.StartOrientation, rToT12.StartOrientation)
	}
	if !(rToT11.StartRatio < rToT12.StartRatio-0.08) {
		t.Errorf("expected R1->T1.1 StartRatio (%f) < R1->T1.2 StartRatio (%f) for non-crossing nested L-bends",
			rToT11.StartRatio, rToT12.StartRatio)
	}

	// Verify symmetry around 0.5 from polish pass
	mid := 0.5 * (rToT11.StartRatio + rToT12.StartRatio)
	if math.Abs(mid-0.5) > 0.02 {
		t.Errorf("expected spread start ratios to be centered around 0.5, got (%f, %f)", rToT11.StartRatio, rToT12.StartRatio)
	}

	segs12, _, _, _ := SimulateRoute(boxes[3], boxes[2], rToT12, 5.0)
	segs11, _, _, _ := SimulateRoute(boxes[3], boxes[1], rToT11, 5.0)
	for _, sa := range segs12 {
		for _, sb := range segs11 {
			if segmentsCross(sa, sb) {
				t.Errorf("expected zero crossings between nested L-bends, but %+v crosses %+v", sa, sb)
			}
			if ok, _ := segmentsParallelOverlap(sa, sb, 14.0); ok {
				t.Errorf("expected zero parallel overlap, got %+v vs %+v", sa, sb)
			}
		}
	}
}

func TestSameColumnSkipObstacleRightUDrop(t *testing.T) {
	// T1 -> T1.1, T1.2, T1.3 with composition trunk on the left.
	// T1.1 -> T1.3 predecessor link skips over T1.2; must route via right-side H->H U-detour.
	boxes := []Box{
		{ID: "T1", X: 100, Y: 50, Width: 250, Height: 70},
		{ID: "T1.1", X: 275, Y: 135, Width: 250, Height: 70},
		{ID: "T1.2", X: 275, Y: 220, Width: 250, Height: 70},
		{ID: "T1.3", X: 275, Y: 305, Width: 250, Height: 70},
	}
	fixedLinks := []LinkSpec{
		{ID: "c1", SourceID: "T1", TargetID: "T1.1", StartOrientation: OrientationVertical, EndOrientation: OrientationHorizontal, StartRatio: 0.5, EndRatio: 0.5, CornerOffsetRatio: 1.5},
		{ID: "c2", SourceID: "T1", TargetID: "T1.2", StartOrientation: OrientationVertical, EndOrientation: OrientationHorizontal, StartRatio: 0.5, EndRatio: 0.5, CornerOffsetRatio: 1.5},
		{ID: "c3", SourceID: "T1", TargetID: "T1.3", StartOrientation: OrientationVertical, EndOrientation: OrientationHorizontal, StartRatio: 0.5, EndRatio: 0.5, CornerOffsetRatio: 1.5},
	}
	depLinks := []LinkSpec{
		{ID: "pred-1-3", SourceID: "T1.1", TargetID: "T1.3"},
	}

	routes := OptimizeLinks(Problem{
		Boxes:      boxes,
		FixedLinks: fixedLinks,
		Links:      depLinks,
	})

	r := routes[0]
	assertZeroPiercings(t, boxes, depLinks[0], r)

	_, sf, ef, bends := SimulateRoute(boxes[1], boxes[3], r, 5.0)
	if sf != SideRight || ef != SideRight || bends != 2 {
		t.Errorf("expected right-side U-detour (SideRight->SideRight, 2 bends), got sf=%v ef=%v bends=%d (route=%+v)", sf, ef, bends, r)
	}
}

func TestStraightZeroBendAndFixedPortAvoidance(t *testing.T) {
	// P1 -> T1 on top row is unobstructed -> 0-bend straight horizontal line.
	// P1.2 -> T1.2 on bottom row is also aligned horizontally, EXCEPT T1.2's left 0.5 port is already occupied by T1 -> T1.2!
	boxes := []Box{
		{ID: "P1", X: 50, Y: 50, Width: 250, Height: 70},
		{ID: "P1.2", X: 225, Y: 220, Width: 250, Height: 70},
		{ID: "T1", X: 675, Y: 50, Width: 250, Height: 70},
		{ID: "T1.2", X: 850, Y: 220, Width: 250, Height: 70},
	}
	fixedLinks := []LinkSpec{
		{ID: "comp-T1.2", SourceID: "T1", TargetID: "T1.2", StartOrientation: OrientationVertical, EndOrientation: OrientationHorizontal, StartRatio: 0.5, EndRatio: 0.5, CornerOffsetRatio: 1.5},
	}
	depLinks := []LinkSpec{
		{ID: "P1->T1", SourceID: "P1", TargetID: "T1"},
		{ID: "P1.2->T1.2", SourceID: "P1.2", TargetID: "T1.2"},
	}

	routes := OptimizeLinks(Problem{
		Boxes:      boxes,
		FixedLinks: fixedLinks,
		Links:      depLinks,
	})

	// P1 -> T1 should be 0 bends at 0.5
	_, _, _, bends0 := SimulateRoute(boxes[0], boxes[2], routes[0], 5.0)
	if bends0 != 0 {
		t.Errorf("expected 0 bends for horizontally aligned P1->T1, got %d (%+v)", bends0, routes[0])
	}

	// P1.2 -> T1.2 must not collide on (T1.2, SideLeft, 0.5)
	assertZeroPiercings(t, boxes, depLinks[1], routes[1])
	_, _, ef1, _ := SimulateRoute(boxes[1], boxes[3], routes[1], 5.0)
	if ef1 == SideLeft && math.Abs(routes[1].EndRatio-0.5) < 0.15 {
		t.Errorf("expected P1.2->T1.2 to avoid T1.2 left 0.5 composition port, got EndRatio=%f", routes[1].EndRatio)
	}

	// Determinism check across repeated invocations
	for range 5 {
		again := OptimizeLinks(Problem{Boxes: boxes, FixedLinks: fixedLinks, Links: depLinks})
		if again[0] != routes[0] || again[1] != routes[1] {
			t.Fatalf("non-deterministic output: %+v vs %+v", again, routes)
		}
	}
}

func TestParallelCorridorTrackSeparationAndDegenerateBoxSafety(t *testing.T) {
	boxes := []Box{
		{ID: "P1", X: 50, Y: 50, Width: 220, Height: 70},
		{ID: "P2", X: 50, Y: 160, Width: 220, Height: 70},
		{ID: "T1", X: 450, Y: 120, Width: 220, Height: 70},
		{ID: "T2", X: 450, Y: 250, Width: 220, Height: 70},
		{ID: "Zero", X: 100, Y: 100, Width: 0, Height: 0},
	}
	links := []LinkSpec{
		{ID: "L1", SourceID: "P1", TargetID: "T2"},
		{ID: "L2", SourceID: "P2", TargetID: "T1"},
		{ID: "LZero", SourceID: "Zero", TargetID: "T1"},
	}

	routes := OptimizeLinks(Problem{Boxes: boxes, Links: links})
	if len(routes) != 3 {
		t.Fatalf("expected 3 routes, got %d", len(routes))
	}

	segs1, _, _, _ := SimulateRoute(boxes[0], boxes[3], routes[0], 5.0)
	segs2, _, _, _ := SimulateRoute(boxes[1], boxes[2], routes[1], 5.0)
	for _, sa := range segs1 {
		for _, sb := range segs2 {
			if ok, _ := segmentsParallelOverlap(sa, sb, 14.0); ok {
				t.Errorf("expected parallel corridor segments to separate onto distinct tracks, got %+v vs %+v", sa, sb)
			}
		}
	}
}

