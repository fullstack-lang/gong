package models

import (
	"fmt"
	"math"
	"strings"
)

type telescopicCanonicalMesh struct {
	verts [][3]float64
	faces [][3]int
	minY  float64
	maxY  float64
}

type telescopicPoseLayer struct {
	ringIndex   int
	meshKind    string // "bottom", "middle", "top", "single"
	dxMM        float64
	dyMM        float64
	thetaOffset float64
	colorHex    string
}

type telescopicPoseStrut struct {
	layerIndex int
	repIndex   int
	j0         [3]float64     // lower hole center (Three.js coordinates, mm)
	j1         [3]float64     // upper hole center (Three.js coordinates, mm)
	w          [3]float64     // link plane outward horizontal unit vector (Three.js coordinates)
	cordPaths  [][][3]float64 // optional world-space Dyneema cord + inside simple knot polylines (Three.js mm)
}

type telescopicBlenderPose struct {
	ratio    float64
	heightMM float64
	layers   []telescopicPoseLayer
	struts   []telescopicPoseStrut
}

func buildCanonicalTelescopicRingMesh(
	plant *PlantAbstract,
	hasBottomHoriz, hasTopHoriz bool,
	hasJ0Sockets, hasJ1Sockets bool,
	degreeStep float64,
) (*telescopicCanonicalMesh, bool) {
	type qKey [3]int64
	quant := func(p [3]float64) qKey {
		return qKey{
			int64(math.Round(p[0] * 1e4)),
			int64(math.Round(p[1] * 1e4)),
			int64(math.Round(p[2] * 1e4)),
		}
	}

	out := &telescopicCanonicalMesh{
		minY: math.MaxFloat64,
		maxY: -math.MaxFloat64,
	}
	vMap := make(map[qKey]int, 4096)

	getIdx := func(p [3]float64) int {
		k := quant(p)
		if idx, ok := vMap[k]; ok {
			return idx
		}
		idx := len(out.verts)
		out.verts = append(out.verts, p)
		vMap[k] = idx
		if p[1] < out.minY {
			out.minY = p[1]
		}
		if p[1] > out.maxY {
			out.maxY = p[1]
		}
		return idx
	}

	ok := EmitTelescopicStoolRingFacets(
		plant,
		0.0, 0.0,
		hasBottomHoriz, hasTopHoriz,
		hasJ0Sockets, hasJ1Sockets,
		degreeStep,
		func(_ TelescopicRingFacetKind, v1, v2, v3 [3]float64) {
			i1 := getIdx(v1)
			i2 := getIdx(v2)
			i3 := getIdx(v3)
			if i1 == i2 || i2 == i3 || i3 == i1 {
				return
			}
			out.faces = append(out.faces, [3]int{i1, i2, i3})
		},
	)
	if !ok || len(out.faces) == 0 {
		return nil, false
	}
	return out, true
}

func writePyTelescopicCanonicalMesh(
	sb *strings.Builder,
	varPrefix string,
	mesh *telescopicCanonicalMesh,
	minFloorY float64,
	normScaleMMToM float64,
) {
	sb.WriteString(varPrefix + "_VERTS = [\n")
	if mesh != nil {
		for _, v := range mesh.verts {
			// Map Three.js right-handed Y-up (X, Y, Z) -> Blender right-handed Z-up (X, -Z, Y - minFloorY) [m].
			// Since det([[1,0,0],[0,0,-1],[0,1,0]]) = +1, outward triangle winding is strictly preserved.
			bx := v[0] * normScaleMMToM
			by := -v[2] * normScaleMMToM
			bz := (v[1] - minFloorY) * normScaleMMToM
			sb.WriteString(fmt.Sprintf("    (%.6f, %.6f, %.6f),\n", bx, by, bz))
		}
	}
	sb.WriteString("]\n\n")

	sb.WriteString(varPrefix + "_FACES = [\n")
	if mesh != nil {
		for i, f := range mesh.faces {
			if i%6 == 0 {
				sb.WriteString("    ")
			}
			sb.WriteString(fmt.Sprintf("(%d, %d, %d),", f[0], f[1], f[2]))
			if i%6 == 5 || i == len(mesh.faces)-1 {
				sb.WriteByte('\n')
			} else {
				sb.WriteByte(' ')
			}
		}
	}
	sb.WriteString("]\n\n")
}

func writePyTelescopicPoseDict(
	sb *strings.Builder,
	poseKey string,
	pose telescopicBlenderPose,
	minFloorY float64,
	normScaleMMToM float64,
) {
	sb.WriteString(fmt.Sprintf("    %q: {\n", poseKey))
	sb.WriteString(fmt.Sprintf("        \"ratio\": %.6f,\n", pose.ratio))
	sb.WriteString(fmt.Sprintf("        \"height_m\": %.6f,\n", pose.heightMM*normScaleMMToM))
	sb.WriteString("        \"layers\": [\n")
	for _, l := range pose.layers {
		// Rotating around Three.js +Y by +thetaOffset corresponds to rotating around Blender +Z by -thetaOffset.
		sb.WriteString(fmt.Sprintf(
			"            {\"ring_index\": %d, \"mesh\": %q, \"dz_m\": %.6f, \"rot_z_rad\": %.6f, \"color_hex\": %q},\n",
			l.ringIndex, l.meshKind, l.dyMM*normScaleMMToM, -l.thetaOffset, l.colorHex,
		))
	}
	sb.WriteString("        ],\n")
	sb.WriteString("        \"struts\": [\n")
	for _, st := range pose.struts {
		j0x := st.j0[0] * normScaleMMToM
		j0y := -st.j0[2] * normScaleMMToM
		j0z := (st.j0[1] - minFloorY) * normScaleMMToM
		j1x := st.j1[0] * normScaleMMToM
		j1y := -st.j1[2] * normScaleMMToM
		j1z := (st.j1[1] - minFloorY) * normScaleMMToM
		sb.WriteString(fmt.Sprintf(
			"            {\"layer\": %d, \"rep\": %d, \"j0\": (%.6f, %.6f, %.6f), \"j1\": (%.6f, %.6f, %.6f), \"w\": (%.6f, %.6f, %.6f)",
			st.layerIndex, st.repIndex, j0x, j0y, j0z, j1x, j1y, j1z, st.w[0], -st.w[2], st.w[1],
		))
		if len(st.cordPaths) > 0 {
			sb.WriteString(", \"cord_paths\": [")
			for pi, path := range st.cordPaths {
				if pi > 0 {
					sb.WriteString(", ")
				}
				sb.WriteByte('[')
				for qi, pt := range path {
					if qi > 0 {
						sb.WriteString(", ")
					}
					bx := pt[0] * normScaleMMToM
					by := -pt[2] * normScaleMMToM
					bz := (pt[1] - minFloorY) * normScaleMMToM
					sb.WriteString(fmt.Sprintf("(%.6f, %.6f, %.6f)", bx, by, bz))
				}
				sb.WriteByte(']')
			}
			sb.WriteByte(']')
		}
		sb.WriteString("},\n")
	}
	sb.WriteString("        ],\n")
	sb.WriteString("    },\n")
}

// GenerateTelescopicStoolBlenderPy generates a self-contained Blender 4.x / 5.x Python (.py) script
// presenting the phyllotactic ball-and-socket Telescopic Stool inside a sleek contemporary
// architectural pavilion / minimalist design studio (honed dark basalt-terrazzo slab floor,
// fluted smoked-walnut acoustic louvers, warm travertine micro-cement feature wall with recessed
// 3000K linear shadow-gap cove lighting, and floor-to-ceiling black steel glazing opening onto
// a tranquil reflecting-pool courtyard).
func GenerateTelescopicStoolBlenderPy(plant *PlantAbstract) string {
	return generateTelescopicStoolBlenderPy(plant, ResolvePlantRenderingPrecision(plant))
}

func (stager *Stager) GenerateTelescopicStoolBlenderPy(plant *PlantAbstract) string {
	precision := DefaultRenderingPrecision
	if stager != nil {
		precision = stager.ResolvePlantRenderingPrecision(plant)
	} else {
		precision = ResolvePlantRenderingPrecision(plant)
	}
	return generateTelescopicStoolBlenderPy(plant, precision)
}

