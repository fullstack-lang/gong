package stool

import (
	"embed"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	abstract_stool "github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/stool"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/probe"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func TestStoolCNCStackManifoldVolumeAndWorkshopExports(t *testing.T) {
	stagePath := filepath.Join("..", "..", "..", "cmd", "phylla", "data", "stage.go")
	if _, err := os.Stat(stagePath); os.IsNotExist(err) {
		t.Skipf("stage.go not found at %s", stagePath)
	}

	stage := models.NewStage("test_stool_cnc_stack")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("failed to parse stage.go: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	updater := NewStool3DStageUpdater()
	stager := models.NewStagerForTest(stage)
	stager.SetStool3DUpdater(updater)
	stager.EnforceSemanticForTest()

	var stoolPlant *models.PlantAbstract
	for p := range stage.PlantAbstracts {
		if p.PlantType == models.Stool && p.StoolAbstract != nil {
			stoolPlant = p
			break
		}
	}
	if stoolPlant == nil {
		t.Fatalf("expected Stool plant in stage.go")
	}

	sa := stoolPlant.StoolAbstract
	if math.Abs(sa.CarvingSeparationRatio-abstract_stool.DefaultCarvingSeparationRatio) > 1e-6 {
		t.Fatalf("expected default CarvingSeparationRatio=%.2f, got %.4f", abstract_stool.DefaultCarvingSeparationRatio, sa.CarvingSeparationRatio)
	}
	if !sa.HasCarvingTetons {
		t.Fatalf("expected HasCarvingTetons=true by default")
	}
	if math.Abs(sa.TetonDiameterRatio-abstract_stool.DefaultTetonDiameterRatio) > 1e-6 {
		t.Fatalf("expected default TetonDiameterRatio=%.2f, got %.4f", abstract_stool.DefaultTetonDiameterRatio, sa.TetonDiameterRatio)
	}

	// 1. Test 5-stool single-trunk CNC stack in Grasshopper mode with 20% separation + 3 tétons per level
	stoolPlant.StackHeight = 5
	sa.CarvingSeparationRatio = 0.20
	sa.HasCarvingTetons = true
	sa.TetonDiameterRatio = 0.25

	singleRes := ComputeStoolGeometries(nil, stager, stoolPlant)
	if singleRes == nil {
		t.Fatalf("expected non-nil single StoolGeometriesResult")
	}
	singleSeatVol := assertWatertightPositiveVolume(t, "Single Stool Seat", singleRes.SeatGeom)
	singleLegsVol := assertWatertightPositiveVolume(t, "Single Stool Legs", singleRes.LegsGeom)
	singleTotalVol := singleSeatVol + singleLegsVol

	stackRes := ComputeStoolCNCStack(nil, stager, stoolPlant)
	if stackRes == nil {
		t.Fatalf("expected non-nil StoolCNCStackResult")
	}
	if !stackRes.HasActiveTetons {
		t.Fatalf("expected active sacrificial solidarity tétons for StackHeight=5, Separation=0.20")
	}
	if stackRes.Insights.TotalTetonCount != 4*sa.RadialRepetitions {
		t.Fatalf("expected %d total tétons, got %d", 4*sa.RadialRepetitions, stackRes.Insights.TotalTetonCount)
	}

	// Verify the ENTIRE 5-stool + 12-téton stitched assembly is a true watertight 2-manifold!
	stackTotalVol := assertWatertightPositiveVolume(t, "5-Stool + 12-Téton Stitched CNC Trunk Stack", stackRes.CombinedStackGeom)

	// Verify exact volume identity: Vol(Stack) == 5 * Vol(SingleStool) + Vol(AllTetons)
	expectedTotalVol := 5.0*singleTotalVol + stackRes.Insights.AllTetonsVolCM3*1000.0
	relErr := math.Abs(stackTotalVol-expectedTotalVol) / expectedTotalVol
	if relErr > 1e-6 {
		t.Fatalf("volume mismatch on stitched CNC stack: got %.3f mm^3, want %.3f mm^3 (relErr=%e)",
			stackTotalVol, expectedTotalVol, relErr)
	}

	// Verify CNC Insights (~83.3% axial wood utilization at 20% separation, >55% trunk length saved vs 5 separate blocks)
	in := stackRes.Insights
	wantAxialPct := 100.0 / 1.20
	if math.Abs(in.AxialSeatUtilizationPct-wantAxialPct) > 0.05 {
		t.Fatalf("expected AxialSeatUtilizationPct=%.2f%% at 20%% separation, got %.2f%%", wantAxialPct, in.AxialSeatUtilizationPct)
	}
	if in.TrunkVolumetricYieldPct <= 2.0*in.SingleTrunkYieldPct {
		t.Fatalf("expected 5-stool trunk volumetric yield (%.2f%%) > 2x single-stool yield (%.2f%%)",
			in.TrunkVolumetricYieldPct, in.SingleTrunkYieldPct)
	}
	if in.TrunkLengthSavedVsSinglePct < 55.0 {
		t.Fatalf("expected >55%% trunk length savings for 5 stacked stools, got %.2f%%", in.TrunkLengthSavedVsSinglePct)
	}

	// 2. Validate CNC Workshop STL & OBJ exports
	stlStr := stager.GenerateStoolCNCStackSTL(stoolPlant)
	if !strings.HasPrefix(stlStr, "solid ") || !strings.Contains(stlStr, "endsolid ") {
		t.Fatalf("invalid CNC stack STL header/footer")
	}
	stlFacets := strings.Count(stlStr, "facet normal")
	if stlFacets != len(stackRes.CombinedStackGeom.Faces) {
		t.Fatalf("expected %d STL facets, got %d", len(stackRes.CombinedStackGeom.Faces), stlFacets)
	}

	objStr := stager.GenerateStoolCNCStackOBJ(stoolPlant)
	for _, token := range []string{
		"PHYLLA CNC WORKSHOP STACKED TRUNK CARVING FILE",
		"CNC Wood Utilization:",
		"Solidarity Tetons:",
		"Recommended Raw Trunk:",
		"o Stool_01_Seat",
		"o Stool_01_Legs",
		"o Stool_05_Seat",
		"o Stool_05_Legs",
		"o CNC_Solidarity_Tetons",
	} {
		if !strings.Contains(objStr, token) {
			t.Errorf("CNC stack OBJ missing expected token %q", token)
		}
	}

	// Verify OBJ syntax and 1-based face indices across all objects
	vCount, fCount := 0, 0
	for lineNum, line := range strings.Split(objStr, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "v ") {
			vCount++
		} else if strings.HasPrefix(line, "f ") {
			fCount++
			parts := strings.Fields(line)
			if len(parts) != 4 {
				t.Fatalf("OBJ line %d: invalid face %q", lineNum+1, line)
			}
			for i := 1; i <= 3; i++ {
				idx, err := strconv.Atoi(parts[i])
				if err != nil || idx < 1 || idx > vCount {
					t.Fatalf("OBJ line %d: out-of-bounds vertex index %q (vCount=%d)", lineNum+1, parts[i], vCount)
				}
			}
		}
	}
	if fCount != len(stackRes.CombinedStackGeom.Faces) {
		t.Fatalf("expected %d OBJ faces, got %d", len(stackRes.CombinedStackGeom.Faces), fCount)
	}

	// 3. Test edge topologies: K=1 leg (single téton wedge), K=4 legs, IsLegsReachTop=true, Separation=0, and Legacy Mode!
	origReps := sa.RadialRepetitions
	for _, reps := range []int{1, 4} {
		sa.RadialRepetitions = reps
		stoolPlant.StackHeight = 3
		resK := ComputeStoolCNCStack(nil, stager, stoolPlant)
		if resK == nil || !resK.HasActiveTetons {
			t.Fatalf("expected active tétons for RadialRepetitions=%d", reps)
		}
		assertWatertightPositiveVolume(t, "Grasshopper CNC Stack K="+strconv.Itoa(reps), resK.CombinedStackGeom)
	}
	sa.RadialRepetitions = origReps

	sa.IsLegsReachTop = true
	resReachTop := ComputeStoolCNCStack(nil, stager, stoolPlant)
	if resReachTop == nil || !resReachTop.HasActiveTetons {
		t.Fatalf("expected active tétons when IsLegsReachTop=true")
	}
	assertWatertightPositiveVolume(t, "Grasshopper CNC Stack (IsLegsReachTop=true)", resReachTop.CombinedStackGeom)
	sa.IsLegsReachTop = false

	sa.CarvingSeparationRatio = 0.0
	resZeroSep := ComputeStoolCNCStack(nil, stager, stoolPlant)
	if resZeroSep == nil || resZeroSep.HasActiveTetons {
		t.Fatalf("expected 0 tétons when CarvingSeparationRatio=0.0")
	}
	assertWatertightPositiveVolume(t, "Grasshopper CNC Stack (Separation=0.0)", resZeroSep.CombinedStackGeom)
	sa.CarvingSeparationRatio = 0.20

	sa.IsGrasshopperMode = false
	resLegacy := ComputeStoolCNCStack(nil, stager, stoolPlant)
	if resLegacy == nil || !resLegacy.HasActiveTetons {
		t.Fatalf("expected active tétons in Legacy mode")
	}
	assertWatertightPositiveVolume(t, "Legacy Mode CNC Stack (3x + tétons)", resLegacy.CombinedStackGeom)
}

