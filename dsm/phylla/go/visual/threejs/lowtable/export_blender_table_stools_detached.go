package lowtable

import (
	"fmt"
	"math"
	"strings"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/expogeom"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/stool"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func polygonCentroid2D(loop []expogeom.Pt2D) (cx, cy float64) {
	n := len(loop)
	if n == 0 {
		return 0, 0
	}
	var area2, sx, sy float64
	for i := range n {
		p0 := loop[i]
		p1 := loop[(i+1)%n]
		cross := p0.X*p1.Y - p1.X*p0.Y
		area2 += cross
		sx += (p0.X + p1.X) * cross
		sy += (p0.Y + p1.Y) * cross
	}
	if math.Abs(area2) > 1e-6 {
		return sx / (3.0 * area2), sy / (3.0 * area2)
	}
	for _, p := range loop {
		sx += p.X
		sy += p.Y
	}
	return sx / float64(n), sy / float64(n)
}

func pointToSegmentDist2D(p, a, b expogeom.Pt2D) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	lSq := dx*dx + dy*dy
	t := 0.0
	if lSq > 1e-18 {
		t = math.Max(0.0, math.Min(1.0, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/lSq))
	}
	return math.Hypot(p.X-(a.X+t*dx), p.Y-(a.Y+t*dy))
}

func segmentsIntersect2D(a0, a1, b0, b1 expogeom.Pt2D) bool {
	rx, ry := a1.X-a0.X, a1.Y-a0.Y
	sx, sy := b1.X-b0.X, b1.Y-b0.Y
	denom := rx*sy - ry*sx
	if math.Abs(denom) < 1e-12 {
		return false
	}
	qpx, qpy := b0.X-a0.X, b0.Y-a0.Y
	ta := (qpx*sy - qpy*sx) / denom
	tb := (qpx*ry - qpy*rx) / denom
	return ta >= 0.0 && ta <= 1.0 && tb >= 0.0 && tb <= 1.0
}

// loopsClearance2D returns 0 if loopA and loopB intersect or overlap, otherwise the exact minimum 2D edge/vertex distance.
func loopsClearance2D(loopA, loopB []expogeom.Pt2D) float64 {
	if len(loopA) < 3 || len(loopB) < 3 {
		return math.MaxFloat64
	}
	for _, p := range loopA {
		if expogeom.PointInPolygon(p, loopB) {
			return 0.0
		}
	}
	for _, p := range loopB {
		if expogeom.PointInPolygon(p, loopA) {
			return 0.0
		}
	}
	minD := math.MaxFloat64
	nA, nB := len(loopA), len(loopB)
	for i := range nA {
		a0, a1 := loopA[i], loopA[(i+1)%nA]
		for j := range nB {
			b0, b1 := loopB[j], loopB[(j+1)%nB]
			if segmentsIntersect2D(a0, a1, b0, b1) {
				return 0.0
			}
			if d := pointToSegmentDist2D(a0, b0, b1); d < minD {
				minD = d
			}
			if d := pointToSegmentDist2D(b0, a0, a1); d < minD {
				minD = d
			}
		}
	}
	return minD
}

func multiLoopsClearance2D(groupA [][]expogeom.Pt2D, loopB []expogeom.Pt2D) float64 {
	best := math.MaxFloat64
	for _, la := range groupA {
		d := loopsClearance2D(la, loopB)
		if d < best {
			best = d
		}
		if best <= 0.0 {
			return 0.0
		}
	}
	return best
}

func circleClearanceToLoops2D(cx, cy, r float64, loops [][]expogeom.Pt2D) float64 {
	best := math.MaxFloat64
	p := expogeom.Pt2D{X: cx, Y: cy}
	for _, loop := range loops {
		if len(loop) < 3 {
			continue
		}
		if expogeom.PointInPolygon(p, loop) {
			return -r
		}
		n := len(loop)
		for i := range n {
			d := pointToSegmentDist2D(p, loop[i], loop[(i+1)%n]) - r
			if d < best {
				best = d
			}
		}
	}
	return best
}

func scaleAndShiftLoop2D(loop []expogeom.Pt2D, offX, offY, scale float64) []expogeom.Pt2D {
	out := make([]expogeom.Pt2D, len(loop))
	for i, p := range loop {
		out[i] = expogeom.Pt2D{
			X: (p.X - offX) * scale,
			Y: (p.Y - offY) * scale,
		}
	}
	return out
}

func findFirstStoolPlant(stager *models.Stager) *models.PlantAbstract {
	if stager == nil || stager.GetStage() == nil {
		return nil
	}
	var found *models.PlantAbstract
	var walkLib func(lib *models.Library)
	walkLib = func(lib *models.Library) {
		if lib == nil || found != nil {
			return
		}
		for _, p := range lib.Plants {
			if p != nil && p.PlantType == models.Stool && p.StoolAbstract != nil {
				found = p
				return
			}
		}
		for _, sub := range lib.SubLibraries {
			walkLib(sub)
			if found != nil {
				return
			}
		}
	}
	walkLib(stager.GetRootLibrary())
	if found != nil {
		return found
	}
	for _, p := range stager.GetStage().GetInstancesSorted[*models.PlantAbstract]() {
		if p != nil && p.PlantType == models.Stool && p.StoolAbstract != nil {
			return p
		}
	}
	return nil
}

// buildFallbackStoolGeom synthesizes a clean 3-legged sculpted stool in Three.js mm coordinates (H=450 mm)
// when GenerateTableStoolsDetachedBlenderPy is invoked on an isolated stage without a Stool plant.
func buildFallbackStoolGeom(stage3d *threejs.Stage) *threejs.BufferGeometry {
	geom := (&threejs.BufferGeometry{Name: "Fallback Stool Geom"}).Stage(stage3d)
	seatLoop := expogeom.MakeCircleLoop(0, 0, 195.0, 48)
	expogeom.AppendExtrudedXZSlab(stage3d, geom, "FallbackStoolSeat", seatLoop, 392.0, 450.0)
	for k := range 3 {
		ang := float64(k)*2.0*math.Pi/3.0 + 0.35
		lx := 132.0 * math.Cos(ang)
		ly := 132.0 * math.Sin(ang)
		expogeom.AppendVerticalCylinder(stage3d, geom, fmt.Sprintf("FallbackStoolLeg%d", k), lx, ly, 0.0, 398.0, 26.0, 28)
	}
	return geom
}

