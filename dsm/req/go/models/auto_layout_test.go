package models

import (
	"net/http"
	"strings"
	"testing"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func TestReqDiagramAutoLayoutAndOrientationToggle(t *testing.T) {
	stage := NewStage("req-autolayout")

	root := (&Library{
		Name:                        "Flight Control ReqIF",
		IsRootLibrary:               true,
		IsDiagramsNodeExpanded:      true,
		IsSpecificationsNodeExpanded: true,
		IsSpecObjectsNodeExpanded:   true,
	}).Stage(stage)

	sotHeading := (&SpecObjectType{Name: "Heading Type"}).Stage(stage)
	sotReq := (&SpecObjectType{Name: "System Requirement"}).Stage(stage)
	srtRefines := (&SpecRelationType{Name: "Refines"}).Stage(stage)
	srtDerives := (&SpecRelationType{Name: "DerivesFrom"}).Stage(stage)
	root.SpecObjectTypes = []*SpecObjectType{sotHeading, sotReq}
	root.SpecRelationTypes = []*SpecRelationType{srtRefines, srtDerives}

	soSec1 := (&SpecObject{Name: "SEC-1", Type: sotHeading, ChapterName: "Flight Control"}).Stage(stage)
	soReq1 := (&SpecObject{Name: "SYS-REQ-001", Type: sotReq, Text: "Maintain roll/pitch within bounds."}).Stage(stage)
	soReq2 := (&SpecObject{Name: "SYS-REQ-002", Type: sotReq, Text: "Fuse 6-DoF IMU at 400 Hz."}).Stage(stage)
	soReq3 := (&SpecObject{Name: "SYS-REQ-003", Type: sotReq, Text: "Command RTH within 250 ms."}).Stage(stage)
	root.SpecObjects = []*SpecObject{soSec1, soReq1, soReq2, soReq3}

	rel1 := (&SpecRelation{Name: "REL-DERIVE-001", Type: srtDerives, Source: soReq2, Target: soReq1}).Stage(stage)
	rel2 := (&SpecRelation{Name: "REL-REFINE-002", Type: srtRefines, Source: soReq1, Target: soSec1}).Stage(stage)
	rel3 := (&SpecRelation{Name: "REL-REFINE-003", Type: srtRefines, Source: soReq3, Target: soSec1}).Stage(stage)
	root.SpecRelations = []*SpecRelation{rel1, rel2, rel3}

	shReq2 := (&SpecHierarchy{Name: "SYS-REQ-002", Object: soReq2}).Stage(stage)
	shReq1 := (&SpecHierarchy{Name: "SYS-REQ-001", Object: soReq1, Children: []*SpecHierarchy{shReq2}}).Stage(stage)
	shReq3 := (&SpecHierarchy{Name: "SYS-REQ-003", Object: soReq3}).Stage(stage)
	shSec1 := (&SpecHierarchy{Name: "SEC-1", Object: soSec1, Children: []*SpecHierarchy{shReq1, shReq3}}).Stage(stage)
	spec := (&Specification{Name: "SRS-001", Children: []*SpecHierarchy{shSec1}}).Stage(stage)
	root.Specifications = []*Specification{spec}

	diag := (&DiagramReq{
		Name:                      "Traceability Diagram",
		IsChecked:                 true,
		IsEditable_:               true,
		IsInAutoLayoutMode:        true,
		Width:                     1200,
		Height:                    760,
		DefaultBoxWidth:           310,
		DefaultBoxHeigth:          120,
		IsSpecObjectsNodeExpanded: true,
	}).Stage(stage)
	root.Diagrams = []*DiagramReq{diag}

	for _, so := range []*SpecObject{soSec1, soReq1, soReq2, soReq3} {
		sh := (&SpecObjectShape{Name: so.Name + "-" + diag.Name, SpecObject: so}).Stage(stage)
		sh.SetReceiver(sh)
		sh.SetWidth(310)
		sh.SetHeight(120)
		diag.SpecObject_Shapes = append(diag.SpecObject_Shapes, sh)
	}
	for _, rel := range []*SpecRelation{rel1, rel2, rel3} {
		rsh := (&SpecRelationShape{
			Name:         rel.Name + "-" + diag.Name,
			SpecRelation: rel,
			Start:        rel.Source,
			End:          rel.Target,
		}).Stage(stage)
		diag.SpecRelation_Shapes = append(diag.SpecRelation_Shapes, rsh)
	}

	mux := http.NewServeMux()
	stager := NewStager(mux, stage, nil)

	findShape := func(so *SpecObject) *SpecObjectShape {
		for _, sh := range diag.SpecObject_Shapes {
			if sh != nil && sh.SpecObject == so {
				return sh
			}
		}
		return nil
	}

	secShape := findShape(soSec1)
	req1Shape := findShape(soReq1)
	req2Shape := findShape(soReq2)
	req3Shape := findShape(soReq3)
	if secShape == nil || req1Shape == nil || req2Shape == nil || req3Shape == nil {
		t.Fatalf("expected all 4 SpecObjectShapes on DiagramReq")
	}

	// 1. Vertical mode: SEC-1 at top, SYS-REQ-001 & SYS-REQ-003 side-by-side below, SYS-REQ-002 below SYS-REQ-001
	if !(secShape.Y < req1Shape.Y && req1Shape.Y == req3Shape.Y && req3Shape.X > req1Shape.X && req2Shape.Y > req1Shape.Y && req2Shape.X == req1Shape.X) {
		t.Fatalf("unexpected initial Vertical layout: sec=(%v,%v), req1=(%v,%v), req2=(%v,%v), req3=(%v,%v)",
			secShape.X, secShape.Y, req1Shape.X, req1Shape.Y, req2Shape.X, req2Shape.Y, req3Shape.X, req3Shape.Y)
	}

	initReq1X := req1Shape.X
	initReq3X := req3Shape.X

	// 2. Reordering SpecHierarchy children swaps their X positions when IsInAutoLayoutMode is true
	shSec1.Children = []*SpecHierarchy{shReq3, shReq1}
	stage.Commit()
	if req3Shape.X != initReq1X || req1Shape.X <= req3Shape.X {
		t.Fatalf("expected reordered children to swap horizontal order: got req3.X=%v, req1.X=%v", req3Shape.X, req1Shape.X)
	}
	shSec1.Children = []*SpecHierarchy{shReq1, shReq3}
	stage.Commit()
	if req1Shape.X != initReq1X || req3Shape.X != initReq3X {
		t.Fatalf("expected restored order: want (%v, %v), got (%v, %v)", initReq1X, initReq3X, req1Shape.X, req3Shape.X)
	}

	// 3. Toggle Disable Auto Layout via diagram node menu button; manual positions must be preserved
	findDiagramNode := func() *tree.Node {
		for _, n := range stager.treeStage.GetInstancesSorted[*tree.Node]() {
			if n.Name == "Traceability Diagram" && n.Menu != nil {
				return n
			}
		}
		return nil
	}

	dNode := findDiagramNode()
	if dNode == nil {
		t.Fatalf("expected diagram tree node with menu")
	}
	var disableBtn *tree.Button
	for _, b := range dNode.Menu.Buttons {
		if b.Name == "Disable Auto Layout" {
			disableBtn = b
			break
		}
	}
	if disableBtn == nil {
		t.Fatalf("expected 'Disable Auto Layout' menu button when IsInAutoLayoutMode=true")
	}
	disableBtn.OnClick()
	if diag.IsInAutoLayoutMode {
		t.Fatalf("expected IsInAutoLayoutMode=false after clicking Disable Auto Layout")
	}

	req1Shape.SetX(175)
	req1Shape.SetY(333)
	stage.Commit()
	if req1Shape.X != 175 || req1Shape.Y != 333 {
		t.Fatalf("expected manual position (175, 333) preserved when IsInAutoLayoutMode=false, got (%v, %v)", req1Shape.X, req1Shape.Y)
	}

	// One-shot "Layout" button lays out without turning IsInAutoLayoutMode back on
	dNode = findDiagramNode()
	for _, b := range dNode.Menu.Buttons {
		if b.Name == "Layout" {
			b.OnClick()
			break
		}
	}
	if diag.IsInAutoLayoutMode {
		t.Fatalf("expected IsInAutoLayoutMode to remain false after one-shot Layout")
	}
	if req1Shape.X != initReq1X {
		t.Fatalf("expected one-shot Layout to restore req1Shape.X=%v, got %v", initReq1X, req1Shape.X)
	}

	// 4. Toggle SEC-1 abstract LayoutDirection to Horizontal via its diagram tree node menu
	findDiagramSec1Node := func() *tree.Node {
		for _, n := range stager.treeStage.GetInstancesSorted[*tree.Node]() {
			if strings.HasPrefix(n.Name, "SEC-1 —") && n.Menu != nil {
				// Pick the checkbox node under the diagram (HasCheckboxButton == true)
				if n.HasCheckboxButton {
					return n
				}
			}
		}
		return nil
	}

	secNode := findDiagramSec1Node()
	if secNode == nil {
		t.Fatalf("expected diagram checkbox tree node with menu for SEC-1")
	}
	var toggleAbstractBtn *tree.Button
	for _, b := range secNode.Menu.Buttons {
		if strings.HasPrefix(b.Name, "Toggle Abstract Layout Direction") {
			toggleAbstractBtn = b
			break
		}
	}
	if toggleAbstractBtn == nil {
		t.Fatalf("expected 'Toggle Abstract Layout Direction' button on SEC-1 node")
	}
	toggleAbstractBtn.OnClick()

	if soSec1.GetLayoutDirection() != Horizontal {
		t.Fatalf("expected soSec1 LayoutDirection == Horizontal, got %v", soSec1.GetLayoutDirection())
	}
	if req1Shape.X != req3Shape.X || req3Shape.Y <= req1Shape.Y || req1Shape.X <= secShape.X+secShape.Width/2 {
		t.Fatalf("expected req1 and req3 stacked vertically & indented under SEC-1 in Horizontal mode, got sec=(%v,%v), req1=(%v,%v), req3=(%v,%v)",
			secShape.X, secShape.Y, req1Shape.X, req1Shape.Y, req3Shape.X, req3Shape.Y)
	}

	// Verify SpecRelation SVG link from indented child to SEC-1 uses optimized L-bend route
	foundHorizontalStart := false
	for _, lnk := range stager.svgStage.GetInstancesSorted[*svg.Link]() {
		if lnk.End != nil && lnk.End.Name == soSec1.Name &&
			lnk.StartOrientation == svg.ORIENTATION_HORIZONTAL &&
			lnk.EndOrientation == svg.ORIENTATION_VERTICAL {
			foundHorizontalStart = true
			break
		}
	}
	if !foundHorizontalStart {
		t.Fatalf("expected SpecRelation link into SEC-1 to route HORIZONTAL -> VERTICAL in indented Horizontal mode")
	}

	// 5. Toggle per-shape IsLayoutDirectionDifferent on SEC-1 shape to invert back to Vertical on this diagram
	secNode = findDiagramSec1Node()
	for _, b := range secNode.Menu.Buttons {
		if b.Name == "Toggle Layout Direction Difference from Abstract" {
			b.OnClick()
			break
		}
	}
	if !secShape.GetIsLayoutDirectionDifferent() || GetConcreteLayoutDirection(secShape) != Vertical {
		t.Fatalf("expected secShape concrete layout direction to invert to Vertical while abstract stays Horizontal")
	}
	if req1Shape.Y != req3Shape.Y || req3Shape.X <= req1Shape.X {
		t.Fatalf("expected req1 and req3 back side-by-side when concrete layout is inverted to Vertical, got req1=(%v,%v), req3=(%v,%v)",
			req1Shape.X, req1Shape.Y, req3Shape.X, req3Shape.Y)
	}
}

func TestReqDiagramAutoLayoutTraceabilityFallbackWithoutHierarchy(t *testing.T) {
	stage := NewStage("req-traceability-fallback")

	root := (&Library{Name: "Flat Traceability ReqIF", IsRootLibrary: true}).Stage(stage)
	soParent := (&SpecObject{Name: "STK-REQ-01", Text: "Top stakeholder need"}).Stage(stage)
	soChildA := (&SpecObject{Name: "SYS-REQ-01", Text: "Derived system req A"}).Stage(stage)
	soChildB := (&SpecObject{Name: "SYS-REQ-02", Text: "Derived system req B"}).Stage(stage)
	root.SpecObjects = []*SpecObject{soChildA, soParent, soChildB}

	rA := (&SpecRelation{Name: "REL-A", Source: soChildA, Target: soParent}).Stage(stage)
	rB := (&SpecRelation{Name: "REL-B", Source: soChildB, Target: soParent}).Stage(stage)
	root.SpecRelations = []*SpecRelation{rA, rB}

	diag := (&DiagramReq{
		Name:               "Pure Relations Diagram",
		IsChecked:          true,
		IsEditable_:        true,
		IsInAutoLayoutMode: true,
		DefaultBoxWidth:    280,
		DefaultBoxHeigth:   110,
	}).Stage(stage)
	root.Diagrams = []*DiagramReq{diag}

	for _, so := range []*SpecObject{soChildA, soParent, soChildB} {
		sh := (&SpecObjectShape{Name: so.Name + "-" + diag.Name, SpecObject: so}).Stage(stage)
		diag.SpecObject_Shapes = append(diag.SpecObject_Shapes, sh)
	}
	for _, rel := range []*SpecRelation{rA, rB} {
		rsh := (&SpecRelationShape{Name: rel.Name + "-" + diag.Name, SpecRelation: rel, Start: rel.Source, End: rel.Target}).Stage(stage)
		diag.SpecRelation_Shapes = append(diag.SpecRelation_Shapes, rsh)
	}

	mux := http.NewServeMux()
	_ = NewStager(mux, stage, nil)

	pos := make(map[*SpecObject]*SpecObjectShape)
	for _, sh := range diag.SpecObject_Shapes {
		pos[sh.SpecObject] = sh
	}
	if !(pos[soParent].Y < pos[soChildA].Y && pos[soChildA].Y == pos[soChildB].Y && pos[soChildB].X > pos[soChildA].X) {
		t.Fatalf("expected parent above derived children via SpecRelation fallback: parent=(%v,%v), childA=(%v,%v), childB=(%v,%v)",
			pos[soParent].X, pos[soParent].Y, pos[soChildA].X, pos[soChildA].Y, pos[soChildB].X, pos[soChildB].Y)
	}
}
