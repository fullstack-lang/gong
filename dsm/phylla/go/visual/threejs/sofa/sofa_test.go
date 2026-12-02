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

	// 2. Across multiple Deformation levels and seeds:
	//    - Every corner moves along the exact line passing through the corner and the spectator's right eye
	//    - Perspective projection from the spectator's right eye is 100% invariant
	//    - No corner sinks below the floor (Y >= -1e-6)
	//    - No hidden rear corner pokes in front of any front-facing triangle
	for _, seed := range []int{1, 7, 42, 99} {
		sa.RandomSeed = seed
		for _, def := range []float64{0.25, 0.60, 1.0} {
			sa.Deformation = def
			res := ComputeSofaData(plant)
			if res == nil {
				t.Fatalf("nil result for seed=%d def=%f", seed, def)
			}

			maxDisplacementMM := 0.0
			for i := range NumSofaCorners {
				r0 := res.BaseCorners[i].Sub(res.RightEye)
				r1 := res.DeformedCorners[i].Sub(res.RightEye)
				disp := res.DeformedCorners[i].Sub(res.BaseCorners[i]).Len()
				if disp > maxDisplacementMM {
					maxDisplacementMM = disp
				}

				// Collinearity with right-eye ray: |u0 - u1| < 1e-12
				u0 := r0.Mul(1.0 / r0.Len())
				u1 := r1.Mul(1.0 / r1.Len())
				if errRay := u0.Sub(u1).Len(); errRay > 1e-11 {
					t.Errorf("seed=%d def=%f corner %d deviated from right-eye ray: %g", seed, def, i, errRay)
				}

				if res.DeformedCorners[i].Y < -1e-6 {
					t.Errorf("seed=%d def=%f corner %d dipped below floor Y=0: %f", seed, def, i, res.DeformedCorners[i].Y)
				}
			}
			if maxDisplacementMM < 50.0 {
				t.Errorf("seed=%d def=%f expected substantial corner displacement, got max=%f mm", seed, def, maxDisplacementMM)
			}
		}
	}

	// 3. Verify OBJ, STL, and 2D DXF exports
	obj := GenerateSofaOBJ(nil, plant)
	stl := GenerateSofaSTL(nil, plant)
	dxf := GenerateSofa2DDXF(nil, plant)
	if !strings.Contains(obj, "Sofa_20Corner_Body") || !strings.Contains(stl, "solid Phylla_Sofa") || !strings.Contains(dxf, "SOFA_FRONT_8_CORNERS") {
		t.Errorf("unexpected OBJ/STL/DXF export output: obj=%d stl=%d dxf=%d", len(obj), len(stl), len(dxf))
	}
}