// GenerateTableStoolsDetachedBlenderPy generates a self-contained Blender 4.x / 5.x Python (.py) script
// presenting the Modular Phyllotactic Low Table beside three carved Matte Solid Walnut Phylla Stools,
// with one outer crescent ring detached from the rest of the table as a standalone satellite side-table.
func GenerateTableStoolsDetachedBlenderPy(stager *models.Stager, plant *models.PlantAbstract) string {
	if plant == nil || plant.PlantType != models.Table || plant.TableAbstract == nil {
		return ""
	}

	// Evaluate nested ground-level table sections without mutating plant.TableAbstract
	taCopy := *plant.TableAbstract
	taCopy.IsStackedMode = false
	taCopy.ExplosionOffset = 0.0
	if taCopy.ExtensionCount < 1 {
		taCopy.ExtensionCount = 4
	}
	plantCopy := *plant
	plantCopy.TableAbstract = &taCopy

	baseData := computeTableData(&plantCopy)
	if baseData == nil || len(baseData.innerSection.loop) < 3 || len(baseData.extSections) == 0 {
		return ""
	}

	// Split extensions into attached rings (0 .. M-2) and the detached outermost crescent ring (M-1)
	numExt := len(baseData.extSections)
	attachedSecs := baseData.extSections[:numExt-1]
	detachedSec := baseData.extSections[numExt-1]

	tmpStage := threejs.NewStage("export_blender_table_stools_detached")

	mainInnerGeom := (&threejs.BufferGeometry{Name: "Main Table Inner Geom"}).Stage(tmpStage)
	mainExtGeom := (&threejs.BufferGeometry{Name: "Main Table Attached Ext Geom"}).Stage(tmpStage)
	mainLegsGeom := (&threejs.BufferGeometry{Name: "Main Table Legs Geom"}).Stage(tmpStage)

	expogeom.AppendExtrudedXZSlab(tmpStage, mainInnerGeom, "MainInnerTop", baseData.innerSection.loop, baseData.innerSection.ySlab0, baseData.innerSection.ySlab1)
	for j, lp := range baseData.innerSection.legPts {
		expogeom.AppendVerticalCylinder(tmpStage, mainLegsGeom, fmt.Sprintf("MainInnerLeg%d", j), lp.X, lp.Y, baseData.innerSection.yBottom, baseData.innerSection.ySlab0, baseData.legRadius, 28)
	}
	for i, sec := range attachedSecs {
		expogeom.AppendExtrudedXZSlab(tmpStage, mainExtGeom, fmt.Sprintf("MainExtTop%d", i), sec.loop, sec.ySlab0, sec.ySlab1)
		for j, lp := range sec.legPts {
			expogeom.AppendVerticalCylinder(tmpStage, mainLegsGeom, fmt.Sprintf("MainExt%dLeg%d", i, j), lp.X, lp.Y, sec.yBottom, sec.ySlab0, baseData.legRadius, 28)
		}
	}

	detTopGeom := (&threejs.BufferGeometry{Name: "Detached Ring Top Geom"}).Stage(tmpStage)
	detLegsGeom := (&threejs.BufferGeometry{Name: "Detached Ring Legs Geom"}).Stage(tmpStage)
	expogeom.AppendExtrudedXZSlab(tmpStage, detTopGeom, "DetachedRingTop", detachedSec.loop, detachedSec.ySlab0, detachedSec.ySlab1)
	for j, lp := range detachedSec.legPts {
		expogeom.AppendVerticalCylinder(tmpStage, detLegsGeom, fmt.Sprintf("DetachedRingLeg%d", j), lp.X, lp.Y, detachedSec.yBottom, detachedSec.ySlab0, baseData.legRadius, 28)
	}

	if len(mainInnerGeom.Faces) == 0 || len(detTopGeom.Faces) == 0 {
		return ""
	}

	// Normalize base table height to physical 0.360 m (36 cm)
	const lowTableTargetHeightM = 0.360
	minMainX, maxMainX, minMainY, maxMainY, minMainZ, maxMainZ, okMain := tableGeomBounds(mainInnerGeom, mainExtGeom, mainLegsGeom)
	if !okMain {
		return ""
	}
	baseRawH := math.Max(maxMainY-minMainY, 50.0)
	sTable := lowTableTargetHeightM / baseRawH

	mainOffX := 0.5 * (minMainX + maxMainX)
	mainOffY3D := minMainY
	mainOffZ3D := 0.5 * (minMainZ + maxMainZ)
	// Recall Three.js Z = -Y_2D, so 2D Y center is -mainOffZ3D
	mainOffY2D := -mainOffZ3D

	detCX2D, detCY2D := polygonCentroid2D(detachedSec.loop)
	detOffX := detCX2D
	detOffY3D := minMainY
	detOffZ3D := -detCY2D

	// Outward pull direction in 2D table space: from main table center through the midpoint of the detached crescent spine
	spinePt := expogeom.Pt2D{X: detCX2D, Y: detCY2D}
	if len(detachedSec.legPts) >= 2 {
		spinePt = detachedSec.legPts[len(detachedSec.legPts)/2]
	}
	pullLocalX := spinePt.X - mainOffX
	pullLocalY := spinePt.Y - mainOffY2D
	if math.Hypot(pullLocalX, pullLocalY) < 1e-6 {
		pullLocalX = 1.0
		pullLocalY = 0.0
	}
	thetaPullLocal := math.Atan2(pullLocalY, pullLocalX)

	// Orient the table so the detached ring pulls toward right / slightly front-right (-16 deg in world XY),
	// nearly perpendicular to the front-left editorial camera ray so the open floor gap is 100% legible.
	targetPullWorldRad := -16.0 * math.Pi / 180.0
	mainTableYawRad := targetPullWorldRad - thetaPullLocal
	detExtraYawRad := 18.0 * math.Pi / 180.0
	detRingYawRad := mainTableYawRad + detExtraYawRad

	// Build local 2D loops in meters for exact clearance solving
	var mainLoopsLocalM [][]expogeom.Pt2D
	mainLoopsLocalM = append(mainLoopsLocalM, scaleAndShiftLoop2D(baseData.innerSection.loop, mainOffX, mainOffY2D, sTable))
	for _, sec := range attachedSecs {
		mainLoopsLocalM = append(mainLoopsLocalM, scaleAndShiftLoop2D(sec.loop, mainOffX, mainOffY2D, sTable))
	}
	detLoopLocalM := scaleAndShiftLoop2D(detachedSec.loop, detCX2D, detCY2D, sTable)

	var mainLoopsWorldM [][]expogeom.Pt2D
	for _, l := range mainLoopsLocalM {
		mainLoopsWorldM = append(mainLoopsWorldM, transformPts2D(l, mainTableYawRad, 0.0, 0.0))
	}

	nestedRelX := (detCX2D - mainOffX) * sTable
	nestedRelY := (detCY2D - mainOffY2D) * sTable
	cMain, sMain := math.Cos(mainTableYawRad), math.Sin(mainTableYawRad)
	nestedWorldX := nestedRelX*cMain - nestedRelY*sMain
	nestedWorldY := nestedRelX*sMain + nestedRelY*cMain

	uPullX, uPullY := math.Cos(targetPullWorldRad), math.Sin(targetPullWorldRad)

	// March along uPull until exact polygon-to-polygon clearance between Main Table and Detached Ring reaches 0.25 m (25 cm)
	const targetRingGapM = 0.25
	detWorldX := nestedWorldX + 0.35*uPullX
	detWorldY := nestedWorldY + 0.35*uPullY
	for step := 1; step <= 240; step++ {
		dist := 0.04 + float64(step)*0.008
		candX := nestedWorldX + dist*uPullX
		candY := nestedWorldY + dist*uPullY
		candLoop := transformPts2D(detLoopLocalM, detRingYawRad, candX, candY)
		if multiLoopsClearance2D(mainLoopsWorldM, candLoop) >= targetRingGapM {
			detWorldX = candX
			detWorldY = candY
			break
		}
	}
	detLoopWorldM := transformPts2D(detLoopLocalM, detRingYawRad, detWorldX, detWorldY)

	// Extract Stool geometry from the library (or fallback) normalized to physical 0.450 m (45 cm) height
	const stoolTargetHeightM = 0.450
	var stoolGeom *threejs.BufferGeometry
	var sStool float64
	stoolBaseYawRad := 0.38

	stoolPlant := findFirstStoolPlant(stager)
	if stoolPlant != nil {
		stoolRes := stool.ComputeStoolGeometries(tmpStage, stager, stoolPlant)
		if stoolRes != nil && stoolRes.CombinedGeom != nil && len(stoolRes.CombinedGeom.Faces) > 0 {
			stoolGeom = stoolRes.CombinedGeom
			rawH := stoolRes.StoolTopHeight
			if rawH <= 1.0 {
				rawH = 450.0
			}
			sStool = stoolTargetHeightM / rawH
		}
	}
	if stoolGeom == nil {
		stoolGeom = buildFallbackStoolGeom(tmpStage)
		sStool = stoolTargetHeightM / 450.0
	}

	stoolRadiusM := 0.215
	if sMinX, sMaxX, _, _, sMinZ, sMaxZ, okS := tableGeomBounds(stoolGeom); okS {
		rx := 0.5 * (sMaxX - sMinX) * sStool
		ry := 0.5 * (sMaxZ - sMinZ) * sStool
		if rMeas := math.Max(rx, ry); rMeas > 0.12 {
			stoolRadiusM = rMeas
		}
	}

	allTableLoops := make([][]expogeom.Pt2D, 0, len(mainLoopsWorldM)+1)
	allTableLoops = append(allTableLoops, mainLoopsWorldM...)
	allTableLoops = append(allTableLoops, detLoopWorldM)

	type stoolPlacement struct {
		x, y, yaw float64
	}
	var placedStools []stoolPlacement

	placeStoolAlongRay := func(anchorX, anchorY, angleDeg, minTableGapM, minStoolGapM, yawOffset float64) stoolPlacement {
		ang := angleDeg * math.Pi / 180.0
		ux, uy := math.Cos(ang), math.Sin(ang)
		bestX := anchorX + 0.65*ux
		bestY := anchorY + 0.65*uy
		for step := 1; step <= 260; step++ {
			d := 0.20 + float64(step)*0.010
			cx := anchorX + d*ux
			cy := anchorY + d*uy
			if circleClearanceToLoops2D(cx, cy, stoolRadiusM, allTableLoops) < minTableGapM {
				continue
			}
			okStools := true
			for _, prev := range placedStools {
				if math.Hypot(cx-prev.x, cy-prev.y)-2.0*stoolRadiusM < minStoolGapM {
					okStools = false
					break
				}
			}
			if okStools {
				bestX, bestY = cx, cy
				break
			}
		}
		sp := stoolPlacement{x: bestX, y: bestY, yaw: stoolBaseYawRad + yawOffset}
		placedStools = append(placedStools, sp)
		return sp
	}

	// 1. Right-side lounge stool right beside the detached crescent ring (serving as its personal side-table)
	stool1 := placeStoolAlongRay(detWorldX, detWorldY, 38.0, 0.16, 0.22, 0.15)
	// 2. Back-right companion stool in conversational arc beside both the main table and detached ring
	stool2 := placeStoolAlongRay(0.32*detWorldX, 0.32*detWorldY, 80.0, 0.20, 0.22, 1.28)
	// 3. Left-midground stool beside the main table, balancing the salon grouping cleanly inside camera margins
	stool3 := placeStoolAlongRay(0.0, 0.0, 128.0, 0.18, 0.22, 2.38)

	// Center the entire 5-piece ensemble (Main Table + Detached Ring + 3 Stools) around world (0, 0) on the salon rug
	ensMinX, ensMaxX := math.MaxFloat64, -math.MaxFloat64
	ensMinY, ensMaxY := math.MaxFloat64, -math.MaxFloat64
	expandPt := func(x, y, pad float64) {
		if x-pad < ensMinX {
			ensMinX = x - pad
		}
		if x+pad > ensMaxX {
			ensMaxX = x + pad
		}
		if y-pad < ensMinY {
			ensMinY = y - pad
		}
		if y+pad > ensMaxY {
			ensMaxY = y + pad
		}
	}
	for _, loop := range allTableLoops {
		for _, p := range loop {
			expandPt(p.X, p.Y, 0.0)
		}
	}
	for _, sp := range []stoolPlacement{stool1, stool2, stool3} {
		expandPt(sp.x, sp.y, stoolRadiusM)
	}

	shiftX := -0.5 * (ensMinX + ensMaxX)
	shiftY := -0.5 * (ensMinY + ensMaxY)

	mainWorldX := shiftX
	mainWorldY := shiftY
	detWorldX += shiftX
	detWorldY += shiftY
	stool1.x += shiftX
	stool1.y += shiftY
	stool2.x += shiftX
	stool2.y += shiftY
	stool3.x += shiftX
	stool3.y += shiftY

	ensembleRadiusM := 0.65
	for _, loop := range allTableLoops {
		for _, p := range loop {
			if r := math.Hypot(p.X+shiftX, p.Y+shiftY); r > ensembleRadiusM {
				ensembleRadiusM = r
			}
		}
	}
	for _, sp := range []stoolPlacement{stool1, stool2, stool3} {
		if r := math.Hypot(sp.x, sp.y) + stoolRadiusM; r > ensembleRadiusM {
			ensembleRadiusM = r
		}
	}

	slug := sanitizeTableSlug(plant.Name)
	precision := models.ResolvePlantRenderingPrecision(plant)
	if stager != nil {
		precision = stager.ResolvePlantRenderingPrecision(plant)
	}
	resX := precision.ScaleResolution(1600)
	resY := precision.ScaleResolution(1200)
	cyclesSamples := precision.ScaleSamples(192)

	var sb strings.Builder
	sb.Grow(320 * 1024)

	sb.WriteString(fmt.Sprintf(`# -*- coding: utf-8 -*-
"""
Blender Parisian Salon Modular Low Table Beside Stools (Detached Ring) — Generated by Phylla (Gong DSM)
Plant: %s (Attached Crescents=%d, Detached Outermost Crescent=1, Companion Stools=3)

Configuration Highlights:
  • Main Low Table (H = 360 mm) : Central Blonde French Ash top + %d nested Golden Ash crescent rings
  • Detached Crescent Ring      : Outermost Golden Ash crescent ring pulled clear (25 cm floor gap) on its
                                  own 3 blackened-bronze legs as a standalone satellite table beside the stools
  • Companion Phylla Stools     : 3 monolithic 450 mm carved Matte Solid Walnut stools arranged beside the table
"""

import math
import os
import bpy
from mathutils import Vector

PLANT_NAME = %q
TABLE_SLUG = %q

TABLE_HEIGHT_M = %.6f
STOOL_HEIGHT_M = %.6f
ENSEMBLE_RADIUS_M = %.6f

MAIN_TABLE_XY = (%.6f, %.6f)
MAIN_TABLE_YAW_RAD = %.6f

DETACHED_RING_XY = (%.6f, %.6f)
DETACHED_RING_YAW_RAD = %.6f

STOOL_PLACEMENTS = [
    ("Phylla_Stool_01_Beside_Detached_Ring", %.6f, %.6f, %.6f, 0.25, 0.25),
    ("Phylla_Stool_02_Midground_Companion",  %.6f, %.6f, %.6f, 1.40, -0.15),
    ("Phylla_Stool_03_Beside_Main_Table",    %.6f, %.6f, %.6f, 2.55, 0.35),
]

RENDERING_PRECISION = %q
AUTO_RENDER_IMAGE = os.environ.get("PHYLLA_NO_RENDER", "0") != "1"
RENDER_RESOLUTION_X = int(os.environ.get("PHYLLA_RES_X", "%d"))
RENDER_RESOLUTION_Y = int(os.environ.get("PHYLLA_RES_Y", "%d"))
CYCLES_SAMPLES = int(os.environ.get("PHYLLA_SAMPLES", "%d"))

`,
		plant.Name, len(attachedSecs), len(attachedSecs),
		plant.Name, slug,
		lowTableTargetHeightM, stoolTargetHeightM, ensembleRadiusM,
		mainWorldX, mainWorldY, mainTableYawRad,
		detWorldX, detWorldY, detRingYawRad,
		stool1.x, stool1.y, stool1.yaw,
		stool2.x, stool2.y, stool2.yaw,
		stool3.x, stool3.y, stool3.yaw,
		string(precision), resX, resY, cyclesSamples,
	))

	writePyTableTransformedGeom(&sb, "MAIN_TABLE_INNER", mainInnerGeom, sTable, mainOffX, mainOffY3D, mainOffZ3D)
	writePyTableTransformedGeom(&sb, "MAIN_TABLE_EXT", mainExtGeom, sTable, mainOffX, mainOffY3D, mainOffZ3D)
	writePyTableTransformedGeom(&sb, "MAIN_TABLE_LEGS", mainLegsGeom, sTable, mainOffX, mainOffY3D, mainOffZ3D)
	writePyTableTransformedGeom(&sb, "DETACHED_RING_TOP", detTopGeom, sTable, detOffX, detOffY3D, detOffZ3D)
	writePyTableTransformedGeom(&sb, "DETACHED_RING_LEGS", detLegsGeom, sTable, detOffX, detOffY3D, detOffZ3D)
	writePyTableTransformedGeom(&sb, "STOOL_MONOLITH", stoolGeom, sStool, 0.0, 0.0, 0.0)

	sb.WriteString(blenderLowTableStoolsDetachedEngine)
	return sb.String()
}

