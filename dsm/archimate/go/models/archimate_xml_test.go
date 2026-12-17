package models

import (
	"encoding/base64"
	"math"
	"net/http"
	"strings"
	"testing"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

func TestAll61ElementTypesAnd11RelationshipsRoundTripBothFormats(t *testing.T) {
	stage := NewStage("archimate")
	root := (&Library{
		Name:          "Full ArchiMate 3.2 Coverage",
		ArchimateID:   "id-cov-root",
		Purpose:       "Verifies all 61 element concepts and 11 relationships.",
		IsRootLibrary: true,
	}).Stage(stage)

	allTypes := AllElementTypes()
	if len(allTypes) != 61 {
		t.Fatalf("expected 61 ArchiMate 3.2 element types, got %d", len(allTypes))
	}

	diag := (&Diagram{
		Name:        "Total Coverage View",
		ArchimateID: "id-cov-view",
		DiagramKind: DiagramKindArchimate,
		Viewpoint:   ViewpointLayered,
		IsChecked:   true,
		IsEditable_: true,
	}).Stage(stage)
	diag.SetOwningLibrary(root)
	root.Diagrams = append(root.Diagrams, diag)

	var shapes []*ElementShape
	var elements []*ArchimateElement
	for i, et := range allTypes {
		jt := JunctionType("")
		if et == ElementJunction {
			jt = JunctionOr
		}
		el := (&ArchimateElement{
			Name:          "Elem_" + string(et),
			ArchimateID:   "id-cov-el-" + string(et),
			Layer:         LayerForElementType(et),
			ElementType:   et,
			JunctionType:  jt,
			Documentation: "Doc for " + string(et),
		}).Stage(stage)
		el.SetOwningLibrary(root)
		root.Elements = append(root.Elements, el)
		elements = append(elements, el)

		es := (&ElementShape{
			Name:        el.Name + "-shape",
			ArchimateID: "id-cov-sh-" + string(et),
			Element:     el,
		}).Stage(stage)
		es.SetReceiver(es)
		es.SetX(float64((i % 8) * 160))
		es.SetY(float64((i / 8) * 90))
		es.SetWidth(130)
		es.SetHeight(55)
		diag.Element_Shapes = append(diag.Element_Shapes, es)
		shapes = append(shapes, es)
	}

	relTypes := []RelationshipType{
		RelComposition, RelAggregation, RelAssignment, RelRealization,
		RelServing, RelAccess, RelInfluence, RelTriggering,
		RelFlow, RelSpecialization, RelAssociation,
	}
	for i, rt := range relTypes {
		rel := (&Relationship{
			Name:             "Rel_" + string(rt),
			ArchimateID:      "id-cov-rel-" + string(rt),
			RelationshipType: rt,
			Source:           elements[i],
			Target:           elements[i+1],
		}).Stage(stage)
		if rt == RelAccess {
			rel.AccessType = AccessReadWrite
		}
		if rt == RelInfluence {
			rel.InfluenceStrength = "++"
		}
		if rt == RelAssociation {
			rel.IsDirected = true
		}
		rel.SetOwningLibrary(root)
		root.Relationships = append(root.Relationships, rel)

		cs := (&ConnectionShape{
			Name:               "Conn_" + string(rt),
			ArchimateID:        "id-cov-conn-" + string(rt),
			Label:              rel.Name,
			Relationship:       rel,
			SourceElementShape: shapes[i],
			TargetElementShape: shapes[i+1],
		}).Stage(stage)
		diag.Connection_Shapes = append(diag.Connection_Shapes, cs)
	}

	_ = NewStager(http.NewServeMux(), stage, nil)

	// 1. Export & re-import Archi Native (.archimate)
	archiBytes, err := MarshalArchiNativeXML(stage)
	if err != nil {
		t.Fatalf("MarshalArchiNativeXML failed: %v", err)
	}
	detected, err := DetectArchimateXMLFormat(archiBytes)
	if err != nil || detected != FormatArchiNative {
		t.Fatalf("expected FormatArchiNative, got %q (err=%v)", detected, err)
	}

	reStage1 := NewStage("re1")
	if err := ImportArchimateXML(reStage1, archiBytes); err != nil {
		t.Fatalf("ImportArchimateXML (.archimate) failed: %v", err)
	}
	if got := len(reStage1.GetInstancesByOrder[*ArchimateElement]()); got != 61 {
		t.Fatalf("Archi round-trip expected 61 elements, got %d", got)
	}
	if got := len(reStage1.GetInstancesByOrder[*Relationship]()); got != 11 {
		t.Fatalf("Archi round-trip expected 11 relationships, got %d", got)
	}
	for _, el := range reStage1.GetInstancesByOrder[*ArchimateElement]() {
		if el.ElementType == ElementJunction && el.JunctionType != JunctionOr {
			t.Errorf("expected OR junction type preserved in .archimate, got %q", el.JunctionType)
		}
	}
	for _, rel := range reStage1.GetInstancesByOrder[*Relationship]() {
		if rel.RelationshipType == RelAccess && rel.AccessType != AccessReadWrite {
			t.Errorf("expected AccessReadWrite preserved in .archimate, got %q", rel.AccessType)
		}
		if rel.RelationshipType == RelInfluence && rel.InfluenceStrength != "++" {
			t.Errorf("expected InfluenceStrength '++' preserved in .archimate, got %q", rel.InfluenceStrength)
		}
		if rel.RelationshipType == RelAssociation && !rel.IsDirected {
			t.Errorf("expected directed Association preserved in .archimate")
		}
	}

	// 2. Export & re-import Open Group ArchiMate 3.x Exchange (.xml)
	exchangeBytes, err := MarshalOpenExchangeXML(reStage1)
	if err != nil {
		t.Fatalf("MarshalOpenExchangeXML failed: %v", err)
	}
	detected2, err := DetectArchimateXMLFormat(exchangeBytes)
	if err != nil || detected2 != FormatOpenExchange {
		t.Fatalf("expected FormatOpenExchange, got %q (err=%v)", detected2, err)
	}

	reStage2 := NewStage("re2")
	if err := ImportArchimateXML(reStage2, exchangeBytes); err != nil {
		t.Fatalf("ImportArchimateXML (Open Exchange .xml) failed: %v", err)
	}
	if got := len(reStage2.GetInstancesByOrder[*ArchimateElement]()); got != 61 {
		t.Fatalf("Exchange round-trip expected 61 elements, got %d", got)
	}
	if got := len(reStage2.GetInstancesByOrder[*Relationship]()); got != 11 {
		t.Fatalf("Exchange round-trip expected 11 relationships, got %d", got)
	}
}

func TestNestedCoordinatesBendpointsAndThreeDiagramTypes(t *testing.T) {
	// Real-world Archi .archimate XML with:
	// - nested Group -> Node -> SystemSoftware -> Artifact (relative <bounds>!)
	// - Draw2D relative <bendpoint startX="..." startY="..." endX="..." endY="..."/>
	// - legacy ArchiMate 2.x type aliases (InfrastructureService, UsedByRelationship)
	// - SketchModel & CanvasModel views
	sampleArchiXML := `<?xml version="1.0" encoding="UTF-8"?>
<archimate:model xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:archimate="http://www.archimatetool.com/archimate" name="Wild Archi Sample" id="id-wild-1" version="4.9.0">
  <folder name="Application" id="id-f-app" type="application">
    <element xsi:type="archimate:ApplicationComponent" name="Billing Core" id="id-el-bill"/>
  </folder>
  <folder name="Technology &amp; Physical" id="id-f-tech" type="technology">
    <element xsi:type="archimate:Node" name="App Server" id="id-el-srv"/>
    <element xsi:type="archimate:InfrastructureService" name="Legacy Infra Svc" id="id-el-isvc"/>
  </folder>
  <folder name="Relations" id="id-f-rel" type="relations">
    <element xsi:type="archimate:UsedByRelationship" name="serves" id="id-rel-usedby" source="id-el-isvc" target="id-el-bill"/>
  </folder>
  <folder name="Views" id="id-f-views" type="diagrams">
    <element xsi:type="archimate:ArchimateDiagramModel" name="Deployment View" id="id-v-dep" viewpoint="technology_usage">
      <child xsi:type="archimate:Group" id="id-g-dc" name="Primary Datacenter" fillColor="#E2E8F0">
        <bounds x="100" y="80" width="500" height="320"/>
        <child xsi:type="archimate:DiagramObject" id="id-do-srv" archimateElement="id-el-srv">
          <bounds x="40" y="50" width="260" height="180"/>
          <child xsi:type="archimate:DiagramObject" id="id-do-isvc" archimateElement="id-el-isvc">
            <bounds x="30" y="60" width="140" height="60"/>
            <sourceConnection xsi:type="archimate:Connection" id="id-conn-1" source="id-do-isvc" target="id-do-bill" archimateRelationship="id-rel-usedby">
              <bendpoint startX="160" startY="-40" endX="-150" endY="20"/>
            </sourceConnection>
          </child>
        </child>
      </child>
      <child xsi:type="archimate:DiagramObject" id="id-do-bill" targetConnections="id-conn-1" archimateElement="id-el-bill">
        <bounds x="700" y="130" width="160" height="60"/>
      </child>
    </element>
    <element xsi:type="archimate:SketchModel" name="Team Sketch" id="id-v-sketch">
      <child xsi:type="archimate:SketchModelActor" id="id-sk-act" name="Architect">
        <bounds x="50" y="60" width="100" height="80"/>
      </child>
      <child xsi:type="archimate:SketchModelSticky" id="id-sk-st">
        <bounds x="220" y="60" width="180" height="80"/>
        <content>Migrate to AMQP</content>
      </child>
    </element>
    <element xsi:type="archimate:CanvasModel" name="Strategy Canvas" id="id-v-canvas">
      <child xsi:type="archimate:CanvasModelBlock" id="id-cv-blk" name="Value Proposition" locked="true">
        <bounds x="40" y="40" width="300" height="240"/>
        <child xsi:type="archimate:CanvasModelSticky" id="id-cv-st">
          <bounds x="20" y="45" width="200" height="70"/>
          <content>Instant policy issuance</content>
        </child>
      </child>
    </element>
  </folder>
  <purpose>Wild compatibility test</purpose>
  <property key="author" value="EA Team"/>
</archimate:model>`

	stage := NewStage("wild")
	if err := ImportArchimateXML(stage, []byte(sampleArchiXML)); err != nil {
		t.Fatalf("ImportArchimateXML failed: %v", err)
	}
	stager := NewStager(http.NewServeMux(), stage, nil)

	// Check legacy type alias resolution
	var infraEl *ArchimateElement
	for _, el := range stage.GetInstancesByOrder[*ArchimateElement]() {
		if el.ArchimateID == "id-el-isvc" {
			infraEl = el
		}
	}
	if infraEl == nil || infraEl.ElementType != ElementTechnologyService {
		t.Fatalf("expected InfrastructureService mapped to TechnologyService, got %+v", infraEl)
	}

	rels := stage.GetInstancesByOrder[*Relationship]()
	if len(rels) != 1 || rels[0].RelationshipType != RelServing {
		t.Fatalf("expected UsedByRelationship mapped to RelServing, got %+v", rels)
	}

	// Verify 3 diagram kinds loaded
	diags := stage.GetInstancesByOrder[*Diagram]()
	if len(diags) != 3 {
		t.Fatalf("expected 3 diagrams (Archimate, Sketch, Canvas), got %d", len(diags))
	}

	// Verify 3-level nested relative bounds converted accurately to absolute canvas coordinates:
	// Group (100, 80) -> srv (+40, +50) = (140, 130) -> isvc (+30, +60) = (170, 190)
	var depDiag *Diagram
	for _, d := range diags {
		if d.ArchimateID == "id-v-dep" {
			depDiag = d
		}
	}
	if depDiag == nil {
		t.Fatal("missing id-v-dep")
	}
	var isvcShape *ElementShape
	var srvShape *ElementShape
	for _, es := range depDiag.Element_Shapes {
		if es.ArchimateID == "id-do-isvc" {
			isvcShape = es
		}
		if es.ArchimateID == "id-do-srv" {
			srvShape = es
		}
	}
	if isvcShape == nil || isvcShape.GetX() != 170 || isvcShape.GetY() != 190 {
		t.Fatalf("expected nested isvcShape at absolute (170, 190), got (%v, %v)", isvcShape.GetX(), isvcShape.GetY())
	}

	// Verify Draw2D relative bendpoint converted to exact absolute point:
	// isvc center = (170 + 70, 190 + 30) = (240, 220); startX=160, startY=-40 => abs (400, 180)
	if len(depDiag.Connection_Shapes) != 1 || len(depDiag.Connection_Shapes[0].ControlPointShapes) != 1 {
		t.Fatalf("expected 1 connection with 1 bendpoint")
	}
	bp := depDiag.Connection_Shapes[0].ControlPointShapes[0]
	if math.Abs(bp.AbsX-400) > 0.5 || math.Abs(bp.AbsY-180) > 0.5 {
		t.Fatalf("expected bendpoint at (400, 180), got (%v, %v)", bp.AbsX, bp.AbsY)
	}

	// Interactive edit test: move outer Group by (+50, +30) -> srvShape & isvcShape move by (+50, +30)!
	grp := depDiag.Group_Shapes[0]
	stager.moveContainerAndDescendants(depDiag, grp, 150, 110)
	if srvShape.GetX() != 190 || srvShape.GetY() != 160 {
		t.Fatalf("expected srvShape shifted to (190, 160), got (%v, %v)", srvShape.GetX(), srvShape.GetY())
	}
	if isvcShape.GetX() != 220 || isvcShape.GetY() != 220 {
		t.Fatalf("expected nested isvcShape shifted to (220, 220), got (%v, %v)", isvcShape.GetX(), isvcShape.GetY())
	}

	// Re-export back to Archi .archimate XML and verify relative child bounds (30, 60) are preserved!
	exportedArchi, err := MarshalArchiNativeXML(stage)
	if err != nil {
		t.Fatalf("MarshalArchiNativeXML failed: %v", err)
	}
	if !strings.Contains(string(exportedArchi), `<bounds x="30" y="60" width="140" height="60"/>`) {
		t.Errorf("expected nested child relative bounds (30, 60) preserved in exported .archimate:\n%s", string(exportedArchi))
	}
	if !strings.Contains(string(exportedArchi), `archimate:SketchModel`) || !strings.Contains(string(exportedArchi), `archimate:CanvasModel`) {
		t.Errorf("expected SketchModel and CanvasModel serialized in exported .archimate")
	}
}

func TestModelEditingAltDragAndOrphanCleanup(t *testing.T) {
	stage := NewStage("edit")
	PopulateSimpleLayeredWebAppStage(stage)
	stager := NewStager(http.NewServeMux(), stage, nil)

	diag := stager.getCurrentDiagram()
	if diag == nil {
		t.Fatal("expected active diagram")
	}
	svgObj := stager.GetSvgObject()
	if svgObj == nil || len(svgObj.Layers) < 4 {
		t.Fatalf("expected rendered SVG layers")
	}

	// Verify stroke opacity rule on every rendered SVG rect and link
	var selectableRects []*svg.Rect
	for _, layer := range svgObj.Layers {
		for _, r := range layer.Rects {
			if r.Stroke != "" && r.Stroke != "none" && r.StrokeOpacity <= 0 {
				t.Errorf("rect %s has stroke %q with zero StrokeOpacity", r.Name, r.Stroke)
			}
			if _, ok := stager.map_SvgRect_Target[r].(*ElementShape); ok {
				selectableRects = append(selectableRects, r)
			}
		}
		for _, l := range layer.Links {
			if l.StrokeOpacity <= 0 {
				t.Errorf("link %s has zero StrokeOpacity", l.Name)
			}
		}
	}
	if len(selectableRects) < 2 {
		t.Fatalf("expected at least 2 element rects, got %d", len(selectableRects))
	}

	// Simulate interactive Alt+drag link creation between two element rects
	initialRels := len(stage.GetInstancesByOrder[*Relationship]())
	frontSVG := &svg.SVG{
		DrawingState: svg.NOT_DRAWING_LINK,
		StartRect:    selectableRects[0],
		EndRect:      selectableRects[len(selectableRects)-1],
	}
	stager.svgObject.DrawingState = svg.DRAWING_LINK
	stager.onUpdateSVG(frontSVG)
	if got := len(stage.GetInstancesByOrder[*Relationship]()); got != initialRels+1 {
		t.Fatalf("expected Alt+drag to create 1 new Relationship, had %d -> %d", initialRels, got)
	}

	// Delete an element and verify orphan shapes & connections are cleaned up by enforceSemantic
	victim := stage.GetInstancesByOrder[*ArchimateElement]()[0]
	for _, r := range stage.GetInstancesByOrder[*Relationship]() {
		if r.Source == victim || r.Target == victim {
			r.Unstage(stage)
		}
	}
	victim.Unstage(stage)
	stage.Clean()
	stage.Commit()

	for _, es := range stage.GetInstancesByOrder[*ElementShape]() {
		if es.Element == nil || es.Element == victim {
			t.Errorf("orphan ElementShape %s was not cleaned up", es.Name)
		}
	}
}

func TestBrowserXMLLoadAndDownloadFlow(t *testing.T) {
	srcStage := NewStage("src")
	PopulateArchiSuranceEnterpriseStage(srcStage)
	_ = NewStager(http.NewServeMux(), srcStage, nil)

	xmlPayload, err := MarshalOpenExchangeXML(srcStage)
	if err != nil {
		t.Fatalf("MarshalOpenExchangeXML failed: %v", err)
	}

	dstStage := NewStage("dst")
	dstStager := NewStager(http.NewServeMux(), dstStage, nil)

	upload := &load.FileToUpload{
		Name:                 "archisurance.xml",
		Base64EncodedContent: base64.StdEncoding.EncodeToString(xmlPayload),
	}
	proxy := &archiXMLUploadProxy{stager: dstStager}
	if err := proxy.OnFileUpload(upload); err != nil {
		t.Fatalf("OnFileUpload failed: %v", err)
	}

	if len(dstStage.GetInstancesByOrder[*ArchimateElement]()) != len(srcStage.GetInstancesByOrder[*ArchimateElement]()) {
		t.Fatalf("element count mismatch after browser upload")
	}

	extLoad := load.NewStage("ext_dl")
	dstStager.SetExternalLoadStage(extLoad)
	dstStager.ExportArchiNativeXML()
	downloads := extLoad.GetInstancesSorted[*load.FileToDownload]()
	if len(downloads) != 1 || !strings.HasSuffix(downloads[0].Name, ".archimate") {
		t.Fatalf("expected .archimate FileToDownload, got %+v", downloads)
	}

	dstStager.ExportOpenExchangeXML()
	downloads = extLoad.GetInstancesSorted[*load.FileToDownload]()
	if len(downloads) != 1 || !strings.HasSuffix(downloads[0].Name, ".xml") {
		t.Fatalf("expected .xml FileToDownload, got %+v", downloads)
	}
}
