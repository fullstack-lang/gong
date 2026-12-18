package mirror

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func loadTestMirrorPlant(t *testing.T) (*models.Stager, *models.PlantAbstract) {
	t.Helper()
	stagePath := filepath.Join("..", "..", "..", "cmd", "phylla", "data", "stage.go")
	stage := models.NewStage("test_mirror")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("ParseAstFile failed: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := models.NewStagerForTest(stage)
	stager.EnforceSemanticForTest()

	for p := range stage.PlantAbstracts {
		if p.PlantType == models.Mirror {
			return stager, p
		}
	}
	t.Fatalf("Mirror plant not found in stage.go")
	return nil, nil
}

func assertWatertightPositiveVolume(t *testing.T, label string, geom *threejs.BufferGeometry) float64 {
	t.Helper()
	if geom == nil || len(geom.Vertices) == 0 || len(geom.Faces) == 0 {
		t.Fatalf("%s: empty geometry", label)
	}
	nV := len(geom.Vertices)
	halfEdges := make(map[[2]int]int, len(geom.Faces)*3)
	vol6 := 0.0

	for fIdx, f := range geom.Faces {
		if f.V1 < 0 || f.V1 >= nV || f.V2 < 0 || f.V2 >= nV || f.V3 < 0 || f.V3 >= nV {
			t.Fatalf("%s: face %d has out-of-range vertex index (%d, %d, %d) / %d", label, fIdx, f.V1, f.V2, f.V3, nV)
		}
		if f.V1 == f.V2 || f.V2 == f.V3 || f.V3 == f.V1 {
			t.Fatalf("%s: face %d has duplicate vertex indices (%d, %d, %d)", label, fIdx, f.V1, f.V2, f.V3)
		}
		edges := [3][2]int{{f.V1, f.V2}, {f.V2, f.V3}, {f.V3, f.V1}}
		for _, e := range edges {
			halfEdges[e]++
			if halfEdges[e] > 1 {
				t.Fatalf("%s: non-manifold duplicate directed half-edge %v (count=%d)", label, e, halfEdges[e])
			}
		}

		a, b, c := geom.Vertices[f.V1], geom.Vertices[f.V2], geom.Vertices[f.V3]
		vol6 += a.X*(b.Y*c.Z-b.Z*c.Y) - a.Y*(b.X*c.Z-b.Z*c.X) + a.Z*(b.X*c.Y-b.Y*c.X)
	}

	unmatched := 0
	for e := range halfEdges {
		opp := [2]int{e[1], e[0]}
		if halfEdges[opp] != 1 {
			unmatched++
		}
	}
	if unmatched != 0 {
		t.Fatalf("%s: mesh is not watertight: %d / %d half-edges lack opposite partner", label, unmatched, len(halfEdges))
	}
	vol := vol6 / 6.0
	if vol <= 0 {
		t.Fatalf("%s: expected strictly positive closed solid volume, got %.4f", label, vol)
	}
	return vol
}

func TestMirrorGeometryAndExports(t *testing.T) {
	stager, plant := loadTestMirrorPlant(t)

	contours := computeMirrorContours(plant)
	if contours == nil || len(contours.coreLoop) < 20 || len(contours.petalLoops) != plant.MirrorAbstract.PetalCount {
		t.Fatalf("expected %d mirror petals and valid core loop, got contours=%v", plant.MirrorAbstract.PetalCount, contours)
	}

	obj := GenerateMirrorOBJ(stager, plant)
	for _, objPart := range []string{
		"o Mirror_Ceramic_Support",
		"o Mirror_Central_Core",
		"o Mirror_Crescent_Petals",
	} {
		if !strings.Contains(obj, objPart) {
			t.Fatalf("Mirror OBJ missing %q (len=%d)", objPart, len(obj))
		}
	}

	stl := GenerateMirrorSTL(stager, plant)
	if !strings.Contains(stl, "solid Phylla_Mirror") || !strings.Contains(stl, "facet normal") {
		t.Fatalf("unexpected Mirror STL output (len=%d)", len(stl))
	}

	dxf := GenerateMirror2DDXF(stager, plant)
	for _, layer := range []string{"MIRROR_CORE", "MIRROR_PETALS", "MIRROR_SUPPORT_OUTLINE"} {
		if !strings.Contains(dxf, layer) {
			t.Fatalf("Mirror 2D DXF missing layer %q (len=%d)", layer, len(dxf))
		}
	}

	py := GenerateMirrorMuseumBlenderPy(stager, plant)
	for _, snippet := range []string{
		"MIRROR_SUPPORT_VERTS = [",
		"MIRROR_CORE_VERTS = [",
		"MIRROR_PETALS_VERTS = [",
		"Phylla_Mirror_BlueGlazedCeramic",
		"Phylla_Mirror_Ceramic_Support",
		"01_Mirror_Front_Gallery_View",
		"02_Mirror_Three_Quarter_View",
		"PHYLLA_OUT_DIR",
	} {
		if !strings.Contains(py, snippet) {
			t.Errorf("Mirror Blender script missing %q", snippet)
		}
	}
	if outPy := os.Getenv("PHYLLA_TEST_OUT_PY"); outPy != "" {
		if err := os.WriteFile(outPy, []byte(py), 0o644); err != nil {
			t.Fatalf("failed to write PHYLLA_TEST_OUT_PY: %v", err)
		}
	}
}

func TestMirrorSupportWatertightManifoldAndAltitude(t *testing.T) {
	_, plant := loadTestMirrorPlant(t)
	ma := plant.MirrorAbstract

	origAlt := ma.SupportAltitude
	origBorder := ma.SupportBorderWidth
	origBack := ma.SupportBackThickness
	origGap := ma.GapOffset
	defer func() {
		ma.SupportAltitude = origAlt
		ma.SupportBorderWidth = origBorder
		ma.SupportBackThickness = origBack
		ma.GapOffset = origGap
	}()

	cases := []struct {
		name      string
		altitude  float64
		border    float64
		backThick float64
		gapOffset float64
	}{
		{name: "flat_zero_altitude", altitude: 0.0, border: 0.18, backThick: 0.08, gapOffset: origGap},
		{name: "recessed_below_glass", altitude: 0.05, border: 0.18, backThick: 0.08, gapOffset: origGap},
		{name: "default_proud_dome", altitude: 0.14, border: 0.18, backThick: 0.08, gapOffset: origGap},
		{name: "high_proud_dome", altitude: 0.28, border: 0.18, backThick: 0.08, gapOffset: origGap},
		{name: "slim_border_narrower_than_gap", altitude: 0.14, border: 0.03, backThick: 0.08, gapOffset: 0.09},
		{name: "zero_gap_touching_mirrors", altitude: 0.14, border: 0.18, backThick: 0.08, gapOffset: 0.0},
	}

	var prevMaxZ float64 = -1.0
	for i, tc := range cases {
		ma.SupportAltitude = tc.altitude
		ma.SupportBorderWidth = tc.border
		ma.SupportBackThickness = tc.backThick
		ma.GapOffset = tc.gapOffset

		st3d := threejs.NewStage("test_support_" + tc.name)
		res := ComputeMirrorMeshes(st3d, plant)
		if res == nil || res.SupportGeom == nil {
			t.Fatalf("%s: ComputeMirrorMeshes returned nil support", tc.name)
		}

		vol := assertWatertightPositiveVolume(t, tc.name, res.SupportGeom)
		sMinX, sMaxX, sMinY, sMaxY, sMinZ, sMaxZ, okS := mirrorGeomBounds(res.SupportGeom)
		mMinX, mMaxX, mMinY, mMaxY, _, _, okM := mirrorGeomBounds(res.CoreGeom, res.PetalsGeom)
		if !okS || !okM {
			t.Fatalf("%s: failed to compute bounds", tc.name)
		}

		expectedMinZ := -tc.backThick * ma.Scale
		if math.Abs(sMinZ-expectedMinZ) > 0.05 {
			t.Errorf("%s: expected support back Z = %.3f, got %.3f", tc.name, expectedMinZ, sMinZ)
		}

		expectedMaxZ := tc.altitude * ma.Scale
		if tc.altitude == 0.0 {
			if math.Abs(sMaxZ) > 1e-4 {
				t.Errorf("%s: expected flat support maxZ = 0, got %.5f", tc.name, sMaxZ)
			}
		} else if math.Abs(sMaxZ-expectedMaxZ) > 0.15*expectedMaxZ+0.5 {
			t.Errorf("%s: expected support crest maxZ near %.3f, got %.3f", tc.name, expectedMaxZ, sMaxZ)
		}

		// First 4 cases increase SupportAltitude monotonically with fixed border/gap
		if i < 4 {
			if sMaxZ <= prevMaxZ-1e-6 {
				t.Errorf("%s: expected support maxZ (%.3f) > previous maxZ (%.3f)", tc.name, sMaxZ, prevMaxZ)
			}
			prevMaxZ = sMaxZ
		}

		// Verify the support is a true round disc whose rear rim vertices all lie on the exact circle
		contours := computeMirrorContours(plant)
		suppW := sMaxX - sMinX
		suppH := sMaxY - sMinY
		if math.Abs(suppW-2.0*contours.discRadius) > 0.5 || math.Abs(suppH-2.0*contours.discRadius) > 0.5 {
			t.Errorf("%s: expected round support diameter %.2f mm, got width=%.2f height=%.2f",
				tc.name, 2.0*contours.discRadius, suppW, suppH)
		}
		cx := contours.discCenter.X
		cy := contours.discCenter.Y + contours.yLift
		backVertCount := 0
		for _, v := range res.SupportGeom.Vertices {
			if math.Abs(v.Z-expectedMinZ) < 1e-4 {
				backVertCount++
				r := math.Hypot(v.X-cx, v.Y-cy)
				if math.Abs(r-contours.discRadius) > 1e-3 {
					t.Fatalf("%s: rear rim vertex off circle: r=%.6f vs discRadius=%.6f", tc.name, r, contours.discRadius)
				}
			}
		}
		if backVertCount < 100 {
			t.Errorf("%s: expected >= 100 circular rim vertices, got %d", tc.name, backVertCount)
		}

		// Verify outer round disc encloses the mirror assembly by at least border margin on all 4 sides
		expectedMargin := tc.border * ma.Scale
		if (mMinX-sMinX) < 0.90*expectedMargin || (sMaxX-mMaxX) < 0.90*expectedMargin ||
			(mMinY-sMinY) < 0.90*expectedMargin || (sMaxY-mMaxY) < 0.90*expectedMargin {
			t.Errorf("%s: outer bezel margin smaller than expected %.2f mm: mirror=[%.1f..%.1f, %.1f..%.1f], support=[%.1f..%.1f, %.1f..%.1f]",
				tc.name, expectedMargin, mMinX, mMaxX, mMinY, mMaxY, sMinX, sMaxX, sMinY, sMaxY)
		}

		t.Logf("%s: R=%.1f mm verts=%d faces=%d vol=%.1f mm^3 z=[%.2f .. %.2f] mm",
			tc.name, contours.discRadius, len(res.SupportGeom.Vertices), len(res.SupportGeom.Faces), vol, sMinZ, sMaxZ)
	}
}
