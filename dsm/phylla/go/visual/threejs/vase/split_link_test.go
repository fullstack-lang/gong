package vase

import (
	"fmt"
	"math"
	"path/filepath"
	"sort"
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
	if math.Abs(kin.CordPeakDimpleDepth) > 1e-9 {
		t.Fatalf("expected default CordPeakDimpleDepth=0.0 mm for seamless flush ring contact, got %.3f", kin.CordPeakDimpleDepth)
	}

	// 1. All 3 ring STLs (with 3.2 mm filleted holes and flush top/bottom contact) must be strict 2-manifold watertight.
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

	// 2. Verify opt-in wave-peak locking dimple (CordPeakDimpleDepth > 0) lowers the ring top surface
	//    at DeployedContactPeakX by CordPeakDimpleDepth while remaining watertight.
	vase.CordPeakDimpleDepth = 1.2
	kinDimple := models.ComputeTelescopicStoolStrutKinematics(plant)
	_, yTopExact, _, okPeak := models.EvalRingBottomTopCenterY(plant, kinDimple.DeployedContactPeakX)
	if !okPeak {
		t.Fatalf("failed evaluating ring top at DeployedContactPeakX=%.2f", kinDimple.DeployedContactPeakX)
	}
	peakTheta := kinDimple.DeployedContactPeakX / kinDimple.GlobalR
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
			kinDimple.DeployedContactPeakX, yTopExact, yWithDimple, yTopExact-yWithDimple, bestDth)
	}
	assertWatertightASCIISTL(t, "Dyneema OneRingSTL (1.2mm dimple)", models.GenerateOneRingSTL(plant), true)
	vase.CordPeakDimpleDepth = models.DefaultTelescopicStoolCordPeakDimpleDepth

	// 3. Verify 3D viewport renders taut cylinder-hugging Dyneema cord + simple knot on the inside face at J1
	//    (-KnotL, -KnotR) with zero floating outside OuterR + rCord and respects the hide toggle.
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
	maxInsideKnotBodyR := 0.0
	minInsideKnotBodyR := math.MaxFloat64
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
			// Points 0..1 exit the J1 bore onto the inside face; points >= 2 form the inside simple knot body.
			for idx, pt := range m.TubeGeometry.Path.Points {
				r := math.Hypot(pt.X, pt.Z)
				if r > kin.OuterR {
					t.Fatalf("inside knot strand %q protrudes onto outside face at idx=%d: r=%.2f > OuterR=%.2f",
						m.Name, idx, r, kin.OuterR)
				}
				if idx >= 2 {
					if r > maxInsideKnotBodyR {
						maxInsideKnotBodyR = r
					}
					if r < minInsideKnotBodyR {
						minInsideKnotBodyR = r
					}
				}
			}
		case strings.HasSuffix(m.Name, "-KnotR Mesh"):
			knotRCount++
			for idx, pt := range m.TubeGeometry.Path.Points {
				r := math.Hypot(pt.X, pt.Z)
				if idx >= 1 {
					if r > maxInsideKnotBodyR {
						maxInsideKnotBodyR = r
					}
					if r < minInsideKnotBodyR {
						minInsideKnotBodyR = r
					}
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
	// Simple knot body must sit strictly on the inside face (r <= GlobalR - rCord) and stay compact!
	if maxInsideKnotBodyR > kin.GlobalR-kin.LinkWireRadius+0.05 {
		t.Fatalf("simple knot body penetrates inner ring wall: maxInsideKnotBodyR=%.2f > GlobalR-rCord=%.2f",
			maxInsideKnotBodyR, kin.GlobalR-kin.LinkWireRadius)
	}
	if minInsideKnotBodyR < kin.GlobalR-3.5*kin.LinkWireRadius {
		t.Fatalf("inside simple knot protrudes too far inward: minInsideKnotBodyR=%.2f vs GlobalR=%.2f",
			minInsideKnotBodyR, kin.GlobalR)
	}

	// Verify knot is located right at the single upper hole J1 place on the inside face.
	stepDX, stepDY, _ := models.ComputePartiallyGrowthCurveDYForRatio(plant, vase.RotationRatio)
	asm0, okAsm0 := models.ComputeDyneemaCord3DAssembly(kin, plant, 0, 0, stepDX, stepDY, 0)
	if !okAsm0 {
		t.Fatalf("expected valid Dyneema cord assembly")
	}
	th1 := (kin.BottomLocalX + kin.UDiff + stepDX) / kin.GlobalR
	y1 := kin.TopLocalY + stepDY
	j1InsideMouth := [3]float64{kin.GlobalR * math.Cos(th1), y1, kin.GlobalR * math.Sin(th1)}
	var cx, cy, cz float64
	var nPts int
	for _, pt := range asm0.KnotLeft[2:] {
		cx += pt[0]
		cy += pt[1]
		cz += pt[2]
		nPts++
	}
	for _, pt := range asm0.KnotRight[1:] {
		cx += pt[0]
		cy += pt[1]
		cz += pt[2]
		nPts++
	}
	cx /= float64(nPts)
	cy /= float64(nPts)
	cz /= float64(nPts)
	distToJ1Inside := math.Sqrt((cx-j1InsideMouth[0])*(cx-j1InsideMouth[0]) + (cy-j1InsideMouth[1])*(cy-j1InsideMouth[1]) + (cz-j1InsideMouth[2])*(cz-j1InsideMouth[2]))
	if distToJ1Inside > 3.5*kin.LinkWireRadius {
		t.Fatalf("expected inside simple knot centered at J1 inside hole mouth (dist <= %.2f mm), got %.2f mm",
			3.5*kin.LinkWireRadius, distToJ1Inside)
	}

	// Verify single upper hole count (1 bottom J0 + 1 top J1 per radial repetition; each Dyneema filleted hole = 7 bore strips x 32 x 2 tris = 448 tris).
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
	if hTop := countDyneemaHoles(false, true); hTop != reps {
		t.Fatalf("expected %d single upper holes (1 per rep) on top ring, got %d", reps, hTop)
	}
	if hMid := countDyneemaHoles(true, true); hMid != 2*reps {
		t.Fatalf("expected %d holes (1 lower + 1 upper per rep) on middle ring, got %d", 2*reps, hMid)
	}

	diag3D.IsHiddenStruts3DShape = true
	updater.UpdateThreeJSStage(stager)
	for m := range *threejsStage.GetInstancesSet[*threejs.Mesh]() {
		if strings.Contains(m.Name, "DyneemaCord-h") {
			t.Fatalf("expected Dyneema cord %q hidden when IsHiddenStruts3DShape=true", m.Name)
		}
	}

	t.Logf("Dyneema Ø2.0mm: hole=%.2fmm fillet=%.2fmm peakY=%.2f->%.2fmm maxStrandR=%.2f (OuterR+r=%.2f) insideKnotR=[%.2f..%.2f] (GlobalR=%.2f) distToJ1=%.2fmm cords=%d",
		2*kin.HoleThroatRadius, kin.HoleChamfer, yTopExact, yWithDimple, maxMainStrandR, kin.OuterR+kin.LinkWireRadius, minInsideKnotBodyR, maxInsideKnotBodyR, kin.GlobalR, distToJ1Inside, cordMeshCount)
}

func TestTelescopicStoolBottomAndTopRingHoleCordAlignment(t *testing.T) {
	_, plant := loadTelescopicStoolForTest(t)
	vase := plant.TubeVaseAbstract
	vase.IsDyneemaCord = true
	if vase.CordDiameter < 3.0 {
		vase.CordDiameter = 3.0
	}

	for _, fillVoid := range []bool{true, false} {
		vase.IsTopBottomRingsVoidFilled = fillVoid
		kin := models.ComputeTelescopicStoolStrutKinematics(plant)
		if kin == nil || !kin.Valid {
			t.Fatalf("expected valid kinematics (fillVoid=%v)", fillVoid)
		}

		// Check that emitted bore facet centroids on bottom ring (J0) and top ring (J1)
		// sit at the exact same vertical height as kin.BottomLocalY and kin.TopLocalY.
		measureBoreMeanY := func(hasBottomHoriz, hasTopHoriz, hasJ0, hasJ1 bool) float64 {
			var sumY float64
			var count int
			ok := models.EmitTelescopicStoolRingFacets(
				plant, 0, 0,
				hasBottomHoriz, hasTopHoriz,
				hasJ0, hasJ1,
				1.5,
				func(kind models.TelescopicRingFacetKind, v1, v2, v3 [3]float64) {
					if kind != models.TelescopicFacetSocket {
						return
					}
					sumY += v1[1] + v2[1] + v3[1]
					count += 3
				},
			)
			if !ok || count == 0 {
				t.Fatalf("expected socket bore facets (botH=%v topH=%v j0=%v j1=%v fillVoid=%v)",
					hasBottomHoriz, hasTopHoriz, hasJ0, hasJ1, fillVoid)
			}
			return sumY / float64(count)
		}

		botHoleY := measureBoreMeanY(true, false, true, false)
		midJ0HoleY := measureBoreMeanY(false, false, true, false)
		topHoleY := measureBoreMeanY(false, true, false, true)
		midJ1HoleY := measureBoreMeanY(false, false, false, true)

		if math.Abs(botHoleY-kin.BottomLocalY) > 0.05 || math.Abs(botHoleY-midJ0HoleY) > 0.05 {
			t.Fatalf("bottom ring J0 hole misaligned vertically (fillVoid=%v): botHoleY=%.3f midJ0HoleY=%.3f expected=%.3f",
				fillVoid, botHoleY, midJ0HoleY, kin.BottomLocalY)
		}
		if math.Abs(topHoleY-kin.TopLocalY) > 0.05 || math.Abs(topHoleY-midJ1HoleY) > 0.05 {
			t.Fatalf("top ring J1 hole misaligned vertically (fillVoid=%v): topHoleY=%.3f midJ1HoleY=%.3f expected=%.3f",
				fillVoid, topHoleY, midJ1HoleY, kin.TopLocalY)
		}

		assertWatertightASCIISTL(t, fmt.Sprintf("BottomRingSTL(fillVoid=%v)", fillVoid), models.GenerateBottomRingSTL(plant), true)
		assertWatertightASCIISTL(t, fmt.Sprintf("OneRingSTL(fillVoid=%v)", fillVoid), models.GenerateOneRingSTL(plant), true)
		assertWatertightASCIISTL(t, fmt.Sprintf("TopRingSTL(fillVoid=%v)", fillVoid), models.GenerateTopRingSTL(plant), true)
	}
}

// TestTelescopicStool3DAdjacentRingsNoGap verifies that consecutive 3D rings emitted at the
// Three.js viewport angular resolution (1.5°) mate flush without gaps across the entire 360°
// circumference when collapsed (RotationRatio = 0.0) and across the entire mating arc when deployed
// (RotationRatio = 1.0), matching the 2D ribbon contact.
func TestTelescopicStool3DAdjacentRingsNoGap(t *testing.T) {
	_, plant := loadTelescopicStoolForTest(t)
	kin := models.ComputeTelescopicStoolStrutKinematics(plant)
	if kin == nil || !kin.Valid {
		t.Fatalf("expected valid kinematics")
	}

	type arcSeg struct {
		th0, y0, th1, y1 float64
	}
	extractCapPolyline := func(h, stackH int, dx, dy, radius float64, wantKind models.TelescopicRingFacetKind) []arcSeg {
		thetaOffset := dx / kin.GlobalR
		hasBotH := h == 0
		hasTopH := h == stackH-1
		hasJ0 := h < stackH-1
		hasJ1 := h > 0

		var segs []arcSeg
		ok := models.EmitTelescopicStoolRingFacets(plant, thetaOffset, dy, hasBotH, hasTopH, hasJ0, hasJ1, 1.5,
			func(kind models.TelescopicRingFacetKind, v1, v2, v3 [3]float64) {
				if kind != wantKind {
					return
				}
				var wallPts [][3]float64
				for _, v := range [3][3]float64{v1, v2, v3} {
					if math.Abs(math.Hypot(v[0], v[2])-radius) < 1e-2 {
						wallPts = append(wallPts, v)
					}
				}
				if len(wallPts) == 2 {
					t0 := math.Atan2(wallPts[0][2], wallPts[0][0])
					t1 := math.Atan2(wallPts[1][2], wallPts[1][0])
					if t0 < 0 {
						t0 += 2 * math.Pi
					}
					if t1 < 0 {
						t1 += 2 * math.Pi
					}
					if math.Abs(t1-t0) > math.Pi {
						if t0 < t1 {
							t0 += 2 * math.Pi
						} else {
							t1 += 2 * math.Pi
						}
					}
					if t0 > t1 {
						t0, t1 = t1, t0
						wallPts[0], wallPts[1] = wallPts[1], wallPts[0]
					}
					segs = append(segs, arcSeg{t0, wallPts[0][1], t1, wallPts[1][1]})
				}
			})
		if !ok || len(segs) == 0 {
			t.Fatalf("failed extracting %v polyline for ring %d", wantKind, h)
		}
		sort.Slice(segs, func(i, j int) bool { return segs[i].th0 < segs[j].th0 })
		return segs
	}

	evalPolyline := func(segs []arcSeg, th float64) (float64, bool) {
		for _, shift := range [2]float64{0, 2 * math.Pi} {
			tq := th + shift
			for _, s := range segs {
				if tq >= s.th0-1e-9 && tq <= s.th1+1e-9 && s.th1 > s.th0+1e-12 {
					u := (tq - s.th0) / (s.th1 - s.th0)
					return s.y0 + u*(s.y1-s.y0), true
				}
			}
		}
		return 0, false
	}

	stackH := max(plant.StackHeight, 3)
	stepDX0, stepDY0, _ := models.ComputePartiallyGrowthCurveDYForRatio(plant, 0.0)
	for _, rCheck := range []float64{kin.OuterR, kin.GlobalR} {
		for h := 0; h < 2; h++ {
			topSegs := extractCapPolyline(h, stackH, float64(h)*stepDX0, float64(h)*stepDY0, rCheck, models.TelescopicFacetTop)
			botSegs := extractCapPolyline(h+1, stackH, float64(h+1)*stepDX0, float64(h+1)*stepDY0, rCheck, models.TelescopicFacetBottom)
			maxAbsGap := 0.0
			worstDeg := 0.0
			for k := range 3600 {
				deg := float64(k) * 0.1
				th := deg * math.Pi / 180.0
				yt, ok1 := evalPolyline(topSegs, th)
				yb, ok2 := evalPolyline(botSegs, th)
				if !ok1 || !ok2 {
					t.Fatalf("missing cap polyline coverage at %.2f° (r=%.2f, h=%d)", deg, rCheck, h)
				}
				if g := math.Abs(yb - yt); g > maxAbsGap {
					maxAbsGap = g
					worstDeg = deg
				}
			}
			t.Logf("Collapsed 3D seam h=%d->%d (r=%.1f mm): max |yBotNext - yTop| = %.4f mm at %.2f°",
				h, h+1, rCheck, maxAbsGap, worstDeg)
			if maxAbsGap > 0.15 {
				t.Fatalf("expected seamless 3D ring contact (<= 0.15 mm) for h=%d->%d at r=%.1f, got %.4f mm at %.2f°",
					h, h+1, rCheck, maxAbsGap, worstDeg)
			}
		}
	}

	// Deployed state (RotationRatio = 1.0): anywhere 2D curves are in flush contact (2D gap < 1e-3 mm),
	// 3D ring surfaces must also mate flush without gaps.
	stepDX1, stepDY1, cdx1 := models.ComputePartiallyGrowthCurveDYForRatio(plant, 1.0)
	top0 := extractCapPolyline(0, stackH, 0, 0, kin.OuterR, models.TelescopicFacetTop)
	bot1 := extractCapPolyline(1, stackH, stepDX1, stepDY1, kin.OuterR, models.TelescopicFacetBottom)
	maxDeployedContactGap := 0.0
	contactSamples := 0
	for k := range 3600 {
		th := float64(k) * 0.1 * math.Pi / 180.0
		x := th * kin.GlobalR
		_, yt2D, _, ok0 := models.EvalRingBottomTopCenterY(plant, x)
		yb2D, _, _, ok1 := models.EvalRingBottomTopCenterY(plant, x-cdx1)
		if !ok0 || !ok1 || math.Abs((yb2D+stepDY1)-yt2D) > 1e-3 {
			continue
		}
		contactSamples++
		yt3D, okT := evalPolyline(top0, th)
		yb3D, okB := evalPolyline(bot1, th)
		if !okT || !okB {
			continue
		}
		if g := math.Abs(yb3D - yt3D); g > maxDeployedContactGap {
			maxDeployedContactGap = g
		}
	}
	if contactSamples == 0 {
		t.Fatalf("expected flush 2D contact samples at RotationRatio=1.0")
	}
	t.Logf("Deployed 3D seam (Rot=1.0, %d contact samples): max |yBot1 - yTop0| = %.4f mm",
		contactSamples, maxDeployedContactGap)
	if maxDeployedContactGap > 0.15 {
		t.Fatalf("expected seamless deployed 3D contact (<= 0.15 mm), got %.4f mm", maxDeployedContactGap)
	}
}
