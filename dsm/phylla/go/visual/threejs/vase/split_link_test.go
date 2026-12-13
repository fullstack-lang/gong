package vase

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func loadTelescopicStoolForTest(t *testing.T) (*models.Stager, *models.PlantAbstract) {
	t.Helper()
	stagePath := filepath.Join("..", "..", "..", "cmd", "phylla", "data", "stage.go")
	stage := models.NewStage("test_telescopic_split_links")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("failed to parse stage.go: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()
	var stoolPlant *models.PlantAbstract
	for plant := range stage.PlantAbstracts {
		if plant.PlantType == models.TelescopicStool && plant.TubeVaseAbstract != nil {
			plant.IsSelected = true
			stoolPlant = plant
		} else {
			plant.IsSelected = false
		}
	}
	if stoolPlant == nil {
		t.Fatalf("Telescopic stool specimen not found")
	}
	stager := models.NewStagerForTest(stage)
	stager.SetCurrentPlant(stoolPlant)
	stager.EnforceSemanticForTest()
	return stager, stoolPlant
}

// TestTelescopicStoolRadialHolesAndSplitLinks checks the Option A design:
//   - every ring-to-ring connection is a pair of radial holes (J0 on the lower ring, J1 on the upper ring)
//   - holed rings and split links are watertight 2-manifolds (separate meshes)
//   - the snap-fit latch male barb never touches the female recess in the as-modeled state.
func TestTelescopicStoolRadialHolesAndSplitLinks(t *testing.T) {
	_, plant := loadTelescopicStoolForTest(t)
	plant.TubeVaseAbstract.IsDyneemaCord = false
	kin := models.ComputeTelescopicStoolStrutKinematics(plant)
	if kin == nil || !kin.Valid {
		t.Fatalf("expected valid kinematics")
	}
	reps := kin.RadialReps

	// Count holes per ring kind through the bore facets: each hole bore = 4 loop strips x 32 x 2 triangles.
	const boreTrisPerHole = 4 * 32 * 2
	countHoles := func(hasJ0, hasJ1 bool) (holes int, stl string) {
		var sb strings.Builder
		sb.WriteString("solid ring\n")
		nBore := 0
		ok := models.EmitTelescopicStoolRingFacets(plant, 0, 0, false, false, hasJ0, hasJ1, 1.5,
			func(kind models.TelescopicRingFacetKind, v1, v2, v3 [3]float64) {
				if kind == models.TelescopicFacetSocket {
					nBore++
				}
				sb.WriteString("facet normal 0 0 0\nouter loop\n")
				for _, v := range [3][3]float64{v1, v2, v3} {
					sb.WriteString(fmt.Sprintf("vertex %.6f %.6f %.6f\n", v[0], v[1], v[2]))
				}
				sb.WriteString("endloop\nendfacet\n")
			})
		if !ok {
			t.Fatalf("ring emission failed")
		}
		sb.WriteString("endsolid ring\n")
		if nBore%boreTrisPerHole != 0 {
			t.Fatalf("bore triangle count %d is not a multiple of %d", nBore, boreTrisPerHole)
		}
		return nBore / boreTrisPerHole, sb.String()
	}
	hMid, stlMid := countHoles(true, true)
	hBot, _ := countHoles(true, false)
	hTop, _ := countHoles(false, true)
	if hMid != 2*reps || hBot != reps || hTop != reps {
		t.Fatalf("expected holes mid=%d bottom=%d top=%d, got %d %d %d", 2*reps, reps, reps, hMid, hBot, hTop)
	}
	assertWatertightASCIISTL(t, "middle ring with holes", stlMid, true)
	total := hBot + hTop + (plant.StackHeight-2)*hMid
	if plant.StackHeight >= 2 && total != 2*(plant.StackHeight-1)*reps {
		t.Fatalf("expected %d holes over the stack, got %d", 2*(plant.StackHeight-1)*reps, total)
	}

	// Split link STL: watertight both laid flat and upright.
	vase := plant.TubeVaseAbstract
	for _, flat := range []bool{true, false} {
		vase.IsLinkExportLaidFlat = flat
		assertWatertightASCIISTL(t, fmt.Sprintf("split link (flat=%v)", flat), models.GenerateSplitLinkSTL(plant), true)
	}
	vase.IsLinkExportLaidFlat = true

	// Latch clearances and spine thinning.
	g := kin.ResolveSplitLinkGeometry()
	tol := vase.LinkSnapTolerance
	if g.RecessMouthR-g.NeckRadius < tol-1e-9 || g.RecessR-g.BarbRadius < tol-1e-9 {
		t.Fatalf("expected radial snap clearance >= %.2f: mouth-neck=%.3f recess-barb=%.3f",
			tol, g.RecessMouthR-g.NeckRadius, g.RecessR-g.BarbRadius)
	}
	if g.BarbRadius <= g.RecessMouthR {
		t.Fatalf("expected barb (%.3f) to overhang the recess mouth (%.3f) for snap retention", g.BarbRadius, g.RecessMouthR)
	}
	tipDepth := g.NeckLength + g.BarbLength - g.SplitGap
	if g.RecessD-tipDepth < tol-1e-9 {
		t.Fatalf("expected axial tip clearance >= %.2f, got %.3f", tol, g.RecessD-tipDepth)
	}
	if g.LatchRadius-g.RecessR < 0.6 {
		t.Fatalf("expected >= 0.6 mm female wall around the recess, got %.3f", g.LatchRadius-g.RecessR)
	}
	if !(g.SpineRadius < g.WireRadius) {
		t.Fatalf("expected thinner compliant spine (%.3f < %.3f)", g.SpineRadius, g.WireRadius)
	}
	if math.Abs(2*g.WireRadius-vase.LinkCrossSectionDiameter) > 1e-9 {
		t.Fatalf("expected wire diameter %.2f, got %.2f", vase.LinkCrossSectionDiameter, 2*g.WireRadius)
	}
	t.Logf("link L=%.1f outer=%.1f inner=%.1f corner=%.1f wire=%.2f hole throat=%.2f edge(out/in)=%.2f/%.2f flare=%.1f°",
		g.Length, g.OuterOffset, g.InnerOffset, g.CornerRadius, 2*g.WireRadius,
		2*kin.HoleThroatRadius, kin.HoleOuterEdgeRadius, kin.HoleInnerEdgeRadius, kin.HoleFlareRad*180/math.Pi)
}

func TestTelescopicStoolDyneemaCordOption(t *testing.T) {
	stager, plant := loadTelescopicStoolForTest(t)
	vase := plant.TubeVaseAbstract
	vase.IsDyneemaCord = true
	vase.CordDiameter = models.DefaultTelescopicStoolCordDiameter
	vase.CordHoleClearance = models.DefaultTelescopicStoolCordHoleClearance
	vase.CordHoleChamfer = models.DefaultTelescopicStoolCordHoleChamfer
	vase.CordPeakDimpleDepth = models.DefaultTelescopicStoolCordPeakDimpleDepth
	stager.EnforceSemanticForTest()

	kin := models.ComputeTelescopicStoolStrutKinematics(plant)
	if kin == nil || !kin.Valid || !kin.IsDyneemaCord {
		t.Fatalf("expected valid Dyneema cord kinematics, got %+v", kin)
	}
	if math.Abs(2*kin.LinkWireRadius-2.0) > 1e-9 {
		t.Fatalf("expected default CordDiameter=2.0 mm, got %.3f", 2*kin.LinkWireRadius)
	}
	if math.Abs(2*kin.HoleThroatRadius-3.2) > 1e-9 {
		t.Fatalf("expected default holeDiameter=3.2 mm (2.0 + 1.2), got %.3f", 2*kin.HoleThroatRadius)
	}
	if math.Abs(kin.HoleChamfer-1.0) > 1e-9 || kin.HoleFlareRad != 0 {
		t.Fatalf("expected straight perpendicular bore (flare=0) with 1.0 mm fillet, got flare=%.3f chamfer=%.3f",
			kin.HoleFlareRad, kin.HoleChamfer)
	}
	if math.Abs(kin.CordPeakDimpleDepth-1.2) > 1e-9 {
		t.Fatalf("expected default CordPeakDimpleDepth=1.2 mm, got %.3f", kin.CordPeakDimpleDepth)
	}

	// 1. All 3 ring STLs (with 3.2 mm filleted holes + 1.2 mm peak locking dimples) must be strict 2-manifold watertight.
	topSTL := models.GenerateTopRingSTL(plant)
	oneSTL := models.GenerateOneRingSTL(plant)
	botSTL := models.GenerateBottomRingSTL(plant)
	assertWatertightASCIISTL(t, "Dyneema TopRingSTL", topSTL, true)
	assertWatertightASCIISTL(t, "Dyneema OneRingSTL", oneSTL, true)
	assertWatertightASCIISTL(t, "Dyneema BottomRingSTL", botSTL, true)

	// Cord visualization must be excluded from STL export.
	if cordSTL := models.GenerateSplitLinkSTL(plant); strings.Contains(cordSTL, "facet normal") {
		t.Fatalf("expected no cord triangles in STL export when IsDyneemaCord=true")
	}

	// 2. Verify wave-peak locking dimple lowers the ring top surface at DeployedContactPeakX by CordPeakDimpleDepth.
	_, yTopExact, _, okPeak := models.EvalRingBottomTopCenterY(plant, kin.DeployedContactPeakX)
	if !okPeak {
		t.Fatalf("failed evaluating ring top at DeployedContactPeakX=%.2f", kin.DeployedContactPeakX)
	}
	peakTheta := kin.DeployedContactPeakX / kin.GlobalR
	bestDth := math.MaxFloat64
	yWithDimple := 0.0
	models.EmitTelescopicStoolRingFacets(plant, 0, 0, false, false, true, true, 1.0,
		func(kind models.TelescopicRingFacetKind, v1, v2, v3 [3]float64) {
			if kind != models.TelescopicFacetTop {
				return
			}
			for _, v := range [3][3]float64{v1, v2, v3} {
				th := math.Atan2(v[2], v[0])
				dth := math.Mod(th-peakTheta, 2.0*math.Pi)
				if dth < -math.Pi {
					dth += 2.0 * math.Pi
				} else if dth > math.Pi {
					dth -= 2.0 * math.Pi
				}
				if ad := math.Abs(dth); ad < bestDth {
					bestDth = ad
					yWithDimple = v[1]
				}
			}
		})
	if math.Abs((yTopExact-yWithDimple)-1.2) > 0.05 {
		t.Fatalf("expected 1.2 mm wave-peak dimple at DeployedContactPeakX (%.2f): exact=%.3f withDimple=%.3f (delta=%.3f, dth=%.5f)",
			kin.DeployedContactPeakX, yTopExact, yWithDimple, yTopExact-yWithDimple, bestDth)
	}

	// 3. Verify 3D viewport renders taut cylinder-hugging Dyneema cord + exterior reef knot (-KnotL, -KnotR)
	//    with zero floating outside OuterR + rCord on the main strand, and respects the hide toggle.
	var diag3D *models.TubeVase3DDiagram
	for i, d := range plant.TubeVase3DDiagrams {
		d.IsChecked = i == 0
		d.IsHiddenStackOfPartiallyRotatedTorusShape = false
		d.IsHiddenTorusStackShape = true
		d.IsHiddenStruts3DShape = false
		if i == 0 {
			diag3D = d
		}
	}
	threejsStage := threejs.NewStage("threejs_dyneema_cords")
	stager.SetThreejsStage(threejsStage)
	updater := NewThreeJSStageUpdater()
	stager.SetThreeJSUpdater(updater)
	updater.UpdateThreeJSStage(stager)

	var cordMeshCount, knotLCount, knotRCount int
	maxMainStrandR := 0.0
	maxKnotR := 0.0
	for m := range *threejsStage.GetInstancesSet[*threejs.Mesh]() {
		if !strings.Contains(m.Name, "DyneemaCord-h") || !strings.HasSuffix(m.Name, " Mesh") {
			continue
		}
		if m.TubeGeometry == nil || math.Abs(m.TubeGeometry.Radius-1.0) > 1e-6 {
			t.Fatalf("expected 2.0 mm diameter (R=1.0) tube on %q, got %+v", m.Name, m.TubeGeometry)
		}
		switch {
		case strings.HasSuffix(m.Name, "-KnotL Mesh"):
			knotLCount++
			for _, pt := range m.TubeGeometry.Path.Points {
				if r := math.Hypot(pt.X, pt.Z); r > maxKnotR {
					maxKnotR = r
				}
			}
		case strings.HasSuffix(m.Name, "-KnotR Mesh"):
			knotRCount++
			for _, pt := range m.TubeGeometry.Path.Points {
				if r := math.Hypot(pt.X, pt.Z); r > maxKnotR {
					maxKnotR = r
				}
			}
		default:
			cordMeshCount++
			for _, pt := range m.TubeGeometry.Path.Points {
				if r := math.Hypot(pt.X, pt.Z); r > maxMainStrandR {
					maxMainStrandR = r
				}
			}
		}
	}
	wantCords := (plant.StackHeight - 1) * vase.RadialRepetitions
	if cordMeshCount != wantCords || knotLCount != wantCords || knotRCount != wantCords {
		t.Fatalf("expected %d main cords, %d KnotL, %d KnotR; got %d, %d, %d",
			wantCords, wantCords, wantCords, cordMeshCount, knotLCount, knotRCount)
	}
	// Taut outer strand must hug the outer ring cylinder (OuterR + rCord), never floating away!
	if maxMainStrandR > kin.OuterR+kin.LinkWireRadius+0.05 {
		t.Fatalf("Dyneema main strand floats outside ring wall: maxR=%.2f > OuterR+rCord=%.2f",
			maxMainStrandR, kin.OuterR+kin.LinkWireRadius)
	}
	if maxKnotR > kin.OuterR+3.5*kin.LinkWireRadius {
		t.Fatalf("exterior reef knot protrudes too far: maxKnotR=%.2f vs OuterR=%.2f", maxKnotR, kin.OuterR)
	}

	// Verify 3-hole upper anchor cluster count (each Dyneema filleted hole = 7 bore strips x 32 x 2 tris = 448 tris).
	const dyneemaBoreTrisPerHole = 7 * 32 * 2
	countDyneemaHoles := func(hasJ0, hasJ1 bool) int {
		nBore := 0
		models.EmitTelescopicStoolRingFacets(plant, 0, 0, false, false, hasJ0, hasJ1, 1.5,
			func(kind models.TelescopicRingFacetKind, _, _, _ [3]float64) {
				if kind == models.TelescopicFacetSocket {
					nBore++
				}
			})
		if nBore%dyneemaBoreTrisPerHole != 0 {
			t.Fatalf("Dyneema bore tris %d not a multiple of %d", nBore, dyneemaBoreTrisPerHole)
		}
		return nBore / dyneemaBoreTrisPerHole
	}
	reps := kin.RadialReps
	if hBot := countDyneemaHoles(true, false); hBot != reps {
		t.Fatalf("expected %d lower holes on bottom ring, got %d", reps, hBot)
	}
	if hTop := countDyneemaHoles(false, true); hTop != 3*reps {
		t.Fatalf("expected %d upper cluster holes (3 per rep) on top ring, got %d", 3*reps, hTop)
	}
	if hMid := countDyneemaHoles(true, true); hMid != 4*reps {
		t.Fatalf("expected %d holes (1 lower + 3 upper per rep) on middle ring, got %d", 4*reps, hMid)
	}

	diag3D.IsHiddenStruts3DShape = true
	updater.UpdateThreeJSStage(stager)
	for m := range *threejsStage.GetInstancesSet[*threejs.Mesh]() {
		if strings.Contains(m.Name, "DyneemaCord-h") {
			t.Fatalf("expected Dyneema cord %q hidden when IsHiddenStruts3DShape=true", m.Name)
		}
	}

	t.Logf("Dyneema Ø2.0mm: hole=%.2fmm fillet=%.2fmm peakY=%.2f->%.2fmm maxStrandR=%.2f (OuterR+r=%.2f) maxKnotR=%.2f cords=%d",
		2*kin.HoleThroatRadius, kin.HoleChamfer, yTopExact, yWithDimple, maxMainStrandR, kin.OuterR+kin.LinkWireRadius, maxKnotR, cordMeshCount)
}
