package sofa

import (
	"math"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	sofa_abs "github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/sofa"
)

func TestAnamorphicSofa20CornersAndPerspectiveInvariance(t *testing.T) {
	stage := models.NewStage("test_sofa")
	sa := (&sofa_abs.SofaAbstract{
		Name:              "Sofa-SofaAbstract",
		Width:             1.84,
		Depth:             0.86,
		SeatHeight:        0.40,
		ArmrestHeight:     0.56,
		BackrestHeight:    0.74,
		ArmrestWidth:      0.20,
		BackrestThickness: 0.22,
		SpectatorDistance: 3.00,
		SpectatorHeight:   1.72,
		Deformation:       0.0,
		RandomSeed:        42,
	}).Stage(stage.SofaStage)

	plant := (&models.PlantAbstract{
		Name:         "Sofa",
		PlantType:    models.Sofa,
		CurrentView:  models.VIEW_SOFA_3D,
		SofaAbstract: sa,
	}).Stage(stage)

	// 1. At Deformation = 0: deformed corners must equal classical base corners identically
	res0 := ComputeSofaMeshes(nil, plant)
	if res0 == nil {
		t.Fatalf("expected non-nil SofaMeshesResult")
	}
	if len(res0.WeldedGeom.Vertices) != 20 {
		t.Fatalf("expected 20 corners (8 front + 8 intermediate backrest + 4 rear), got %d", len(res0.WeldedGeom.Vertices))
	}
	if len(res0.WeldedGeom.Faces) != 36 {
		t.Fatalf("expected 36 manifold triangles, got %d", len(res0.WeldedGeom.Faces))
	}
	for i := range NumSofaCorners {
		if d := res0.DeformedCorners[i].Sub(res0.BaseCorners[i]).Len(); d > 1e-9 {
			t.Errorf("corner %d moved by %g mm when Deformation=0", i, d)
		}
	}

	// Verify right eye position: 3.0 m in front of front face (zFront = 430 mm -> 3430 mm) and 1.72 m spectator stature
	if math.Abs(res0.RightEye.Z-(res0.BaseCorners[0].Z+3000.0)) > 1e-6 {
		t.Errorf("expected spectator right eye 3000 mm in front of sofa front face, got eye.Z=%f front.Z=%f", res0.RightEye.Z, res0.BaseCorners[0].Z)
	}

	// Verify closed 2-manifold topology: every directed edge (u -> v) has its exact opposite (v -> u)
	directedEdges := make(map[[2]int]int)
	for _, tri := range sofaManifoldTriangles {
		for k := range 3 {
			u, v := tri[k], tri[(k+1)%3]
			directedEdges[[2]int{u, v}]++
		}
	}
	if len(directedEdges) != 108 {
		t.Fatalf("expected 108 half-edges in 36 triangles, got %d", len(directedEdges))
	}
	for edge, count := range directedEdges {
		if count != 1 {
			t.Errorf("non-manifold edge %v appears %d times", edge, count)
		}
		opp := [2]int{edge[1], edge[0]}
		if directedEdges[opp] != 1 {
			t.Errorf("boundary hole: edge %v missing opposite half-edge %v", edge, opp)
		}
	}

	// 2. Verify floor corners (0, 1, 16, 17) and rear/back corners (16, 17, 18, 19) are marked fixed,
	//    and across all seeds 1..100 and Deformation levels:
	//    - Floor and back corners (0, 1, 16, 17, 18, 19) NEVER move
	//    - Movable corners (2..15) move strictly along the line passing through the corner and the spectator's right eye
	//    - Perspective projection from the spectator's right eye is 100% invariant
	//    - No corner sinks below the floor (Y >= 0, MinY == 0) or pokes behind zBack
	//    - The 36-triangle closed 2-manifold never self-intersects
	expectedFixed := map[int]bool{0: true, 1: true, 16: true, 17: true, 18: true, 19: true}
	for i := range NumSofaCorners {
		if IsFixedSofaCorner(i) != expectedFixed[i] {
			t.Fatalf("corner %d IsFixedSofaCorner=%v, want %v", i, IsFixedSofaCorner(i), expectedFixed[i])
		}
	}

	zBack := res0.BaseCorners[16].Z
	for seed := 1; seed <= 100; seed++ {
		sa.RandomSeed = seed
		for _, def := range []float64{0.25, 0.33, 0.60, 1.0} {
			sa.Deformation = def
			res := ComputeSofaData(plant)
			if res == nil {
				t.Fatalf("nil result for seed=%d def=%f", seed, def)
			}
			if res.MinY != 0.0 {
				t.Errorf("seed=%d def=%f expected MinY=0.0 with floor corners fixed, got %f", seed, def, res.MinY)
			}

			maxDisplacementMM := 0.0
			for i := range NumSofaCorners {
				disp := res.DeformedCorners[i].Sub(res.BaseCorners[i]).Len()
				if IsFixedSofaCorner(i) {
					if disp > 1e-9 {
						t.Errorf("seed=%d def=%f fixed floor/back corner %d moved by %g mm (base=%+v deformed=%+v)",
							seed, def, i, disp, res.BaseCorners[i], res.DeformedCorners[i])
					}
					continue
				}

				if disp < 1.0 {
					t.Errorf("seed=%d def=%f expected movable corner %d to move, got disp=%g mm", seed, def, i, disp)
				}
				if disp > maxDisplacementMM {
					maxDisplacementMM = disp
				}

				r0 := res.BaseCorners[i].Sub(res.RightEye)
				r1 := res.DeformedCorners[i].Sub(res.RightEye)
				// Collinearity with right-eye ray: |u0 - u1| < 1e-11
				u0 := r0.Mul(1.0 / r0.Len())
				u1 := r1.Mul(1.0 / r1.Len())
				if errRay := u0.Sub(u1).Len(); errRay > 1e-11 {
					t.Errorf("seed=%d def=%f corner %d deviated from right-eye ray: %g", seed, def, i, errRay)
				}

				if res.DeformedCorners[i].Y < -1e-6 {
					t.Errorf("seed=%d def=%f corner %d dipped below floor Y=0: %f", seed, def, i, res.DeformedCorners[i].Y)
				}
				if res.DeformedCorners[i].Z <= zBack+5.0 {
					t.Errorf("seed=%d def=%f movable corner %d crossed or approached rear plane zBack=%f: Z=%f",
						seed, def, i, zBack, res.DeformedCorners[i].Z)
				}
			}
			if maxDisplacementMM < 150.0*def {
				t.Errorf("seed=%d def=%f expected substantial corner displacement (>= %.1f mm), got max=%f mm", seed, def, 150.0*def, maxDisplacementMM)
			}
			if meshHasSelfIntersection(res.DeformedCorners) {
				t.Errorf("seed=%d def=%f deformed 20-corner sofa mesh self-intersects", seed, def)
			}
		}
	}

	// 3. Verify extreme slider geometry combinations also keep floor & back corners fixed and manifold valid
	extremeConfigs := []struct {
		width, depth, seatH, armH, backH, armW, backT, specDist, specH float64
	}{
		{1.10, 0.55, 0.25, 0.40, 0.55, 0.08, 0.10, 1.00, 1.00},
		{2.80, 1.40, 0.50, 0.78, 1.15, 0.40, 0.40, 8.00, 2.20},
		{1.50, 0.70, 0.35, 0.65, 1.10, 0.30, 0.30, 1.20, 1.05},
	}
	for cfgIdx, cfg := range extremeConfigs {
		sa.Width = cfg.width
		sa.Depth = cfg.depth
		sa.SeatHeight = cfg.seatH
		sa.ArmrestHeight = cfg.armH
		sa.BackrestHeight = cfg.backH
		sa.ArmrestWidth = cfg.armW
		sa.BackrestThickness = cfg.backT
		sa.SpectatorDistance = cfg.specDist
		sa.SpectatorHeight = cfg.specH
		sa.Deformation = 1.0
		for _, seed := range []int{1, 16, 42, 77} {
			sa.RandomSeed = seed
			res := ComputeSofaData(plant)
			if res == nil {
				t.Fatalf("cfg=%d seed=%d nil result", cfgIdx, seed)
			}
			for i := range NumSofaCorners {
				disp := res.DeformedCorners[i].Sub(res.BaseCorners[i]).Len()
				if IsFixedSofaCorner(i) && disp > 1e-9 {
					t.Errorf("cfg=%d seed=%d fixed corner %d moved by %g mm", cfgIdx, seed, i, disp)
				}
				if res.DeformedCorners[i].Y < -1e-6 {
					t.Errorf("cfg=%d seed=%d corner %d below floor: Y=%f", cfgIdx, seed, i, res.DeformedCorners[i].Y)
				}
			}
			if meshHasSelfIntersection(res.DeformedCorners) {
				t.Errorf("cfg=%d seed=%d sofa mesh self-intersects", cfgIdx, seed)
			}
		}
	}

	// 4. Verify OBJ, STL, 2D DXF, and Blender Cycles exports
	obj := GenerateSofaOBJ(nil, plant)
	stl := GenerateSofaSTL(nil, plant)
	dxf := GenerateSofa2DDXF(nil, plant)
	if !strings.Contains(obj, "Sofa_20Corner_Body") || !strings.Contains(stl, "solid Phylla_Sofa") || !strings.Contains(dxf, "SOFA_FRONT_8_CORNERS") {
		t.Errorf("unexpected OBJ/STL/DXF export output: obj=%d stl=%d dxf=%d", len(obj), len(stl), len(dxf))
	}

	py := GenerateSofaMuseumBlenderPy(nil, plant)
	for _, snippet := range []string{
		"SOFA_VERTS = [",
		"SOFA_DEFORMED_CORNERS = [",
		"SPECTATOR_EYE_XYZ =",
		"01_Sofa_Spectator_RightEye_View",
		"02_Sofa_Oblique_Sculptural_View",
		"PHYLLA_OUT_DIR",
	} {
		if !strings.Contains(py, snippet) {
			t.Errorf("Sofa Blender script missing %q", snippet)
		}
	}
}