func generateTelescopicStoolBlenderPy(plant *PlantAbstract, precision RenderingPrecision) string {
	if plant == nil || plant.PlantType != TelescopicStool || plant.TubeVaseAbstract == nil {
		return ""
	}

	kin := ComputeTelescopicStoolStrutKinematics(plant)
	if kin == nil || !kin.Valid || kin.GlobalR <= 0 || kin.CircLen <= 0 {
		return ""
	}

	vase := plant.TubeVaseAbstract
	stackHeight := max(plant.StackHeight, 1)

	var checkedDiagram *TubeVase3DDiagram
	for _, d := range plant.TubeVase3DDiagrams {
		if d.IsChecked {
			checkedDiagram = d
			break
		}
	}
	if checkedDiagram == nil && len(plant.TubeVase3DDiagrams) > 0 {
		checkedDiagram = plant.TubeVase3DDiagrams[0]
	}

	showStruts := true
	if checkedDiagram != nil && checkedDiagram.IsHiddenStruts3DShape {
		showStruts = false
	}

	// Align hero orientation with the active Three.js 3D camera if available.
	heroYawRad := 0.28
	if checkedDiagram != nil && checkedDiagram.Rendered3DShape != nil {
		rs := checkedDiagram.Rendered3DShape
		dx := rs.ViewX - rs.TargetX
		dz := rs.ViewZ - rs.TargetZ
		if math.Hypot(dx, dz) > 1e-3 {
			camAzThree := math.Atan2(-dz, dx)
			targetAzBlender := math.Atan2(-1.96, 0.36)
			heroYawRad = targetAzBlender - camAzThree
		}
	}

	// Build watertight welded canonical ring templates (degreeStep = 1.0° for smooth Cycles silhouettes).
	const degreeStep = 1.0
	var singleMesh, botMesh, midMesh, topMesh *telescopicCanonicalMesh
	var minFloorY, maxTopLocalY float64

	if stackHeight == 1 {
		var ok bool
		singleMesh, ok = buildCanonicalTelescopicRingMesh(plant, true, true, true, true, degreeStep)
		if !ok {
			return ""
		}
		minFloorY = singleMesh.minY
		maxTopLocalY = singleMesh.maxY
	} else {
		var okBot, okTop bool
		botMesh, okBot = buildCanonicalTelescopicRingMesh(plant, true, false, true, false, degreeStep)
		topMesh, okTop = buildCanonicalTelescopicRingMesh(plant, false, true, false, true, degreeStep)
		if !okBot || !okTop {
			return ""
		}
		if stackHeight > 2 {
			var okMid bool
			midMesh, okMid = buildCanonicalTelescopicRingMesh(plant, false, false, true, true, degreeStep)
			if !okMid {
				return ""
			}
		} else {
			midMesh = botMesh
		}
		minFloorY = botMesh.minY
		maxTopLocalY = topMesh.maxY
	}

	meshKindForIndex := func(h, totalRings int) string {
		if totalRings <= 1 {
			return "single"
		}
		if h == 0 {
			return "bottom"
		}
		if h == totalRings-1 {
			return "top"
		}
		return "middle"
	}

	buildPoseFromShifts := func(ratio float64, dxs, dys []float64) telescopicBlenderPose {
		nRings := len(dxs)
		pose := telescopicBlenderPose{
			ratio:  ratio,
			layers: make([]telescopicPoseLayer, 0, nRings),
		}
		for h := range nRings {
			pose.layers = append(pose.layers, telescopicPoseLayer{
				ringIndex:   h,
				meshKind:    meshKindForIndex(h, nRings),
				dxMM:        dxs[h],
				dyMM:        dys[h],
				thetaOffset: dxs[h] / kin.GlobalR,
				colorHex:    GetVaseRingColor(vase.ColorCombination, h),
			})
		}
		if showStruts && nRings > 1 {
			for h := 0; h < nRings-1; h++ {
				for rep := range kin.RadialReps {
					_, j0, _, j1 := kin.Joint3DPositions(dxs[h], dys[h], dxs[h+1], dys[h+1], rep)
					_, _, w, _, okFrame := LinkFrame3D(j0, j1)
					if !okFrame {
						continue
					}
					st := telescopicPoseStrut{
						layerIndex: h,
						repIndex:   rep,
						j0:         j0,
						j1:         j1,
						w:          w,
					}
					if kin.IsDyneemaCord {
						if asm, okAsm := ComputeDyneemaCord3DAssembly(kin, plant, dxs[h], dys[h], dxs[h+1], dys[h+1], rep); okAsm {
							st.cordPaths = [][][3]float64{asm.MainStrand, asm.KnotLeft, asm.KnotRight}
						}
					}
					pose.struts = append(pose.struts, st)
				}
			}
		}
		topMax := maxTopLocalY
		if nRings == 1 && singleMesh != nil {
			topMax = singleMesh.maxY
		}
		lastDY := 0.0
		if nRings > 0 {
			lastDY = dys[nRings-1]
		}
		pose.heightMM = math.Max(1.0, (topMax+lastDY)-minFloorY)
		return pose
	}

	buildSequentialPose := func(rotRatio float64) telescopicBlenderPose {
		clamped := math.Max(0.0, math.Min(1.0, rotRatio))
		dxs := make([]float64, stackHeight)
		dys := make([]float64, stackHeight)
		numSteps := stackHeight - 1
		if numSteps > 0 {
			totalProgress := clamped * float64(numSteps)
			var cumDX, cumDY float64
			for k := 1; k <= numSteps; k++ {
				var rK float64
				kFloat := float64(numSteps - k + 1)
				if totalProgress >= kFloat {
					rK = 1.0
				} else if totalProgress <= kFloat-1.0 {
					rK = 0.0
				} else {
					rK = totalProgress - (kFloat - 1.0)
				}
				stepDX, stepDY, _ := ComputePartiallyGrowthCurveDYForRatio(plant, rK)
				cumDX += stepDX
				cumDY += stepDY
				dxs[k] = cumDX
				dys[k] = cumDY
			}
		}
		return buildPoseFromShifts(clamped, dxs, dys)
	}

	// Build active pose respecting checkedDiagram visibility flags, plus extended (1.0), collapsed (0.0), and mid-twist (0.48).
	activeRatio := math.Max(0.0, math.Min(1.0, vase.RotationRatio))
	var poseActive telescopicBlenderPose
	if checkedDiagram != nil && checkedDiagram.IsHiddenStackOfPartiallyRotatedTorusShape {
		if !checkedDiagram.IsHiddenPartiallyRotatedTorusShape && stackHeight >= 2 {
			dx, dy, _ := ComputePartiallyGrowthCurveDYForRatio(plant, activeRatio)
			poseActive = buildPoseFromShifts(activeRatio, []float64{0, dx}, []float64{0, dy})
		} else if !checkedDiagram.IsHiddenTorusStackShape {
			poseActive = buildSequentialPose(1.0)
		} else {
			poseActive = buildSequentialPose(activeRatio)
		}
	} else {
		poseActive = buildSequentialPose(activeRatio)
	}

	poseExtended := buildSequentialPose(1.0)
	poseCollapsed := buildSequentialPose(0.0)
	poseMidTwist := buildSequentialPose(0.48)

	// Normalize extended stool height uniformly to ergonomic 0.450 m (450 mm),
	// with a 0.480 m max outer diameter guard for unusual low-stack aspect ratios.
	const targetExtendedHeightM = 0.450
	const maxOuterDiameterM = 0.480
	rawExtendedHeightMM := math.Max(poseExtended.heightMM, 1.0)
	linkGeom := kin.ResolveSplitLinkGeometry()
	rawOuterDiameterMM := math.Max(2.0*(kin.JointR+kin.LinkOuterOffset+linkGeom.LatchRadius), 2.0*kin.OuterR)
	normScaleMMToM := targetExtendedHeightM / rawExtendedHeightMM
	if diamScale := maxOuterDiameterM / math.Max(rawOuterDiameterMM, 1.0); diamScale < normScaleMMToM {
		normScaleMMToM = diamScale
	}

	extendedHeightM := poseExtended.heightMM * normScaleMMToM
	collapsedHeightM := poseCollapsed.heightMM * normScaleMMToM
	activeHeightM := poseActive.heightMM * normScaleMMToM
	outerRadiusM := kin.OuterR * normScaleMMToM
	innerRadiusM := kin.GlobalR * normScaleMMToM
	jointRadiusM := kin.JointR * normScaleMMToM
	linkWireRadiusM := kin.LinkWireRadius * normScaleMMToM
	holeThroatRadiusM := kin.HoleThroatRadius * normScaleMMToM

	precision = NormalizeRenderingPrecision(precision)
	resX := precision.ScaleResolution(1600)
	resY := precision.ScaleResolution(1000)
	cyclesSamples := precision.ScaleSamples(176)

	slug := sanitizeBlenderSlug(plant.Name)
	if slug == "" || slug == "tube_vase_suspension" {
		slug = "telescopic_stool"
	}
	transparency := math.Max(0.0, math.Min(0.95, vase.Transparency))

	var sb strings.Builder
	sb.Grow(384 * 1024)

	sb.WriteString(fmt.Sprintf(`# -*- coding: utf-8 -*-
"""
Blender Sleek Architectural Pavilion Telescopic Stool Presentation — Generated by Phylla (Gong DSM)
Plant: %s (N=%d, M=%d, StackHeight=%d, RadialReps=%d, Angle=%.1f°, Side=%.1f mm, RotRatio=%.3f)

Design & Sleek Environment Overview:
  • Single high-impact editorial PNG (<slug>_sleek_telescopic_stool.png) rendered in Blender Cycles (4.x / 5.x LTS).
  • Showcases the kinetic phyllotactic Telescopic Stool with chamfered radial through-holes and
    brushed dark-titanium snap-fit split links connecting consecutive rings:
      - Hero deployed & active telescopic state(s) normalized to ergonomic 450 mm seating scale,
        paired with its compact nested collapsed state so the full telescopic kinematics read at a glance.
      - Rings shaded in each layer's exact Phylla designer palette color (ColorCombination=%d) with crisp
        36° CAD auto-split mechanical rims and 0.45 mm Cycles micro-bevel highlights.
  • Sleek Contemporary Architectural Pavilion Environment:
      - Honed dark basalt-terrazzo architectural slab floor (1.10 m monolithic grid with 2.5 mm shadow joints)
      - Warm micro-cement travertine feature plane & vertical fluted smoked-walnut acoustic louver screen
        accented by a recessed 3000K linear architectural shadow-gap LED grazing cove
      - Floor-to-ceiling matte-black anodized steel glazing opening onto a minimalist reflecting-pool terrace
        with soft-bokeh sculptural courtyard foliage and crisp natural daylighting

How to use in Blender (4.x / 5.x LTS):
  1. Open Blender -> switch to the 'Scripting' workspace tab (or run: blender -b -P this_script.py).
  2. Click 'Open', select this .py file, and click 'Run Script' (▶).
  3. Renders a single PNG next to this script (or ~/Downloads) and loads it into Blender's Image Editor.
"""

import math
import os
import random
import bpy
import bmesh
from mathutils import Vector, Matrix

# ==============================================================================
# USER CONFIGURATION
# ==============================================================================
PLANT_NAME = %q
PLANT_SLUG = %q

# Include companion telescopic state(s) beside the hero stool to reveal full extended vs. collapsed kinematics:
SHOW_COMPANION_STATES = True
SHOW_STRUTS = %s
IS_DYNEEMA_CORD = %s
RANDOM_SEED = 42

# Render settings (override via env vars for headless / Phylla precision presets)
RENDERING_PRECISION = %q
AUTO_RENDER_IMAGE = os.environ.get("PHYLLA_NO_RENDER", "0") != "1"
RENDER_RESOLUTION_X = int(os.environ.get("PHYLLA_RES_X", "%d"))
RENDER_RESOLUTION_Y = int(os.environ.get("PHYLLA_RES_Y", "%d"))
CYCLES_SAMPLES = int(os.environ.get("PHYLLA_SAMPLES", "%d"))

# ==============================================================================
# PHYLLA TELESCOPIC STOOL KINEMATICS & DIMENSIONS (meters & radians)
# ==============================================================================
STACK_HEIGHT = %d
RADIAL_REPETITIONS = %d
COLOR_COMBINATION = %d
TRANSPARENCY = %.4f
ACTIVE_ROTATION_RATIO = %.6f

EXTENDED_HEIGHT_M = %.6f
COLLAPSED_HEIGHT_M = %.6f
ACTIVE_HEIGHT_M = %.6f
INNER_RADIUS_M = %.6f
OUTER_RADIUS_M = %.6f
JOINT_RADIUS_M = %.6f
LINK_WIRE_RADIUS_M = %.6f
HOLE_THROAT_RADIUS_M = %.6f
HERO_YAW_RAD = %.6f

`,
		plant.Name, plant.N, plant.M, stackHeight, kin.RadialReps, plant.RhombusInsideAngle, plant.RhombusSideLength, activeRatio,
		vase.ColorCombination,
		plant.Name, slug,
		pyBool(showStruts), pyBool(kin.IsDyneemaCord),
		string(precision), resX, resY, cyclesSamples,
		stackHeight, kin.RadialReps, vase.ColorCombination, transparency, activeRatio,
		extendedHeightM, collapsedHeightM, activeHeightM,
		innerRadiusM, outerRadiusM, jointRadiusM, linkWireRadiusM, holeThroatRadiusM, heroYawRad,
	))

	if stackHeight == 1 {
		writePyTelescopicCanonicalMesh(&sb, "RING_SINGLE", singleMesh, minFloorY, normScaleMMToM)
		sb.WriteString("RING_BOTTOM_VERTS, RING_BOTTOM_FACES = RING_SINGLE_VERTS, RING_SINGLE_FACES\n")
		sb.WriteString("RING_MIDDLE_VERTS, RING_MIDDLE_FACES = RING_SINGLE_VERTS, RING_SINGLE_FACES\n")
		sb.WriteString("RING_TOP_VERTS, RING_TOP_FACES = RING_SINGLE_VERTS, RING_SINGLE_FACES\n\n")
	} else {
		writePyTelescopicCanonicalMesh(&sb, "RING_BOTTOM", botMesh, minFloorY, normScaleMMToM)
		writePyTelescopicCanonicalMesh(&sb, "RING_MIDDLE", midMesh, minFloorY, normScaleMMToM)
		writePyTelescopicCanonicalMesh(&sb, "RING_TOP", topMesh, minFloorY, normScaleMMToM)
		sb.WriteString("RING_SINGLE_VERTS, RING_SINGLE_FACES = RING_BOTTOM_VERTS, RING_BOTTOM_FACES\n\n")
	}

	// Canonical link or 2 mm Dyneema cord loop mesh in link-local (a, b, z) coordinates [m];
	// posed in Python with the frame (u = J0->J1, w = outward bisector, n = u x w) at J0.
	sb.WriteString("LINK_VERTS = [\n")
	var linkFaces [][3]int
	linkVIdx := map[[3]int64]int{}
	nLinkVerts := 0
	collectLinkTri := func(v1, v2, v3 [3]float64) {
		var ids [3]int
		for q, v := range [3][3]float64{v1, v2, v3} {
			key := [3]int64{int64(math.Round(v[0] * 1e4)), int64(math.Round(v[1] * 1e4)), int64(math.Round(v[2] * 1e4))}
			idx, ok := linkVIdx[key]
			if !ok {
				idx = nLinkVerts
				linkVIdx[key] = idx
				nLinkVerts++
				sb.WriteString(fmt.Sprintf("    (%.6f, %.6f, %.6f),\n", v[0]*normScaleMMToM, v[1]*normScaleMMToM, v[2]*normScaleMMToM))
			}
			ids[q] = idx
		}
		if ids[0] != ids[1] && ids[1] != ids[2] && ids[2] != ids[0] {
			linkFaces = append(linkFaces, ids)
		}
	}
	if kin.IsDyneemaCord {
		EmitDyneemaCordLoopFacets(linkGeom, collectLinkTri)
	} else {
		EmitSplitLinkFacets(linkGeom, false, collectLinkTri)
	}
	sb.WriteString("]\n\nLINK_FACES = [\n")
	for _, f := range linkFaces {
		sb.WriteString(fmt.Sprintf("    (%d, %d, %d),\n", f[0], f[1], f[2]))
	}
	sb.WriteString("]\n\n")

	sb.WriteString("TELESCOPIC_POSES = {\n")
	writePyTelescopicPoseDict(&sb, "active", poseActive, minFloorY, normScaleMMToM)
	writePyTelescopicPoseDict(&sb, "extended", poseExtended, minFloorY, normScaleMMToM)
	writePyTelescopicPoseDict(&sb, "collapsed", poseCollapsed, minFloorY, normScaleMMToM)
	writePyTelescopicPoseDict(&sb, "mid_twist", poseMidTwist, minFloorY, normScaleMMToM)
	sb.WriteString("}\n\n")

	sb.WriteString(blenderSleekTelescopicStoolEngine)
	return sb.String()
}

