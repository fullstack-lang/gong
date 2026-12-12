package vase

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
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