func TestStoolCNCSliders3DViewTreeInsightsAndRoundtrip(t *testing.T) {
	var emptyFS embed.FS
	mux := http.NewServeMux()
	stage := models.NewStage("stool-cnc-ui-test")
	prb := probe.NewProbe(mux, emptyFS, emptyFS, true, stage)

	lib := (&models.Library{
		Name:          "Herbarium",
		IsRootLibrary: true,
		IsExpanded:    true,
	}).Stage(stage)

	plant := (&models.PlantAbstract{
		Name:               "TrunkStool",
		PlantType:          models.Stool,
		RhombusSideLength:  90.0,
		RhombusInsideAngle: 119.0,
		N:                  2,
		M:                  3,
		StackHeight:        4,
		CurrentView:        models.VIEW_STOOL_3D,
		IsSelected:         true,
		IsExpanded:         true,
	}).Stage(stage)
	lib.Plants = append(lib.Plants, plant)

	sa := (&abstract_stool.StoolAbstract{
		Name:                    "TrunkStool-StoolAbstract",
		RadialRepetitions:       3,
		RelativeTubeDiameter:    0.042,
		RelativeHeight3DTorus:   4.44,
		StoolTorusVerticalScale: 3.90,
		RelativeHeight:          5.0,
		RelativeSeatThickness:   0.832,
		ProjectionAngle:         8.5,
		IsGrasshopperMode:       true,
		InnerLegOffset:          0.4,
		LegFilletRadius:         1.5,
		SeatTopFilletRadius:     0.5,
	}).Stage(stage.StoolStage)
	plant.StoolAbstract = sa

	updater := NewStool3DStageUpdater()
	stager := models.NewStager(mux, stage, prb, "", nil, updater, nil, nil)
	stager.SetCurrentPlant(plant)
	stager.UxSliderStool()
	stager.UpdateStool3DStage()

	// 1. Verify "CNC Trunk Carving" slider accordion and default controls
	fgs := stager.GetSliderStoolStage().GetInstancesSorted[*form.FormGroup]()
	if len(fgs) != 1 {
		t.Fatalf("expected 1 FormGroup in sliderStoolStage, got %d", len(fgs))
	}
	var hasCNCAccordion bool
	var sepSlider, tetonDiamSlider *form.FormFieldFloat64
	var tetonsCB *form.CheckBox
	for _, div := range fgs[0].FormDivs {
		if div.IsAStartAccordionGroup && div.AccordionGroupName == "CNC Trunk Carving" {
			hasCNCAccordion = true
		}
		for _, cb := range div.CheckBoxs {
			if cb.Name == "Carving Tétons" {
				tetonsCB = cb
			}
		}
		for _, ff := range div.FormFields {
			if ff.FormFieldFloat64 == nil {
				continue
			}
			switch ff.Name {
			case "Carving Separation":
				sepSlider = ff.FormFieldFloat64
			case "Téton Rel Diameter":
				tetonDiamSlider = ff.FormFieldFloat64
			}
		}
	}
	if !hasCNCAccordion || sepSlider == nil || tetonsCB == nil || !tetonsCB.Value || tetonDiamSlider == nil {
		t.Fatalf("missing CNC Trunk Carving controls: acc=%v sep=%v cb=%v diam=%v",
			hasCNCAccordion, sepSlider != nil, tetonsCB != nil, tetonDiamSlider != nil)
	}

	// Verify sliding Carving Separation to 0.0 does NOT snap back to 0.20 in enforceDefaultValues!
	frontSep := *sepSlider
	frontSep.Value = 0.0
	stager.GetSliderStoolStage().OnAfterUpdateFromFront(sepSlider, &frontSep)
	if sa.CarvingSeparationRatio != 0.0 {
		t.Fatalf("expected CarvingSeparationRatio=0.0 to stick without snapping back, got %.4f", sa.CarvingSeparationRatio)
	}

	// Slide Carving Separation to 0.25 and verify 3D stage renders 3 upper stools + tétons mesh
	frontSep.Value = 0.25
	stager.GetSliderStoolStage().OnAfterUpdateFromFront(sepSlider, &frontSep)

	stool3D := stager.GetStool3dStage()
	upperMeshCount := 0
	hasTetonsMesh := false
	for m := range *stool3D.GetInstancesSet[*threejs.Mesh]() {
		if strings.HasPrefix(m.Name, "Stool Rotated Seat and Legs Mesh ") {
			upperMeshCount++
		}
		if m.Name == "Stool CNC Carving Tetons Mesh" {
			hasTetonsMesh = true
		}
	}
	if upperMeshCount != 3 {
		t.Fatalf("expected 3 upper rotated stool meshes for StackHeight=4, got %d", upperMeshCount)
	}
	if !hasTetonsMesh {
		t.Fatalf("expected 'Stool CNC Carving Tetons Mesh' in Stool 3D stage")
	}

	// Unhide CNC Raw Trunk Envelope on Stool3DDiagram and verify trunk wireframe meshes appear
	if len(plant.Stool3DDiagrams) == 0 {
		t.Fatalf("expected Stool3DDiagram created by semantic enforcement")
	}
	diag := plant.Stool3DDiagrams[0]
	if !diag.IsHiddenCarvingTrunk3DShape {
		t.Fatalf("expected IsHiddenCarvingTrunk3DShape=true by default on new Stool3DDiagram")
	}
	diag.IsChecked = true
	diag.IsExpanded = true
	diag.IsHiddenCarvingTrunk3DShape = false
	stage.Commit()
	stager.UpdateStool3DStage()

	hasTrunkMesh := false
	for m := range *stool3D.GetInstancesSet[*threejs.Mesh]() {
		if strings.HasPrefix(m.Name, "Stool CNC Trunk ") {
			hasTrunkMesh = true
			break
		}
	}
	if !hasTrunkMesh {
		t.Fatalf("expected Stool CNC Trunk envelope meshes when IsHiddenCarvingTrunk3DShape=false")
	}

	// Verify tree nodes: CNC Insights + CNC workshop STL/OBJ menu buttons + 3D diagram toggles
	var foundInsightsNode, foundStackSTLBtn, foundStackOBJBtn, foundTetonsDiagNode, foundTrunkDiagNode bool
	for n := range *stager.GetTreeStage().GetInstancesSet[*tree.Node]() {
		if strings.HasPrefix(n.Name, "CNC Insights (") && len(n.Children) >= 4 {
			foundInsightsNode = true
		}
		if n.Name == "CNC Carving Tétons" {
			foundTetonsDiagNode = true
		}
		if n.Name == "CNC Raw Trunk Envelope" {
			foundTrunkDiagNode = true
		}
		if n.Menu != nil {
			for _, b := range n.Menu.Buttons {
				if b.Name == "export CNC Workshop Stack STL" {
					foundStackSTLBtn = true
				}
				if b.Name == "export CNC Workshop Stack OBJ" {
					foundStackOBJBtn = true
				}
			}
		}
	}
	if !foundInsightsNode || !foundStackSTLBtn || !foundStackOBJBtn || !foundTetonsDiagNode || !foundTrunkDiagNode {
		t.Fatalf("missing tree elements: insights=%v stlBtn=%v objBtn=%v tetonsNode=%v trunkNode=%v",
			foundInsightsNode, foundStackSTLBtn, foundStackOBJBtn, foundTetonsDiagNode, foundTrunkDiagNode)
	}

	// Verify AST Marshall/Parse roundtrip of new StoolAbstract and Stool3DDiagram CNC fields
	sa.CarvingSeparationRatio = 0.22
	sa.TetonDiameterRatio = 0.30
	tmpPath := filepath.Join(t.TempDir(), "stool_cnc_stage.go")
	stage.MarshallFile(tmpPath, "main")

	stage2 := models.NewStage("stool-cnc-roundtrip")
	if err := stage2.ParseAstFile(tmpPath, true); err != nil {
		t.Fatalf("failed to parse marshalled stage: %v", err)
	}
	for sa2 := range stage2.StoolStage.StoolAbstracts {
		if math.Abs(sa2.CarvingSeparationRatio-0.22) > 1e-6 || !sa2.HasCarvingTetons || math.Abs(sa2.TetonDiameterRatio-0.30) > 1e-6 {
			t.Fatalf("roundtrip lost StoolAbstract CNC fields: %+v", sa2)
		}
	}
}