const blenderSleekTelescopicStoolEngine = `# ==============================================================================
# BLENDER SLEEK ARCHITECTURAL PAVILION & TELESCOPIC STOOL CYCLES ENGINE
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


def srgb_hex_to_linear_rgba(hex_str, alpha=1.0):
    s = hex_str.strip().lstrip("#")
    if len(s) != 6:
        return (0.85, 0.83, 0.79, alpha)
    rgb = [int(s[i : i + 2], 16) / 255.0 for i in (0, 2, 4)]
    lin = [
        c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4
        for c in rgb
    ]
    return (lin[0], lin[1], lin[2], alpha)


def clear_all_datablocks():
    fresh_scene = bpy.data.scenes.new("__phylla_sleek_telescopic__")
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


def build_clean_cad_mesh(name, verts, faces, sharp_angle_deg=36.0):
    if not verts or not faces:
        return None
    mesh = bpy.data.meshes.new(name)
    mesh.from_pydata(verts, [], faces)
    mesh.update(calc_edges=True)

    if sharp_angle_deg is not None and sharp_angle_deg > 0.0:
        try:
            bm = bmesh.new()
            bm.from_mesh(mesh)
            bm.normal_update()
            thresh = math.radians(sharp_angle_deg)
            sharp_edges = [
                e for e in bm.edges
                if len(e.link_faces) == 2 and e.calc_face_angle(0.0) > thresh
            ]
            if sharp_edges:
                bmesh.ops.split_edges(bm, edges=sharp_edges)
            bm.to_mesh(mesh)
            bm.free()
            mesh.update()
        except Exception:
            pass

    if hasattr(mesh, "shade_smooth"):
        mesh.shade_smooth()
    else:
        for poly in mesh.polygons:
            poly.use_smooth = True
    return mesh


def add_mesh_object(name, verts, faces, collection, material=None, smooth=True, sharp_angle_deg=None):
    if not verts or not faces:
        return None
    if smooth and sharp_angle_deg is not None:
        mesh = build_clean_cad_mesh(name + "_Mesh", verts, faces, sharp_angle_deg=sharp_angle_deg)
    else:
        mesh = bpy.data.meshes.new(name + "_Mesh")
        mesh.from_pydata(verts, [], faces)
        mesh.update(calc_edges=True)
        if smooth:
            if hasattr(mesh, "shade_smooth"):
                mesh.shade_smooth()
            else:
                for poly in mesh.polygons:
                    poly.use_smooth = True
        else:
            if hasattr(mesh, "shade_flat"):
                mesh.shade_flat()

    obj = bpy.data.objects.new(name, mesh)
    collection.objects.link(obj)
    if material is not None:
        obj.data.materials.append(material)
    return obj


def add_beveled_box(name, x0, x1, y0, y1, z0, z1, bev, collection, material, smooth=True):
    b = min(bev, 0.25 * abs(x1 - x0), 0.25 * abs(y1 - y0), 0.25 * abs(z1 - z0))
    verts = [
        (x0 + b, y0 + b, z0), (x1 - b, y0 + b, z0), (x1 - b, y1 - b, z0), (x0 + b, y1 - b, z0),
        (x0, y0, z0 + b), (x1, y0, z0 + b), (x1, y1, z0 + b), (x0, y1, z0 + b),
        (x0, y0, z1 - b), (x1, y0, z1 - b), (x1, y1, z1 - b), (x0, y1, z1 - b),
        (x0 + b, y0 + b, z1), (x1 - b, y0 + b, z1), (x1 - b, y1 - b, z1), (x0 + b, y1 - b, z1),
    ]
    faces = [
        (0, 3, 2, 1),
        (0, 1, 5, 4), (1, 2, 6, 5), (2, 3, 7, 6), (3, 0, 4, 7),
        (4, 5, 9, 8), (5, 6, 10, 9), (6, 7, 11, 10), (7, 4, 8, 11),
        (8, 9, 13, 12), (9, 10, 14, 13), (10, 11, 15, 14), (11, 8, 12, 15),
        (12, 13, 14, 15),
    ]
    return add_mesh_object(name, verts, faces, collection, material=material, smooth=smooth)


def add_cylinder_rod(name, p0, p1, r0, r1, segments, collection, material, cap_ends=False):
    v0 = Vector(p0)
    v1 = Vector(p1)
    axis = v1 - v0
    if axis.length < 1e-6:
        return None
    tang = axis.normalized()
    ref = Vector((0.0, 0.0, 1.0)) if abs(tang.z) < 0.9 else Vector((1.0, 0.0, 0.0))
    nrm = tang.cross(ref).normalized()
    binrm = tang.cross(nrm).normalized()

    verts = []
    faces = []
    for k, (center, rad) in enumerate(((v0, r0), (v1, r1))):
        for s in range(segments):
            ang = 2.0 * math.pi * s / segments
            pt = center + rad * (math.cos(ang) * nrm + math.sin(ang) * binrm)
            verts.append((pt.x, pt.y, pt.z))

    for s in range(segments):
        ns = (s + 1) % segments
        faces.append((s, ns, segments + ns, segments + s))

    if cap_ends:
        c0_idx = len(verts)
        verts.append((v0.x, v0.y, v0.z))
        c1_idx = len(verts)
        verts.append((v1.x, v1.y, v1.z))
        for s in range(segments):
            ns = (s + 1) % segments
            faces.append((c0_idx, ns, s))
            faces.append((c1_idx, segments + s, segments + ns))

    return add_mesh_object(name, verts, faces, collection, material=material, smooth=True, sharp_angle_deg=45.0 if cap_ends else None)


def build_uv_sphere_mesh(name, radius, n_lon=24, n_lat=16):
    verts = [(0.0, 0.0, -radius)]
    for ilat in range(1, n_lat):
        phi = -0.5 * math.pi + math.pi * ilat / n_lat
        cp = math.cos(phi)
        sp = math.sin(phi)
        for ilon in range(n_lon):
            th = 2.0 * math.pi * ilon / n_lon
            verts.append((radius * cp * math.cos(th), radius * cp * math.sin(th), radius * sp))
    top_idx = len(verts)
    verts.append((0.0, 0.0, radius))

    faces = []
    for ilon in range(n_lon):
        nlon = (ilon + 1) % n_lon
        faces.append((0, 1 + nlon, 1 + ilon))
    for ilat in range(n_lat - 2):
        row0 = 1 + ilat * n_lon
        row1 = row0 + n_lon
        for ilon in range(n_lon):
            nlon = (ilon + 1) % n_lon
            faces.append((row0 + ilon, row0 + nlon, row1 + nlon, row1 + ilon))
    last_row = 1 + (n_lat - 2) * n_lon
    for ilon in range(n_lon):
        nlon = (ilon + 1) % n_lon
        faces.append((last_row + ilon, last_row + nlon, top_idx))

    mesh = bpy.data.meshes.new(name)
    mesh.from_pydata(verts, [], faces)
    mesh.update(calc_edges=True)
    if hasattr(mesh, "shade_smooth"):
        mesh.shade_smooth()
    else:
        for poly in mesh.polygons:
            poly.use_smooth = True
    return mesh


# ==============================================================================
# PROCEDURAL SLEEK ARCHITECTURAL & INDUSTRIAL-DESIGN MATERIALS
# ==============================================================================

def create_telescopic_ring_material(color_hex, transparency=0.0):
    mat_name = f"Phylla_SleekRing_{color_hex.lstrip('#')}"
    if mat_name in bpy.data.materials:
        return bpy.data.materials[mat_name]

    mat = bpy.data.materials.new(mat_name)
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (640, 0)

    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (320, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    base_rgba = srgb_hex_to_linear_rgba(color_hex, 1.0)

    # Subtle micro-bead matte industrial-design polymer / ceramic-composite variation
    tex_coord = nodes.new("ShaderNodeTexCoord")
    tex_coord.location = (-560, 0)

    noise_fine = nodes.new("ShaderNodeTexNoise")
    noise_fine.location = (-320, -140)
    set_socket(noise_fine, "Scale", 420.0)
    set_socket(noise_fine, "Detail", 4.0)
    set_socket(noise_fine, "Roughness", 0.55)
    links.new(tex_coord.outputs["Object"], noise_fine.inputs["Vector"])

    # Slight tonal warmth & tactile satin roughness
    mix_col = nodes.new("ShaderNodeMix")
    mix_col.data_type = "RGBA"
    mix_col.location = (60, 140)
    set_socket(mix_col, "Factor", 0.04)
    dark_rgba = (base_rgba[0] * 0.90, base_rgba[1] * 0.90, base_rgba[2] * 0.90, 1.0)
    if "A" in mix_col.inputs and "B" in mix_col.inputs:
        mix_col.inputs["A"].default_value = base_rgba
        mix_col.inputs["B"].default_value = dark_rgba
    links.new(noise_fine.outputs["Fac"], mix_col.inputs["Factor"])
    if "Result" in mix_col.outputs:
        links.new(mix_col.outputs["Result"], bsdf.inputs["Base Color"])
    else:
        set_socket(bsdf, "Base Color", base_rgba)

    set_socket(bsdf, "Metallic", 0.0)
    set_socket(bsdf, "IOR", 1.51)
    set_socket(bsdf, ("Specular IOR Level", "Specular"), 0.54)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.16)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.20)

    if transparency > 0.01:
        # Sleek frosted architectural polycarbonate / resin when Transparency slider > 0
        set_socket(bsdf, ("Transmission Weight", "Transmission"), min(0.92, transparency))
        set_socket(bsdf, "Roughness", 0.12 + 0.14 * (1.0 - transparency))
    else:
        set_socket(bsdf, "Roughness", 0.25)

    bevel = nodes.new("ShaderNodeBevel")
    bevel.location = (-120, -300)
    bevel.samples = 4
    set_socket(bevel, "Radius", 0.00042)

    bump = nodes.new("ShaderNodeBump")
    bump.location = (100, -220)
    set_socket(bump, "Strength", 0.022)
    set_socket(bump, "Distance", 0.0004)
    links.new(noise_fine.outputs["Fac"], bump.inputs["Height"])
    links.new(bevel.outputs["Normal"], bump.inputs["Normal"])
    links.new(bump.outputs["Normal"], bsdf.inputs["Normal"])

    return mat


def create_brushed_titanium_strut_material():
    mat = bpy.data.materials.new("Phylla_Brushed_Dark_Titanium")
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (420, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (140, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    # Anodized dark titanium / gunmetal (#2b3a4a)
    set_socket(bsdf, "Base Color", (0.052, 0.074, 0.102, 1.0))
    set_socket(bsdf, "Metallic", 0.94)
    set_socket(bsdf, "Roughness", 0.23)
    set_socket(bsdf, "Anisotropic", 0.45)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.12)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.15)
    return mat


def create_braided_dyneema_cord_material():
    mat = bpy.data.materials.new("Phylla_Braided_Dyneema_Cord")
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (420, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (140, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    # Matte braided silver-grey UHMWPE Dyneema cord (#dce4ec)
    set_socket(bsdf, "Base Color", srgb_hex_to_linear_rgba("#dce4ec", 1.0))
    set_socket(bsdf, "Metallic", 0.04)
    set_socket(bsdf, "Roughness", 0.56)
    set_socket(bsdf, ("Sheen Weight", "Sheen"), 0.28)
    return mat


def create_champagne_brass_ball_material():
    mat = bpy.data.materials.new("Phylla_Machined_Champagne_Brass")
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (420, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (140, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    # Precision CNC-turned warm champagne gold-brass (#d99b26)
    set_socket(bsdf, "Base Color", (0.76, 0.53, 0.18, 1.0))
    set_socket(bsdf, "Metallic", 0.97)
    set_socket(bsdf, "Roughness", 0.17)
    set_socket(bsdf, "Anisotropic", 0.28)
    return mat


def create_honed_basalt_terrazzo_material():
    mat = bpy.data.materials.new("Sleek_Honed_Basalt_Terrazzo")
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (700, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (400, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    tc.location = (-640, 0)

    noise_cloud = nodes.new("ShaderNodeTexNoise")
    noise_cloud.location = (-380, 160)
    set_socket(noise_cloud, "Scale", 3.6)
    set_socket(noise_cloud, "Detail", 6.0)
    set_socket(noise_cloud, "Roughness", 0.62)
    links.new(tc.outputs["Object"], noise_cloud.inputs["Vector"])

    vor = nodes.new("ShaderNodeTexVoronoi")
    vor.location = (-380, -100)
    set_socket(vor, "Scale", 95.0)
    set_socket(vor, "Randomness", 0.88)
    links.new(tc.outputs["Object"], vor.inputs["Vector"])

    ramp_chip = nodes.new("ShaderNodeValToRGB")
    ramp_chip.location = (-120, -80)
    ramp_chip.color_ramp.elements[0].position = 0.0
    ramp_chip.color_ramp.elements[0].color = (0.145, 0.148, 0.155, 1.0)
    ramp_chip.color_ramp.elements[1].position = 0.34
    ramp_chip.color_ramp.elements[1].color = (0.048, 0.050, 0.055, 1.0)
    dist_out = vor.outputs["Distance"] if "Distance" in vor.outputs else vor.outputs[0]
    links.new(dist_out, ramp_chip.inputs["Fac"])

    mix_stone = nodes.new("ShaderNodeMix")
    mix_stone.data_type = "RGBA"
    mix_stone.location = (140, 120)
    links.new(noise_cloud.outputs["Fac"], mix_stone.inputs["Factor"])
    if "A" in mix_stone.inputs and "B" in mix_stone.inputs:
        links.new(ramp_chip.outputs["Color"], mix_stone.inputs["A"])
        mix_stone.inputs["B"].default_value = (0.068, 0.070, 0.076, 1.0)
    if "Result" in mix_stone.outputs:
        links.new(mix_stone.outputs["Result"], bsdf.inputs["Base Color"])

    # Satin honed architectural concrete-basalt sheen for grounded floor reflections
    ramp_rough = nodes.new("ShaderNodeValToRGB")
    ramp_rough.location = (120, -140)
    ramp_rough.color_ramp.elements[0].position = 0.2
    ramp_rough.color_ramp.elements[0].color = (0.21, 0.21, 0.21, 1.0)
    ramp_rough.color_ramp.elements[1].position = 0.8
    ramp_rough.color_ramp.elements[1].color = (0.32, 0.32, 0.32, 1.0)
    links.new(noise_cloud.outputs["Fac"], ramp_rough.inputs["Fac"])
    links.new(ramp_rough.outputs["Color"], bsdf.inputs["Roughness"])

    set_socket(bsdf, "IOR", 1.52)
    set_socket(bsdf, ("Specular IOR Level", "Specular"), 0.55)

    bump = nodes.new("ShaderNodeBump")
    bump.location = (160, -300)
    set_socket(bump, "Strength", 0.025)
    set_socket(bump, "Distance", 0.0008)
    links.new(noise_cloud.outputs["Fac"], bump.inputs["Height"])
    links.new(bump.outputs["Normal"], bsdf.inputs["Normal"])
    return mat


def create_warm_microcement_wall_material():
    mat = bpy.data.materials.new("Sleek_Warm_Travertine_Microcement")
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (560, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (280, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    tc.location = (-480, 0)
    noise = nodes.new("ShaderNodeTexNoise")
    noise.location = (-240, 60)
    set_socket(noise, "Scale", 4.5)
    set_socket(noise, "Detail", 7.0)
    set_socket(noise, "Roughness", 0.65)
    links.new(tc.outputs["Object"], noise.inputs["Vector"])

    ramp = nodes.new("ShaderNodeValToRGB")
    ramp.location = (0, 100)
    ramp.color_ramp.elements[0].position = 0.22
    ramp.color_ramp.elements[0].color = (0.48, 0.45, 0.41, 1.0)
    ramp.color_ramp.elements[1].position = 0.80
    ramp.color_ramp.elements[1].color = (0.58, 0.55, 0.50, 1.0)
    links.new(noise.outputs["Fac"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])

    set_socket(bsdf, "Roughness", 0.72)
    bump = nodes.new("ShaderNodeBump")
    bump.location = (40, -140)
    set_socket(bump, "Strength", 0.035)
    set_socket(bump, "Distance", 0.001)
    links.new(noise.outputs["Fac"], bump.inputs["Height"])
    links.new(bump.outputs["Normal"], bsdf.inputs["Normal"])
    return mat


def create_smoked_walnut_slat_material():
    mat = bpy.data.materials.new("Sleek_Smoked_Walnut_Louvers")
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (560, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (280, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    tc.location = (-520, 0)
    mapping = nodes.new("ShaderNodeMapping")
    mapping.location = (-340, 0)
    set_socket(mapping, "Scale", (18.0, 18.0, 2.2))
    links.new(tc.outputs["Object"], mapping.inputs["Vector"])

    noise = nodes.new("ShaderNodeTexNoise")
    noise.location = (-140, 80)
    set_socket(noise, "Scale", 6.5)
    set_socket(noise, "Detail", 6.0)
    links.new(mapping.outputs["Vector"], noise.inputs["Vector"])

    ramp = nodes.new("ShaderNodeValToRGB")
    ramp.location = (50, 100)
    ramp.color_ramp.elements[0].position = 0.25
    ramp.color_ramp.elements[0].color = (0.048, 0.030, 0.020, 1.0)
    ramp.color_ramp.elements[1].position = 0.78
    ramp.color_ramp.elements[1].color = (0.105, 0.068, 0.044, 1.0)
    links.new(noise.outputs["Fac"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])

    set_socket(bsdf, "Roughness", 0.36)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.08)
    return mat


def create_simple_pbr_material(name, base_rgba, metallic=0.0, roughness=0.4, transmission=0.0, ior=1.5, emission_rgba=None, emission_strength=0.0):
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (360, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (80, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    set_socket(bsdf, "Base Color", base_rgba)
    set_socket(bsdf, "Metallic", metallic)
    set_socket(bsdf, "Roughness", roughness)
    set_socket(bsdf, "IOR", ior)
    if transmission > 0.0:
        set_socket(bsdf, ("Transmission Weight", "Transmission"), transmission)
    if emission_rgba is not None and emission_strength > 0.0:
        set_socket(bsdf, ("Emission Color", "Emission"), emission_rgba)
        set_socket(bsdf, "Emission Strength", emission_strength)
    return mat


# ==============================================================================
# TELESCOPIC STOOL ASSEMBLY BUILDER (RINGS WITH RADIAL HOLES + SNAP-FIT SPLIT LINKS)
# ==============================================================================

def build_telescopic_stool_assembly(prefix, pose_key, base_xy, yaw_rad, col_target, mesh_bank, mat_titanium, mat_brass):
    pose = TELESCOPIC_POSES.get(pose_key)
    if not pose:
        return None

    parent_empty = bpy.data.objects.new(f"{prefix}_Root", None)
    parent_empty.location = (base_xy[0], base_xy[1], 0.0)
    parent_empty.rotation_euler = (0.0, 0.0, yaw_rad)
    col_target.objects.link(parent_empty)

    # 1. Stacked wave rings with chamfered radial link holes
    for layer in pose["layers"]:
        r_idx = layer["ring_index"]
        m_kind = layer["mesh"]
        ring_mesh = mesh_bank.get(m_kind) or mesh_bank.get("bottom")
        if ring_mesh is None:
            continue

        ring_mat = create_telescopic_ring_material(layer["color_hex"], TRANSPARENCY)
        obj = bpy.data.objects.new(f"{prefix}_Ring_h{r_idx:02d}", ring_mesh)
        col_target.objects.link(obj)
        if not obj.data.materials:
            obj.data.materials.append(ring_mat)
        obj.material_slots[0].link = "OBJECT"
        obj.material_slots[0].material = ring_mat

        obj.parent = parent_empty
        obj.location = (0.0, 0.0, layer["dz_m"])
        obj.rotation_euler = (0.0, 0.0, layer["rot_z_rad"])

    # 2. Snap-fit split links or braided Dyneema cords (with inside simple knot at J1) threaded through radial ring holes
    if SHOW_STRUTS and pose["struts"]:
        cord_mat = mesh_bank.get("dyneema_mat")
        link_mesh = mesh_bank.get("link")
        for st in pose["struts"]:
            h_idx = st["layer"]
            rep_idx = st["rep"]
            cord_paths = st.get("cord_paths")
            if IS_DYNEEMA_CORD and cord_paths:
                curve_data = bpy.data.curves.new(f"{prefix}_DyneemaCord_h{h_idx:02d}_r{rep_idx}_Curve", type="CURVE")
                curve_data.dimensions = "3D"
                curve_data.bevel_depth = LINK_WIRE_RADIUS_M
                curve_data.bevel_resolution = 4
                if hasattr(curve_data, "use_fill_caps"):
                    curve_data.use_fill_caps = True
                for pts in cord_paths:
                    if len(pts) < 2:
                        continue
                    sp = curve_data.splines.new("NURBS")
                    sp.points.add(len(pts) - 1)
                    for pi, (px, py, pz) in enumerate(pts):
                        sp.points[pi].co = (px, py, pz, 1.0)
                    sp.use_endpoint_u = True
                    sp.order_u = min(4, len(pts))
                    sp.resolution_u = 6
                if cord_mat is not None:
                    curve_data.materials.append(cord_mat)
                c_obj = bpy.data.objects.new(f"{prefix}_DyneemaCord_h{h_idx:02d}_r{rep_idx}", curve_data)
                col_target.objects.link(c_obj)
                c_obj.parent = parent_empty
                continue
            if link_mesh is None:
                continue
            p0 = Vector(st["j0"])
            p1 = Vector(st["j1"])
            u = p1 - p0
            if u.length < 1e-9:
                continue
            u.normalize()
            w = Vector(st["w"])
            w = w - u * w.dot(u)
            if w.length < 1e-9:
                continue
            w.normalize()
            n = u.cross(w)
            l_obj = bpy.data.objects.new(f"{prefix}_SplitLink_h{h_idx:02d}_r{rep_idx}", link_mesh)
            col_target.objects.link(l_obj)
            l_obj.parent = parent_empty
            l_obj.matrix_basis = Matrix((
                (u.x, w.x, n.x, p0.x),
                (u.y, w.y, n.y, p0.y),
                (u.z, w.z, n.z, p0.z),
                (0.0, 0.0, 0.0, 1.0),
            ))

    return parent_empty


def populate_telescopic_stools(col_stools):
    mesh_bank = {
        "bottom": build_clean_cad_mesh("Canonical_Bottom_Ring", RING_BOTTOM_VERTS, RING_BOTTOM_FACES, sharp_angle_deg=36.0),
        "middle": build_clean_cad_mesh("Canonical_Middle_Ring", RING_MIDDLE_VERTS, RING_MIDDLE_FACES, sharp_angle_deg=36.0),
        "top": build_clean_cad_mesh("Canonical_Top_Ring", RING_TOP_VERTS, RING_TOP_FACES, sharp_angle_deg=36.0),
        "single": build_clean_cad_mesh("Canonical_Single_Ring", RING_SINGLE_VERTS, RING_SINGLE_FACES, sharp_angle_deg=36.0),
        "link": build_clean_cad_mesh("Canonical_Split_Link", LINK_VERTS, LINK_FACES, sharp_angle_deg=60.0),
    }

    mat_titanium = create_brushed_titanium_strut_material()
    mat_brass = create_champagne_brass_ball_material()
    mesh_bank["dyneema_mat"] = create_braided_dyneema_cord_material()
    if mesh_bank["link"] is not None:
        mesh_bank["link"].materials.append(mat_titanium)

    if not SHOW_COMPANION_STATES or STACK_HEIGHT <= 1:
        hero_pose = "extended" if ACTIVE_ROTATION_RATIO < 0.02 else "active"
        build_telescopic_stool_assembly(
            "TelescopicStool_Hero",
            hero_pose,
            (0.0, 0.0),
            HERO_YAW_RAD,
            col_stools,
            mesh_bank,
            mat_titanium,
            mat_brass,
        )
        return (-0.02, 0.0)

    # Curated non-overlapping golden-triangle ensemble showcasing the 3 telescopic phases:
    #   • Front-Left:  Hero primary stool (deployed 450 mm when r~0/1, or exact live user slider ratio)
    #   • Front-Right: Compact nested collapsed state (r=0.0)
    #   • Center-Back: Mid-deployment sequential helical transition (r=0.48, or extended reference when slider active)
    sep = max(2.55 * OUTER_RADIUS_M, 0.38)
    if 0.05 <= ACTIVE_ROTATION_RATIO <= 0.95:
        hero_xy = (-0.64 * sep, -0.06)
        build_telescopic_stool_assembly(
            "TelescopicStool_01_ActiveHero",
            "active",
            hero_xy,
            HERO_YAW_RAD,
            col_stools,
            mesh_bank,
            mat_titanium,
            mat_brass,
        )
        build_telescopic_stool_assembly(
            "TelescopicStool_02_CollapsedCompanion",
            "collapsed",
            (0.68 * sep, -0.22),
            HERO_YAW_RAD + 0.62,
            col_stools,
            mesh_bank,
            mat_titanium,
            mat_brass,
        )
        build_telescopic_stool_assembly(
            "TelescopicStool_03_ExtendedReference",
            "extended",
            (0.16 * sep, 0.56),
            HERO_YAW_RAD - 0.44,
            col_stools,
            mesh_bank,
            mat_titanium,
            mat_brass,
        )
        return hero_xy
    else:
        hero_xy = (-0.64 * sep, -0.06)
        primary_pose = "active" if ACTIVE_ROTATION_RATIO > 0.95 else "extended"
        secondary_pose = "collapsed" if ACTIVE_ROTATION_RATIO > 0.95 else "active"
        build_telescopic_stool_assembly(
            "TelescopicStool_01_ExtendedHero",
            primary_pose,
            hero_xy,
            HERO_YAW_RAD,
            col_stools,
            mesh_bank,
            mat_titanium,
            mat_brass,
        )
        build_telescopic_stool_assembly(
            "TelescopicStool_02_CollapsedCompanion",
            secondary_pose,
            (0.68 * sep, -0.22),
            HERO_YAW_RAD + 0.58,
            col_stools,
            mesh_bank,
            mat_titanium,
            mat_brass,
        )
        build_telescopic_stool_assembly(
            "TelescopicStool_03_MidHelicalAccent",
            "mid_twist",
            (0.14 * sep, 0.56),
            HERO_YAW_RAD + 1.05,
            col_stools,
            mesh_bank,
            mat_titanium,
            mat_brass,
        )
        return hero_xy


# ==============================================================================
# SLEEK CONTEMPORARY ARCHITECTURAL PAVILION ENVIRONMENT
# ==============================================================================

def build_courtyard_terrace_outside_glazing(win_x0, win_x1, wall_y, col_props):
    rng = random.Random(RANDOM_SEED)

    travertine_mat = create_simple_pbr_material("Courtyard_Travertine_Deck", (0.56, 0.52, 0.46, 1.0), roughness=0.68)
    water_mat = create_simple_pbr_material("Courtyard_Reflecting_Pool", (0.018, 0.026, 0.030, 1.0), metallic=0.0, roughness=0.03, ior=1.333)
    garden_wall_mat = create_simple_pbr_material("Courtyard_Sunlit_Limestone", (0.64, 0.60, 0.54, 1.0), roughness=0.76)
    bark_mat = create_simple_pbr_material("Courtyard_Sculptural_Bark", (0.14, 0.11, 0.09, 1.0), roughness=0.74)
    leaf_olive_mat = create_simple_pbr_material("Courtyard_Olive_Foliage", (0.13, 0.20, 0.11, 1.0), roughness=0.44)
    leaf_bright_mat = create_simple_pbr_material("Courtyard_Sunlit_Leaf", (0.24, 0.34, 0.16, 1.0), roughness=0.38)

    # Exterior flush travertine terrace & shallow dark architectural reflecting pool
    add_beveled_box("Courtyard_Terrace_Apron", win_x0 - 0.6, win_x1 + 1.8, wall_y, wall_y + 1.05, -0.04, -0.004, 0.004, col_props, travertine_mat)
    add_beveled_box("Courtyard_Reflecting_Pool_Basin", win_x0 - 0.4, win_x1 + 1.8, wall_y + 1.05, wall_y + 2.75, -0.08, -0.012, 0.003, col_props, water_mat)
    add_beveled_box("Courtyard_Far_Walkway", win_x0 - 0.6, win_x1 + 1.8, wall_y + 2.75, wall_y + 3.65, -0.04, 0.02, 0.005, col_props, travertine_mat)
    add_beveled_box("Courtyard_Sunlit_Garden_Wall", win_x0 - 1.0, win_x1 + 2.2, wall_y + 3.65, wall_y + 3.85, -0.04, 2.55, 0.01, col_props, garden_wall_mat)

    # Minimalist architectural bamboo grove (slender segmented culms + delicate pointed leaf blades in soft bokeh)
    grove_base = Vector((win_x0 + 0.42 * (win_x1 - win_x0), wall_y + 1.32, -0.01))
    add_beveled_box("Courtyard_Planter_Island", grove_base.x - 0.56, grove_base.x + 0.66, grove_base.y - 0.28, grove_base.y + 0.28, -0.05, 0.045, 0.010, col_props, travertine_mat)

    culm_mat = create_simple_pbr_material("Courtyard_Bamboo_Culm", (0.14, 0.19, 0.10, 1.0), roughness=0.34)
    node_ring_mat = create_simple_pbr_material("Courtyard_Bamboo_Node", (0.22, 0.25, 0.15, 1.0), roughness=0.48)

    leaf_verts = [
        (0.0, 0.0, 0.0),
        (0.042, 0.009, 0.006),
        (0.115, 0.0, -0.010),
        (0.042, -0.009, 0.006),
    ]
    leaf_faces = [(0, 1, 2, 3)]
    blade_mesh = bpy.data.meshes.new("Courtyard_Bamboo_Blade_Mesh")
    blade_mesh.from_pydata(leaf_verts, [], leaf_faces)
    blade_mesh.update(calc_edges=True)
    if hasattr(blade_mesh, "shade_smooth"):
        blade_mesh.shade_smooth()
    blade_mesh.materials.append(leaf_bright_mat)

    culm_specs = [
        (-0.38, -0.06, 0.014, 0.04, -0.03),
        (-0.18,  0.07, 0.016, -0.03, 0.04),
        (-0.02, -0.04, 0.013, 0.05,  0.02),
        ( 0.16,  0.06, 0.015, -0.04, -0.02),
        ( 0.34, -0.03, 0.014, 0.03,  0.03),
        ( 0.50,  0.05, 0.012, -0.05, 0.02),
    ]
    blade_idx = 0
    for c_i, (ox, oy, rad, lean_x, lean_y) in enumerate(culm_specs):
        p_bot = grove_base + Vector((ox, oy, 0.03))
        p_top = grove_base + Vector((ox + lean_x * 2.2, oy + lean_y * 2.2, 2.25))
        add_cylinder_rod(f"Courtyard_Bamboo_Culm_{c_i}", p_bot, p_top, rad, rad * 0.72, 12, col_props, culm_mat)

        for n_k in range(1, 8):
            t_n = n_k / 8.0
            node_pt = p_bot.lerp(p_top, t_n)
            add_cylinder_rod(
                f"Courtyard_Bamboo_Node_{c_i}_{n_k}",
                node_pt - Vector((0.0, 0.0, 0.003)),
                node_pt + Vector((0.0, 0.0, 0.003)),
                rad * 1.12, rad * 1.12, 12, col_props, node_ring_mat,
            )
            if 0.16 <= node_pt.z <= 1.45:
                for _ in range(9):
                    b_obj = bpy.data.objects.new(f"Courtyard_Bamboo_Leaf_{blade_idx}", blade_mesh)
                    b_obj.location = node_pt + Vector((rng.uniform(-0.02, 0.02), rng.uniform(-0.02, 0.02), rng.uniform(-0.015, 0.03)))
                    s_len = rng.uniform(0.85, 1.45)
                    b_obj.scale = (s_len, rng.uniform(0.85, 1.30), 1.0)
                    b_obj.rotation_euler = (
                        rng.uniform(-0.45, 0.45),
                        rng.uniform(-0.35, 0.55),
                        rng.uniform(0.0, 2.0 * math.pi),
                    )
                    col_props.objects.link(b_obj)
                    b_obj.material_slots[0].link = "OBJECT"
                    b_obj.material_slots[0].material = leaf_bright_mat if rng.random() > 0.42 else leaf_olive_mat
                    blade_idx += 1


def build_sleek_architectural_pavilion(col_arch, col_props):
    basalt_mat = create_honed_basalt_terrazzo_material()
    grout_mat = create_simple_pbr_material("Sleek_Recessed_ShadowJoint", (0.018, 0.019, 0.022, 1.0), roughness=0.85)
    microcement_mat = create_warm_microcement_wall_material()
    walnut_slat_mat = create_smoked_walnut_slat_material()
    black_steel_mat = create_simple_pbr_material("Sleek_Anodized_Black_Steel", (0.022, 0.023, 0.026, 1.0), metallic=0.88, roughness=0.26)
    brushed_alu_mat = create_simple_pbr_material("Sleek_Brushed_Champagne_Titanium", (0.54, 0.52, 0.49, 1.0), metallic=0.92, roughness=0.22)
    arch_glass_mat = create_simple_pbr_material("Sleek_Architectural_Glazing", (0.94, 0.97, 0.98, 1.0), roughness=0.015, transmission=0.95, ior=1.51)
    smoked_glass_mat = create_simple_pbr_material("Sleek_Smoked_Lounge_Glass", (0.14, 0.16, 0.18, 1.0), roughness=0.04, transmission=0.84, ior=1.52)
    cove_led_mat = create_simple_pbr_material(
        "Sleek_Warm_3000K_Cove_LED",
        (1.0, 0.90, 0.74, 1.0),
        roughness=0.2,
        emission_rgba=(1.0, 0.86, 0.64, 1.0),
        emission_strength=11.0,
    )
    ceramic_matte_mat = create_simple_pbr_material("Sleek_Charcoal_Ceramic", (0.045, 0.046, 0.050, 1.0), roughness=0.34)
    linen_book_mat = create_simple_pbr_material("Sleek_Linen_Monograph", (0.76, 0.73, 0.67, 1.0), roughness=0.78)

    # 1. Monolithic 1.10 m x 1.10 m Honed Basalt-Terrazzo Slab Grid with 2.5 mm architectural shadow joints
    add_beveled_box("Floor_ShadowJoint_Subbase", -6.5, 6.5, -6.5, 6.5, -0.055, -0.0022, 0.001, col_arch, grout_mat, smooth=False)
    slab_pitch = 1.10
    joint_half = 0.0014
    for ix in range(-4, 4):
        for iy in range(-4, 3):
            sx0 = ix * slab_pitch + joint_half
            sx1 = (ix + 1) * slab_pitch - joint_half
            sy0 = iy * slab_pitch + joint_half
            sy1 = (iy + 1) * slab_pitch - joint_half
            add_beveled_box(
                f"Floor_BasaltSlab_{ix}_{iy}",
                sx0, sx1, sy0, sy1,
                -0.020, 0.0,
                0.0012, col_arch, basalt_mat, smooth=True,
            )

    # 2. Rear Architectural Backdrop at Y = +1.36 m:
    #    - Left (-2.80 .. -0.86): Fluted Smoked-Walnut Vertical Acoustic Louver Screen
    #    - Cove (-0.86 .. -0.81): Recessed Warm 3000K Vertical Linear Grazing Reveal
    #    - Center (-0.81 .. +0.34): Smooth Warm Travertine Micro-Cement Feature Wall (14 mm floating shadow-gap base)
    #    - Right (+0.34 .. +2.55): Floor-to-Ceiling Slim Matte-Black Steel Courtyard Glazing
    wall_y = 1.36
    ceil_z = 2.85

    # Ceiling soffit plane (keeps interior realistic bounce & prevents stray sky leaks)
    add_beveled_box("Arch_Ceiling_Soffit", -4.8, 4.8, -4.2, wall_y + 0.25, ceil_z, ceil_z + 0.14, 0.005, col_arch, microcement_mat)

    # Dark recessed shadow-gap backing behind wall & slats
    add_beveled_box("Arch_ShadowGap_Backing", -3.10, 0.36, wall_y + 0.035, wall_y + 0.14, 0.0, ceil_z, 0.002, col_arch, grout_mat, smooth=False)

    # Smooth Warm Micro-Cement Feature Plane (floating 14 mm above basalt floor for crisp negative shadow reveal)
    add_beveled_box("Arch_Microcement_Feature_Wall", -0.81, 0.34, wall_y - 0.02, wall_y + 0.04, 0.014, ceil_z - 0.02, 0.003, col_arch, microcement_mat)

    # Recessed 3000K vertical linear LED cove reveal grazing the micro-cement & walnut slats
    add_beveled_box("Arch_Vertical_LED_Cove_Strip", -0.845, -0.822, wall_y + 0.012, wall_y + 0.026, 0.03, ceil_z - 0.06, 0.001, col_arch, cove_led_mat)

    # Fluted Smoked-Walnut Acoustic Louver Screen (-2.55 .. -0.86)
    slat_x_start = -2.50
    slat_x_end = -0.87
    n_slats = 24
    slat_pitch = (slat_x_end - slat_x_start) / n_slats
    slat_w = slat_pitch * 0.58
    for i in range(n_slats):
        lx0 = slat_x_start + i * slat_pitch
        add_beveled_box(
            f"Arch_Walnut_Louver_{i:02d}",
            lx0, lx0 + slat_w,
            wall_y - 0.022, wall_y + 0.032,
            0.014, ceil_z - 0.02,
            0.0022, col_arch, walnut_slat_mat,
        )

    # Left perpendicular return wall so wide reflections see warm architecture
    add_beveled_box("Arch_Left_Return_Wall", -3.10, -2.55, -3.5, wall_y + 0.10, 0.014, ceil_z, 0.004, col_arch, microcement_mat)

    # 3. Floor-to-Ceiling Slim Anodized Black Steel Glazing (X in [+0.34 .. +2.54])
    win_x0, win_x1 = 0.34, 2.54
    frame_d = 0.036
    frame_w = 0.026
    add_beveled_box("Glazing_Frame_Bottom", win_x0, win_x1, wall_y - frame_d, wall_y + frame_d, 0.0, 0.022, 0.002, col_arch, black_steel_mat)
    add_beveled_box("Glazing_Frame_Top", win_x0, win_x1, wall_y - frame_d, wall_y + frame_d, ceil_z - 0.035, ceil_z, 0.002, col_arch, black_steel_mat)
    add_beveled_box("Glazing_Frame_Left", win_x0, win_x0 + frame_w, wall_y - frame_d, wall_y + frame_d, 0.022, ceil_z - 0.035, 0.002, col_arch, black_steel_mat)
    add_beveled_box("Glazing_Frame_Right", win_x1 - frame_w, win_x1, wall_y - frame_d, wall_y + frame_d, 0.022, ceil_z - 0.035, 0.002, col_arch, black_steel_mat)

    # Ultra-slim architectural mullions (open casement view onto sunlit courtyard reflecting pool & tree)
    mullion_x = win_x0 + 0.72
    transom_z = 1.62
    add_beveled_box("Glazing_Mullion_V1", mullion_x - 0.011, mullion_x + 0.011, wall_y - 0.024, wall_y + 0.024, 0.022, ceil_z - 0.035, 0.0018, col_arch, black_steel_mat)
    add_beveled_box("Glazing_Transom_H1", win_x0 + frame_w, win_x1 - frame_w, wall_y - 0.022, wall_y + 0.022, transom_z - 0.010, transom_z + 0.010, 0.0018, col_arch, black_steel_mat)
    # Narrow fixed side-pane architectural glass only on right bay so main casement has zero refractive haze
    add_beveled_box("Glazing_SideBay_Glass", mullion_x + 0.011, win_x1 - frame_w, wall_y - 0.003, wall_y + 0.003, 0.022, transom_z - 0.010, 0.0004, col_arch, arch_glass_mat)

    # Far right solid pier framing the glazing
    add_beveled_box("Arch_Right_Limestone_Pier", win_x1, 3.80, wall_y - 0.04, wall_y + 0.14, 0.014, ceil_z, 0.004, col_arch, microcement_mat)

    # Courtyard reflecting pool & sculptural tree outside the glazing
    build_courtyard_terrace_outside_glazing(win_x0, win_x1, wall_y + frame_d, col_props)

    # 4. Sleek Minimalist Low Architectural Bench / Console (back-left, height 0.36 m, anchoring scale)
    bx0, bx1 = -1.48, -0.36
    by0, by1 = 0.84, 1.18
    bz_top = 0.355
    add_beveled_box("Prop_SleekBench_WalnutDeck", bx0, bx1, by0, by1, bz_top - 0.026, bz_top, 0.003, col_props, walnut_slat_mat)
    add_beveled_box("Prop_SleekBench_TitaniumTrim", bx0 - 0.003, bx1 + 0.003, by0 - 0.003, by1 + 0.003, bz_top - 0.034, bz_top - 0.025, 0.0015, col_props, brushed_alu_mat)
    add_beveled_box("Prop_SleekBench_BladeLeg_L", bx0 + 0.09, bx0 + 0.106, by0 + 0.04, by1 - 0.04, 0.0, bz_top - 0.034, 0.0015, col_props, black_steel_mat)
    add_beveled_box("Prop_SleekBench_BladeLeg_R", bx1 - 0.106, bx1 - 0.09, by0 + 0.04, by1 - 0.04, 0.0, bz_top - 0.034, 0.0015, col_props, black_steel_mat)

    # Minimalist architectural monograph & matte ceramic vessel on the bench
    add_beveled_box("Prop_Design_Monograph", bx1 - 0.38, bx1 - 0.12, by0 + 0.07, by1 - 0.08, bz_top, bz_top + 0.024, 0.002, col_props, linen_book_mat)
    add_cylinder_rod("Prop_Matte_Ceramic_Vessel", (bx1 - 0.25, 0.5 * (by0 + by1), bz_top + 0.024), (bx1 - 0.25, 0.5 * (by0 + by1), bz_top + 0.135), 0.042, 0.034, 28, col_props, ceramic_matte_mat, cap_ends=True)

    # 5. Subtle Foreground-Right Sleek Smoked-Glass & Brushed-Titanium Lounge Table Corner (soft foreground bokeh depth)
    tx0, tx1 = 0.56, 1.48
    ty0, ty1 = -1.58, -0.76
    tz_top = 0.33
    add_beveled_box("Prop_Foreground_SmokedGlass_Top", tx0, tx1, ty0, ty1, tz_top - 0.014, tz_top, 0.002, col_props, smoked_glass_mat)
    add_beveled_box("Prop_Foreground_Titanium_FrameL", tx0 - 0.005, tx0 + 0.005, ty0, ty1, tz_top - 0.020, tz_top - 0.002, 0.0015, col_props, brushed_alu_mat)
    add_beveled_box("Prop_Foreground_Titanium_FrameB", tx0, tx1, ty1 - 0.005, ty1 + 0.005, tz_top - 0.020, tz_top - 0.002, 0.0015, col_props, brushed_alu_mat)
    add_cylinder_rod("Prop_Foreground_Titanium_Leg", (tx0 + 0.032, ty1 - 0.032, 0.0), (tx0 + 0.032, ty1 - 0.032, tz_top - 0.018), 0.0095, 0.0095, 16, col_props, brushed_alu_mat)

    return {
        "win_center": (0.5 * (win_x0 + win_x1), wall_y + 0.06, 1.35),
        "win_size": (win_x1 - win_x0, 2.35),
        "cove_center": (-0.83, wall_y - 0.04, 1.15),
    }


# ==============================================================================
# ARCHITECTURAL DAYLIGHTING & EDITORIAL 60MM PRODUCT CAMERA
# ==============================================================================

def setup_sleek_pavilion_lighting(col_lights, info):
    world = bpy.data.worlds.new("Sleek_Pavilion_Daylight_World")
    nt = ensure_node_tree(world)
    nodes = nt.nodes
    links = nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputWorld")
    out.location = (320, 0)
    bg = nodes.new("ShaderNodeBackground")
    bg.location = (100, 0)
    links.new(bg.outputs["Background"], out.inputs["Surface"])

    # Clean architectural courtyard sky illumination
    set_socket(bg, "Color", (0.86, 0.89, 0.92, 1.0))
    set_socket(bg, "Strength", 1.35)

    # 1. Courtyard Glazing Daylight Fill (invisible to camera rays so courtyard pool & foliage shine straight through!)
    win_loc = Vector((info["win_center"][0], info["win_center"][1] - 0.10, info["win_center"][2]))
    win_target = Vector((-0.06, -0.06, 0.24))
    portal = bpy.data.lights.new("Glazing_Daylight_Portal", type="AREA")
    portal.shape = "RECTANGLE"
    portal.size = info["win_size"][0] * 0.90
    portal.size_y = info["win_size"][1] * 0.85
    portal.energy = 115.0
    portal.color = (0.97, 0.98, 1.0)
    if hasattr(portal, "spread"):
        portal.spread = math.radians(110.0)
    p_obj = bpy.data.objects.new("Glazing_Daylight_Portal", portal)
    p_obj.location = win_loc
    p_obj.rotation_euler = (win_target - win_loc).to_track_quat("-Z", "Y").to_euler()
    if hasattr(p_obj, "visible_camera"):
        p_obj.visible_camera = False
    if hasattr(p_obj, "visible_transmission"):
        p_obj.visible_transmission = False
    col_lights.objects.link(p_obj)

    # 2. Low-angle warm architectural afternoon sun raking across the courtyard & into the pavilion
    sun = bpy.data.lights.new("Courtyard_Grazing_Sun", type="SUN")
    sun.energy = 2.85
    sun.color = (1.0, 0.93, 0.82)
    if hasattr(sun, "angle"):
        sun.angle = math.radians(3.5)
    s_obj = bpy.data.objects.new("Courtyard_Grazing_Sun", sun)
    sun_from = Vector((2.20, 3.10, 2.05))
    s_obj.location = sun_from
    s_obj.rotation_euler = (Vector((-0.12, -0.10, 0.14)) - sun_from).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(s_obj)

    # 3. Studio Front-Left Overhead Architectural Softbox Key-Fill (reveals ring concavity & socket jaws cleanly)
    key_fill = bpy.data.lights.new("Studio_Architectural_KeyScrim_Left", type="AREA")
    key_fill.shape = "RECTANGLE"
    key_fill.size = 2.10
    key_fill.size_y = 1.65
    key_fill.energy = 62.0
    key_fill.color = (1.0, 0.97, 0.93)
    kf_obj = bpy.data.objects.new("Studio_Architectural_KeyScrim_Left", key_fill)
    kf_loc = Vector((-1.55, -1.55, 1.48))
    kf_obj.location = kf_loc
    kf_obj.rotation_euler = (Vector((0.0, 0.0, 0.24)) - kf_loc).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(kf_obj)

    # 4. Subtle Warm 3000K Cove Accent Fill grazing the fluted walnut louvers & micro-cement backdrop
    cove_light = bpy.data.lights.new("Architectural_Cove_WarmWash", type="AREA")
    cove_light.shape = "RECTANGLE"
    cove_light.size = 0.14
    cove_light.size_y = 2.10
    cove_light.energy = 16.0
    cove_light.color = (1.0, 0.82, 0.58)
    cl_obj = bpy.data.objects.new("Architectural_Cove_WarmWash", cove_light)
    cl_loc = Vector(info["cove_center"])
    cl_obj.location = cl_loc
    cl_obj.rotation_euler = (Vector((-0.35, 1.34, 1.10)) - cl_loc).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(cl_obj)

    return world


def create_sleek_editorial_camera(col_cam, hero_xy, ref_height_m):
    """
    Elevated three-quarter industrial-design editorial camera (60mm lens, ~20° downward pitch):
      • Frames the deployed & collapsed Telescopic Stools head-to-toe on the honed basalt-terrazzo floor,
        peering slightly into the sculptural top seat ring while keeping vertical lines architectural
        and rendering every C-cup socket, titanium strut, and champagne-brass ball joint tack-sharp.
    """
    h = max(ref_height_m, 0.36)
    cam_loc = Vector((0.40, -2.24, 0.96))
    cam_target = Vector((0.03, 0.10, 0.50 * h))
    focus_pt = Vector((hero_xy[0] + 0.04, hero_xy[1] - OUTER_RADIUS_M, 0.54 * h))

    cam_data = bpy.data.cameras.new("Sleek_Editorial_Camera_56mm")
    cam_data.lens = 56.0
    cam_data.sensor_width = 36.0
    cam_data.clip_start = 0.05
    cam_data.clip_end = 50.0
    cam_data.dof.use_dof = True
    cam_data.dof.focus_distance = (focus_pt - cam_loc).length
    cam_data.dof.aperture_fstop = 4.2

    cam_obj = bpy.data.objects.new("Sleek_Editorial_Camera_56mm", cam_data)
    cam_obj.location = cam_loc
    cam_obj.rotation_euler = (cam_target - cam_loc).to_track_quat("-Z", "Y").to_euler()
    col_cam.objects.link(cam_obj)
    return cam_obj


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


def configure_scene_render(scene, camera_obj, world, samples, exposure=0.08):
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
    vs.exposure = exposure

    cscene = scene.cycles
    cscene.samples = samples
    cscene.use_adaptive_sampling = True
    cscene.adaptive_threshold = 0.015
    cscene.use_denoising = True
    if hasattr(cscene, "use_preview_denoising"):
        cscene.use_preview_denoising = True
    if hasattr(cscene, "use_light_tree"):
        cscene.use_light_tree = True
    cscene.max_bounces = 8
    cscene.diffuse_bounces = 4
    cscene.glossy_bounces = 4
    cscene.transmission_bounces = 6
    cscene.sample_clamp_indirect = 8.0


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
    scene.name = "Sleek_Pavilion_Telescopic_Stool"
    gpu_backend = enable_cycles_gpu()

    col_arch = make_collection("01_Sleek_Pavilion_Architecture", scene.collection)
    col_props = make_collection("02_Minimalist_Studio_And_Courtyard", scene.collection)
    col_stools = make_collection("03_Phyllotactic_Telescopic_Stools", scene.collection)
    col_lights = make_collection("04_Architectural_Daylighting", scene.collection)
    col_cam = make_collection("05_Editorial_Camera", scene.collection)

    info = build_sleek_architectural_pavilion(col_arch, col_props)
    hero_xy = populate_telescopic_stools(col_stools)
    world = setup_sleek_pavilion_lighting(col_lights, info)
    cam_obj = create_sleek_editorial_camera(col_cam, hero_xy, EXTENDED_HEIGHT_M)

    configure_scene_render(scene, cam_obj, world, CYCLES_SAMPLES, exposure=0.08)
    if gpu_backend != "CPU":
        scene.cycles.device = "GPU"

    out_dir = resolve_output_directory()
    out_png = os.path.join(out_dir, f"{PLANT_SLUG}_sleek_telescopic_stool.png")
    scene.render.filepath = out_png

    print(f"[Phylla Telescopic Stool] Built Sleek Architectural Pavilion scene using Cycles ({gpu_backend}).")
    print(f"  Output PNG: {out_png}")

    if AUTO_RENDER_IMAGE:
        bpy.ops.render.render(write_still=True, scene=scene.name)
        if os.path.isfile(out_png):
            img = bpy.data.images.load(out_png, check_existing=True)
            img.name = "Render_Sleek_Telescopic_Stool"
        print("[Phylla Telescopic Stool] Render complete!")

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