const blenderLowTableStoolsDetachedEngine = `# ==============================================================================
# BLENDER LOW TABLE BESIDE STOOLS (DETACHED RING) BUILDER & CYCLES ENGINE
# ==============================================================================

def ensure_node_tree(id_block):
    if getattr(id_block, "node_tree", None) is None and hasattr(id_block, "use_nodes"):
        id_block.use_nodes = True
    return id_block.node_tree


def set_socket(node, names, value):
    if isinstance(names, str):
        names = (names,)
    for name in names:
        if name in node.inputs:
            try:
                node.inputs[name].default_value = value
                return True
            except Exception:
                continue
    return False


def clear_all_datablocks():
    fresh_scene = bpy.data.scenes.new("__phylla_low_table_stools_init__")
    if bpy.context.window is not None:
        bpy.context.window.scene = fresh_scene
    for sc in list(bpy.data.scenes):
        if sc != fresh_scene:
            bpy.data.scenes.remove(sc, do_unlink=True)

    for block_collection in (
        bpy.data.objects,
        bpy.data.meshes,
        bpy.data.curves,
        bpy.data.materials,
        bpy.data.lights,
        bpy.data.cameras,
        bpy.data.collections,
        bpy.data.worlds,
    ):
        for item in list(block_collection):
            block_collection.remove(item, do_unlink=True)

    return fresh_scene


def make_collection(name, parent=None):
    col = bpy.data.collections.new(name)
    if parent is not None:
        parent.children.link(col)
    return col


def add_mesh_object(name, verts, faces, collection, material=None, smooth=False):
    if not verts or not faces:
        return None
    mesh = bpy.data.meshes.new(name + "_Mesh")
    mesh.from_pydata(verts, [], faces)
    mesh.update(calc_edges=True)
    for poly in mesh.polygons:
        poly.use_smooth = smooth
    obj = bpy.data.objects.new(name, mesh)
    collection.objects.link(obj)
    if material is not None:
        obj.data.materials.append(material)
    return obj


def add_box(name, x0, x1, y0, y1, z0, z1, collection, material):
    verts = [
        (x0, y0, z0), (x1, y0, z0), (x1, y1, z0), (x0, y1, z0),
        (x0, y0, z1), (x1, y0, z1), (x1, y1, z1), (x0, y1, z1),
    ]
    faces = [
        (0, 3, 2, 1), (4, 5, 6, 7),
        (0, 1, 5, 4), (2, 3, 7, 6),
        (1, 2, 6, 5), (3, 0, 4, 7),
    ]
    return add_mesh_object(name, verts, faces, collection, material=material, smooth=False)


def add_cylinder_disc(name, cx, cy, z0, z1, radius, segments, collection, material):
    verts, faces = [], []
    for i in range(segments):
        ang = 2.0 * math.pi * i / segments
        x = cx + radius * math.cos(ang)
        y = cy + radius * math.sin(ang)
        verts.append((x, y, z0))
        verts.append((x, y, z1))
    for i in range(segments):
        nxt = (i + 1) % segments
        faces.append((2 * i, 2 * nxt, 2 * nxt + 1, 2 * i + 1))
    faces.append(tuple(2 * i for i in range(segments - 1, -1, -1)))
    faces.append(tuple(2 * i + 1 for i in range(segments)))
    return add_mesh_object(name, verts, faces, collection, material=material, smooth=True)


def create_blonde_ash_table_material(name, col_lo, col_hi, angle_deg=14.0):
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputMaterial")
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    mp = nodes.new("ShaderNodeMapping")
    mp.inputs["Scale"].default_value = (1.6, 8.5, 2.0)
    mp.inputs["Rotation"].default_value = (0.0, 0.0, math.radians(angle_deg))
    links.new(tc.outputs["Object"], mp.inputs["Vector"])

    wave = nodes.new("ShaderNodeTexWave")
    wave.wave_type = "RINGS"
    wave.rings_direction = "Y"
    wave.wave_profile = "SIN"
    set_socket(wave, "Scale", 3.2)
    set_socket(wave, "Distortion", 3.8)
    set_socket(wave, "Detail", 6.0)
    set_socket(wave, "Detail Roughness", 0.62)
    links.new(mp.outputs["Vector"], wave.inputs["Vector"])

    fine = nodes.new("ShaderNodeTexNoise")
    set_socket(fine, "Scale", 85.0)
    set_socket(fine, "Detail", 7.0)
    links.new(mp.outputs["Vector"], fine.inputs["Vector"])

    mix_f = nodes.new("ShaderNodeMix")
    mix_f.data_type = "FLOAT"
    mix_f.inputs["Factor"].default_value = 0.34
    links.new(wave.outputs["Fac"], mix_f.inputs[2])
    links.new(fine.outputs["Fac"], mix_f.inputs[3])

    mix_c = nodes.new("ShaderNodeMix")
    mix_c.data_type = "RGBA"
    links.new(mix_f.outputs[0], mix_c.inputs["Factor"])
    mix_c.inputs[6].default_value = (*col_lo, 1.0)
    mix_c.inputs[7].default_value = (*col_hi, 1.0)
    links.new(mix_c.outputs[2], bsdf.inputs["Base Color"])

    set_socket(bsdf, "Roughness", 0.22)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.18)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.14)

    bump = nodes.new("ShaderNodeBump")
    set_socket(bump, "Strength", 0.04)
    set_socket(bump, "Distance", 0.0008)
    links.new(fine.outputs["Fac"], bump.inputs["Height"])
    links.new(bump.outputs["Normal"], bsdf.inputs["Normal"])
    return mat


def create_monolithic_matte_walnut_material(name, seed_offset=0.0, warmth_shift=0.0):
    """Continuous 3D solid-block Walnut shader for the one-piece carved Phylla Stools."""
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tex_coord = nodes.new("ShaderNodeTexCoord")
    ang_seed = seed_offset * 2.1
    rot_xyz = (math.radians(24.0), math.radians(-14.0), ang_seed)
    loc_xyz = (0.82 * math.cos(ang_seed), 0.82 * math.sin(ang_seed), 0.10)

    map_fiber = nodes.new("ShaderNodeMapping")
    set_socket(map_fiber, "Location", loc_xyz)
    set_socket(map_fiber, "Rotation", rot_xyz)
    set_socket(map_fiber, "Scale", (28.0, 28.0, 1.8))
    links.new(tex_coord.outputs["Object"], map_fiber.inputs["Vector"])

    noise_fiber = nodes.new("ShaderNodeTexNoise")
    set_socket(noise_fiber, "Scale", 14.0)
    set_socket(noise_fiber, "Detail", 12.0)
    set_socket(noise_fiber, "Roughness", 0.70)
    set_socket(noise_fiber, "Distortion", 0.42)
    links.new(map_fiber.outputs["Vector"], noise_fiber.inputs["Vector"])

    map_ring = nodes.new("ShaderNodeMapping")
    set_socket(map_ring, "Location", loc_xyz)
    set_socket(map_ring, "Rotation", rot_xyz)
    set_socket(map_ring, "Scale", (1.85, 1.85, 0.42))
    links.new(tex_coord.outputs["Object"], map_ring.inputs["Vector"])

    wave = nodes.new("ShaderNodeTexWave")
    if hasattr(wave, "wave_type"):
        wave.wave_type = "RINGS"
    if hasattr(wave, "rings_direction"):
        wave.rings_direction = "Z"
    if hasattr(wave, "wave_profile"):
        wave.wave_profile = "SIN"
    set_socket(wave, "Scale", 1.35)
    set_socket(wave, "Distortion", 3.4)
    set_socket(wave, "Detail", 6.0)
    set_socket(wave, "Detail Scale", 1.6)
    links.new(map_ring.outputs["Vector"], wave.inputs["Vector"])

    mix_fac = nodes.new("ShaderNodeMath")
    mix_fac.operation = "MULTIPLY_ADD"
    mix_fac.inputs[1].default_value = 0.28
    links.new(wave.outputs["Fac"], mix_fac.inputs[0])

    mul_fib = nodes.new("ShaderNodeMath")
    mul_fib.operation = "MULTIPLY"
    mul_fib.inputs[1].default_value = 0.72
    links.new(noise_fiber.outputs["Fac"], mul_fib.inputs[0])
    links.new(mul_fib.outputs["Value"], mix_fac.inputs[2])

    ramp = nodes.new("ShaderNodeValToRGB")
    links.new(mix_fac.outputs["Value"], ramp.inputs["Fac"])

    w = warmth_shift * 0.010
    elems = ramp.color_ramp.elements
    elems[0].position = 0.16
    elems[0].color = (max(0.010, 0.028 + w), max(0.008, 0.015 + 0.6 * w), 0.009, 1.0)
    elems[1].position = 0.86
    elems[1].color = (0.108 + w, 0.058 + 0.6 * w, 0.030, 1.0)
    mid = elems.new(0.50)
    mid.color = (0.060 + w, 0.032 + 0.6 * w, 0.017, 1.0)
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])

    rough_map = nodes.new("ShaderNodeMapRange")
    set_socket(rough_map, "From Min", 0.0)
    set_socket(rough_map, "From Max", 1.0)
    set_socket(rough_map, "To Min", 0.56)
    set_socket(rough_map, "To Max", 0.72)
    links.new(noise_fiber.outputs["Fac"], rough_map.inputs["Value"])
    links.new(rough_map.outputs["Result"], bsdf.inputs["Roughness"])

    set_socket(bsdf, ("IOR",), 1.42)
    set_socket(bsdf, ("Specular IOR Level", "Specular"), 0.25)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.0)

    bump = nodes.new("ShaderNodeBump")
    set_socket(bump, "Strength", 0.042)
    set_socket(bump, "Distance", 0.0008)
    links.new(noise_fiber.outputs["Fac"], bump.inputs["Height"])
    links.new(bump.outputs["Normal"], bsdf.inputs["Normal"])
    return mat


def create_boucle_rug_material():
    mat = bpy.data.materials.new("Salon_Ivory_Boucle_Rug")
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputMaterial")
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    noise = nodes.new("ShaderNodeTexNoise")
    set_socket(noise, "Scale", 140.0)
    set_socket(noise, "Detail", 12.0)
    set_socket(noise, "Roughness", 0.85)
    links.new(tc.outputs["Object"], noise.inputs["Vector"])

    ramp = nodes.new("ShaderNodeValToRGB")
    ramp.color_ramp.elements[0].position = 0.25
    ramp.color_ramp.elements[0].color = (0.58, 0.54, 0.47, 1.0)
    ramp.color_ramp.elements[1].position = 0.78
    ramp.color_ramp.elements[1].color = (0.72, 0.68, 0.61, 1.0)
    links.new(noise.outputs["Fac"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])
    set_socket(bsdf, "Roughness", 0.94)
    set_socket(bsdf, ("Sheen Weight", "Sheen"), 0.55)

    bump = nodes.new("ShaderNodeBump")
    set_socket(bump, "Strength", 0.22)
    set_socket(bump, "Distance", 0.0025)
    links.new(noise.outputs["Fac"], bump.inputs["Height"])
    links.new(bump.outputs["Normal"], bsdf.inputs["Normal"])
    return mat


def create_simple_pbr_material(name, rgba, roughness=0.45, metallic=0.0):
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputMaterial")
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    set_socket(bsdf, "Base Color", rgba)
    set_socket(bsdf, "Roughness", roughness)
    set_socket(bsdf, "Metallic", metallic)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])
    return mat


def build_table_stools_and_salon(col_table, col_stools, col_room):
    mat_inner = create_blonde_ash_table_material("LowTable_Inner_BlondeAsh", (0.34, 0.24, 0.14), (0.49, 0.37, 0.23), angle_deg=14.0)
    mat_ext = create_blonde_ash_table_material("LowTable_Crescents_GoldenAsh", (0.26, 0.175, 0.098), (0.41, 0.29, 0.17), angle_deg=-24.0)
    mat_detached = create_blonde_ash_table_material("LowTable_Detached_Ring_GoldenAsh", (0.25, 0.168, 0.094), (0.40, 0.285, 0.165), angle_deg=-18.0)
    mat_legs = create_simple_pbr_material("LowTable_Legs_BlackenedBronze", (0.028, 0.024, 0.020, 1.0), roughness=0.28, metallic=0.84)

    rug_top_z = 0.006

    # 1. Main Low Table (central inner top + remaining nested crescent rings)
    for name, vlist, flist, mat in (
        ("Phylla_LowTable_Main_Inner_Top", MAIN_TABLE_INNER_VERTS, MAIN_TABLE_INNER_FACES, mat_inner),
        ("Phylla_LowTable_Attached_Crescents", MAIN_TABLE_EXT_VERTS, MAIN_TABLE_EXT_FACES, mat_ext),
        ("Phylla_LowTable_Main_Legs", MAIN_TABLE_LEGS_VERTS, MAIN_TABLE_LEGS_FACES, mat_legs),
    ):
        obj = add_mesh_object(name, vlist, flist, col_table, material=mat, smooth=False)
        if obj is not None:
            for poly in obj.data.polygons:
                poly.use_smooth = abs(poly.normal.z) < 0.82
            obj.location = Vector((MAIN_TABLE_XY[0], MAIN_TABLE_XY[1], rug_top_z))
            obj.rotation_euler = (0.0, 0.0, MAIN_TABLE_YAW_RAD)

    # 2. Detached Outermost Crescent Ring (standalone satellite table beside the stools)
    for name, vlist, flist, mat in (
        ("Phylla_LowTable_Detached_Crescent_Ring", DETACHED_RING_TOP_VERTS, DETACHED_RING_TOP_FACES, mat_detached),
        ("Phylla_LowTable_Detached_Ring_Legs", DETACHED_RING_LEGS_VERTS, DETACHED_RING_LEGS_FACES, mat_legs),
    ):
        obj = add_mesh_object(name, vlist, flist, col_table, material=mat, smooth=False)
        if obj is not None:
            for poly in obj.data.polygons:
                poly.use_smooth = abs(poly.normal.z) < 0.82
            obj.location = Vector((DETACHED_RING_XY[0], DETACHED_RING_XY[1], rug_top_z))
            obj.rotation_euler = (0.0, 0.0, DETACHED_RING_YAW_RAD)

    # 3. Companion Monolithic Carved Solid Walnut Phylla Stools beside the table & detached ring
    for obj_name, sx, sy, syaw, seed_off, warmth in STOOL_PLACEMENTS:
        mat_st = create_monolithic_matte_walnut_material(obj_name + "_Walnut", seed_offset=seed_off, warmth_shift=warmth)
        st_obj = add_mesh_object(obj_name, STOOL_MONOLITH_VERTS, STOOL_MONOLITH_FACES, col_stools, material=mat_st, smooth=True)
        if st_obj is not None:
            st_obj.location = Vector((sx, sy, rug_top_z))
            st_obj.rotation_euler = (0.0, 0.0, syaw)

    # 4. Parisian salon architecture: warm oak floor, generous circular ivory bouclé rug, and boiserie wall
    oak_floor = create_blonde_ash_table_material("Salon_Herringbone_Oak_Floor", (0.14, 0.088, 0.048), (0.22, 0.145, 0.082), angle_deg=35.0)
    rug_mat = create_boucle_rug_material()
    wall_mat = create_simple_pbr_material("Salon_Warm_Plaster_Wall", (0.66, 0.63, 0.58, 1.0), roughness=0.76)
    trim_mat = create_simple_pbr_material("Salon_Boiserie_Molding", (0.76, 0.73, 0.68, 1.0), roughness=0.45)

    rug_r = max(1.48, ENSEMBLE_RADIUS_M + 0.36)
    room_half = max(4.20, rug_r + 1.85)
    wall_y = max(2.15, rug_r + 0.58)

    add_box("Salon_Oak_Floor", -room_half, room_half, -room_half, wall_y + 0.10, -0.05, 0.0, col_room, oak_floor)
    add_cylinder_disc("Salon_Boucle_Rug", 0.0, 0.0, 0.0, rug_top_z, rug_r, 112, col_room, rug_mat)
    add_box("Salon_Back_Wall", -room_half, room_half, wall_y, wall_y + 0.10, 0.0, 3.20, col_room, wall_mat)
    add_box("Salon_Baseboard", -room_half, room_half, wall_y - 0.016, wall_y, 0.0, 0.115, col_room, trim_mat)
    add_box("Salon_Wainscot_Rail", -room_half, room_half, wall_y - 0.020, wall_y, 0.86, 0.895, col_room, trim_mat)

    for cx in (-1.65, 0.0, 1.65):
        pw = 1.15
        add_box(f"Boiserie_L_{cx:.2f}", cx - 0.5 * pw, cx - 0.5 * pw + 0.024, wall_y - 0.018, wall_y, 1.04, 2.55, col_room, trim_mat)
        add_box(f"Boiserie_R_{cx:.2f}", cx + 0.5 * pw - 0.024, cx + 0.5 * pw, wall_y - 0.018, wall_y, 1.04, 2.55, col_room, trim_mat)
        add_box(f"Boiserie_T_{cx:.2f}", cx - 0.5 * pw, cx + 0.5 * pw, wall_y - 0.018, wall_y, 2.55 - 0.024, 2.55, col_room, trim_mat)
        add_box(f"Boiserie_B_{cx:.2f}", cx - 0.5 * pw, cx + 0.5 * pw, wall_y - 0.018, wall_y, 1.04, 1.04 + 0.024, col_room, trim_mat)


def setup_lighting_and_camera(col_lights):
    world = bpy.data.worlds.new("LowTable_Stools_Salon_World")
    nt = ensure_node_tree(world)
    nodes, links = nt.nodes, nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputWorld")
    bg = nodes.new("ShaderNodeBackground")
    set_socket(bg, "Color", (0.78, 0.80, 0.84, 1.0))
    set_socket(bg, "Strength", 0.46)
    links.new(bg.outputs["Background"], out.inputs["Surface"])

    def add_area(name, loc, target, energy, color, sx, sy, spread_deg=115.0):
        ld = bpy.data.lights.new(name, type="AREA")
        ld.shape = "RECTANGLE"
        ld.size = sx
        ld.size_y = sy
        ld.energy = energy
        ld.color = color
        if hasattr(ld, "spread"):
            ld.spread = math.radians(spread_deg)
        lo = bpy.data.objects.new(name, ld)
        lo.location = Vector(loc)
        lo.rotation_euler = (Vector(target) - Vector(loc)).to_track_quat("-Z", "Y").to_euler()
        col_lights.objects.link(lo)

    target = Vector((-0.03, 0.04, 0.52 * TABLE_HEIGHT_M))
    span_ref = max(1.08, ENSEMBLE_RADIUS_M)

    # Raking French window key light from front-right sculpting the detached crescent gap & stool arches
    add_area("Salon_Window_Key", (2.25 * span_ref, -1.25 * span_ref, 2.05), target, 245.0, (1.0, 0.965, 0.90), 1.65, 2.25, spread_deg=102.0)
    # Overhead specular softbox revealing blonde ash table grain & carved walnut stool seats
    add_area("Overhead_Ash_Softbox", (-0.30, -0.45, 2.85), target, 145.0, (1.0, 0.98, 0.95), 2.40, 2.00, spread_deg=135.0)
    # Soft cool fill from front-left so dark walnut stools retain rich sculptural shadow detail
    add_area("Salon_Left_Fill", (-2.15 * span_ref, -1.55 * span_ref, 1.55), target, 85.0, (0.92, 0.96, 1.0), 1.95, 1.60, spread_deg=145.0)

    cam_dist = max(2.72, 2.58 * span_ref)
    cam_z = max(1.32, 0.51 * cam_dist + 0.16)
    cam_loc = Vector((-0.42 * cam_dist, -0.91 * cam_dist, cam_z))

    cd = bpy.data.cameras.new("LowTable_Stools_Editorial_Camera")
    cd.lens = 48.0
    cd.sensor_width = 36.0
    cd.clip_start = 0.05
    cd.clip_end = 45.0
    cd.dof.use_dof = True
    cd.dof.focus_distance = (target - cam_loc).length
    cd.dof.aperture_fstop = 4.5

    cam_obj = bpy.data.objects.new("LowTable_Stools_Editorial_Camera", cd)
    cam_obj.location = cam_loc
    cam_obj.rotation_euler = (target - cam_loc).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(cam_obj)
    return world, cam_obj


def enable_cycles_gpu():
    try:
        cprefs = bpy.context.preferences.addons["cycles"].preferences
    except Exception:
        return "CPU"
    preferred_backends = ("METAL", "OPTIX", "CUDA", "HIP", "ONEAPI")
    try:
        available = [item[0] for item in cprefs.get_device_types(bpy.context)]
    except Exception:
        available = list(preferred_backends)
    for backend in preferred_backends:
        if backend not in available:
            continue
        try:
            cprefs.compute_device_type = backend
            if hasattr(cprefs, "refresh_devices"):
                cprefs.refresh_devices()
            elif hasattr(cprefs, "get_devices"):
                cprefs.get_devices()
            found_gpu = False
            for dev in cprefs.devices:
                if dev.type == backend:
                    dev.use = True
                    found_gpu = True
                elif dev.type == "CPU":
                    dev.use = False
            if found_gpu:
                return backend
        except Exception:
            continue
    return "CPU"


def configure_scene_render(scene, camera_obj, world, samples, gpu_backend):
    scene.camera = camera_obj
    scene.world = world

    rd = scene.render
    rd.engine = "CYCLES"
    rd.resolution_x = RENDER_RESOLUTION_X
    rd.resolution_y = RENDER_RESOLUTION_Y
    rd.resolution_percentage = 100
    rd.image_settings.file_format = "PNG"
    rd.image_settings.color_mode = "RGBA"
    rd.image_settings.color_depth = "8"

    vs = scene.view_settings
    for vt in ("AgX", "Filmic", "Standard"):
        try:
            vs.view_transform = vt
            break
        except Exception:
            continue
    for lk in ("AgX - Medium High Contrast", "Medium High Contrast", "None"):
        try:
            vs.look = lk
            break
        except Exception:
            continue
    vs.exposure = 0.08

    cscene = scene.cycles
    cscene.samples = samples
    cscene.use_adaptive_sampling = True
    cscene.adaptive_threshold = 0.012
    cscene.use_denoising = True
    if hasattr(cscene, "use_light_tree"):
        cscene.use_light_tree = True
    cscene.max_bounces = 8
    cscene.diffuse_bounces = 4
    cscene.glossy_bounces = 4
    cscene.transmission_bounces = 4
    cscene.sample_clamp_indirect = 10.0
    if gpu_backend != "CPU":
        cscene.device = "GPU"


def resolve_output_directory():
    env_out = os.environ.get("PHYLLA_OUT_DIR", "").strip()
    if env_out and os.path.isdir(env_out) and os.access(env_out, os.W_OK):
        return env_out
    try:
        space = getattr(bpy.context, "space_data", None)
        if space is not None and getattr(space, "text", None) is not None and space.text.filepath:
            p = bpy.path.abspath(space.text.filepath)
            if os.path.isdir(os.path.dirname(p)):
                return os.path.dirname(p)
    except Exception:
        pass
    try:
        if "__file__" in globals() and __file__:
            d = os.path.dirname(os.path.abspath(__file__))
            if os.path.isdir(d) and os.access(d, os.W_OK):
                return d
    except Exception:
        pass
    dl = os.path.expanduser("~/Downloads")
    if os.path.isdir(dl) and os.access(dl, os.W_OK):
        return dl
    return "/tmp"


def build_and_render():
    scene = clear_all_datablocks()
    scene.name = "Salon_Low_Table_Beside_Stools_Detached_Ring"
    gpu_backend = enable_cycles_gpu()

    col_table = make_collection("01_Phylla_Modular_Low_Table_And_Detached_Ring", scene.collection)
    col_stools = make_collection("02_Phylla_Companion_Walnut_Stools", scene.collection)
    col_room = make_collection("03_Parisian_Salon_Architecture", scene.collection)
    col_lights = make_collection("04_Lights_And_Camera", scene.collection)

    build_table_stools_and_salon(col_table, col_stools, col_room)
    world, cam_obj = setup_lighting_and_camera(col_lights)
    configure_scene_render(scene, cam_obj, world, CYCLES_SAMPLES, gpu_backend)

    out_dir = resolve_output_directory()
    out_path = os.path.join(out_dir, f"{TABLE_SLUG}_low_table_stools_detached_ring.png")
    scene.render.filepath = out_path

    bpy.context.view_layer.update()
    print(f"[Phylla Low Table + Stools] Built scene for '{PLANT_NAME}' (1 detached ring + 3 stools) using Cycles ({gpu_backend}).")
    print(f"  Render output: {out_path}")

    if AUTO_RENDER_IMAGE:
        bpy.ops.render.render(write_still=True, scene=scene.name)
        if os.path.isfile(out_path):
            img = bpy.data.images.load(out_path, check_existing=True)
            img.name = "Render_Salon_Low_Table_Stools_Detached_Ring"
        print("[Phylla Low Table + Stools] Render complete!")

    if bpy.context.window is not None:
        bpy.context.window.scene = scene
        for screen in bpy.data.screens:
            for area in screen.areas:
                if area.type == "VIEW_3D":
                    for space in area.spaces:
                        if space.type == "VIEW_3D" and space.region_3d is not None:
                            space.region_3d.view_perspective = "CAMERA"


if __name__ == "__main__":
    build_and_render()
`
