package clock

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
)

func loadSpecimenPlant(t *testing.T, targetType models.PlantType) (*models.Stager, *models.PlantAbstract) {
	t.Helper()
	stagePath := filepath.Join("..", "..", "..", "cmd", "phylla", "data", "stage.go")
	stage := models.NewStage("test_clock")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("ParseAstFile failed: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := models.NewStagerForTest(stage)
	stager.EnforceSemanticForTest()

	for p := range stage.PlantAbstracts {
		if p.PlantType == targetType {
			return stager, p
		}
	}
	t.Fatalf("plant of type %s not found in stage.go", targetType)
	return nil, nil
}

func TestClockGeometryAndExports(t *testing.T) {
	stager, plant := loadSpecimenPlant(t, models.Clock)

	obj := GenerateClockOBJ(stager, plant)
	if !strings.Contains(obj, "o Clock_Outer_Disc") || !strings.Contains(obj, "o Clock_Minutes_Disc") || !strings.Contains(obj, "o Clock_Hours_Disc") {
		t.Fatalf("unexpected Clock OBJ output (len=%d)", len(obj))
	}

	stl := GenerateClockSTL(stager, plant)
	if !strings.Contains(stl, "solid Phylla_Clock") || !strings.Contains(stl, "facet normal") {
		t.Fatalf("unexpected Clock STL output (len=%d)", len(stl))
	}

	plant.ClockAbstract.HasHangingKeyhole = true
	dxf := GenerateClock2DDXF(stager, plant)
	if !strings.Contains(dxf, "CLOCK_OUTER_DISC") || !strings.Contains(dxf, "CLOCK_MINUTES_DISC") || !strings.Contains(dxf, "CLOCK_HOURS_DISC") {
		t.Fatalf("unexpected Clock 2D DXF output (len=%d)", len(dxf))
	}
}

func TestClockCurvedVCutoutGeometry(t *testing.T) {
	stager, plant := loadSpecimenPlant(t, models.Clock)
	ca := plant.ClockAbstract
	ca.HasCurvedVCutout = true
	ca.VCutoutHalfAngleDeg = 9.0
	ca.VCutoutConvexity = 0.045
	ca.ShaftRadius = 0.0

	cConvex := computeClockContours(plant)
	if cConvex == nil {
		t.Fatalf("expected non-nil clock contours with HasCurvedVCutout=true")
	}

	// Verify both minutesLoop and hoursLoop have the V vertex right on the center (0, 0)
	for _, name := range []string{"minutes", "hours"} {
		pts := cConvex.minutesLoop
		if name == "hours" {
			pts = cConvex.hoursLoop
		}
		foundCenter := false
		for _, p := range pts {
			if math.Hypot(p.X, p.Y) < 1e-6 {
				foundCenter = true
				break
			}
		}
		if !foundCenter {
			t.Errorf("expected %s loop with HasCurvedVCutout=true and ShaftRadius=0 to hit center (0,0)", name)
		}
	}

	// Verify outward convexity reduces solid plate area compared to straight V (convexity=0)
	ca.VCutoutConvexity = 0.0
	cStraight := computeClockContours(plant)
	polyArea := func(ptsCount int, getPt func(int) (float64, float64)) float64 {
		var a float64
		for i := range ptsCount {
			x0, y0 := getPt(i)
			x1, y1 := getPt((i + 1) % ptsCount)
			a += x0*y1 - x1*y0
		}
		return 0.5 * math.Abs(a)
	}
	areaStraight := polyArea(len(cStraight.hoursLoop), func(i int) (float64, float64) {
		return cStraight.hoursLoop[i].X, cStraight.hoursLoop[i].Y
	})
	areaConvex := polyArea(len(cConvex.hoursLoop), func(i int) (float64, float64) {
		return cConvex.hoursLoop[i].X, cConvex.hoursLoop[i].Y
	})
	if !(areaConvex < areaStraight-1.0) {
		t.Errorf("expected outward convex V cutout to carve more area than straight V (convex=%.2f, straight=%.2f)", areaConvex, areaStraight)
	}

	// Also verify ShaftRadius > 0.15 cleanly trims center without hitting (0,0)
	ca.VCutoutConvexity = 0.045
	ca.ShaftRadius = 4.0
	cWithShaft := computeClockContours(plant)
	for _, p := range cWithShaft.hoursLoop {
		if math.Hypot(p.X, p.Y) < 3.9 {
			t.Errorf("expected ShaftRadius=4.0 to trim V apex away from origin, got r=%.3f", math.Hypot(p.X, p.Y))
		}
	}

	res := ComputeClockMeshes(nil, plant)
	if res == nil || len(res.MinutesGeom.Faces) == 0 || len(res.HoursGeom.Faces) == 0 {
		t.Fatalf("expected valid extruded Clock meshes with HasCurvedVCutout=true")
	}
	if len(GenerateClock2DDXF(stager, plant)) == 0 || len(GenerateClockSTL(stager, plant)) == 0 {
		t.Fatalf("expected non-empty DXF and STL exports with HasCurvedVCutout=true")
	}
}

func TestClockMinutePlateScale(t *testing.T) {
	stager, plant := loadSpecimenPlant(t, models.Clock)
	ca := plant.ClockAbstract

	maxLoopRadius := func(ptsCount int, getPt func(int) (float64, float64)) float64 {
		var mr float64
		for i := range ptsCount {
			x, y := getPt(i)
			if r := math.Hypot(x, y); r > mr {
				mr = r
			}
		}
		return mr
	}

	for _, hasV := range []bool{false, true} {
		ca.HasCurvedVCutout = hasV
		ca.ShaftRadius = 4.0

		ca.MinutePlateScale = 1.0
		cBase := computeClockContours(plant)
		if cBase == nil {
			t.Fatalf("expected non-nil clock contours (hasV=%v, scale=1.0)", hasV)
		}
		rMinBase := maxLoopRadius(len(cBase.minutesLoop), func(i int) (float64, float64) {
			return cBase.minutesLoop[i].X, cBase.minutesLoop[i].Y
		})
		rHrBase := maxLoopRadius(len(cBase.hoursLoop), func(i int) (float64, float64) {
			return cBase.hoursLoop[i].X, cBase.hoursLoop[i].Y
		})
		rOutBase := maxLoopRadius(len(cBase.outerLoop), func(i int) (float64, float64) {
			return cBase.outerLoop[i].X, cBase.outerLoop[i].Y
		})

		ca.MinutePlateScale = 1.4
		cScaled := computeClockContours(plant)
		if cScaled == nil {
			t.Fatalf("expected non-nil clock contours (hasV=%v, scale=1.4)", hasV)
		}
		rMinScaled := maxLoopRadius(len(cScaled.minutesLoop), func(i int) (float64, float64) {
			return cScaled.minutesLoop[i].X, cScaled.minutesLoop[i].Y
		})
		rHrScaled := maxLoopRadius(len(cScaled.hoursLoop), func(i int) (float64, float64) {
			return cScaled.hoursLoop[i].X, cScaled.hoursLoop[i].Y
		})
		rOutScaled := maxLoopRadius(len(cScaled.outerLoop), func(i int) (float64, float64) {
			return cScaled.outerLoop[i].X, cScaled.outerLoop[i].Y
		})

		ratio := rMinScaled / rMinBase
		if math.Abs(ratio-1.4) > 1e-4 {
			t.Errorf("hasV=%v: expected minute plate max radius ratio 1.4, got %.6f (base=%.3f, scaled=%.3f)", hasV, ratio, rMinBase, rMinScaled)
		}
		if math.Abs(rHrScaled-rHrBase) > 1e-6 || math.Abs(rOutScaled-rOutBase) > 1e-6 {
			t.Errorf("hasV=%v: expected hour and outer plates to remain unchanged when scaling minute plate", hasV)
		}

		// Verify clamping above 1.4
		ca.MinutePlateScale = 2.0
		cClampedHigh := computeClockContours(plant)
		rMinClampedHigh := maxLoopRadius(len(cClampedHigh.minutesLoop), func(i int) (float64, float64) {
			return cClampedHigh.minutesLoop[i].X, cClampedHigh.minutesLoop[i].Y
		})
		if math.Abs(rMinClampedHigh-rMinScaled) > 1e-6 {
			t.Errorf("hasV=%v: expected MinutePlateScale=2.0 to clamp to 1.4 (got %.3f vs %.3f)", hasV, rMinClampedHigh, rMinScaled)
		}

		// Verify clamping below 1.0 (and unset 0.0)
		ca.MinutePlateScale = 0.0
		cUnset := computeClockContours(plant)
		rMinUnset := maxLoopRadius(len(cUnset.minutesLoop), func(i int) (float64, float64) {
			return cUnset.minutesLoop[i].X, cUnset.minutesLoop[i].Y
		})
		if math.Abs(rMinUnset-rMinBase) > 1e-6 {
			t.Errorf("hasV=%v: expected MinutePlateScale=0.0 to default to 1.0 (got %.3f vs %.3f)", hasV, rMinUnset, rMinBase)
		}

		// Verify shaft radius remains unscaled at 4.0 mm
		if hasV {
			minR := math.MaxFloat64
			for _, p := range cScaled.minutesLoop {
				if r := math.Hypot(p.X, p.Y); r < minR {
					minR = r
				}
			}
			if math.Abs(minR-4.0) > 0.1 {
				t.Errorf("expected V-cutout minute plate shaft trim radius ~4.0 mm at MinutePlateScale=1.4, got %.3f", minR)
			}
		} else if len(cScaled.minutesHoles) > 0 {
			rShaft := maxLoopRadius(len(cScaled.minutesHoles[0]), func(i int) (float64, float64) {
				return cScaled.minutesHoles[0][i].X, cScaled.minutesHoles[0][i].Y
			})
			if math.Abs(rShaft-4.0) > 0.05 {
				t.Errorf("expected circular shaft hole radius ~4.0 mm at MinutePlateScale=1.4, got %.3f", rShaft)
			}
		}

		ca.MinutePlateScale = 1.4
		res := ComputeClockMeshes(nil, plant)
		if res == nil || len(res.MinutesGeom.Faces) == 0 {
			t.Fatalf("hasV=%v: expected valid extruded MinutesGeom at MinutePlateScale=1.4", hasV)
		}
		if len(GenerateClock2DDXF(stager, plant)) == 0 {
			t.Fatalf("hasV=%v: expected non-empty DXF at MinutePlateScale=1.4", hasV)
		}
	}
}
