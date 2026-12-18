package gallery

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/clock"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/expogeom"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/lowtable"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/mirror"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/sofa"
	"github.com/fullstack-lang/gong/dsm/phylla/go/visual/threejs/stool"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

var nonAlnumGallerySlugRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

func sanitizeGallerySlug(name string) string {
	s := strings.TrimSpace(name)
	s = nonAlnumGallerySlugRe.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	if s == "" {
		return "phylla_gallery"
	}
	return s
}

type GalleryExporter struct{}

func NewGalleryExporter() *GalleryExporter {
	return &GalleryExporter{}
}

func collectAllLibraryPlants(stager *models.Stager) []*models.PlantAbstract {
	if stager == nil || stager.GetStage() == nil {
		return nil
	}
	seen := make(map[*models.PlantAbstract]bool)
	var ordered []*models.PlantAbstract

	var walkLib func(lib *models.Library)
	walkLib = func(lib *models.Library) {
		if lib == nil {
			return
		}
		for _, p := range lib.Plants {
			if p != nil && !seen[p] {
				seen[p] = true
				ordered = append(ordered, p)
			}
		}
		for _, sub := range lib.SubLibraries {
			walkLib(sub)
		}
	}
	walkLib(stager.GetRootLibrary())

	for _, p := range stager.GetStage().GetInstancesSorted[*models.PlantAbstract]() {
		if p != nil && !seen[p] {
			seen[p] = true
			ordered = append(ordered, p)
		}
	}
	return ordered
}

func geomBounds(geoms ...*threejs.BufferGeometry) (minX, maxX, minY, maxY, minZ, maxZ float64, ok bool) {
	minX, minY, minZ = math.MaxFloat64, math.MaxFloat64, math.MaxFloat64
	maxX, maxY, maxZ = -math.MaxFloat64, -math.MaxFloat64, -math.MaxFloat64
	for _, g := range geoms {
		if g == nil {
			continue
		}
		for _, v := range g.Vertices {
			if v == nil {
				continue
			}
			ok = true
			minX = math.Min(minX, v.X)
			maxX = math.Max(maxX, v.X)
			minY = math.Min(minY, v.Y)
			maxY = math.Max(maxY, v.Y)
			minZ = math.Min(minZ, v.Z)
			maxZ = math.Max(maxZ, v.Z)
		}
	}
	return
}

// writePyTransformedGeom maps Three.js right-handed Y-up (X, Y, Z) -> Blender right-handed Z-up:
//
//	bx = (X - offX) * scale
//	by = -(Z - offZ) * scale
//	bz = (Y - offY) * scale
//
// Because det([[1,0,0],[0,0,-1],[0,1,0]]) = +1, triangle outward winding is strictly preserved.
func writePyTransformedGeom(
	sb *strings.Builder,
	varPrefix string,
	geom *threejs.BufferGeometry,
	scale, offX, offY, offZ float64,
) {
	sb.WriteString(varPrefix + "_VERTS = [\n")
	if geom != nil {
		for _, v := range geom.Vertices {
			bx := (v.X - offX) * scale
			by := -(v.Z - offZ) * scale
			bz := (v.Y - offY) * scale
			sb.WriteString(fmt.Sprintf("    (%.6f, %.6f, %.6f),\n", bx, by, bz))
		}
	}
	sb.WriteString("]\n\n")

	sb.WriteString(varPrefix + "_FACES = [\n")
	if geom != nil {
		for i, f := range geom.Faces {
			if i%6 == 0 {
				sb.WriteString("    ")
			}
			sb.WriteString(fmt.Sprintf("(%d, %d, %d),", f.V1, f.V2, f.V3))
			if i%6 == 5 || i == len(geom.Faces)-1 {
				sb.WriteByte('\n')
			} else {
				sb.WriteByte(' ')
			}
		}
	}
	sb.WriteString("]\n\n")
}

func computePolygonCentroid2D(loop []expogeom.Pt2D) (cx, cy float64) {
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

func pyBoolLiteral(b bool) string {
	if b {
		return "True"
	}
	return "False"
}

// GenerateGalleryMuseumBlenderPy generates a self-contained Blender 4.x / 5.x Python (.py) script
// presenting all seven curated Phylla objects in a luminous Decorative Arts Museum / Design Gallery setting:
//   1. Stool (450 mm monolithic carved solid walnut — foreground hero + stacked pair on museum plinth)
//   2. Low Table (central inner top + crescent extensions in front of the gallery sofa)
//   3. Vase Trapeze (25 cm East-of-France crystal base + multi-colored crystal rings + cut flowers on the Low Table)
//   4. Guéridon near the sofa (scaled-down 3 rotated/stacked Vase Trapeze rings in satin black with beveled glass resting on top of the ring borders)
//   5. Mirror (organic core + crescent mirror petals mounted on the gallery exhibition wall)
//   6. Clock (3-disc phyllotactic wall clock in Gold, Alabaster, and Platinum for Back, Hour & Minutes)
//   7. Tube Vase Suspension (sculptural phyllotactic rings + warm curved-glass void lamps suspended from the gallery ceiling)
func (e *GalleryExporter) GenerateGalleryMuseumBlenderPy(stager *models.Stager) string {
	return GenerateGalleryMuseumBlenderPy(stager)
}

func GenerateGalleryMuseumBlenderPy(stager *models.Stager) string {
	if stager == nil || stager.GetStage() == nil {
		return ""
	}

	plants := collectAllLibraryPlants(stager)
	var stoolPlant, tablePlant, mirrorPlant, clockPlant, sofaPlant, tubeVasePlant *models.PlantAbstract
	var vaseTrapezePlant, gueridonPlant *models.PlantAbstract
	var allVaseTrapeze []*models.PlantAbstract

	for _, p := range plants {
		switch p.PlantType {
		case models.Stool:
			if stoolPlant == nil && p.StoolAbstract != nil {
				stoolPlant = p
			}
		case models.Table:
			if tablePlant == nil && p.TableAbstract != nil {
				tablePlant = p
			}
		case models.Mirror:
			if mirrorPlant == nil && p.MirrorAbstract != nil {
				mirrorPlant = p
			}
		case models.Clock:
			if clockPlant == nil && p.ClockAbstract != nil {
				clockPlant = p
			}
		case models.Sofa:
			if sofaPlant == nil && p.SofaAbstract != nil {
				sofaPlant = p
			}
		case models.Suspension:
			if tubeVasePlant == nil && p.TubeVaseAbstract != nil {
				tubeVasePlant = p
			}
		case models.VaseTrapeze:
			if p.TubeVaseAbstract != nil {
				allVaseTrapeze = append(allVaseTrapeze, p)
			}
		}
	}

	// Pick Vase Trapeze (prefer "Vase Trapeze" / RadialRepetitions >= 2 for crystal vase on Low Table)
	// and Guéridon source (prefer "Flower Pot" / RadialRepetitions == 1 stepped-pocket VaseTrapeze for 3-ring black guéridon)
	for _, p := range allVaseTrapeze {
		if strings.EqualFold(strings.TrimSpace(p.Name), "Vase Trapeze") {
			vaseTrapezePlant = p
			break
		}
	}
	if vaseTrapezePlant == nil {
		for _, p := range allVaseTrapeze {
			if p.TubeVaseAbstract.RadialRepetitions >= 2 {
				vaseTrapezePlant = p
				break
			}
		}
	}
	if vaseTrapezePlant == nil && len(allVaseTrapeze) > 0 {
		vaseTrapezePlant = allVaseTrapeze[0]
	}

	for _, p := range allVaseTrapeze {
		if p != vaseTrapezePlant && p.TubeVaseAbstract.RadialRepetitions == 1 {
			gueridonPlant = p
			break
		}
	}
	if gueridonPlant == nil {
		for _, p := range allVaseTrapeze {
			if p.TubeVaseAbstract.RadialRepetitions == 1 {
				gueridonPlant = p
				break
			}
		}
	}
	if gueridonPlant == nil {
		gueridonPlant = vaseTrapezePlant
	}

	libName := "Phylla"
	if root := stager.GetRootLibrary(); root != nil && strings.TrimSpace(root.Name) != "" {
		libName = root.Name
	}
	slug := sanitizeGallerySlug(libName)
	precision := stager.GetRenderingPrecision()
	resX := precision.ScaleResolution(1920)
	resY := precision.ScaleResolution(1200)
	cyclesSamples := precision.ScaleSamples(192)

	tmpStage := threejs.NewStage("export_blender_gallery")

	// 1. Stool (normalized to 0.450 m)
	const stoolTargetHeightM = 0.450
	var stoolRes *stool.StoolGeometriesResult
	stoolStackDZM := 0.145
	stoolStackDThetaRad := -2.10
	stoolHeroYawRad := 0.42
	hasStool := false
	if stoolPlant != nil {
		stoolRes = stool.ComputeStoolGeometries(tmpStage, stager, stoolPlant)
		if stoolRes != nil && stoolRes.CombinedGeom != nil && len(stoolRes.CombinedGeom.Faces) > 0 {
			hasStool = true
			rawH := stoolRes.StoolTopHeight
			if rawH <= 1.0 {
				rawH = 450.0
			}
			sStool := stoolTargetHeightM / rawH
			stoolStackDThetaRad = -stoolRes.GrowthThetaStep
			stoolStackDZM = stoolRes.GrowthYStep * sStool
			if stoolStackDZM <= 0.005 {
				stoolStackDZM = (stoolRes.StoolTopHeight - stoolRes.SeatBottomHeight) * sStool
			}
		}
	}

	// 2. Low Table (normalized to 0.360 m coffee-table height)
	const lowTableTargetHeightM = 0.360
	var tableRes *lowtable.TableMeshesResult
	var sTable, tableVaseOffX, tableVaseOffY float64
	hasTable := false
	if tablePlant != nil {
		tableRes = lowtable.ComputeTableMeshes(tmpStage, tablePlant)
		if tableRes != nil && tableRes.InnerGeom != nil && len(tableRes.InnerGeom.Faces) > 0 {
			hasTable = true
			rawTopY := math.Max(tableRes.TopY, 50.0)
			sTable = lowTableTargetHeightM / rawTopY
			cx2D, cy2D := computePolygonCentroid2D(tableRes.InnerLoop)
			tableVaseOffX = cx2D * sTable
			tableVaseOffY = cy2D * sTable
		}
	}

	// 3. Mirror (normalized to 1.04 m museum wall span)
	const mirrorTargetSpanM = 1.04
	var mirrorRes *mirror.MirrorMeshesResult
	var sMirror, mOffX, mOffY, mOffZ float64
	mirrorDistinctPetals := true
	hasMirror := false
	if mirrorPlant != nil {
		mirrorRes = mirror.ComputeMirrorMeshes(tmpStage, mirrorPlant)
		if mirrorRes != nil && mirrorRes.CoreGeom != nil && len(mirrorRes.CoreGeom.Faces) > 0 {
			minX, maxX, minY, maxY, minZ, _, okB := geomBounds(mirrorRes.CoreGeom, mirrorRes.PetalsGeom)
			if okB {
				hasMirror = true
				span := math.Max(maxX-minX, maxY-minY)
				if span <= 1.0 {
					span = 1000.0
				}
				sMirror = mirrorTargetSpanM / span
				mOffX = 0.5 * (minX + maxX)
				mOffY = 0.5 * (minY + maxY)
				mOffZ = minZ
				mirrorDistinctPetals = mirrorRes.UseDistinctPetalColor
			}
		}
	}

	// 4. Clock (normalized to 0.52 m museum wall span, with accentuated gallery relief spacing)
	const clockTargetSpanM = 0.52
	var clockRes *clock.ClockMeshesResult
	var sClock, cOffX, cOffY, cOffZ, clockFrontDepthM, clockShaftRadiusM float64
	hasClock := false
	if clockPlant != nil {
		clockRes = clock.ComputeClockMeshes(tmpStage, clockPlant)
		if clockRes != nil && clockRes.OuterGeom != nil && len(clockRes.OuterGeom.Faces) > 0 {
			minX, maxX, minY, maxY, minZ, maxZ, okB := geomBounds(clockRes.OuterGeom, clockRes.MinutesGeom, clockRes.HoursGeom)
			if okB {
				hasClock = true
				span := math.Max(maxX-minX, maxY-minY)
				if span <= 1.0 {
					span = 400.0
				}
				sClock = clockTargetSpanM / span
				cOffX = 0.0
				cOffY = clockRes.YLift
				cOffZ = minZ
				clockFrontDepthM = math.Max(0.018, (maxZ-minZ)*sClock+0.012)
				if clockRes.ShaftRadius > 0.15 {
					clockShaftRadiusM = math.Max(0.005, clockRes.ShaftRadius*sClock*1.35)
				} else {
					clockShaftRadiusM = 0.0
				}
			}
		}
	}

	// 5. Sofa (20-corner 2-seater gallery sofa with optional right-eye anamorphic perspective deformation, in meters)
	var sofaRes *sofa.SofaMeshesResult
	hasSofa := false
	sofaDeformation := 0.0
	if sofaPlant != nil {
		sofaRes = sofa.ComputeSofaMeshes(tmpStage, sofaPlant)
		if sofaRes != nil && sofaRes.WeldedGeom != nil && len(sofaRes.WeldedGeom.Vertices) >= 20 && len(sofaRes.WeldedGeom.Faces) > 0 {
			hasSofa = true
			sofaDeformation = sofaRes.Deformation
		}
	}

	var sb strings.Builder
	sb.Grow(640 * 1024)

	sb.WriteString(fmt.Sprintf(`# -*- coding: utf-8 -*-
"""
Blender Decorative Arts Museum / Design Gallery Exhibition — Generated by Phylla (Gong DSM)
Library: %s
Authors: Valérie ROSTAING & Thomas PEUGOT

Curated Phylla Collection in Scene:
  1. Monolithic 450 mm Solid Walnut Stool (hero foreground stool + helically stacked pair on museum plinth)
  2. Phyllotactic Low Table (central inner top + crescent extension tops on blackened bronze legs, H = 36 cm)
  3. Vase Trapeze on the Low Table (25 cm East-of-France lead crystal base + multi-colored crystal rings + cut flowers)
  4. Guéridon near the Gallery Sofa (scaled-down 3 rotated/stacked Vase Trapeze rings in satin obsidian black
     with beveled architectural glass resting on top of the ring borders, not recessed within)
  5. Wall Mirror (silvered core + 11 Venetian rose-champagne crescent mirror petals mounted on exhibition wall)
  6. Wall Clock (3-disc phyllotactic clock in Gold, Alabaster, and Platinum for Back, Hour & Minutes)
  7. Tube Vase Ceiling Suspension (sculptural phyllotactic rings + outward-facing curved-glass void lamps + taut cables)

How to use in Blender (4.x / 5.x LTS):
  1. Open Blender -> switch to the 'Scripting' workspace tab.
  2. Click 'Open', select this .py file, and click 'Run Script' (▶).
  3. Or run headlessly:
       blender --background --python %s_gallery_museum_blender.py
"""

import math
import os
import random
import bpy
from mathutils import Vector, Matrix

# ==============================================================================
# USER CONFIGURATION
# ==============================================================================
LIBRARY_NAME = %q
GALLERY_SLUG = %q

# Physical target dimensions in meters
STOOL_TARGET_HEIGHT_M = 0.450000
LOW_TABLE_TOP_Z_M = %.6f
VASE_BASE_TARGET_HEIGHT_M = 0.250000
GUERIDON_TARGET_HEIGHT_M = 0.535000
MIRROR_SPAN_M = %.6f
CLOCK_SPAN_M = %.6f
SUSPENSION_TARGET_DIAMETER_M = 0.340000
SUSPENSION_MAX_HEIGHT_M = 0.780000
SUSPENSION_CENTER_Z_M = 1.780000

# Curated gallery layout coordinates (X right, Y depth toward back wall, Z up)
GALLERY_WALL_Y_M = 1.920000
CEILING_Z_M = 2.580000
SOFA_CENTER_XY = (-0.84, 1.24)
LOW_TABLE_XY = (-0.64, 0.16)
LOW_TABLE_YAW_RAD = 0.22
LOW_TABLE_VASE_LOCAL_XY = (%.6f, %.6f)
GUERIDON_XY = (0.38, 1.02)
GUERIDON_TOP_GLASS_THICKNESS_M = 0.0030
GUERIDON_CRESCENT_GLASS_THICKNESS_M = 0.0026
GUERIDON_GLASS_BEVEL_M = 0.0004
HERO_STOOL_XY = (0.84, 0.14)
PLINTH_STOOL_XY = (1.50, 0.92)
PLINTH_HEIGHT_M = 0.075000
MIRROR_WALL_XZ = (-0.82, 1.52)
CLOCK_WALL_XZ = (0.90, 1.54)
SUSPENSION_XY = (0.10, 0.28)

# Suspension luminaire parameters
SHOW_SUSPENSION_HARDWARE = True
SUSPENSION_CABLE_COUNT = 3
SUSPENSION_CABLE_RADIUS_M = 0.00085
VOID_LAMP_COLOR_LINEAR = (1.00, 0.94, 0.86)
VOID_LAMP_CAMERA_EMISSION = 0.32
VOID_LAMP_BOUNCE_EMISSION = 1.10
VOID_LAMP_TOTAL_BEAM_WATTS = 6.5
VOID_LAMP_SPOT_SPREAD_DEG = 68.0
VOID_LAMP_SEGMENTS = 28

INCLUDE_PLINTH_STACKED_STOOLS = True
ADD_VASE_WATER_AND_FLOWERS = False
RANDOM_SEED = 42

# Render settings (override via PHYLLA_* env vars for fast headless previews)
RENDERING_PRECISION = %q
AUTO_RENDER_IMAGE = os.environ.get("PHYLLA_NO_RENDER", "0") != "1"
RENDER_RESOLUTION_X = int(os.environ.get("PHYLLA_RES_X", "%d"))
RENDER_RESOLUTION_Y = int(os.environ.get("PHYLLA_RES_Y", "%d"))
CYCLES_SAMPLES = int(os.environ.get("PHYLLA_SAMPLES", "%d"))

# Object availability flags & metadata
HAS_STOOL_DATA = %s
STOOL_STACK_DZ_M = %.6f
STOOL_STACK_DTHETA_RAD = %.6f
STOOL_HERO_YAW_RAD = %.6f

HAS_LOW_TABLE_DATA = %s
HAS_MIRROR_DATA = %s
MIRROR_DISTINCT_PETALS = %s

HAS_CLOCK_DATA = %s
CLOCK_FRONT_DEPTH_M = %.6f
CLOCK_SHAFT_RADIUS_M = %.6f

HAS_SOFA_DATA = %s
SOFA_DEFORMATION = %.6f

`,
		libName, slug,
		libName, slug,
		lowTableTargetHeightM, mirrorTargetSpanM, clockTargetSpanM,
		tableVaseOffX, tableVaseOffY,
		string(precision), resX, resY, cyclesSamples,
		pyBoolLiteral(hasStool), stoolStackDZM, stoolStackDThetaRad, stoolHeroYawRad,
		pyBoolLiteral(hasTable),
		pyBoolLiteral(hasMirror), pyBoolLiteral(mirrorDistinctPetals),
		pyBoolLiteral(hasClock), clockFrontDepthM, clockShaftRadiusM,
		pyBoolLiteral(hasSofa), sofaDeformation,
	))

	// Emit Stool mesh
	if hasStool {
		rawH := math.Max(stoolRes.StoolTopHeight, 1.0)
		writePyTransformedGeom(&sb, "STOOL", stoolRes.CombinedGeom, stoolTargetHeightM/rawH, 0, 0, 0)
	} else {
		writePyTransformedGeom(&sb, "STOOL", nil, 1, 0, 0, 0)
	}

	// Emit Low Table meshes
	if hasTable {
		writePyTransformedGeom(&sb, "TABLE_INNER", tableRes.InnerGeom, sTable, 0, 0, 0)
		writePyTransformedGeom(&sb, "TABLE_EXT", tableRes.ExtGeom, sTable, 0, 0, 0)
		writePyTransformedGeom(&sb, "TABLE_LEGS", tableRes.LegsGeom, sTable, 0, 0, 0)
	} else {
		writePyTransformedGeom(&sb, "TABLE_INNER", nil, 1, 0, 0, 0)
		writePyTransformedGeom(&sb, "TABLE_EXT", nil, 1, 0, 0, 0)
		writePyTransformedGeom(&sb, "TABLE_LEGS", nil, 1, 0, 0, 0)
	}

	// Emit Mirror meshes
	if hasMirror {
		writePyTransformedGeom(&sb, "MIRROR_CORE", mirrorRes.CoreGeom, sMirror, mOffX, mOffY, mOffZ)
		writePyTransformedGeom(&sb, "MIRROR_PETALS", mirrorRes.PetalsGeom, sMirror, mOffX, mOffY, mOffZ)
	} else {
		writePyTransformedGeom(&sb, "MIRROR_CORE", nil, 1, 0, 0, 0)
		writePyTransformedGeom(&sb, "MIRROR_PETALS", nil, 1, 0, 0, 0)
	}

	// Emit Clock meshes
	if hasClock {
		writePyTransformedGeom(&sb, "CLOCK_OUTER", clockRes.OuterGeom, sClock, cOffX, cOffY, cOffZ)
		writePyTransformedGeom(&sb, "CLOCK_MINUTES", clockRes.MinutesGeom, sClock, cOffX, cOffY, cOffZ)
		writePyTransformedGeom(&sb, "CLOCK_HOURS", clockRes.HoursGeom, sClock, cOffX, cOffY, cOffZ)
	} else {
		writePyTransformedGeom(&sb, "CLOCK_OUTER", nil, 1, 0, 0, 0)
		writePyTransformedGeom(&sb, "CLOCK_MINUTES", nil, 1, 0, 0, 0)
		writePyTransformedGeom(&sb, "CLOCK_HOURS", nil, 1, 0, 0, 0)
	}

	// Emit Sofa 20-corner mesh (mm -> meters via 0.001)
	if hasSofa {
		writePyTransformedGeom(&sb, "SOFA", sofaRes.WeldedGeom, 0.001, 0, 0, 0)
	} else {
		writePyTransformedGeom(&sb, "SOFA", nil, 1, 0, 0, 0)
	}

	// Emit Vase Trapeze (crystal vase on Low Table), Guéridon (3-ring black with on-border glass), & Tube Vase Suspension
	models.WritePyGalleryCrystalVaseData(&sb, vaseTrapezePlant)
	models.WritePyGalleryGueridonData(&sb, gueridonPlant, 3)
	models.WritePyGallerySuspensionData(&sb, tubeVasePlant)

	sb.WriteString(blenderGalleryMuseumEngine)
	return sb.String()
}

const blenderGalleryMuseumEngine = `# ==============================================================================
# PHYLLA DECORATIVE ARTS MUSEUM & DESIGN GALLERY ENGINE
# ==============================================================================

GOLDEN_ANGLE = math.radians(137.507764)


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
    fresh_scene = bpy.data.scenes.new("__phylla_gallery_museum__")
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


def add_mesh_object(name, verts, faces, collection, material=None, smooth=True):
    if not verts or not faces:
        return None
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


def add_cylinder_rod(name, p0, p1, r0, r1, segments, collection, material, smooth=True):
    v0 = Vector(p0)
    v1 = Vector(p1)
    axis = v1 - v0
    if axis.length < 1e-6:
        return None
    tang = axis.normalized()
    ref = Vector((0.0, 0.0, 1.0)) if abs(tang.z) < 0.9 else Vector((1.0, 0.0, 0.0))
    nrm = tang.cross(ref).normalized()
    binorm = tang.cross(nrm).normalized()

    verts = []
    faces = []
    for s in range(segments):
        ang = 2.0 * math.pi * s / segments
        d = nrm * math.cos(ang) + binorm * math.sin(ang)
        verts.append(tuple(v0 + d * r0))
    for s in range(segments):
        ang = 2.0 * math.pi * s / segments
        d = nrm * math.cos(ang) + binorm * math.sin(ang)
        verts.append(tuple(v1 + d * r1))

    c0 = len(verts)
    verts.append(tuple(v0))
    c1 = len(verts)
    verts.append(tuple(v1))
    for s in range(segments):
        sn = (s + 1) % segments
        faces.append((s, sn, segments + sn, segments + s))
        faces.append((c0, sn, s))
        faces.append((c1, segments + s, segments + sn))
    return add_mesh_object(name, verts, faces, collection, material=material, smooth=smooth)


class MeshBuilder:
    def __init__(self):
        self.verts = []
        self.faces = []

    def add_grid(self, rows, cyclic_u=False, flip=False):
        if len(rows) < 2:
            return
        nu = len(rows[0])
        if nu < 2:
            return
        idx_rows = []
        for row in rows:
            base = len(self.verts)
            self.verts.extend(row)
            idx_rows.append(list(range(base, base + nu)))
        u_limit = nu if cyclic_u else nu - 1
        for r in range(len(rows) - 1):
            r0 = idx_rows[r]
            r1 = idx_rows[r + 1]
            for i in range(u_limit):
                ni = (i + 1) % nu
                if flip:
                    self.faces.append((r0[i], r1[i], r1[ni], r0[ni]))
                else:
                    self.faces.append((r0[i], r0[ni], r1[ni], r1[i]))

    def add_tube_along_frames(self, centers, normals, binormals, radii, segs=10, cap_start=True, cap_end=True):
        if len(centers) < 2:
            return
        rings = []
        for k, c in enumerate(centers):
            n_vec = normals[k]
            b_vec = binormals[k]
            rad = radii[k]
            ring = []
            for s in range(segs):
                ang = (2.0 * math.pi * s) / segs
                ca, sa = math.cos(ang), math.sin(ang)
                ring.append(c + (n_vec * ca + b_vec * sa) * rad)
            rings.append(ring)
        self.add_grid(rings, cyclic_u=True, flip=False)
        if cap_start:
            c0_idx = len(self.verts)
            self.verts.append(centers[0])
            first_base = c0_idx - len(rings) * segs
            for s in range(segs):
                ns = (s + 1) % segs
                self.faces.append((c0_idx, first_base + ns, first_base + s))
        if cap_end:
            ce_idx = len(self.verts)
            self.verts.append(centers[-1])
            last_base = ce_idx - segs - (1 if cap_start else 0)
            for s in range(segs):
                ns = (s + 1) % segs
                self.faces.append((ce_idx, last_base + s, last_base + ns))

    def build_object(self, name, collection, material=None, smooth=True):
        return add_mesh_object(name, self.verts, self.faces, collection, material=material, smooth=smooth)


# ==============================================================================
# 1. CURATED MUSEUM & ARTISANAL MATERIALS
# ==============================================================================

def create_simple_pbr_material(name, rgba, roughness=0.45, metallic=0.0, coat=0.0, emission_rgb=None, emission_strength=0.0):
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (360, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (60, 0)
    set_socket(bsdf, "Base Color", rgba)
    set_socket(bsdf, "Roughness", roughness)
    set_socket(bsdf, "Metallic", metallic)
    if coat > 0.0:
        set_socket(bsdf, ("Coat Weight", "Clearcoat"), coat)
        set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.08)
    if emission_rgb is not None and emission_strength > 0.0:
        set_socket(bsdf, ("Emission Color", "Emission"), (*emission_rgb, 1.0))
        set_socket(bsdf, "Emission Strength", emission_strength)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])
    return mat


def create_monolithic_walnut_material(name, seed_offset=0.0, warmth_shift=0.0):
    """Continuous 3D solid-block Walnut shader for monolithic CNC-carved stools."""
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (780, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (460, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    tc.location = (-920, 0)
    ang_seed = seed_offset * 2.1
    rot_xyz = (math.radians(24.0), math.radians(-14.0), ang_seed)
    loc_xyz = (0.82 * math.cos(ang_seed), 0.82 * math.sin(ang_seed), 0.10)

    map_fib = nodes.new("ShaderNodeMapping")
    map_fib.location = (-700, 150)
    set_socket(map_fib, "Location", loc_xyz)
    set_socket(map_fib, "Rotation", rot_xyz)
    set_socket(map_fib, "Scale", (28.0, 28.0, 1.8))
    links.new(tc.outputs["Object"], map_fib.inputs["Vector"])

    noise_fib = nodes.new("ShaderNodeTexNoise")
    noise_fib.location = (-460, 180)
    set_socket(noise_fib, "Scale", 14.0)
    set_socket(noise_fib, "Detail", 11.0)
    set_socket(noise_fib, "Roughness", 0.70)
    set_socket(noise_fib, "Distortion", 0.42)
    links.new(map_fib.outputs["Vector"], noise_fib.inputs["Vector"])

    map_ring = nodes.new("ShaderNodeMapping")
    map_ring.location = (-700, -200)
    set_socket(map_ring, "Location", loc_xyz)
    set_socket(map_ring, "Rotation", rot_xyz)
    set_socket(map_ring, "Scale", (3.1, 3.1, 0.55))
    links.new(tc.outputs["Object"], map_ring.inputs["Vector"])

    wave = nodes.new("ShaderNodeTexWave")
    wave.location = (-460, -190)
    if hasattr(wave, "wave_type"):
        wave.wave_type = "RINGS"
    if hasattr(wave, "rings_direction"):
        wave.rings_direction = "Z"
    set_socket(wave, "Scale", 2.1)
    set_socket(wave, "Distortion", 6.4)
    set_socket(wave, "Detail", 7.0)
    links.new(map_ring.outputs["Vector"], wave.inputs["Vector"])

    mix_fac = nodes.new("ShaderNodeMath")
    mix_fac.location = (-210, 20)
    mix_fac.operation = "MULTIPLY_ADD"
    mix_fac.inputs[1].default_value = 0.36
    links.new(wave.outputs["Fac"], mix_fac.inputs[0])

    mul_fib = nodes.new("ShaderNodeMath")
    mul_fib.location = (-210, 190)
    mul_fib.operation = "MULTIPLY"
    mul_fib.inputs[1].default_value = 0.64
    links.new(noise_fib.outputs["Fac"], mul_fib.inputs[0])
    links.new(mul_fib.outputs["Value"], mix_fac.inputs[2])

    ramp = nodes.new("ShaderNodeValToRGB")
    ramp.location = (40, 140)
    w = warmth_shift * 0.010
    elems = ramp.color_ramp.elements
    elems[0].position = 0.14
    elems[0].color = (max(0.01, 0.030 + w), max(0.008, 0.016 + 0.6 * w), 0.009, 1.0)
    elems[1].position = 0.88
    elems[1].color = (0.118 + w, 0.064 + 0.6 * w, 0.033, 1.0)
    mid = elems.new(0.50)
    mid.color = (0.066 + w, 0.035 + 0.6 * w, 0.018, 1.0)
    links.new(mix_fac.outputs["Value"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])

    set_socket(bsdf, "Roughness", 0.68)
    set_socket(bsdf, "IOR", 1.42)
    set_socket(bsdf, ("Specular IOR Level", "Specular"), 0.24)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.0)

    bump = nodes.new("ShaderNodeBump")
    bump.location = (220, -220)
    set_socket(bump, "Strength", 0.042)
    set_socket(bump, "Distance", 0.0008)
    links.new(noise_fib.outputs["Fac"], bump.inputs["Height"])
    links.new(bump.outputs["Normal"], bsdf.inputs["Normal"])
    return mat


def create_blonde_ash_table_material(name, col_lo, col_hi, angle_deg=12.0):
    """Warm satin-oiled blonde French ash / sycamore wood for the Low Table."""
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (640, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (340, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    mp = nodes.new("ShaderNodeMapping")
    set_socket(mp, "Rotation", (math.radians(2.0), math.radians(1.5), math.radians(angle_deg)))
    set_socket(mp, "Scale", (2.2, 2.2, 2.8))
    links.new(tc.outputs["Object"], mp.inputs["Vector"])

    wave = nodes.new("ShaderNodeTexWave")
    if hasattr(wave, "wave_type"):
        wave.wave_type = "BANDS"
    if hasattr(wave, "bands_direction"):
        wave.bands_direction = "Y"
    set_socket(wave, "Scale", 2.4)
    set_socket(wave, "Distortion", 1.8)
    set_socket(wave, "Detail", 5.0)
    links.new(mp.outputs["Vector"], wave.inputs["Vector"])

    ramp = nodes.new("ShaderNodeValToRGB")
    ramp.color_ramp.elements[0].position = 0.16
    ramp.color_ramp.elements[0].color = (*col_lo, 1.0)
    ramp.color_ramp.elements[1].position = 0.86
    ramp.color_ramp.elements[1].color = (*col_hi, 1.0)
    links.new(wave.outputs["Fac"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])

    set_socket(bsdf, "Roughness", 0.28)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.25)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.12)
    return mat


def create_gueridon_black_material(ring_idx=0):
    """
    Deep matte-satin architectural obsidian black for the 3-ring Guéridon:
    unmistakably rich gallery black with crisp sculpted lobe & lip rim highlights.
    """
    mat = bpy.data.materials.new(f"Gueridon_Noir_Galerie_{ring_idx:02d}")
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (620, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (300, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    noise = nodes.new("ShaderNodeTexNoise")
    set_socket(noise, "Scale", 42.0)
    set_socket(noise, "Detail", 7.0)
    set_socket(noise, "Roughness", 0.65)
    links.new(tc.outputs["Object"], noise.inputs["Vector"])

    ramp = nodes.new("ShaderNodeValToRGB")
    ramp.color_ramp.elements[0].position = 0.20
    ramp.color_ramp.elements[0].color = (0.0045, 0.0045, 0.0055, 1.0)
    ramp.color_ramp.elements[1].position = 0.85
    ramp.color_ramp.elements[1].color = (0.0110, 0.0110, 0.0130, 1.0)
    links.new(noise.outputs["Fac"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])

    rough_map = nodes.new("ShaderNodeMapRange")
    set_socket(rough_map, "From Min", 0.0)
    set_socket(rough_map, "From Max", 1.0)
    set_socket(rough_map, "To Min", 0.30)
    set_socket(rough_map, "To Max", 0.40)
    links.new(noise.outputs["Fac"], rough_map.inputs["Value"])
    links.new(rough_map.outputs["Result"], bsdf.inputs["Roughness"])

    set_socket(bsdf, "Metallic", 0.04)
    set_socket(bsdf, "IOR", 1.49)
    set_socket(bsdf, ("Specular IOR Level", "Specular"), 0.42)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.08)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.14)

    bump = nodes.new("ShaderNodeBump")
    set_socket(bump, "Strength", 0.016)
    set_socket(bump, "Distance", 0.0005)
    links.new(noise.outputs["Fac"], bump.inputs["Height"])
    links.new(bump.outputs["Normal"], bsdf.inputs["Normal"])
    return mat


def create_gueridon_window_glass_material():
    """
    Polished smoked black architectural glass (obsidian / dark Parsol glass) for the slim
    horizontal Guéridon glass slabs resting on top of the black ring borders:
      • Deep neutral jet-black smoked glass body with zero green tint
      • Mirror-crisp gallery specular reflections contrasting against the satin-matte black rings
      • Subtle smoked-glass translucency over the hollow interior cavity
    """
    mat = bpy.data.materials.new("Gueridon_Horizontal_Window_Glass")
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (620, 40)

    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (60, 180)
    set_socket(bsdf, "Base Color", (0.042, 0.042, 0.048, 1.0))
    set_socket(bsdf, "Roughness", 0.008)
    set_socket(bsdf, "IOR", 1.52)
    set_socket(bsdf, ("Transmission Weight", "Transmission"), 0.86)
    set_socket(bsdf, ("Specular IOR Level", "Specular"), 0.58)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.35)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.008)

    shadow_transp = nodes.new("ShaderNodeBsdfTransparent")
    shadow_transp.location = (60, -120)
    set_socket(shadow_transp, "Color", (0.18, 0.18, 0.20, 1.0))

    lp = nodes.new("ShaderNodeLightPath")
    lp.location = (-220, -40)
    sh_scale = nodes.new("ShaderNodeMath")
    sh_scale.operation = "MULTIPLY"
    sh_scale.location = (60, 20)
    sh_scale.inputs[1].default_value = 0.88
    links.new(lp.outputs["Is Shadow Ray"], sh_scale.inputs[0])

    mix_sh = nodes.new("ShaderNodeMixShader")
    mix_sh.location = (360, 100)
    links.new(sh_scale.outputs["Value"], mix_sh.inputs["Fac"])
    links.new(bsdf.outputs["BSDF"], mix_sh.inputs[1])
    links.new(shadow_transp.outputs["BSDF"], mix_sh.inputs[2])
    links.new(mix_sh.outputs["Shader"], out.inputs["Surface"])

    vol = nodes.new("ShaderNodeVolumeAbsorption")
    vol.location = (340, -160)
    set_socket(vol, "Color", (0.015, 0.015, 0.018, 1.0))
    set_socket(vol, "Density", 360.0)
    links.new(vol.outputs["Volume"], out.inputs["Volume"])
    return mat


def create_gueridon_glass_edge_material():
    """
    Polished micro-beveled jet-black glass perimeter edge for the slim Guéridon glass slabs resting
    on top of the black ring borders — crisp dark obsidian edge with sharp specular hairline highlight.
    """
    mat = bpy.data.materials.new("Gueridon_Polished_Glass_Edge")
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (540, 40)

    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (180, 80)
    set_socket(bsdf, "Base Color", (0.022, 0.022, 0.026, 1.0))
    set_socket(bsdf, "Roughness", 0.012)
    set_socket(bsdf, "IOR", 1.52)
    set_socket(bsdf, ("Transmission Weight", "Transmission"), 0.78)
    set_socket(bsdf, ("Specular IOR Level", "Specular"), 0.70)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.45)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.012)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    vol = nodes.new("ShaderNodeVolumeAbsorption")
    vol.location = (180, -160)
    set_socket(vol, "Color", (0.010, 0.010, 0.012, 1.0))
    set_socket(vol, "Density", 480.0)
    links.new(vol.outputs["Volume"], out.inputs["Volume"])
    return mat


def create_clock_gold_material():
    """Brushed 24k museum gold for the Clock back (outer) disc."""
    mat = bpy.data.materials.new("Phylla_Clock_Back_Gold")
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (520, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (220, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    noise = nodes.new("ShaderNodeTexNoise")
    set_socket(noise, "Scale", 95.0)
    set_socket(noise, "Detail", 5.0)
    links.new(tc.outputs["Object"], noise.inputs["Vector"])

    ramp = nodes.new("ShaderNodeValToRGB")
    ramp.color_ramp.elements[0].color = (0.86, 0.60, 0.14, 1.0)
    ramp.color_ramp.elements[1].color = (0.97, 0.75, 0.24, 1.0)
    links.new(noise.outputs["Fac"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])

    rough_map = nodes.new("ShaderNodeMapRange")
    set_socket(rough_map, "From Min", 0.0)
    set_socket(rough_map, "From Max", 1.0)
    set_socket(rough_map, "To Min", 0.17)
    set_socket(rough_map, "To Max", 0.25)
    links.new(noise.outputs["Fac"], rough_map.inputs["Value"])
    links.new(rough_map.outputs["Result"], bsdf.inputs["Roughness"])

    set_socket(bsdf, "Metallic", 0.98)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.10)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.12)
    return mat


def create_clock_platinum_material():
    """Cool satin-brushed 950 platinum for the Clock minutes disc."""
    mat = bpy.data.materials.new("Phylla_Clock_Minutes_Platinum")
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (520, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (220, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    noise = nodes.new("ShaderNodeTexNoise")
    set_socket(noise, "Scale", 140.0)
    set_socket(noise, "Detail", 6.0)
    links.new(tc.outputs["Object"], noise.inputs["Vector"])

    ramp = nodes.new("ShaderNodeValToRGB")
    ramp.color_ramp.elements[0].color = (0.44, 0.48, 0.54, 1.0)
    ramp.color_ramp.elements[1].color = (0.62, 0.66, 0.73, 1.0)
    links.new(noise.outputs["Fac"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])

    rough_map = nodes.new("ShaderNodeMapRange")
    set_socket(rough_map, "From Min", 0.0)
    set_socket(rough_map, "From Max", 1.0)
    set_socket(rough_map, "To Min", 0.19)
    set_socket(rough_map, "To Max", 0.28)
    links.new(noise.outputs["Fac"], rough_map.inputs["Value"])
    links.new(rough_map.outputs["Result"], bsdf.inputs["Roughness"])

    set_socket(bsdf, "Metallic", 0.96)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.10)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.12)
    return mat


def create_clock_alabaster_material():
    """Carved translucent cloud-veined Volterra alabaster for the Clock hour disc."""
    mat = bpy.data.materials.new("Phylla_Clock_Hours_Alabaster")
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (620, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (300, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    noise = nodes.new("ShaderNodeTexNoise")
    set_socket(noise, "Scale", 9.5)
    set_socket(noise, "Detail", 7.0)
    set_socket(noise, "Roughness", 0.62)
    set_socket(noise, "Distortion", 2.4)
    links.new(tc.outputs["Object"], noise.inputs["Vector"])

    ramp = nodes.new("ShaderNodeValToRGB")
    ramp.color_ramp.elements[0].position = 0.24
    ramp.color_ramp.elements[0].color = (0.83, 0.69, 0.48, 1.0)
    ramp.color_ramp.elements[1].position = 0.72
    ramp.color_ramp.elements[1].color = (0.96, 0.91, 0.82, 1.0)
    links.new(noise.outputs["Fac"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])

    set_socket(bsdf, "Metallic", 0.0)
    set_socket(bsdf, "Roughness", 0.22)
    set_socket(bsdf, "IOR", 1.53)
    set_socket(bsdf, ("Subsurface Weight", "Subsurface"), 0.50)
    set_socket(bsdf, "Subsurface Scale", 0.022)
    set_socket(bsdf, "Subsurface Radius", (1.0, 0.76, 0.48))
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.20)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.14)
    return mat


def srgb_to_linear(c):
    if c <= 0.04045:
        return c / 12.92
    return ((c + 0.055) / 1.055) ** 2.4


def hex_to_linear_rgba(hex_str, alpha=1.0):
    s = hex_str.strip().lstrip("#")
    if len(s) != 6:
        return (0.82, 0.80, 0.76, alpha)
    r = srgb_to_linear(int(s[0:2], 16) / 255.0)
    g = srgb_to_linear(int(s[2:4], 16) / 255.0)
    b = srgb_to_linear(int(s[4:6], 16) / 255.0)
    return (r, g, b, alpha)


def create_suspension_matte_aluminium_material(ring_idx):
    """
    Bead-blasted / satin-anodized Matte Aluminium shader for the sculptural suspension rings:
    soft diffused metallic sheen with fine micro-textured aluminium grain and zero mirror glare.
    """
    mat = bpy.data.materials.new(f"Phylla_Suspension_MatteAluminium_RingMat_{ring_idx:02d}")
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (620, 0)
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (300, 0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    tc.location = (-740, 0)
    mp = nodes.new("ShaderNodeMapping")
    mp.location = (-520, 0)
    set_socket(mp, "Location", (0.19 * ring_idx, -0.13 * ring_idx, 0.07 * ring_idx))
    set_socket(mp, "Scale", (1.6, 1.6, 3.2))
    links.new(tc.outputs["Object"], mp.inputs["Vector"])

    noise = nodes.new("ShaderNodeTexNoise")
    noise.location = (-300, 80)
    set_socket(noise, "Scale", 260.0)
    set_socket(noise, "Detail", 6.0)
    set_socket(noise, "Roughness", 0.72)
    links.new(mp.outputs["Vector"], noise.inputs["Vector"])

    tone_delta = ((ring_idx * 29) % 7 - 3) * 0.005
    ramp = nodes.new("ShaderNodeValToRGB")
    ramp.location = (-20, 140)
    ramp.color_ramp.elements[0].position = 0.18
    ramp.color_ramp.elements[0].color = (0.51 + tone_delta, 0.53 + tone_delta, 0.56 + tone_delta, 1.0)
    ramp.color_ramp.elements[1].position = 0.85
    ramp.color_ramp.elements[1].color = (0.59 + tone_delta, 0.61 + tone_delta, 0.64 + tone_delta, 1.0)
    links.new(noise.outputs["Fac"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])

    rough_map = nodes.new("ShaderNodeMapRange")
    rough_map.location = (-20, -60)
    set_socket(rough_map, "From Min", 0.0)
    set_socket(rough_map, "From Max", 1.0)
    set_socket(rough_map, "To Min", 0.42)
    set_socket(rough_map, "To Max", 0.50)
    links.new(noise.outputs["Fac"], rough_map.inputs["Value"])
    links.new(rough_map.outputs["Result"], bsdf.inputs["Roughness"])

    set_socket(bsdf, "Metallic", 0.93)
    set_socket(bsdf, ("Anisotropic",), 0.14)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.0)

    bump = nodes.new("ShaderNodeBump")
    bump.location = (80, -220)
    set_socket(bump, "Strength", 0.018)
    set_socket(bump, "Distance", 0.0003)
    links.new(noise.outputs["Fac"], bump.inputs["Height"])
    links.new(bump.outputs["Normal"], bsdf.inputs["Normal"])
    return mat


def create_void_lamp_glass_material(name, intensity):
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (520, 0)

    if intensity > 0.0:
        lp = nodes.new("ShaderNodeLightPath")
        lp.location = (60, 240)

        bsdf_cam = nodes.new("ShaderNodeBsdfPrincipled")
        bsdf_cam.location = (-20, 40)
        set_socket(bsdf_cam, "Base Color", (0.86, 0.85, 0.83, 1.0))
        set_socket(bsdf_cam, "Roughness", 0.20)
        set_socket(bsdf_cam, "IOR", 1.50)
        set_socket(bsdf_cam, ("Coat Weight", "Clearcoat"), 0.45)
        set_socket(bsdf_cam, ("Coat Roughness", "Clearcoat Roughness"), 0.08)

        layer_wt = nodes.new("ShaderNodeLayerWeight")
        layer_wt.location = (-460, -80)
        set_socket(layer_wt, "Blend", 0.46)

        em_ramp = nodes.new("ShaderNodeValToRGB")
        em_ramp.location = (-260, -80)
        c_core = tuple(v for v in VOID_LAMP_COLOR_LINEAR) + (1.0,)
        c_rim = tuple(v * 0.26 for v in VOID_LAMP_COLOR_LINEAR) + (1.0,)
        em_ramp.color_ramp.elements[0].position = 0.0
        em_ramp.color_ramp.elements[0].color = c_core
        em_ramp.color_ramp.elements[1].position = 0.88
        em_ramp.color_ramp.elements[1].color = c_rim
        links.new(layer_wt.outputs["Facing"], em_ramp.inputs["Fac"])
        links.new(em_ramp.outputs["Color"], bsdf_cam.inputs["Emission Color" if "Emission Color" in bsdf_cam.inputs else "Emission"])
        set_socket(bsdf_cam, "Emission Strength", max(0.0, VOID_LAMP_CAMERA_EMISSION * intensity))

        emit_gi = nodes.new("ShaderNodeEmission")
        emit_gi.location = (-20, -220)
        set_socket(emit_gi, "Color", (*VOID_LAMP_COLOR_LINEAR, 1.0))
        set_socket(emit_gi, "Strength", max(0.0, VOID_LAMP_BOUNCE_EMISSION * intensity))

        mix_shader = nodes.new("ShaderNodeMixShader")
        mix_shader.location = (300, 0)
        links.new(lp.outputs["Is Camera Ray"], mix_shader.inputs["Fac"])
        links.new(emit_gi.outputs["Emission"], mix_shader.inputs[1])
        links.new(bsdf_cam.outputs["BSDF"], mix_shader.inputs[2])
        links.new(mix_shader.outputs["Shader"], out.inputs["Surface"])
    else:
        bsdf = nodes.new("ShaderNodeBsdfPrincipled")
        links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])
        set_socket(bsdf, "Base Color", (0.97, 0.97, 0.96, 1.0))
        set_socket(bsdf, "Roughness", 0.18)
        set_socket(bsdf, "IOR", 1.50)
        set_socket(bsdf, ("Subsurface Weight", "Subsurface"), 0.35)
        set_socket(bsdf, "Subsurface Scale", 0.015)
        set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.50)
        set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.06)

    return mat


def create_vase_trapeze_material(palette_hex, wall_thickness_m):
    """
    Builds the Vase Trapeze material from the plant's ColorCombination / palette_hex and
    Transparency parameters:
      • ColorCombination == 2 ('#4a4e54', Anthracite Black): rich deep architectural obsidian
        black with silky dual-lobe specular + clearcoat ribbons sculpting its curvy sides.
      • Other palettes (1, 3..10): true-to-palette linear color per ring.
      • Respects VASE_TRANSPARENCY (low/zero transmission when Transparency is low, preventing
        background bleed-through while preserving deep glazed/crystal edge depth).
    """
    clean_hex = palette_hex.strip().lower()
    tag = clean_hex.lstrip("#") or "default"
    is_black_palette = (globals().get("VASE_COLOR_COMBINATION", 0) == 2) or (clean_hex == "#4a4e54")

    mat = bpy.data.materials.new(f"Gallery_VaseTrapeze_Mat_{tag}")
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (620, 60)

    if is_black_palette:
        body_rgb = (0.0085, 0.0090, 0.0105)
        absorb_rgb = (0.025, 0.027, 0.032)
        shadow_rgb = (0.08, 0.08, 0.09)
        sss_weight = 0.0
        sss_radius = (0.20, 0.20, 0.22)
        base_roughness = 0.036
        coat_weight = 0.44
        coat_roughness = 0.007
        spec_min = 0.24
    else:
        r, g, b, _ = hex_to_linear_rgba(palette_hex)
        body_rgb = (r, g, b)
        absorb_rgb = (max(0.02, r), max(0.02, g), max(0.02, b))
        shadow_rgb = (0.14 + 0.65 * r, 0.14 + 0.65 * g, 0.14 + 0.65 * b)
        sss_weight = 0.06
        sss_radius = (max(0.15, r), max(0.15, g), max(0.15, b))
        base_roughness = 0.024
        coat_weight = 0.38
        coat_roughness = 0.006
        spec_min = 0.28

    tr = max(0.0, min(1.0, float(globals().get("VASE_TRANSPARENCY", 0.10))))
    trans_weight = (tr ** 1.35) * 0.85 if tr > 1e-4 else 0.0
    optical_depth = max(1.80, 9.00 * (1.0 - 0.72 * tr))

    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (120, 180)
    set_socket(bsdf, "Base Color", (*body_rgb, 1.0))
    set_socket(bsdf, "Roughness", base_roughness)
    set_socket(bsdf, "IOR", 1.56)
    set_socket(bsdf, ("Transmission Weight", "Transmission"), trans_weight)
    if sss_weight > 0.0:
        set_socket(bsdf, ("Subsurface Weight", "Subsurface"), sss_weight)
        set_socket(bsdf, "Subsurface Scale", 0.008)
        set_socket(bsdf, "Subsurface Radius", sss_radius)
    set_socket(bsdf, ("Specular Tint",), (0.95, 0.97, 1.0, 1.0))
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), coat_weight)
    set_socket(bsdf, "Coat IOR", 1.56)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), coat_roughness)

    # Suppress flat normal-incidence tabletop glare while amplifying specular ribbons along curvy sides
    lw = nodes.new("ShaderNodeLayerWeight")
    lw.location = (-340, 120)
    set_socket(lw, "Blend", 0.52)
    spec_ramp = nodes.new("ShaderNodeMapRange")
    spec_ramp.location = (-120, 120)
    set_socket(spec_ramp, "From Min", 0.0)
    set_socket(spec_ramp, "From Max", 0.72)
    set_socket(spec_ramp, "To Min", spec_min)
    set_socket(spec_ramp, "To Max", 1.00)
    links.new(lw.outputs["Facing"], spec_ramp.inputs["Value"])
    if "Specular IOR Level" in bsdf.inputs:
        links.new(spec_ramp.outputs["Result"], bsdf.inputs["Specular IOR Level"])
    elif "Specular" in bsdf.inputs:
        links.new(spec_ramp.outputs["Result"], bsdf.inputs["Specular"])

    if trans_weight > 1e-4:
        lp = nodes.new("ShaderNodeLightPath")
        shadow_fac = nodes.new("ShaderNodeMath")
        shadow_fac.operation = "MULTIPLY"
        shadow_fac.inputs[1].default_value = min(0.65, 0.55 * trans_weight)
        links.new(lp.outputs["Is Shadow Ray"], shadow_fac.inputs[0])

        transp = nodes.new("ShaderNodeBsdfTransparent")
        set_socket(transp, "Color", (*shadow_rgb, 1.0))

        mix_sh = nodes.new("ShaderNodeMixShader")
        links.new(shadow_fac.outputs["Value"], mix_sh.inputs["Fac"])
        links.new(bsdf.outputs["BSDF"], mix_sh.inputs[1])
        links.new(transp.outputs["BSDF"], mix_sh.inputs[2])
        links.new(mix_sh.outputs["Shader"], out.inputs["Surface"])

        eff_wall = max(wall_thickness_m, 0.0026)
        vol = nodes.new("ShaderNodeVolumeAbsorption")
        set_socket(vol, "Color", (*absorb_rgb, 1.0))
        set_socket(vol, "Density", optical_depth / (2.0 * eff_wall))
        links.new(vol.outputs["Volume"], out.inputs["Volume"])
    else:
        links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    return mat


def create_crystal_water_material():
    mat = bpy.data.materials.new("Gallery_Crystal_Vase_Water")
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputMaterial")
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    set_socket(bsdf, "Base Color", (0.99, 0.998, 1.0, 1.0))
    set_socket(bsdf, "Roughness", 0.006)
    set_socket(bsdf, "IOR", 1.333)
    set_socket(bsdf, ("Transmission Weight", "Transmission"), 1.0)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])
    return mat


def create_optical_mirror_material(name, tint_rgb=(0.95, 0.965, 0.985), roughness=0.012):
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputMaterial")
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    set_socket(bsdf, "Base Color", (*tint_rgb, 1.0))
    set_socket(bsdf, "Metallic", 1.0)
    set_socket(bsdf, "Roughness", roughness)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.35)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.006)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])
    return mat


def create_boucle_textile_material(name, col_lo, col_hi, scale=110.0):
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputMaterial")
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    noise = nodes.new("ShaderNodeTexNoise")
    set_socket(noise, "Scale", scale)
    set_socket(noise, "Detail", 12.0)
    set_socket(noise, "Roughness", 0.82)
    links.new(tc.outputs["Object"], noise.inputs["Vector"])

    ramp = nodes.new("ShaderNodeValToRGB")
    ramp.color_ramp.elements[0].position = 0.24
    ramp.color_ramp.elements[0].color = (*col_lo, 1.0)
    ramp.color_ramp.elements[1].position = 0.78
    ramp.color_ramp.elements[1].color = (*col_hi, 1.0)
    links.new(noise.outputs["Fac"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])

    set_socket(bsdf, "Roughness", 0.92)
    set_socket(bsdf, ("Sheen Weight", "Sheen"), 0.58)
    set_socket(bsdf, "Sheen Roughness", 0.65)

    bump = nodes.new("ShaderNodeBump")
    set_socket(bump, "Strength", 0.18)
    set_socket(bump, "Distance", 0.0022)
    links.new(noise.outputs["Fac"], bump.inputs["Height"])
    links.new(bump.outputs["Normal"], bsdf.inputs["Normal"])
    return mat


def create_museum_stone_material(name, col_lo, col_hi, scale=2.8, roughness=0.58):
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputMaterial")
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    tc = nodes.new("ShaderNodeTexCoord")
    noise = nodes.new("ShaderNodeTexNoise")
    set_socket(noise, "Scale", scale)
    set_socket(noise, "Detail", 7.0)
    set_socket(noise, "Distortion", 0.45)
    links.new(tc.outputs["Object"], noise.inputs["Vector"])

    ramp = nodes.new("ShaderNodeValToRGB")
    ramp.color_ramp.elements[0].position = 0.20
    ramp.color_ramp.elements[0].color = (*col_lo, 1.0)
    ramp.color_ramp.elements[1].position = 0.84
    ramp.color_ramp.elements[1].color = (*col_hi, 1.0)
    links.new(noise.outputs["Fac"], ramp.inputs["Fac"])
    links.new(ramp.outputs["Color"], bsdf.inputs["Base Color"])

    set_socket(bsdf, "Roughness", roughness)
    set_socket(bsdf, ("Specular IOR Level", "Specular"), 0.30)

    bump = nodes.new("ShaderNodeBump")
    set_socket(bump, "Strength", 0.035)
    set_socket(bump, "Distance", 0.0010)
    links.new(noise.outputs["Fac"], bump.inputs["Height"])
    links.new(bump.outputs["Normal"], bsdf.inputs["Normal"])
    return mat


def create_petal_material(name, inner_rgb, outer_rgb, sss_radius=(1.0, 0.45, 0.35)):
    mat = bpy.data.materials.new(name)
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputMaterial")
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])
    set_socket(bsdf, "Base Color", (*outer_rgb, 1.0))
    set_socket(bsdf, "Roughness", 0.34)
    set_socket(bsdf, ("Subsurface Weight", "Subsurface"), 0.40)
    set_socket(bsdf, "Subsurface Scale", 0.006)
    set_socket(bsdf, "Subsurface Radius", sss_radius)
    set_socket(bsdf, ("Sheen Weight", "Sheen"), 0.28)
    return mat


# ==============================================================================
# 2. PHYLLA COLLECTION BUILDERS (ALL 6 CURATED OBJECTS)
# ==============================================================================

def build_stools(col_stools):
    if not HAS_STOOL_DATA or not STOOL_VERTS:
        return
    mat_hero = create_monolithic_walnut_material("Gallery_Stool_Walnut_Hero", seed_offset=0.25, warmth_shift=0.35)
    hero = add_mesh_object("Phylla_Stool_Hero_450mm", STOOL_VERTS, STOOL_FACES, col_stools, material=mat_hero, smooth=True)
    hero.location = Vector((HERO_STOOL_XY[0], HERO_STOOL_XY[1], 0.0))
    hero.rotation_euler = (0.0, 0.0, STOOL_HERO_YAW_RAD)

    if INCLUDE_PLINTH_STACKED_STOOLS:
        mat_lo = create_monolithic_walnut_material("Gallery_Stool_Walnut_PlinthLower", seed_offset=1.65, warmth_shift=-0.15)
        mat_hi = create_monolithic_walnut_material("Gallery_Stool_Walnut_PlinthUpper", seed_offset=2.95, warmth_shift=0.45)
        base_yaw = STOOL_HERO_YAW_RAD - 0.58

        st_lo = add_mesh_object("Phylla_Stool_Plinth_Lower", STOOL_VERTS, STOOL_FACES, col_stools, material=mat_lo, smooth=True)
        st_lo.location = Vector((PLINTH_STOOL_XY[0], PLINTH_STOOL_XY[1], PLINTH_HEIGHT_M))
        st_lo.rotation_euler = (0.0, 0.0, base_yaw)

        st_hi = add_mesh_object("Phylla_Stool_Plinth_Upper", STOOL_VERTS, STOOL_FACES, col_stools, material=mat_hi, smooth=True)
        st_hi.location = Vector((PLINTH_STOOL_XY[0], PLINTH_STOOL_XY[1], PLINTH_HEIGHT_M + STOOL_STACK_DZ_M))
        st_hi.rotation_euler = (0.0, 0.0, base_yaw + STOOL_STACK_DTHETA_RAD)


def build_low_table(col_table):
    if not HAS_LOW_TABLE_DATA or not TABLE_INNER_VERTS:
        return Vector((LOW_TABLE_XY[0], LOW_TABLE_XY[1], LOW_TABLE_TOP_Z_M))

    mat_inner = create_blonde_ash_table_material("LowTable_Inner_BlondeAsh", (0.34, 0.24, 0.14), (0.48, 0.36, 0.22), angle_deg=14.0)
    mat_ext = create_blonde_ash_table_material("LowTable_Crescents_GoldenAsh", (0.28, 0.19, 0.11), (0.42, 0.30, 0.18), angle_deg=-22.0)
    mat_legs = create_simple_pbr_material("LowTable_Legs_BlackenedBronze", (0.025, 0.022, 0.019, 1.0), roughness=0.30, metallic=0.82)

    for name, vlist, flist, mat in (
        ("Phylla_LowTable_Inner_Top", TABLE_INNER_VERTS, TABLE_INNER_FACES, mat_inner),
        ("Phylla_LowTable_Crescent_Extensions", TABLE_EXT_VERTS, TABLE_EXT_FACES, mat_ext),
        ("Phylla_LowTable_Cylindrical_Legs", TABLE_LEGS_VERTS, TABLE_LEGS_FACES, mat_legs),
    ):
        obj = add_mesh_object(name, vlist, flist, col_table, material=mat, smooth=False)
        if obj is not None:
            # Flat-shade horizontal caps, smooth-shade vertical curved edges!
            for poly in obj.data.polygons:
                poly.use_smooth = abs(poly.normal.z) < 0.82
            obj.location = Vector((LOW_TABLE_XY[0], LOW_TABLE_XY[1], 0.0))
            obj.rotation_euler = (0.0, 0.0, LOW_TABLE_YAW_RAD)

    c_yaw, s_yaw = math.cos(LOW_TABLE_YAW_RAD), math.sin(LOW_TABLE_YAW_RAD)
    lx, ly = LOW_TABLE_VASE_LOCAL_XY
    vase_wx = LOW_TABLE_XY[0] + lx * c_yaw - ly * s_yaw
    vase_wy = LOW_TABLE_XY[1] + lx * s_yaw + ly * c_yaw
    return Vector((vase_wx, vase_wy, LOW_TABLE_TOP_Z_M))


def eval_vase_lut(lut, is_curved, y_val, y_min, y_span):
    if not is_curved or y_span <= 1e-9 or not lut:
        return 0.0
    u = max(0.0, min(1.0, (y_val - y_min) / y_span))
    pos = u * (len(lut) - 1)
    idx = min(int(pos), len(lut) - 2)
    frac = pos - idx
    return (1.0 - frac) * lut[idx] + frac * lut[idx + 1]


def build_vase_trapeze_on_low_table(vase_origin_world, cam_xy, col_vase):
    if not VASE_HAS_DATA or len(VASE_BASE_PROFILE) < 3:
        return

    n_az = len(VASE_BASE_PROFILE)
    cam_dir_xy = (cam_xy[0] - vase_origin_world.x, cam_xy[1] - vase_origin_world.y)
    view_align_rot = 0.0
    if VASE_HAS_REF_CAMERA:
        three_az = math.atan2(VASE_REF_CAM_DZ, VASE_REF_CAM_DX)
        bl_cam_az = math.atan2(cam_dir_xy[1], cam_dir_xy[0])
        view_align_rot = bl_cam_az - three_az

    s_bulb = 24
    s_wall = max(VASE_WALL_SUBDIVISIONS, 8)
    rim_u_steps = (0.10, 0.28, 0.50, 0.72, 0.90)

    beta = math.radians(VASE_BULBOUS_END_ANGLE_DEG)
    v1_r = VASE_BULBOUS_END_MAG_MM * (-math.sin(beta))
    v1_y = VASE_BULBOUS_END_MAG_MM * (-math.cos(beta))
    plancher_y = VASE_H_PLANCHER_MM
    vert_scale = (VASE_P2_BASE_H_MM - plancher_y) / max(VASE_P2_BASE_H_MM, 1e-6)

    base_ring_outer_rows = [[] for _ in range(s_wall + 1)]
    base_ring_inner_rows = [[] for _ in range(s_wall + 1)]
    bulb_outer_rows = [[] for _ in range(s_bulb + 1)]
    bulb_inner_rows = [[] for _ in range(s_bulb + 1)]
    lip_rows = [[] for _ in range(3)] if VASE_HAS_LIP else []
    rim_rows = [[] for _ in range(len(rim_u_steps))]

    raw_wall_thickness_sum = 0.0
    sum_out_x = sum_out_z = sum_in_x = sum_in_z = 0.0

    for i in range(n_az):
        (
            th_out0, th_in0,
            r_out_p2b, r_out_st_p1, r_out_top, y_out_top,
            r_in_p2b, r_in_st_p1, r_in_top, y_in_top,
            r_wall_lip_bot, y_lip_bot, r_lip_bot, r_lip_top,
        ) = VASE_BASE_PROFILE[i]

        th_out = th_out0 + view_align_rot
        th_in = th_in0 + view_align_rot
        co, so = math.cos(th_out), math.sin(th_out)
        ci, si = math.cos(th_in), math.sin(th_in)

        raw_wall_thickness_sum += abs(r_out_top - r_in_top)
        sum_out_x += r_out_p2b * co
        sum_out_z += r_out_p2b * so
        sum_in_x += r_in_p2b * ci
        sum_in_z += r_in_p2b * si

        y_top_wall_out = y_lip_bot if VASE_HAS_LIP else y_out_top
        r_top_wall_out = r_wall_lip_bot if VASE_HAS_LIP else r_out_top

        for rw in range(s_wall + 1):
            t_w = rw / float(s_wall)
            if rw == 0:
                ro, yo = r_top_wall_out, y_top_wall_out
                ri, yi = r_in_top, y_in_top
            elif rw == s_wall:
                ro, yo = r_out_p2b, VASE_P2_BASE_H_MM
                ri, yi = r_in_p2b, VASE_P2_BASE_H_MM
            else:
                yo = (1.0 - t_w) * y_top_wall_out + t_w * VASE_P2_BASE_H_MM
                uo = (yo - VASE_P2_BASE_H_MM) / max(VASE_BASE_RING_SPAN_MM, 1e-6)
                ro = (1.0 - uo) * r_out_p2b + uo * r_out_st_p1 + eval_vase_lut(VASE_BASE_OUT_DELTA_R_LUT, VASE_IS_CURVED_WALL, yo, VASE_P2_BASE_H_MM, VASE_BASE_RING_SPAN_MM)
                yi = (1.0 - t_w) * y_in_top + t_w * VASE_P2_BASE_H_MM
                ui = (yi - VASE_P2_BASE_H_MM) / max(VASE_BASE_RING_SPAN_MM, 1e-6)
                ri = (1.0 - ui) * r_in_p2b + ui * r_in_st_p1 + eval_vase_lut(VASE_BASE_IN_DELTA_R_LUT, VASE_IS_CURVED_WALL, yi, VASE_P2_BASE_H_MM, VASE_BASE_RING_SPAN_MM)

            base_ring_outer_rows[rw].append((ro * co, yo, ro * so))
            base_ring_inner_rows[rw].append((ri * ci, yi, ri * si))

        if VASE_HAS_LIP:
            lip_rows[0].append((r_wall_lip_bot * co, y_lip_bot, r_wall_lip_bot * so))
            lip_rows[1].append((r_lip_bot * co, y_lip_bot, r_lip_bot * so))
            lip_rows[2].append((r_lip_top * co, y_out_top, r_lip_top * so))
            r_rim_out = r_lip_top
        else:
            r_rim_out = r_out_top

        local_w_mm = max(2.0, abs(r_rim_out - r_in_top))
        for kr, u_rim in enumerate(rim_u_steps):
            arch = math.sin(u_rim * math.pi) * (0.42 * local_w_mm)
            rr = (1.0 - u_rim) * r_rim_out + u_rim * r_in_top
            yr = (1.0 - u_rim) * y_out_top + u_rim * y_in_top + arch
            px = (1.0 - u_rim) * (r_rim_out * co) + u_rim * (r_in_top * ci)
            pz = (1.0 - u_rim) * (r_rim_out * so) + u_rim * (r_in_top * si)
            cur_r = math.hypot(px, pz)
            if cur_r > 1e-6:
                px, pz = px * (rr / cur_r), pz * (rr / cur_r)
            rim_rows[kr].append((px, yr, pz))

        radial_scale = r_in_p2b / max(r_out_p2b, 1e-6)
        delta_r = r_out_p2b - r_out_st_p1
        delta_y = VASE_P2_BASE_H_MM - VASE_P1_H_MM
        if abs(delta_y) > 1e-6:
            delta_r += VASE_D_BASE_OUT_DY_AT_BOTTOM * delta_y
        l_ring = math.hypot(delta_r, delta_y)
        t0_r, t0_y = (delta_r / l_ring, delta_y / l_ring) if l_ring > 1e-6 else (0.0, -1.0)
        v0_r, v0_y = VASE_BULBOUS_START_MAG_MM * t0_r, VASE_BULBOUS_START_MAG_MM * t0_y

        p0_r, p0_y = r_out_p2b, VASE_P2_BASE_H_MM
        p1_r, p1_y = r_out_p2b + v0_r / 3.0, VASE_P2_BASE_H_MM + v0_y / 3.0
        p2_r, p2_y = r_out_p2b - v1_r / 3.0, 0.0 - v1_y / 3.0
        p3_r, p3_y = r_out_p2b, 0.0

        foot_bevel_mm = 0.0055 * VASE_P1_H_MM
        for s in range(s_bulb + 1):
            t = s / float(s_bulb)
            omt = 1.0 - t
            rs = (omt**3) * p0_r + 3.0 * (omt**2) * t * p1_r + 3.0 * omt * (t**2) * p2_r + (t**3) * p3_r
            ys = (omt**3) * p0_y + 3.0 * (omt**2) * t * p1_y + 3.0 * omt * (t**2) * p2_y + (t**3) * p3_y
            if s == 0:
                rs, ys = r_out_p2b, VASE_P2_BASE_H_MM
            elif s == s_bulb:
                rs, ys = r_out_p2b - 0.65 * foot_bevel_mm, 0.0
            elif s == s_bulb - 1 and ys < foot_bevel_mm:
                ys = max(ys, foot_bevel_mm)
            bulb_outer_rows[s].append((rs * co, ys, rs * so))
            if s == 0:
                bulb_inner_rows[s].append((r_in_p2b * ci, VASE_P2_BASE_H_MM, r_in_p2b * si))
            elif s == s_bulb:
                bulb_inner_rows[s].append((0.88 * r_in_p2b * ci, plancher_y, 0.88 * r_in_p2b * si))
            else:
                bulb_inner_rows[s].append((rs * radial_scale * ci, plancher_y + ys * vert_scale, rs * radial_scale * si))

    raw_meridian_rows = []
    for s in range(s_bulb, 0, -1):
        raw_meridian_rows.append(bulb_outer_rows[s])
    for rw in range(s_wall, -1, -1):
        raw_meridian_rows.append(base_ring_outer_rows[rw])
    if VASE_HAS_LIP:
        raw_meridian_rows.append(lip_rows[1])
        raw_meridian_rows.append(lip_rows[2])
    for kr in range(len(rim_u_steps)):
        raw_meridian_rows.append(rim_rows[kr])
    for rw in range(0, s_wall):
        raw_meridian_rows.append(base_ring_inner_rows[rw])
    for s in range(0, s_bulb + 1):
        raw_meridian_rows.append(bulb_inner_rows[s])

    min_raw_y = min(pt[1] for row in raw_meridian_rows for pt in row)
    max_raw_y = max(pt[1] for row in raw_meridian_rows for pt in row)
    scale = VASE_BASE_TARGET_HEIGHT_M / max(max_raw_y - min_raw_y, 1e-6)
    mean_wall_m = (raw_wall_thickness_sum / float(n_az)) * scale

    ox, oy, oz = vase_origin_world.x, vase_origin_world.y, vase_origin_world.z

    def to_world(pt_raw, extra_z_m=0.0):
        return Vector((
            ox + pt_raw[0] * scale,
            oy + pt_raw[2] * scale,
            oz + (pt_raw[1] - min_raw_y) * scale + extra_z_m,
        ))

    base_mb = MeshBuilder()
    world_base_rows = [[to_world(pt) for pt in row] for row in raw_meridian_rows]
    p_a, p_b, p_c = world_base_rows[1][0], world_base_rows[1][1], world_base_rows[2][0]
    flip_base = (p_b - p_a).cross(p_c - p_a).dot(Vector((p_a.x - ox, p_a.y - oy, 0.0))) < 0.0
    base_mb.add_grid(world_base_rows, cyclic_u=True, flip=flip_base)

    floor_center = to_world((sum_out_x / n_az, min_raw_y, sum_out_z / n_az))
    plancher_center = to_world((sum_in_x / n_az, plancher_y, sum_in_z / n_az))

    outer_floor_ring = world_base_rows[0]
    c_floor_idx = len(base_mb.verts)
    base_mb.verts.append(floor_center)
    ring_floor_base = len(base_mb.verts)
    base_mb.verts.extend(outer_floor_ring)
    for i in range(n_az):
        ni = (i + 1) % n_az
        if (outer_floor_ring[i] - floor_center).cross(outer_floor_ring[ni] - floor_center).z < 0.0:
            base_mb.faces.append((c_floor_idx, ring_floor_base + i, ring_floor_base + ni))
        else:
            base_mb.faces.append((c_floor_idx, ring_floor_base + ni, ring_floor_base + i))

    inner_floor_ring = world_base_rows[-1]
    c_pl_idx = len(base_mb.verts)
    base_mb.verts.append(plancher_center)
    ring_pl_base = len(base_mb.verts)
    base_mb.verts.extend(inner_floor_ring)
    for i in range(n_az):
        ni = (i + 1) % n_az
        if (inner_floor_ring[i] - plancher_center).cross(inner_floor_ring[ni] - plancher_center).z > 0.0:
            base_mb.faces.append((c_pl_idx, ring_pl_base + i, ring_pl_base + ni))
        else:
            base_mb.faces.append((c_pl_idx, ring_pl_base + ni, ring_pl_base + i))

    vase_mat_cache = {}

    def get_vase_ring_material(hex_code):
        key = hex_code.strip().lower()
        if key not in vase_mat_cache:
            vase_mat_cache[key] = create_vase_trapeze_material(hex_code, mean_wall_m)
        return vase_mat_cache[key]

    base_hex = globals().get("VASE_BASE_COLOR_HEX", "#4a4e54")
    base_mb.build_object("Phylla_VaseTrapeze_00_Base_25cm", col_vase, material=get_vase_ring_material(base_hex), smooth=True)

    optical_air_gap_m = 0.00018
    max_crystal_z_m = oz + VASE_BASE_TARGET_HEIGHT_M
    min_throat_r_m = min(math.hypot(pt[0] * scale, pt[2] * scale) for pt in base_ring_inner_rows[0])
    max_outer_r_m = max(math.hypot(v.x - ox, v.y - oy) for v in base_mb.verts)

    for layer_idx, layer in enumerate(VASE_UPPER_CRYSTAL_RINGS):
        h_idx = layer["ring_index"]
        dy_mm = layer["dy_mm"]
        rot_theta = layer["theta_rad"] + view_align_rot
        extra_z = (layer_idx + 1) * optical_air_gap_m

        r_outer_rows = [[] for _ in range(s_wall + 1)]
        r_inner_rows = [[] for _ in range(s_wall + 1)]
        r_lip_rows = [[] for _ in range(3)] if VASE_HAS_LIP else []
        r_top_rim_rows = [[] for _ in range(len(rim_u_steps))]
        r_bot_rim_rows = [[] for _ in range(len(rim_u_steps))]

        for i in range(len(VASE_RING_PROFILE)):
            (
                th_out0, th_in0,
                r_out_st_p2, r_out_st_p1, r_out_p2, r_out_top, y_out_top,
                r_in_st_p2, r_in_st_p1, r_in_p2, r_in_top, y_in_top,
                r_wall_lip_bot, y_lip_bot, r_lip_bot, r_lip_top,
            ) = VASE_RING_PROFILE[i]
            th_out, th_in = th_out0 + rot_theta, th_in0 + rot_theta
            co, so = math.cos(th_out), math.sin(th_out)
            ci, si = math.cos(th_in), math.sin(th_in)
            y_top_w_out = y_lip_bot if VASE_HAS_LIP else y_out_top
            r_top_w_out = r_wall_lip_bot if VASE_HAS_LIP else r_out_top

            for rw in range(s_wall + 1):
                tw = rw / float(s_wall)
                if rw == 0:
                    ro, yo = r_top_w_out, y_top_w_out
                    ri, yi = r_in_top, y_in_top
                elif rw == s_wall:
                    ro, yo = r_out_p2, VASE_P2_H_MM
                    ri, yi = r_in_p2, VASE_P2_H_MM
                else:
                    yo = (1.0 - tw) * y_top_w_out + tw * VASE_P2_H_MM
                    uo = (yo - VASE_P2_H_MM) / max(VASE_RING_HEIGHT_MM, 1e-6)
                    ro = (1.0 - uo) * r_out_st_p2 + uo * r_out_st_p1 + eval_vase_lut(VASE_RING_DELTA_R_LUT, VASE_IS_CURVED_WALL, yo, VASE_P2_H_MM, VASE_RING_HEIGHT_MM)
                    yi = (1.0 - tw) * y_in_top + tw * VASE_P2_H_MM
                    ui = (yi - VASE_P2_H_MM) / max(VASE_RING_HEIGHT_MM, 1e-6)
                    ri = (1.0 - ui) * r_in_st_p2 + ui * r_in_st_p1 + eval_vase_lut(VASE_RING_DELTA_R_LUT, VASE_IS_CURVED_WALL, yi, VASE_P2_H_MM, VASE_RING_HEIGHT_MM)
                r_outer_rows[rw].append((ro * co, yo + dy_mm, ro * so))
                r_inner_rows[rw].append((ri * ci, yi + dy_mm, ri * si))

            if VASE_HAS_LIP:
                r_lip_rows[0].append((r_wall_lip_bot * co, y_lip_bot + dy_mm, r_wall_lip_bot * so))
                r_lip_rows[1].append((r_lip_bot * co, y_lip_bot + dy_mm, r_lip_bot * so))
                r_lip_rows[2].append((r_lip_top * co, y_out_top + dy_mm, r_lip_top * so))
                r_rim_o = r_lip_top
            else:
                r_rim_o = r_out_top

            w_top_mm = max(2.0, abs(r_rim_o - r_in_top))
            w_bot_mm = max(2.0, abs(r_out_p2 - r_in_p2))
            for kr, u_rim in enumerate(rim_u_steps):
                arch_t = math.sin(u_rim * math.pi) * (0.42 * w_top_mm)
                rr_t = (1.0 - u_rim) * r_rim_o + u_rim * r_in_top
                yr_t = (1.0 - u_rim) * y_out_top + u_rim * y_in_top + dy_mm + arch_t
                px_t = (1.0 - u_rim) * (r_rim_o * co) + u_rim * (r_in_top * ci)
                pz_t = (1.0 - u_rim) * (r_rim_o * so) + u_rim * (r_in_top * si)
                cr_t = math.hypot(px_t, pz_t)
                if cr_t > 1e-6:
                    px_t, pz_t = px_t * (rr_t / cr_t), pz_t * (rr_t / cr_t)
                r_top_rim_rows[kr].append((px_t, yr_t, pz_t))

                arch_b = -math.sin(u_rim * math.pi) * (0.36 * w_bot_mm)
                rr_b = (1.0 - u_rim) * r_in_p2 + u_rim * r_out_p2
                yr_b = VASE_P2_H_MM + dy_mm + arch_b
                px_b = (1.0 - u_rim) * (r_in_p2 * ci) + u_rim * (r_out_p2 * co)
                pz_b = (1.0 - u_rim) * (r_in_p2 * si) + u_rim * (r_out_p2 * so)
                cr_b = math.hypot(px_b, pz_b)
                if cr_b > 1e-6:
                    px_b, pz_b = px_b * (rr_b / cr_b), pz_b * (rr_b / cr_b)
                r_bot_rim_rows[kr].append((px_b, yr_b, pz_b))

        ring_loop_raw = []
        for rw in range(s_wall, -1, -1):
            ring_loop_raw.append(r_outer_rows[rw])
        if VASE_HAS_LIP:
            ring_loop_raw.append(r_lip_rows[1])
            ring_loop_raw.append(r_lip_rows[2])
        for kr in range(len(rim_u_steps)):
            ring_loop_raw.append(r_top_rim_rows[kr])
        for rw in range(0, s_wall + 1):
            ring_loop_raw.append(r_inner_rows[rw])
        for kr in range(len(rim_u_steps)):
            ring_loop_raw.append(r_bot_rim_rows[kr])
        ring_loop_raw.append(r_outer_rows[s_wall])

        world_ring_rows = [[to_world(pt, extra_z) for pt in row] for row in ring_loop_raw]
        pa, pb, pc = world_ring_rows[0][0], world_ring_rows[0][1], world_ring_rows[1][0]
        flip_r = (pb - pa).cross(pc - pa).dot(Vector((pa.x - ox, pa.y - oy, 0.0))) < 0.0
        ring_mb = MeshBuilder()
        ring_mb.add_grid(world_ring_rows, cyclic_u=True, flip=flip_r)
        ring_hex = layer.get("palette_hex", base_hex)
        ring_mb.build_object(f"Phylla_VaseTrapeze_{h_idx:02d}_CrystalRing", col_vase, material=get_vase_ring_material(ring_hex), smooth=True)

        for v in ring_mb.verts:
            max_crystal_z_m = max(max_crystal_z_m, v.z)
            max_outer_r_m = max(max_outer_r_m, math.hypot(v.x - ox, v.y - oy))
        for pt in r_inner_rows[0]:
            min_throat_r_m = min(min_throat_r_m, math.hypot(pt[0] * scale, pt[2] * scale))

    if ADD_VASE_WATER_AND_FLOWERS:
        # Concave water column inside crystal base
        water_z = oz + 0.78 * VASE_BASE_TARGET_HEIGHT_M
        cavity_rings = []
        for row in reversed(bulb_inner_rows):
            wr = [to_world(pt) for pt in row]
            mz = sum(v.z for v in wr) / len(wr)
            if mz <= water_z:
                cavity_rings.append([Vector((ox + (v.x - ox) * 0.99, oy + (v.y - oy) * 0.99, v.z + 0.0003)) for v in wr])
        if len(cavity_rings) >= 3:
            top_w = [Vector((v.x, v.y, water_z)) for v in cavity_rings[-1]]
            cavity_rings.append(top_w)
            w_mb = MeshBuilder()
            pa, pb, pc = cavity_rings[1][0], cavity_rings[1][1], cavity_rings[2][0]
            flip_w = (pb - pa).cross(pc - pa).dot(Vector((pa.x - ox, pa.y - oy, 0.0))) < 0.0
            w_mb.add_grid(cavity_rings, cyclic_u=True, flip=flip_w)
            w_mb.build_object("Phylla_VaseTrapeze_Water", col_vase, material=create_crystal_water_material(), smooth=True)

        # Airy sculpted stems & ranunculus blossoms on top of Vase Trapeze
        rng = random.Random(RANDOM_SEED)
        plancher_z = plancher_center.z
        safe_r = 0.42 * max(0.014, min_throat_r_m)
        out_reach = max(0.80 * max_outer_r_m, 0.052)
        fwd = Vector((-cam_dir_xy[0], -cam_dir_xy[1], 0.0)).normalized()
        right = Vector((-fwd.y, fwd.x, 0.0))

        stem_mb = MeshBuilder()
        ivory_mb = MeshBuilder()
        blush_mb = MeshBuilder()
        apricot_mb = MeshBuilder()
        stamen_mb = MeshBuilder()

        specs = [
            ((-0.24, 0.18), (0.14, -0.10), (-0.50 * out_reach, -0.22 * out_reach, 0.105), 0.035, ivory_mb),
            ((0.28, -0.14), (-0.20, -0.14), (0.58 * out_reach, -0.20 * out_reach, 0.074), 0.033, blush_mb),
            ((-0.10, -0.24), (0.06, 0.16), (0.10 * out_reach, 0.14 * out_reach, 0.138), 0.031, apricot_mb),
            ((0.20, 0.22), (-0.26, 0.10), (-0.75 * out_reach, 0.08 * out_reach, 0.058), 0.022, blush_mb),
        ]
        for bx, nxy, (tx_r, ty_f, tz_up), bloom_r, p_mb in specs:
            p0 = Vector((ox, oy, plancher_z + 0.008)) + right * (bx[0] * safe_r) + fwd * (bx[1] * safe_r)
            pn = Vector((ox, oy, max_crystal_z_m - 0.012)) + right * (nxy[0] * safe_r) + fwd * (nxy[1] * safe_r)
            p3 = Vector((ox, oy, max_crystal_z_m + tz_up)) + right * tx_r + fwd * ty_f
            centers = []
            for s in range(14):
                t = s / 14.0
                centers.append(p0 * (1.0 - t) + pn * t)
            for s in range(13):
                t = s / 12.0
                omt = 1.0 - t
                pm1 = pn + Vector((0.0, 0.0, 0.055))
                pm2 = p3 - Vector(((p3.x - pn.x) * 0.35, (p3.y - pn.y) * 0.35, 0.035))
                centers.append(pn * (omt**3) + pm1 * (3 * omt * omt * t) + pm2 * (3 * omt * t * t) + p3 * (t**3))
            normals, binormals, radii = [], [], []
            prev_n = Vector((1.0, 0.0, 0.0))
            for k in range(len(centers)):
                tang = (centers[min(k + 1, len(centers) - 1)] - centers[max(k - 1, 0)]).normalized()
                nv = prev_n - tang * prev_n.dot(tang)
                nv = nv.normalized() if nv.length > 1e-5 else Vector((0.0, 1.0, 0.0)).cross(tang).normalized()
                prev_n = nv
                normals.append(nv)
                binormals.append(tang.cross(nv).normalized())
                radii.append(0.0018 * (1.0 - 0.30 * k / len(centers)))
            stem_mb.add_tube_along_frames(centers, normals, binormals, radii, segs=7)

            # Cupped phyllotactic petals
            z_ax = ((centers[-1] - centers[-2]).normalized() * 0.55 + (-fwd) * 0.45).normalized()
            x_ax = Vector((0.0, 0.0, 1.0)).cross(z_ax)
            x_ax = x_ax.normalized() if x_ax.length > 1e-4 else Vector((1.0, 0.0, 0.0))
            y_ax = z_ax.cross(x_ax).normalized()
            basis = Matrix((x_ax, y_ax, z_ax)).transposed()
            for kp in range(28):
                tp = kp / 27.0
                rot_z = Matrix.Rotation(kp * GOLDEN_ANGLE, 3, "Z")
                open_a = math.radians(11.0 + 58.0 * (tp ** 0.9))
                pl = bloom_r * (0.50 + 0.55 * (tp ** 0.62))
                pw = pl * 0.84
                rows = []
                for iv in range(7):
                    vv = iv / 6.0
                    hw = 0.5 * pw * (math.sin(min(1.0, vv * 0.92 + 0.08) * math.pi * 0.88) ** 0.72)
                    rl = pl * vv * math.sin(open_a)
                    zl = pl * (vv * math.cos(open_a) - 0.16 * vv * vv * math.sin(open_a))
                    row = []
                    for iu in range(5):
                        uu = (iu / 4.0) * 2.0 - 1.0
                        cup = 0.28 * pw * (1.0 - uu * uu) * math.sin(vv * math.pi)
                        row.append(centers[-1] + basis @ rot_z @ Vector((uu * hw, rl - cup, zl)))
                    rows.append(row)
                p_mb.add_grid(rows, cyclic_u=False, flip=False)

        stem_mb.build_object("Phylla_VaseTrapeze_Stems", col_vase, material=create_simple_pbr_material("Vase_Stem_Green", (0.035, 0.165, 0.045, 1.0), roughness=0.35))
        ivory_mb.build_object("Phylla_VaseTrapeze_Blossoms_Ivory", col_vase, material=create_petal_material("Vase_Petal_Ivory", (0.88, 0.72, 0.46), (0.99, 0.95, 0.88)))
        blush_mb.build_object("Phylla_VaseTrapeze_Blossoms_Blush", col_vase, material=create_petal_material("Vase_Petal_Blush", (0.72, 0.11, 0.22), (0.95, 0.56, 0.64)))
        apricot_mb.build_object("Phylla_VaseTrapeze_Blossoms_Apricot", col_vase, material=create_petal_material("Vase_Petal_Apricot", (0.86, 0.31, 0.07), (0.98, 0.74, 0.42)))


# ==============================================================================
# 3. BLACK 3-RING GUÉRIDON WITH GLASS WINDOWS ON THE HORIZONTAL AREAS
# ==============================================================================

def eval_gueridon_delta_r_mm(local_y_mm):
    if not GUERIDON_IS_CURVED_WALL or not GUERIDON_DELTA_R_LUT:
        return 0.0
    t = max(0.0, min(1.0, (local_y_mm - GUERIDON_P2_H_MM) / max(1e-6, GUERIDON_RING_HEIGHT_MM)))
    pos = t * (len(GUERIDON_DELTA_R_LUT) - 1)
    idx = min(int(pos), len(GUERIDON_DELTA_R_LUT) - 2)
    frac = pos - idx
    return GUERIDON_DELTA_R_LUT[idx] * (1.0 - frac) + GUERIDON_DELTA_R_LUT[idx + 1] * frac


def lookup_polar360(arr360, phi_rad):
    deg = math.degrees(phi_rad) % 360.0
    b0 = int(math.floor(deg)) % 360
    b1 = (b0 + 1) % 360
    fr = deg - math.floor(deg)
    return arr360[b0] * (1.0 - fr) + arr360[b1] * fr


def gueridon_outer_radius_at(rinfo, phi_rad, z_m):
    z0 = rinfo["z_bot"]
    z1 = lookup_polar360(rinfo["out_z_top"], phi_rad)
    if z_m < z0 - 0.015 or z_m > z1 + 0.02:
        return 0.0
    u = max(0.0, min(1.0, (z_m - z0) / max(1e-4, z1 - z0)))
    return (1.0 - u) * lookup_polar360(rinfo["out_r_bot"], phi_rad) + u * lookup_polar360(rinfo["out_r_top"], phi_rad)


def gueridon_inner_radius_at(rinfo, phi_rad, z_m):
    z0 = rinfo["z_plancher"]
    z1 = lookup_polar360(rinfo["in_z_rim"], phi_rad)
    u = max(0.0, min(1.0, (z_m - z0) / max(1e-4, z1 - z0)))
    return (1.0 - u) * lookup_polar360(rinfo["in_r_plancher"], phi_rad) + u * lookup_polar360(rinfo["in_r_rim"], phi_rad)


def triangulate_ear_clipping_2d(pts):
    def cross2(a, b, c):
        return (b[0] - a[0]) * (c[1] - a[1]) - (b[1] - a[1]) * (c[0] - a[0])

    def pt_in_tri(p, a, b, c):
        return cross2(a, b, p) >= -1e-9 and cross2(b, c, p) >= -1e-9 and cross2(c, a, p) >= -1e-9

    idx_list = list(range(len(pts)))
    tris = []
    guard = 0
    while len(idx_list) > 3 and guard < len(pts) * len(pts) * 2:
        guard += 1
        m = len(idx_list)
        ear_found = False
        for k in range(m):
            ip, ic, inx = idx_list[(k - 1) % m], idx_list[k], idx_list[(k + 1) % m]
            a, b, c = pts[ip], pts[ic], pts[inx]
            if cross2(a, b, c) <= 1e-11:
                continue
            inside = False
            for j in range(m):
                ij = idx_list[j]
                if ij in (ip, ic, inx):
                    continue
                if pt_in_tri(pts[ij], a, b, c):
                    inside = True
                    break
            if not inside:
                tris.append((ip, ic, inx))
                idx_list.pop(k)
                ear_found = True
                break
        if not ear_found:
            tris.append((idx_list[0], idx_list[1], idx_list[2]))
            idx_list.pop(1)
    if len(idx_list) == 3:
        tris.append((idx_list[0], idx_list[1], idx_list[2]))
    return tris


def build_extruded_2d_loop_slab(name, loop_xy, z_bot, z_top, col, mat):
    """Builds a clean watertight horizontal slab for a star/crescent 2D polygon in XY."""
    n = len(loop_xy)
    if n < 3:
        return None
    area2 = 0.0
    for i in range(n):
        x0, y0 = loop_xy[i]
        x1, y1 = loop_xy[(i + 1) % n]
        area2 += x0 * y1 - x1 * y0
    pts = list(loop_xy) if area2 >= 0.0 else list(reversed(loop_xy))
    tris = triangulate_ear_clipping_2d(pts)

    verts = []
    faces = []
    for x, y in pts:
        verts.append((x, y, z_top))
    for x, y in pts:
        verts.append((x, y, z_bot))
    np = len(pts)
    for i0, i1, i2 in tris:
        faces.append((i0, i1, i2))
        faces.append((np + i0, np + i2, np + i1))

    wt_base = len(verts)
    for x, y in pts:
        verts.append((x, y, z_top))
    wb_base = len(verts)
    for x, y in pts:
        verts.append((x, y, z_bot))
    for i in range(np):
        ni = (i + 1) % np
        faces.append((wb_base + i, wb_base + ni, wt_base + ni, wt_base + i))

    return add_mesh_object(name, verts, faces, col, material=mat, smooth=False)


def build_beveled_glass_slab_2d(name, loop_xy, z_bot, z_top, bevel_m, col, face_mat, edge_mat):
    """
    Builds a thick architectural float-glass slab resting ON TOP OF a ring border,
    with clear horizontal top/bottom faces (face_mat) and a 45° polished emerald-glass
    beveled perimeter edge (edge_mat).
    """
    n = len(loop_xy)
    if n < 3:
        return None
    area2 = 0.0
    for i in range(n):
        x0, y0 = loop_xy[i]
        x1, y1 = loop_xy[(i + 1) % n]
        area2 += x0 * y1 - x1 * y0
    pts = list(loop_xy) if area2 >= 0.0 else list(reversed(loop_xy))

    thick = max(1e-4, z_top - z_bot)
    bev = min(bevel_m, 0.28 * thick)

    inner_pts = []
    for i in range(n):
        pp = pts[(i - 1) % n]
        pc = pts[i]
        pn = pts[(i + 1) % n]
        dx0, dy0 = pc[0] - pp[0], pc[1] - pp[1]
        l0 = max(1e-8, math.hypot(dx0, dy0))
        n0x, n0y = -dy0 / l0, dx0 / l0

        dx1, dy1 = pn[0] - pc[0], pn[1] - pc[1]
        l1 = max(1e-8, math.hypot(dx1, dy1))
        n1x, n1y = -dy1 / l1, dx1 / l1

        mx, my = n0x + n1x, n0y + n1y
        ml = math.hypot(mx, my)
        if ml < 1e-6:
            mx, my = n0x, n0y
        else:
            mx, my = mx / ml, my / ml
        proj = max(0.45, mx * n0x + my * n0y)
        step_in = min(2.0 * bev, bev / proj)
        inner_pts.append((pc[0] + mx * step_in, pc[1] + my * step_in))

    tris = triangulate_ear_clipping_2d(inner_pts)
    verts = []
    faces = []
    face_mats = []

    # Top horizontal glass face (+Z)
    top_in_base = len(verts)
    for x, y in inner_pts:
        verts.append((x, y, z_top))
    # Bottom horizontal glass face (-Z)
    bot_in_base = len(verts)
    for x, y in inner_pts:
        verts.append((x, y, z_bot))
    for i0, i1, i2 in tris:
        faces.append((top_in_base + i0, top_in_base + i1, top_in_base + i2))
        face_mats.append(0)
        faces.append((bot_in_base + i0, bot_in_base + i2, bot_in_base + i1))
        face_mats.append(0)

    # Polished 45° top chamfer + vertical perimeter edge + 45° bottom chamfer
    r_ti = len(verts)
    for x, y in inner_pts:
        verts.append((x, y, z_top))
    r_to = len(verts)
    for x, y in pts:
        verts.append((x, y, z_top - bev))
    r_bo = len(verts)
    for x, y in pts:
        verts.append((x, y, z_bot + bev))
    r_bi = len(verts)
    for x, y in inner_pts:
        verts.append((x, y, z_bot))

    for i in range(n):
        ni = (i + 1) % n
        faces.append((r_to + i, r_to + ni, r_ti + ni, r_ti + i))
        face_mats.append(1)
        faces.append((r_bo + i, r_bo + ni, r_to + ni, r_to + i))
        face_mats.append(1)
        faces.append((r_bi + i, r_bi + ni, r_bo + ni, r_bo + i))
        face_mats.append(1)

    mesh = bpy.data.meshes.new(name + "_Mesh")
    mesh.from_pydata(verts, [], faces)
    mesh.update(calc_edges=True)
    for idx, poly in enumerate(mesh.polygons):
        poly.material_index = face_mats[idx]
        poly.use_smooth = face_mats[idx] == 1

    obj = bpy.data.objects.new(name, mesh)
    col.objects.link(obj)
    obj.data.materials.append(face_mat)
    obj.data.materials.append(edge_mat if edge_mat is not None else face_mat)
    return obj


def build_gueridon_near_sofa(cam_xy, col_gueridon):
    """
    Builds the scaled-down 3-ring rotated/stacked black Guéridon beside the gallery sofa,
    resting beveled architectural float-glass slabs ON TOP OF the ring borders (not within):
      • Full top glass tabletop resting on top of the outer border of Ring 3
      • Stepped horizontal crescent glass panes resting on top of the exposed borders of Ring 1 & Ring 2
    """
    if not GUERIDON_HAS_DATA or len(GUERIDON_RING_PROFILE) < 3 or not GUERIDON_LAYERS:
        return

    gx, gy = GUERIDON_XY
    max_y_rel_mm = GUERIDON_RING_HEIGHT_MM
    for layer in GUERIDON_LAYERS:
        dy_rel = layer["dy_rel_mm"]
        for row in GUERIDON_RING_PROFILE:
            max_y_rel_mm = max(max_y_rel_mm, (row[6] - GUERIDON_P2_H_MM) + dy_rel)

    scale = GUERIDON_TARGET_HEIGHT_M / max(max_y_rel_mm, 1.0)

    cam_az_from_g = math.atan2(cam_xy[1] - gy, cam_xy[0] - gx)
    bulge_i = max(range(len(GUERIDON_RING_PROFILE)), key=lambda idx: GUERIDON_RING_PROFILE[idx][5])
    th_bulge = GUERIDON_RING_PROFILE[bulge_i][0]
    if len(GUERIDON_LAYERS) >= 2:
        step_th = GUERIDON_LAYERS[1]["theta_rad"] - GUERIDON_LAYERS[0]["theta_rad"]
    else:
        step_th = 0.0
    d_step = ((-step_th + math.pi) % (2.0 * math.pi)) - math.pi
    delta_alpha = cam_az_from_g + th_bulge - 0.5 * d_step

    m_pts = len(GUERIDON_RING_PROFILE)
    s_wall = max(8, GUERIDON_WALL_SUBDIVISIONS)
    use_foot_rim = GUERIDON_HAS_FOOT_RIM and len(GUERIDON_FOOT_RIM_PROFILE) == m_pts

    interior_floor_mat = create_simple_pbr_material(
        "Gueridon_Interior_CharcoalWell",
        (0.022, 0.022, 0.026, 1.0),
        roughness=0.46,
    )
    window_glass_mat = create_gueridon_window_glass_material()
    window_edge_mat = create_gueridon_glass_edge_material()

    ring_infos = []

    for ring_idx, layer in enumerate(GUERIDON_LAYERS):
        dy_rel_mm = layer["dy_rel_mm"]
        theta_off = layer["theta_rad"]
        z_bot_m = dy_rel_mm * scale
        black_mat = create_gueridon_black_material(ring_idx)

        profiles_xyz = []
        floor_outer_ring = []
        plancher_inner_ring = []
        outer_wall_bot_ring = []
        foot_out_ring, foot_in_ring, recess_out_ring = [], [], []

        def go_pt_to_bl(x_mm, y_local_mm, z_mm):
            r = math.hypot(x_mm, z_mm)
            th = math.atan2(z_mm, x_mm)
            phi = -(th + theta_off) + delta_alpha
            return (
                gx + r * math.cos(phi) * scale,
                gy + r * math.sin(phi) * scale,
                (y_local_mm - GUERIDON_P2_H_MM + dy_rel_mm) * scale,
            )

        bins_in_r_rim = [0.0] * 360
        bins_in_z_rim = [0.0] * 360
        bins_in_r_plancher = [0.0] * 360
        bins_in_wt = [0.0] * 360

        bins_out_r_bot = [0.0] * 360
        bins_out_r_top = [0.0] * 360
        bins_out_z_top = [0.0] * 360
        bins_out_wt = [0.0] * 360

        for i in range(m_pts):
            (
                th_out, th_in,
                r_out_st_p2, r_out_st_p1, r_out_p2, r_out_top, y_out_top,
                r_in_st_p2, r_in_st_p1, r_in_pl, y_in_pl, r_in_top, y_in_top,
                r_wall_lip_bot, y_lip_bot, r_lip_bot, r_lip_top,
            ) = GUERIDON_RING_PROFILE[i]

            phi_out = -(th_out + theta_off) + delta_alpha
            phi_in = -(th_in + theta_off) + delta_alpha
            co_o, si_o = math.cos(phi_out), math.sin(phi_out)
            co_i, si_i = math.cos(phi_in), math.sin(phi_in)

            def pt_out(r_mm, y_local_mm):
                rm = r_mm * scale
                zm = (y_local_mm - GUERIDON_P2_H_MM + dy_rel_mm) * scale
                return (gx + rm * co_o, gy + rm * si_o, zm)

            def pt_in(r_mm, y_local_mm):
                rm = r_mm * scale
                zm = (y_local_mm - GUERIDON_P2_H_MM + dy_rel_mm) * scale
                return (gx + rm * co_i, gy + rm * si_i, zm)

            def pt_blend(u_in, r_mm, y_local_mm):
                dphi = (phi_in - phi_out + math.pi) % (2.0 * math.pi) - math.pi
                ph = phi_out + u_in * dphi
                rm = r_mm * scale
                zm = (y_local_mm - GUERIDON_P2_H_MM + dy_rel_mm) * scale
                return (gx + rm * math.cos(ph), gy + rm * math.sin(ph), zm)

            sec = []
            y_wall_end = y_lip_bot if GUERIDON_HAS_LIP else y_out_top
            r_wall_end = r_wall_lip_bot if GUERIDON_HAS_LIP else r_out_top

            if use_foot_rim:
                ow_x, ow_y, ow_z, fo_x, fo_y, fo_z, fi_x, fi_y, fi_z, ro_x, ro_y, ro_z = GUERIDON_FOOT_RIM_PROFILE[i]
                pt_ow = go_pt_to_bl(ow_x, ow_y, ow_z)
                outer_wall_bot_ring.append(pt_ow)
                foot_out_ring.append(go_pt_to_bl(fo_x, fo_y, fo_z))
                foot_in_ring.append(go_pt_to_bl(fi_x, fi_y, fi_z))
                recess_out_ring.append(go_pt_to_bl(ro_x, ro_y, ro_z))
                y_wall_start = ow_y
                for s in range(s_wall + 1):
                    if s == 0:
                        sec.append(pt_ow)
                        continue
                    elif s == s_wall:
                        yl, rl = y_wall_end, r_wall_end
                    else:
                        yl = y_wall_start + (s / float(s_wall)) * (y_wall_end - y_wall_start)
                        u = (yl - GUERIDON_P2_H_MM) / max(1e-6, GUERIDON_RING_HEIGHT_MM)
                        rl = (1.0 - u) * r_out_st_p2 + u * r_out_st_p1 + eval_gueridon_delta_r_mm(yl)
                    sec.append(pt_out(rl, yl))
            else:
                foot_bev_mm = min(1.6, 0.08 * max(1.0, y_wall_end - GUERIDON_P2_H_MM))
                sec.append(pt_out(max(1.0, r_out_p2 - 0.8 * foot_bev_mm), GUERIDON_P2_H_MM))
                for s in range(s_wall + 1):
                    yl = (GUERIDON_P2_H_MM + foot_bev_mm) + (s / float(s_wall)) * (y_wall_end - (GUERIDON_P2_H_MM + foot_bev_mm))
                    if s == s_wall:
                        rl = r_wall_end
                    else:
                        u = (yl - GUERIDON_P2_H_MM) / max(1e-6, GUERIDON_RING_HEIGHT_MM)
                        rl = (1.0 - u) * r_out_st_p2 + u * r_out_st_p1 + eval_gueridon_delta_r_mm(yl)
                    sec.append(pt_out(rl, yl))

            if GUERIDON_HAS_LIP:
                lip_w_bot = max(0.0, r_lip_bot - r_wall_lip_bot)
                lip_w_top = max(0.0, r_lip_top - r_out_top)
                lip_h = max(0.0, y_out_top - y_lip_bot)
                b_lip = min(1.4, 0.18 * lip_w_bot, 0.18 * lip_h)
                s_lip = max(4, s_wall // 2) if GUERIDON_IS_CURVED_WALL else 1
                for s in range(s_lip + 1):
                    tc = s / float(max(1, s_lip))
                    yl = (1.0 - tc) * y_lip_bot + tc * y_out_top
                    u = (yl - GUERIDON_P2_H_MM) / max(1e-6, GUERIDON_RING_HEIGHT_MM)
                    off = (1.0 - tc) * lip_w_bot + tc * lip_w_top
                    rl = (1.0 - u) * r_out_st_p2 + u * r_out_st_p1 + eval_gueridon_delta_r_mm(yl) + off
                    sec.append(pt_out(rl, yl))
                r_rim_outer = r_lip_top - b_lip
            else:
                r_rim_outer = r_out_top

            # Flat horizontal top border landing so the glass slab seats cleanly ON TOP OF the border
            y_border_mm = max(y_out_top, y_in_top)
            rim_span_tot = max(0.5, r_rim_outer - r_in_top)
            b_in = min(1.4, 0.18 * rim_span_tot, 0.10 * max(1.0, y_in_top - y_in_pl))
            sec.append(pt_out(r_rim_outer, y_border_mm))
            sec.append(pt_blend(0.5, 0.5 * (r_rim_outer + r_in_top + b_in), y_border_mm))
            sec.append(pt_in(r_in_top + b_in, y_border_mm))

            for s in range(s_wall, -1, -1):
                yl = y_in_pl + (s / float(s_wall)) * ((y_in_top - b_in) - y_in_pl)
                if s == 0:
                    rl = r_in_pl
                else:
                    u = (yl - GUERIDON_P2_H_MM) / max(1e-6, GUERIDON_RING_HEIGHT_MM)
                    rl = (1.0 - u) * r_in_st_p2 + u * r_in_st_p1 + eval_gueridon_delta_r_mm(yl)
                sec.append(pt_in(rl, yl))

            profiles_xyz.append(sec)
            floor_outer_ring.append(sec[0])
            plancher_inner_ring.append(sec[-1])

            deg_in = math.degrees(phi_in) % 360.0
            bi0 = int(math.floor(deg_in)) % 360
            bi1 = (bi0 + 1) % 360
            fri = deg_in - math.floor(deg_in)
            for b_idx, w in ((bi0, 1.0 - fri), (bi1, fri)):
                bins_in_r_rim[b_idx] += w * (r_in_top * scale)
                bins_in_z_rim[b_idx] += w * ((y_border_mm - GUERIDON_P2_H_MM + dy_rel_mm) * scale)
                bins_in_r_plancher[b_idx] += w * (r_in_pl * scale)
                bins_in_wt[b_idx] += w

            deg_out = math.degrees(phi_out) % 360.0
            bo0 = int(math.floor(deg_out)) % 360
            bo1 = (bo0 + 1) % 360
            fro = deg_out - math.floor(deg_out)
            r_max_out_m = (r_lip_top if GUERIDON_HAS_LIP else r_out_top) * scale
            for b_idx, w in ((bo0, 1.0 - fro), (bo1, fro)):
                bins_out_r_bot[b_idx] += w * (r_out_p2 * scale)
                bins_out_r_top[b_idx] += w * r_max_out_m
                bins_out_z_top[b_idx] += w * ((y_border_mm - GUERIDON_P2_H_MM + dy_rel_mm) * scale)
                bins_out_wt[b_idx] += w

        for _ in range(4):
            for b in range(360):
                bp, bn = (b - 1) % 360, (b + 1) % 360
                if bins_in_wt[b] <= 1e-5:
                    wt = bins_in_wt[bp] + bins_in_wt[bn]
                    if wt > 1e-5:
                        bins_in_r_rim[b] = bins_in_r_rim[bp] + bins_in_r_rim[bn]
                        bins_in_z_rim[b] = bins_in_z_rim[bp] + bins_in_z_rim[bn]
                        bins_in_r_plancher[b] = bins_in_r_plancher[bp] + bins_in_r_plancher[bn]
                        bins_in_wt[b] = wt
                if bins_out_wt[b] <= 1e-5:
                    wto = bins_out_wt[bp] + bins_out_wt[bn]
                    if wto > 1e-5:
                        bins_out_r_bot[b] = bins_out_r_bot[bp] + bins_out_r_bot[bn]
                        bins_out_r_top[b] = bins_out_r_top[bp] + bins_out_r_top[bn]
                        bins_out_z_top[b] = bins_out_z_top[bp] + bins_out_z_top[bn]
                        bins_out_wt[b] = wto
        for b in range(360):
            inv_i = 1.0 / max(1e-6, bins_in_wt[b])
            bins_in_r_rim[b] *= inv_i
            bins_in_z_rim[b] *= inv_i
            bins_in_r_plancher[b] *= inv_i

            inv_o = 1.0 / max(1e-6, bins_out_wt[b])
            bins_out_r_bot[b] *= inv_o
            bins_out_r_top[b] *= inv_o
            bins_out_z_top[b] *= inv_o

        p_len = len(profiles_xyz[0])
        verts = []
        faces = []
        for i in range(m_pts):
            verts.extend(profiles_xyz[i])
        for i in range(m_pts):
            ni = (i + 1) % m_pts
            b0, b1 = i * p_len, ni * p_len
            for s in range(p_len - 1):
                faces.append((b0 + s, b0 + s + 1, b1 + s + 1, b1 + s))

        def add_quad_strip(ring_a, ring_b):
            ba = len(verts)
            verts.extend(ring_a)
            bb = len(verts)
            verts.extend(ring_b)
            for idx in range(m_pts):
                nidx = (idx + 1) % m_pts
                faces.append((ba + idx, bb + idx, bb + nidx, ba + nidx))

        if use_foot_rim:
            add_quad_strip(foot_out_ring, outer_wall_bot_ring)
            add_quad_strip(foot_in_ring, foot_out_ring)
            add_quad_strip(recess_out_ring, foot_in_ring)

        underside_outer = recess_out_ring if use_foot_rim else floor_outer_ring
        cz_pl = sum(p[2] for p in plancher_inner_ring) / m_pts

        pl_base = len(verts)
        verts.extend(plancher_inner_ring)
        cx_pl = sum(p[0] for p in plancher_inner_ring) / m_pts
        cy_pl = sum(p[1] for p in plancher_inner_ring) / m_pts
        pl_center = len(verts)
        verts.append((cx_pl, cy_pl, cz_pl))

        fl_base = len(verts)
        verts.extend(underside_outer)
        fl_center = len(verts)
        verts.append((
            sum(p[0] for p in underside_outer) / m_pts,
            sum(p[1] for p in underside_outer) / m_pts,
            sum(p[2] for p in underside_outer) / m_pts,
        ))
        for i in range(m_pts):
            ni = (i + 1) % m_pts
            faces.append((pl_center, pl_base + ni, pl_base + i))
            faces.append((fl_center, fl_base + i, fl_base + ni))

        add_mesh_object(f"Phylla_Gueridon_Black_Ring_{ring_idx + 1:02d}", verts, faces, col_gueridon, material=black_mat, smooth=True)

        liner_xy = [
            (gx + (p[0] - gx) * 0.96, gy + (p[1] - gy) * 0.96)
            for p in plancher_inner_ring[::max(1, m_pts // 72)]
        ]
        build_extruded_2d_loop_slab(
            f"Phylla_Gueridon_Interior_Floor_{ring_idx + 1:02d}",
            liner_xy,
            cz_pl + 0.0005,
            cz_pl + 0.0025,
            col_gueridon,
            interior_floor_mat,
        )

        ring_infos.append({
            "index": ring_idx,
            "z_bot": z_bot_m,
            "z_plancher": cz_pl,
            "z_border_top": max(bins_out_z_top),
            "in_r_rim": bins_in_r_rim,
            "in_z_rim": bins_in_z_rim,
            "in_r_plancher": bins_in_r_plancher,
            "out_r_bot": bins_out_r_bot,
            "out_r_top": bins_out_r_top,
            "out_z_top": bins_out_z_top,
        })

    # --------------------------------------------------------------------------
    # FIT BEVELED ARCHITECTURAL GLASS ON TOP OF THE RING BORDERS (NOT WITHIN)
    # --------------------------------------------------------------------------
    num_rings = len(ring_infos)
    for r_idx, rinfo in enumerate(ring_infos):
        z_border = rinfo["z_border_top"]

        if r_idx == num_rings - 1:
            # Top Ring (Ring 3): slim horizontal beveled black glass tabletop resting ON TOP OF the outer border of Ring 3
            z_win_bot = z_border + 0.00015
            z_win_top = z_win_bot + GUERIDON_TOP_GLASS_THICKNESS_M
            top_loop_xy = []
            for k in range(180):
                phi = math.radians(k * 2.0)
                r_border_out = max(0.020, lookup_polar360(rinfo["out_r_top"], phi) - 0.0003)
                top_loop_xy.append((gx + r_border_out * math.cos(phi), gy + r_border_out * math.sin(phi)))

            build_beveled_glass_slab_2d(
                "Phylla_Gueridon_Window_Top_Horizontal",
                top_loop_xy,
                z_win_bot,
                z_win_top,
                GUERIDON_GLASS_BEVEL_M,
                col_gueridon,
                window_glass_mat,
                window_edge_mat,
            )
        else:
            # Lower / Middle Rings (Ring 1 & Ring 2): slim beveled black crescent glass resting ON TOP OF the exposed ring border
            r_above = ring_infos[r_idx + 1]
            z_win_bot = z_border + 0.00015
            z_win_top = z_win_bot + GUERIDON_CRESCENT_GLASS_THICKNESS_M
            fine_n = 360
            gaps = []
            r_out_border_arr = []
            r_ab_arr = []
            for b in range(fine_n):
                phi = math.radians(b)
                ri_rim = lookup_polar360(rinfo["in_r_rim"], phi)
                ro_border = lookup_polar360(rinfo["out_r_top"], phi) - 0.0003
                ra = max(
                    gueridon_outer_radius_at(r_above, phi, z_win_bot),
                    gueridon_outer_radius_at(r_above, phi, z_win_top),
                ) + 0.0022
                r_out_border_arr.append(ro_border)
                r_ab_arr.append(ra)
                gaps.append(ri_rim - ra)

            min_gap_thresh = 0.0155
            open_mask = [g >= min_gap_thresh for g in gaps]
            if any(open_mask) and not all(open_mask):
                start_b = next(b for b in range(fine_n) if not open_mask[b])
                in_seg = False
                seg_s = 0
                segs = []
                for step in range(fine_n + 1):
                    b = (start_b + step) % fine_n
                    if step < fine_n and open_mask[b]:
                        if not in_seg:
                            in_seg = True
                            seg_s = step
                    else:
                        if in_seg:
                            seg_len = step - seg_s
                            if seg_len >= 10:
                                segs.append(((start_b + seg_s) % fine_n, seg_len))
                            in_seg = False

                for s_i, (seg_start, seg_len) in enumerate(segs):
                    cres_loop = []
                    # Outer arc resting ON TOP OF the lower ring's outer border (increasing phi)
                    for step in range(0, seg_len, 2):
                        b = (seg_start + step) % fine_n
                        phi = math.radians(b)
                        rr = r_out_border_arr[b]
                        cres_loop.append((gx + rr * math.cos(phi), gy + rr * math.sin(phi)))
                    b_end = (seg_start + seg_len - 1) % fine_n
                    phi_end = math.radians(b_end)
                    rm_end = 0.5 * (r_out_border_arr[b_end] + r_ab_arr[b_end])
                    cres_loop.append((gx + rm_end * math.cos(phi_end), gy + rm_end * math.sin(phi_end)))

                    # Inner arc clearing the upper ring's outer wall (decreasing phi)
                    for step in range(seg_len - 1, -1, -2):
                        b = (seg_start + step) % fine_n
                        phi = math.radians(b)
                        rr = r_ab_arr[b]
                        cres_loop.append((gx + rr * math.cos(phi), gy + rr * math.sin(phi)))
                    phi_st = math.radians(seg_start)
                    rm_st = 0.5 * (r_out_border_arr[seg_start] + r_ab_arr[seg_start])
                    cres_loop.append((gx + rm_st * math.cos(phi_st), gy + rm_st * math.sin(phi_st)))

                    build_beveled_glass_slab_2d(
                        f"Phylla_Gueridon_Window_Ring_{r_idx + 1:02d}_Crescent_{s_i + 1:02d}",
                        cres_loop,
                        z_win_bot,
                        z_win_top,
                        GUERIDON_GLASS_BEVEL_M,
                        col_gueridon,
                        window_glass_mat,
                        window_edge_mat,
                    )


# ==============================================================================
# 4. WALL MIRROR & WALL CLOCK (GOLD, ALABASTER & PLATINUM) ON EXHIBITION WALL
# ==============================================================================

def build_mirror_and_clock_on_wall(col_wall_art):
    wall_y = GALLERY_WALL_Y_M
    cleat_mat = create_simple_pbr_material("Museum_Wall_Cleat_Black", (0.025, 0.025, 0.028, 1.0), roughness=0.55, metallic=0.50)

    if HAS_MIRROR_DATA and MIRROR_CORE_VERTS:
        mx, mz = MIRROR_WALL_XZ
        my = wall_y - 0.014
        mat_core = create_optical_mirror_material("Phylla_Mirror_SilverCore", (0.95, 0.965, 0.985), roughness=0.010)
        petal_tint = (0.95, 0.80, 0.84) if MIRROR_DISTINCT_PETALS else (0.94, 0.96, 0.98)
        mat_petals = create_optical_mirror_material("Phylla_Mirror_VenetianRosePetals", petal_tint, roughness=0.014)

        core_obj = add_mesh_object("Phylla_Mirror_Central_Core", MIRROR_CORE_VERTS, MIRROR_CORE_FACES, col_wall_art, material=mat_core, smooth=False)
        if core_obj is not None:
            core_obj.location = Vector((mx, my, mz))
        pet_obj = add_mesh_object("Phylla_Mirror_Crescent_Petals", MIRROR_PETALS_VERTS, MIRROR_PETALS_FACES, col_wall_art, material=mat_petals, smooth=False)
        if pet_obj is not None:
            pet_obj.location = Vector((mx, my, mz))

        add_cylinder_rod("Phylla_Mirror_WallCleat", (mx, wall_y, mz), (mx, my + 0.001, mz), 0.16, 0.16, 32, col_wall_art, cleat_mat)

    if HAS_CLOCK_DATA and CLOCK_OUTER_VERTS:
        cx, cz = CLOCK_WALL_XZ
        cy = wall_y - 0.016
        # Noble horological triad: Gold (Back / Outer), Alabaster (Hours), Platinum (Minutes)
        mat_back_gold = create_clock_gold_material()
        mat_hours_alabaster = create_clock_alabaster_material()
        mat_minutes_platinum = create_clock_platinum_material()

        for cname, vlist, flist, cmat, extra_y in (
            ("Phylla_Clock_Outer_Disc", CLOCK_OUTER_VERTS, CLOCK_OUTER_FACES, mat_back_gold, 0.0),
            ("Phylla_Clock_Minutes_Disc", CLOCK_MINUTES_VERTS, CLOCK_MINUTES_FACES, mat_minutes_platinum, -0.006),
            ("Phylla_Clock_Hours_Disc", CLOCK_HOURS_VERTS, CLOCK_HOURS_FACES, mat_hours_alabaster, -0.012),
        ):
            cobj = add_mesh_object(cname, vlist, flist, col_wall_art, material=cmat, smooth=False)
            if cobj is not None:
                for poly in cobj.data.polygons:
                    poly.use_smooth = abs(poly.normal.y) < 0.82
                if hasattr(cobj.data, "set_sharp_from_angle"):
                    cobj.data.set_sharp_from_angle(angle=math.radians(35.0))
                cobj.location = Vector((cx, cy + extra_y, cz))

        if CLOCK_SHAFT_RADIUS_M > 0.0005:
            add_cylinder_rod(
                "Phylla_Clock_Central_Shaft_Pin",
                (cx, wall_y, cz),
                (cx, cy - CLOCK_FRONT_DEPTH_M - 0.016, cz),
                CLOCK_SHAFT_RADIUS_M,
                CLOCK_SHAFT_RADIUS_M * 0.88,
                28,
                col_wall_art,
                mat_back_gold,
            )


# ==============================================================================
# 4B. TUBE VASE CEILING SUSPENSION WITH PHYLLOTACTIC VOID LAMPS
# ==============================================================================

def get_suspension_ring_base_curves(ring_idx):
    ring_bots = globals().get("SUSP_RING_BOTTOMS", [])
    ring_tops = globals().get("SUSP_RING_TOPS", [])
    b = ring_bots[ring_idx] if 0 <= ring_idx < len(ring_bots) else SUSP_BASE_BOTTOM
    t = ring_tops[ring_idx] if 0 <= ring_idx < len(ring_tops) else SUSP_BASE_TOP
    return b, t


def build_suspension_repetition_loops(theta_offset, ring_idx=0):
    reps = max(1, SUSP_RADIAL_REPETITIONS)
    base_bot, base_top = get_suspension_ring_base_curves(ring_idx)
    raw_bot, raw_top = [], []
    n_pts = min(len(base_bot), len(base_top))
    for k in range(reps):
        tot_off = theta_offset + k * 2.0 * math.pi / reps
        seg_b, seg_t = [], []
        for i in range(n_pts):
            th_b, r_b, y_b = base_bot[i]
            th_t, r_t, y_t = base_top[i]
            seg_b.append((th_b + tot_off, r_b, y_b))
            seg_t.append((th_t + tot_off, r_t, y_t))
        raw_bot.append(seg_b)
        raw_top.append(seg_t)

    def pt3(th, r, y):
        return (r * math.cos(th), y, r * math.sin(th))

    def dist3(a, b):
        return math.sqrt((a[0] - b[0]) ** 2 + (a[1] - b[1]) ** 2 + (a[2] - b[2]) ** 2)

    all_stitch = True
    for k in range(reps):
        nxt = (k + 1) % reps
        if dist3(pt3(*raw_bot[k][-1]), pt3(*raw_bot[nxt][0])) > 0.5 or dist3(pt3(*raw_top[k][-1]), pt3(*raw_top[nxt][0])) > 0.5:
            all_stitch = False
            break
    if all_stitch:
        merged_b, merged_t = [], []
        for k in range(reps):
            merged_b.extend(raw_bot[k][:-1])
            merged_t.extend(raw_top[k][:-1])
        return [(merged_b, merged_t, True)]
    return [(raw_bot[k], raw_top[k], False) for k in range(reps)]


def build_single_suspension_void_lamp(lamp, ox, oy, scale, z_offset_m, delta_alpha, n_seg):
    """
    Builds a 3D spherical white opal lamp nestled inside the suspension at one phyllotactic void,
    resting tangentially against the inner edges of the rings.
    """
    th_c = lamp["theta_rad"]
    y_c_mm = lamp["y_mm"]
    r_in_mm = lamp["r_in_mm"]
    r_out_mm = lamp["r_out_mm"]
    void_r_mm = lamp["void_radius_mm"]

    if abs(SUSP_VOID_LAMP_DIAMETER - SUSP_EMITTED_LAMP_DIAMETER) < 1e-5:
        sph_r_mm = lamp["sphere_radius_mm"]
        ctr_r_mm = lamp["center_r_mm"]
    else:
        sph_r_mm = max(0.25, min(SUSP_VOID_LAMP_DIAMETER * void_r_mm, 0.90 * r_in_mm))
        if sph_r_mm <= void_r_mm + 1e-6:
            ctr_r_mm = max(0.0, r_in_mm - sph_r_mm)
        else:
            ctr_r_mm = max(0.0, r_in_mm - math.sqrt(max(0.0, sph_r_mm * sph_r_mm - void_r_mm * void_r_mm)))

    rad_m = sph_r_mm * scale
    ctr_r_m = ctr_r_mm * scale
    r_out_m = r_out_mm * scale
    z_c = y_c_mm * scale + z_offset_m
    phi_c = -th_c + delta_alpha

    cx = ox + ctr_r_m * math.cos(phi_c)
    cy = oy + ctr_r_m * math.sin(phi_c)
    cz = z_c

    n_lon = max(16, int(n_seg))
    n_lat = max(10, n_lon // 2)

    s_verts = [(cx, cy, cz + rad_m)]
    for j in range(1, n_lat):
        ph = math.pi * j / n_lat
        sp, cp = math.sin(ph), math.cos(ph)
        for s in range(n_lon):
            ang = 2.0 * math.pi * s / n_lon
            s_verts.append((
                cx + rad_m * sp * math.cos(ang),
                cy + rad_m * sp * math.sin(ang),
                cz + rad_m * cp,
            ))
    south_idx = len(s_verts)
    s_verts.append((cx, cy, cz - rad_m))

    s_faces = []
    for s in range(n_lon):
        sn = (s + 1) % n_lon
        s_faces.append((0, 1 + s, 1 + sn))
    for j in range(1, n_lat - 1):
        b0 = 1 + (j - 1) * n_lon
        b1 = 1 + j * n_lon
        for s in range(n_lon):
            sn = (s + 1) % n_lon
            s_faces.append((b0 + s, b1 + s, b1 + sn, b0 + sn))
    last_base = 1 + (n_lat - 2) * n_lon
    for s in range(n_lon):
        sn = (s + 1) % n_lon
        s_faces.append((south_idx, last_base + sn, last_base + s))

    axis_vec = Vector((math.cos(phi_c), math.sin(phi_c), 0.0))
    front_r = max(r_out_m, ctr_r_m + rad_m)
    front_pt = Vector((ox + front_r * math.cos(phi_c), oy + front_r * math.sin(phi_c), z_c))
    return s_verts, s_faces, front_pt, axis_vec, rad_m


def build_tube_vase_suspension_in_gallery(cam_xy, col_susp, col_lights):
    if not SUSP_HAS_DATA or not SUSP_BASE_BOTTOM or not SUSP_LAYERS:
        return

    ox, oy = SUSPENSION_XY
    min_y_mm = float("inf")
    max_y_mm = float("-inf")
    max_r_out_mm = SUSP_GLOBAL_RADIUS_MM + SUSP_RADIAL_THICKNESS_MM

    for _, r_b, _ in SUSP_BASE_BOTTOM:
        max_r_out_mm = max(max_r_out_mm, r_b + SUSP_RADIAL_THICKNESS_MM)
    for _, r_t, _ in SUSP_BASE_TOP:
        max_r_out_mm = max(max_r_out_mm, r_t + SUSP_RADIAL_THICKNESS_MM)

    for layer in SUSP_LAYERS:
        if layer["is_horiz"]:
            min_y_mm = min(min_y_mm, layer["horiz_min_y"])
            max_y_mm = max(max_y_mm, layer["horiz_max_y"])
        else:
            dy = layer["dy_mm"]
            layer_bot, layer_top = get_suspension_ring_base_curves(layer["index"])
            for _, r_b, yb in layer_bot:
                max_r_out_mm = max(max_r_out_mm, r_b + SUSP_RADIAL_THICKNESS_MM)
                min_y_mm = min(min_y_mm, yb + dy)
                max_y_mm = max(max_y_mm, yb + dy)
            for _, r_t, yt in layer_top:
                max_r_out_mm = max(max_r_out_mm, r_t + SUSP_RADIAL_THICKNESS_MM)
                min_y_mm = min(min_y_mm, yt + dy)
                max_y_mm = max(max_y_mm, yt + dy)

    raw_diam_mm = max(1e-3, 2.0 * max_r_out_mm)
    raw_height_mm = max(1e-3, max_y_mm - min_y_mm)

    scale = SUSPENSION_TARGET_DIAMETER_M / raw_diam_mm
    if raw_height_mm * scale > SUSPENSION_MAX_HEIGHT_M:
        scale = SUSPENSION_MAX_HEIGHT_M / raw_height_mm

    mid_y_mm = 0.5 * (min_y_mm + max_y_mm)
    z_offset_m = SUSPENSION_CENTER_Z_M - mid_y_mm * scale

    cam_azimuth = math.atan2(cam_xy[1] - oy, cam_xy[0] - ox)
    if SUSP_HAS_REF_CAMERA:
        src_azimuth = math.atan2(-SUSP_REF_CAM_DZ, SUSP_REF_CAM_DX)
        delta_alpha = cam_azimuth - src_azimuth
    else:
        delta_alpha = 0.0

    material_cache = {}
    top_most_z = float("-inf")

    # 1. Sculptural phyllotactic Matte Aluminium rings & horizontal cap rings
    for layer_idx, layer in enumerate(SUSP_LAYERS):
        h = layer["index"]
        if layer_idx not in material_cache:
            material_cache[layer_idx] = create_suspension_matte_aluminium_material(layer_idx)
        ring_mat = material_cache[layer_idx]

        loops = build_suspension_repetition_loops(layer["theta_rad"], h)
        dy_mm = layer["dy_mm"]
        ring_verts, ring_faces = [], []

        for seg_b, seg_t, is_closed in loops:
            m_pts = len(seg_b)
            if m_pts < 3:
                continue
            ring_base_v = len(ring_verts)
            for i in range(m_pts):
                th_b, r_b, yb_raw = seg_b[i]
                th_t, r_t, yt_raw = seg_t[i]
                if layer["is_horiz"]:
                    z_bot = layer["horiz_min_y"] * scale + z_offset_m
                    z_top = layer["horiz_max_y"] * scale + z_offset_m
                else:
                    z_bot = (yb_raw + dy_mm) * scale + z_offset_m
                    z_top = (yt_raw + dy_mm) * scale + z_offset_m
                if z_top < z_bot:
                    z_bot, z_top = z_top, z_bot
                top_most_z = max(top_most_z, z_top)

                phi_b = -th_b + delta_alpha
                phi_t = -th_t + delta_alpha
                dphi = (phi_t - phi_b + math.pi) % (2.0 * math.pi) - math.pi

                r_in_b = r_b * scale
                r_in_t = r_t * scale
                w_rad = SUSP_RADIAL_THICKNESS_MM * scale
                h_vert = max(1e-5, z_top - z_bot)
                chamfer = min(w_rad, h_vert) * 0.08

                def ring_pt(r_off, z_val):
                    t_fac = (z_val - z_bot) / h_vert if h_vert > 1e-6 else 0.5
                    phi = phi_b + t_fac * dphi
                    r_in = r_in_b + t_fac * (r_in_t - r_in_b)
                    r_tot = r_in + r_off
                    return (ox + r_tot * math.cos(phi), oy + r_tot * math.sin(phi), z_val)

                ring_verts.extend([
                    ring_pt(chamfer, z_bot),
                    ring_pt(w_rad - chamfer, z_bot),
                    ring_pt(w_rad, z_bot + chamfer),
                    ring_pt(w_rad, z_top - chamfer),
                    ring_pt(w_rad - chamfer, z_top),
                    ring_pt(chamfer, z_top),
                    ring_pt(0.0, z_top - chamfer),
                    ring_pt(0.0, z_bot + chamfer),
                ])

            n_steps = m_pts if is_closed else (m_pts - 1)
            for i in range(n_steps):
                nxt = (i + 1) % m_pts
                b0 = ring_base_v + 8 * i
                b1 = ring_base_v + 8 * nxt
                for p in range(8):
                    pn = (p + 1) % 8
                    ring_faces.append((b0 + p, b0 + pn, b1 + pn, b1 + p))

            if not is_closed:
                b_start = ring_base_v
                ring_faces.append(tuple(b_start + p for p in range(7, -1, -1)))
                b_end = ring_base_v + 8 * (m_pts - 1)
                ring_faces.append(tuple(b_end + p for p in range(8)))

        suffix = f"HorizCap_{layer_idx}" if layer["is_horiz"] else f"Ring_{h:02d}"
        add_mesh_object(f"Phylla_Suspension_{suffix}", ring_verts, ring_faces, col_susp, ring_mat, smooth=True)

    # 2. Spherical white opal phyllotactic void lamps nestled inside against the rings
    glass_lit_mat = create_void_lamp_glass_material("Phylla_VoidLamp_WhiteSphere_Lit", SUSP_VOID_LAMP_INTENSITY)

    n_lamps = len(SUSP_VOID_LAMPS)
    per_lamp_watts = (max(0.0, VOID_LAMP_TOTAL_BEAM_WATTS * SUSP_VOID_LAMP_INTENSITY) / max(1, n_lamps)) if n_lamps > 0 else 0.0
    n_seg = max(16, int(VOID_LAMP_SEGMENTS))

    for lamp_i, lamp in enumerate(SUSP_VOID_LAMPS):
        s_verts, s_faces, front_pt, axis_vec, rad_m = build_single_suspension_void_lamp(
            lamp, ox, oy, scale, z_offset_m, delta_alpha, n_seg
        )
        tag = f"L{lamp['layer']:02d}_V{lamp['void_idx']:02d}_{lamp_i:03d}"
        lit_obj = add_mesh_object(f"Phylla_VoidLamp_Sphere_{tag}", s_verts, s_faces, col_susp, glass_lit_mat, smooth=True)
        if lit_obj is not None and hasattr(lit_obj, "visible_shadow"):
            lit_obj.visible_shadow = False

        if per_lamp_watts > 1e-4:
            ldata = bpy.data.lights.new(f"Phylla_VoidLamp_Beam_{tag}", type="SPOT")
            ldata.energy = per_lamp_watts
            ldata.color = VOID_LAMP_COLOR_LINEAR
            ldata.spot_size = math.radians(VOID_LAMP_SPOT_SPREAD_DEG)
            ldata.spot_blend = 0.65
            if hasattr(ldata, "shadow_soft_size"):
                ldata.shadow_soft_size = max(0.004, rad_m * 0.85)
            lobj = bpy.data.objects.new(f"Phylla_VoidLamp_Beam_{tag}", ldata)
            lobj.location = front_pt + axis_vec * 0.0020
            lobj.rotation_euler = axis_vec.to_track_quat("-Z", "Y").to_euler()
            col_lights.objects.link(lobj)

    # 3. Ceiling canopy rose & 3 ultra-fine stainless-steel suspension cables up to CEILING_Z_M
    if SHOW_SUSPENSION_HARDWARE:
        canopy_mat = create_simple_pbr_material("Phylla_Suspension_Canopy_MatteAluminium", (0.53, 0.55, 0.58, 1.0), roughness=0.45, metallic=0.93)
        wire_mat = create_simple_pbr_material("Phylla_Suspension_Steel_Wire", (0.48, 0.50, 0.53, 1.0), roughness=0.28, metallic=0.94)

        r_wire_m = max(0.02, SUSP_GLOBAL_RADIUS_MM * scale - 0.002)
        canopy_r = max(0.065, min(0.11, r_wire_m * 0.62))
        canopy_h = 0.022
        add_cylinder_rod(
            "Phylla_Suspension_Ceiling_Canopy",
            (ox, oy, CEILING_Z_M - canopy_h),
            (ox, oy, CEILING_Z_M + 0.002),
            canopy_r,
            canopy_r,
            48,
            col_susp,
            canopy_mat,
        )

        non_horiz_layers = [ly for ly in SUSP_LAYERS if not ly["is_horiz"]]
        anchor_layer = non_horiz_layers[-1] if non_horiz_layers else (SUSP_LAYERS[-1] if SUSP_LAYERS else None)

        for c_idx in range(SUSPENSION_CABLE_COUNT):
            wire_phi = delta_alpha + (2.0 * math.pi * c_idx / max(1, SUSPENSION_CABLE_COUNT)) + 0.35
            wx = ox + r_wire_m * math.cos(wire_phi)
            wy = oy + r_wire_m * math.sin(wire_phi)

            z_wire_bottom = top_most_z - 0.004
            anchor_top = get_suspension_ring_base_curves(anchor_layer["index"])[1] if anchor_layer is not None else SUSP_BASE_TOP
            if anchor_layer is not None and anchor_top:
                th_target = -(wire_phi - delta_alpha)
                best_diff = float("inf")
                best_y = anchor_top[0][2]
                for th_t, _, yt in anchor_top:
                    diff = (th_t + anchor_layer["theta_rad"] - th_target + math.pi) % (2.0 * math.pi) - math.pi
                    if abs(diff) < best_diff:
                        best_diff = abs(diff)
                        best_y = yt
                z_wire_bottom = (best_y + anchor_layer["dy_mm"]) * scale + z_offset_m - 0.002

            add_cylinder_rod(
                f"Phylla_Suspension_Anchor_Pin_{c_idx + 1}",
                (wx, wy, CEILING_Z_M - 0.014),
                (wx, wy, CEILING_Z_M + 0.002),
                0.0042,
                0.0042,
                16,
                col_susp,
                canopy_mat,
            )
            add_cylinder_rod(
                f"Phylla_Suspension_Cable_{c_idx + 1}",
                (wx, wy, z_wire_bottom),
                (wx, wy, CEILING_Z_M),
                SUSPENSION_CABLE_RADIUS_M,
                SUSPENSION_CABLE_RADIUS_M,
                10,
                col_susp,
                wire_mat,
            )


# ==============================================================================
# 5. GALLERY SOFA & CONTEMPORARY DECORATIVE ARTS MUSEUM ARCHITECTURE
# ==============================================================================

def build_gallery_sofa(col_sofa):
    """Phylla 20-corner 2-seater gallery sofa (with optional right-eye anamorphic deformation) in warm ivory-oatmeal bouclé."""
    sx, sy = SOFA_CENTER_XY
    boucle_mat = create_boucle_textile_material("Gallery_Sofa_IvoryBoucle", (0.54, 0.49, 0.42), (0.68, 0.63, 0.55), scale=125.0)
    foot_mat = create_simple_pbr_material("Sofa_Recessed_Walnut_Feet", (0.045, 0.024, 0.012, 1.0), roughness=0.52)

    if HAS_SOFA_DATA and len(SOFA_VERTS) >= 20 and SOFA_FACES:
        max_by = max(v[1] for v in SOFA_VERTS)
        min_bz = min(v[2] for v in SOFA_VERTS)
        place_y = min(sy, GALLERY_WALL_Y_M - 0.045 - max_by)
        place_z = max(0.0, -min_bz)

        sofa_obj = add_mesh_object("Phylla_Gallery_Sofa", SOFA_VERTS, SOFA_FACES, col_sofa, material=boucle_mat, smooth=False)
        if sofa_obj is not None:
            sofa_obj.location = Vector((sx, place_y, place_z))
            try:
                bev = sofa_obj.modifiers.new(name="SofaEdgeBevel", type="BEVEL")
                bev.width = 0.008
                bev.segments = 2
                bev.limit_method = "ANGLE"
                bev.angle_limit = math.radians(24.0)
            except Exception:
                pass
        return

    half_w = 0.92
    half_d = 0.43
    cushion_sage = create_boucle_textile_material("Gallery_Cushion_WarmUmber", (0.20, 0.14, 0.10), (0.30, 0.22, 0.16), scale=95.0)
    cushion_terracotta = create_boucle_textile_material("Gallery_Cushion_MutedOchre", (0.42, 0.24, 0.12), (0.56, 0.34, 0.18), scale=95.0)

    # Recessed shadow plinth legs
    for fx in (sx - half_w + 0.14, sx + half_w - 0.14):
        for fy in (sy - half_d + 0.12, sy + half_d - 0.12):
            add_cylinder_rod("Sofa_Foot", (fx, fy, 0.0), (fx, fy, 0.055), 0.032, 0.038, 20, col_sofa, foot_mat)

    # Base deck
    add_beveled_box("Sofa_Base_Deck", sx - half_w, sx + half_w, sy - half_d, sy + half_d, 0.050, 0.215, 0.038, col_sofa, boucle_mat, smooth=True)

    # Two plush bench seat cushions
    gap_c = 0.008
    arm_t = 0.175
    inner_x0 = sx - half_w + arm_t
    inner_x1 = sx + half_w - arm_t
    mid_x = 0.5 * (inner_x0 + inner_x1)
    add_beveled_box("Sofa_Seat_Cushion_L", inner_x0, mid_x - gap_c, sy - half_d - 0.015, sy + half_d - 0.16, 0.210, 0.405, 0.048, col_sofa, boucle_mat, smooth=True)
    add_beveled_box("Sofa_Seat_Cushion_R", mid_x + gap_c, inner_x1, sy - half_d - 0.015, sy + half_d - 0.16, 0.210, 0.405, 0.048, col_sofa, boucle_mat, smooth=True)

    # Sculpted rounded armrests (Z = 0.555 m — harmonizing with the 0.535 m 3-ring Guéridon right beside!)
    add_beveled_box("Sofa_Armrest_Left", sx - half_w, inner_x0 + 0.01, sy - half_d, sy + half_d, 0.180, 0.555, 0.055, col_sofa, boucle_mat, smooth=True)
    add_beveled_box("Sofa_Armrest_Right", inner_x1 - 0.01, sx + half_w, sy - half_d, sy + half_d, 0.180, 0.555, 0.055, col_sofa, boucle_mat, smooth=True)

    # Low gallery backrest (Z = 0.74 m so wall Mirror above has generous museum breathing room)
    add_beveled_box("Sofa_Backrest", sx - half_w, sx + half_w, sy + half_d - 0.20, sy + half_d, 0.190, 0.740, 0.058, col_sofa, boucle_mat, smooth=True)

    # Two tailored gallery accent cushions (built at local origin so Euler rotation pivots in place!)
    c1 = add_beveled_box("Sofa_Accent_Cushion_1", -0.19, 0.19, -0.075, 0.075, -0.155, 0.155, 0.045, col_sofa, cushion_sage, smooth=True)
    c1.location = Vector((inner_x0 + 0.23, sy + half_d - 0.28, 0.535))
    c1.rotation_euler = (math.radians(-18.0), math.radians(8.0), math.radians(-18.0))

    c2 = add_beveled_box("Sofa_Accent_Cushion_2", -0.18, 0.18, -0.075, 0.075, -0.150, 0.150, 0.045, col_sofa, cushion_terracotta, smooth=True)
    c2.location = Vector((inner_x1 - 0.23, sy + half_d - 0.28, 0.530))
    c2.rotation_euler = (math.radians(-17.0), math.radians(-8.0), math.radians(16.0))


def build_museum_gallery_architecture(col_arch):
    wall_y = GALLERY_WALL_Y_M
    floor_stone = create_museum_stone_material("Museum_Limestone_Floor", (0.28, 0.245, 0.205), (0.36, 0.315, 0.265), scale=2.2, roughness=0.48)
    grout_mat = create_simple_pbr_material("Museum_Stone_Joint", (0.14, 0.125, 0.11, 1.0), roughness=0.80)
    plinth_stone = create_museum_stone_material("Museum_Travertine_Plinth", (0.22, 0.19, 0.155), (0.30, 0.26, 0.215), scale=3.6, roughness=0.44)
    wall_plaster = create_museum_stone_material("Museum_Chalk_Plaster_Wall", (0.33, 0.305, 0.275), (0.40, 0.37, 0.335), scale=1.8, roughness=0.88)
    rug_mat = create_boucle_textile_material("Museum_RawWool_Exhibition_Rug", (0.12, 0.105, 0.090), (0.175, 0.155, 0.135), scale=160.0)
    shadow_gap_mat = create_simple_pbr_material("Museum_Shadow_Gap_Reveal", (0.025, 0.025, 0.028, 1.0), roughness=0.75)
    mullion_mat = create_simple_pbr_material("Museum_Window_BronzeMullion", (0.04, 0.036, 0.032, 1.0), roughness=0.36, metallic=0.75)

    # 1. Honed limestone gallery slab floor (90 cm x 90 cm architectural museum grid)
    add_beveled_box("Museum_Subfloor", -4.4, 4.4, -4.8, wall_y + 0.25, -0.04, -0.002, 0.001, col_arch, grout_mat, smooth=False)
    tile_s = 0.90
    seam = 0.0035
    tx = -3.60
    t_idx = 0
    while tx < 3.55:
        ty = -4.50
        while ty < wall_y + 0.15:
            add_beveled_box(
                f"Museum_Floor_Slab_{t_idx:03d}",
                tx + seam * 0.5, min(3.60, tx + tile_s - seam * 0.5),
                ty + seam * 0.5, min(wall_y + 0.15, ty + tile_s - seam * 0.5),
                -0.008, 0.0, 0.0015, col_arch, floor_stone, smooth=False,
            )
            t_idx += 1
            ty += tile_s
        tx += tile_s

    # 2. Low woven raw-wool museum exhibition rug anchoring the sofa, low table & guéridon
    add_beveled_box("Museum_Exhibition_Rug", -1.92, 0.72, -0.58, 1.72, 0.0, 0.006, 0.0025, col_arch, rug_mat, smooth=True)

    # 3. Low honed-travertine museum display plinth on the right for the stacked Stools
    px, py = PLINTH_STOOL_XY
    add_beveled_box("Museum_Display_Plinth", px - 0.34, px + 0.34, py - 0.34, py + 0.34, 0.0, PLINTH_HEIGHT_M, 0.004, col_arch, plinth_stone, smooth=False)

    # 4. Back Exhibition Wall with architectural shadow-gap reveal (plinthe en retrait) + subtle museum pilasters
    ceil_z = CEILING_Z_M
    add_beveled_box("Museum_BackWall_ShadowGap", -3.4, 3.4, wall_y + 0.015, wall_y + 0.16, 0.0, 0.055, 0.001, col_arch, shadow_gap_mat, smooth=False)
    add_beveled_box("Museum_BackWall_Main", -3.4, 3.4, wall_y, wall_y + 0.18, 0.048, ceil_z + 0.15, 0.003, col_arch, wall_plaster, smooth=False)
    add_beveled_box("Museum_Pilaster_Left", -2.22, -1.98, wall_y - 0.055, wall_y + 0.01, 0.048, ceil_z, 0.003, col_arch, wall_plaster, smooth=False)
    add_beveled_box("Museum_Pilaster_Right", 1.98, 2.22, wall_y - 0.055, wall_y + 0.01, 0.048, ceil_z, 0.003, col_arch, wall_plaster, smooth=False)

    # 5. Left Gallery Daylight Bay Window (X = -2.38 m) with architectural bronze mullions
    wx = -2.38
    win_top_z = ceil_z - 0.22
    add_beveled_box("Museum_LeftWall_RearPier", wx - 0.18, wx, 1.30, wall_y + 0.15, 0.0, ceil_z + 0.15, 0.003, col_arch, wall_plaster, smooth=False)
    add_beveled_box("Museum_LeftWall_FrontPier", wx - 0.18, wx, -4.60, -1.15, 0.0, ceil_z + 0.15, 0.003, col_arch, wall_plaster, smooth=False)
    add_beveled_box("Museum_LeftWall_Sill", wx - 0.20, wx + 0.04, -1.15, 1.30, 0.0, 0.26, 0.004, col_arch, plinth_stone, smooth=False)
    add_beveled_box("Museum_LeftWall_Header", wx - 0.18, wx, -1.15, 1.30, win_top_z, ceil_z + 0.15, 0.003, col_arch, wall_plaster, smooth=False)
    for my_m in (-1.12, -0.32, 0.48, 1.27):
        add_beveled_box("Museum_Window_VertMullion", wx - 0.05, wx - 0.01, my_m - 0.018, my_m + 0.018, 0.26, win_top_z, 0.002, col_arch, mullion_mat, smooth=False)
    for mz_m in (0.98, 1.68):
        add_beveled_box("Museum_Window_HorizMullion", wx - 0.05, wx - 0.01, -1.14, 1.29, mz_m - 0.015, mz_m + 0.015, 0.002, col_arch, mullion_mat, smooth=False)

    # 6. Right Gallery Wall with tall museum archway portal (X = +2.42 m)
    rx = 2.42
    add_beveled_box("Museum_RightWall_Rear", rx, rx + 0.18, 1.05, wall_y + 0.15, 0.0, ceil_z + 0.15, 0.003, col_arch, wall_plaster, smooth=False)
    add_beveled_box("Museum_RightWall_Front", rx, rx + 0.18, -4.60, -0.45, 0.0, ceil_z + 0.15, 0.003, col_arch, wall_plaster, smooth=False)
    add_beveled_box("Museum_RightWall_PortalHeader", rx, rx + 0.18, -0.45, 1.05, ceil_z - 0.28, ceil_z + 0.15, 0.003, col_arch, wall_plaster, smooth=False)

    # 7. Serene matte plaster gallery ceiling (Z = CEILING_Z_M) framing the Suspension's bronze canopy rose
    add_beveled_box("Museum_Ceiling_Main", -3.4, 3.4, -4.6, wall_y + 0.18, ceil_z, ceil_z + 0.20, 0.002, col_arch, wall_plaster, smooth=False)

    # 8. Opposite Gallery Wall behind camera (Y = -4.50 m) reflected softly in the Mirror
    add_beveled_box("Museum_RearCamera_Wall", -3.4, 3.4, -4.65, -4.50, 0.0, ceil_z + 0.15, 0.003, col_arch, wall_plaster, smooth=False)
    niche_stone = create_museum_stone_material("Reflected_Limestone_Niche", (0.44, 0.39, 0.33), (0.54, 0.48, 0.41), scale=2.0, roughness=0.78)
    add_beveled_box("Reflected_Gallery_ArchPanel_L", -2.10, -0.55, -4.50, -4.44, 0.35, ceil_z - 0.25, 0.006, col_arch, niche_stone, smooth=False)
    add_beveled_box("Reflected_Gallery_ArchPanel_R", 0.35, 1.95, -4.50, -4.44, 0.35, ceil_z - 0.25, 0.006, col_arch, niche_stone, smooth=False)


# ==============================================================================
# 6. MUSEUM DAYLIGHT, GALLERY SPOTLIGHTS & EDITORIAL CAMERA
# ==============================================================================

def setup_gallery_lighting_and_camera(col_lights):
    # Full-frame gallery perspective capturing floor-to-ceiling canopy with zero foot or petal cropping
    cam_loc = Vector((0.10, -3.65, 1.32))
    cam_target = Vector((0.04, 0.80, 1.15))

    cam_data = bpy.data.cameras.new("Phylla_Gallery_Camera")
    cam_data.lens = 30.0
    cam_data.sensor_width = 36.0
    cam_data.clip_start = 0.08
    cam_data.clip_end = 50.0
    cam_data.dof.use_dof = True
    cam_data.dof.focus_distance = (Vector((0.05, 0.55, 0.95)) - cam_loc).length
    cam_data.dof.aperture_fstop = 9.0

    cam_obj = bpy.data.objects.new("Phylla_Gallery_Camera", cam_data)
    cam_obj.location = cam_loc
    cam_obj.rotation_euler = (cam_target - cam_loc).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(cam_obj)

    world = bpy.data.worlds.new("Museum_Gallery_Sky")
    nt = ensure_node_tree(world)
    nodes, links = nt.nodes, nt.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputWorld")
    bg = nodes.new("ShaderNodeBackground")
    set_socket(bg, "Color", (0.72, 0.76, 0.82, 1.0))
    set_socket(bg, "Strength", 0.15)
    links.new(bg.outputs["Background"], out.inputs["Surface"])

    def add_area_light(name, loc, target, size_x, size_y, energy, color, shape="RECTANGLE"):
        ld = bpy.data.lights.new(name, type="AREA")
        ld.shape = shape
        ld.size = size_x
        if shape == "RECTANGLE":
            ld.size_y = size_y
        ld.energy = energy
        ld.color = color
        lo = bpy.data.objects.new(name, ld)
        lo.location = Vector(loc)
        lo.rotation_euler = (Vector(target) - Vector(loc)).to_track_quat("-Z", "Y").to_euler()
        col_lights.objects.link(lo)
        return lo

    # 1. Left Gallery Daylight Bay Window
    add_area_light("Gallery_Window_Daylight", (-2.30, 0.08, 1.32), (0.30, 0.65, 0.68), 2.20, 2.02, 88.0, (0.94, 0.97, 1.0))

    # 2. Narrow Front-Offset Ceiling Ribbon Light strictly below CEILING_Z_M
    add_area_light("Museum_Front_Skylight_Slot", (-0.10, -1.45, CEILING_Z_M - 0.04), (0.10, 0.55, 0.45), 2.10, 0.52, 54.0, (1.0, 0.98, 0.94))

    # 3. Warm Morning Sunbeam through Left Gallery Window
    sun_data = bpy.data.lights.new("Museum_Morning_Sun", type="SUN")
    sun_data.energy = 1.15
    sun_data.color = (1.0, 0.92, 0.80)
    if hasattr(sun_data, "angle"):
        sun_data.angle = math.radians(2.0)
    sun_obj = bpy.data.objects.new("Museum_Morning_Sun", sun_data)
    sun_dir_from = Vector((-2.4, -0.85, 1.55))
    sun_obj.location = Vector((0.0, 0.5, 0.5)) + sun_dir_from
    sun_obj.rotation_euler = (-sun_dir_from).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(sun_obj)

    # 4. Aimed Warm 3300K Recessed Museum Ceiling Spotlights strictly below CEILING_Z_M
    spot_specs = [
        ("Museum_Spot_Mirror", (-0.98, 1.08, CEILING_Z_M - 0.05), (MIRROR_WALL_XZ[0], GALLERY_WALL_Y_M, MIRROR_WALL_XZ[1]), 48.0, 40.0),
        ("Museum_Spot_Gueridon", (0.42, 0.88, CEILING_Z_M - 0.05), (GUERIDON_XY[0], GUERIDON_XY[1], 0.42), 62.0, 34.0),
        ("Museum_Spot_Vase_And_Stool", (-0.18, -0.40, CEILING_Z_M - 0.05), (0.05, 0.14, 0.35), 48.0, 48.0),
    ]
    for sname, sloc, stgt, senergy, sdeg in spot_specs:
        sd = bpy.data.lights.new(sname, type="SPOT")
        sd.energy = senergy
        sd.color = (1.0, 0.90, 0.76)
        sd.spot_size = math.radians(sdeg)
        sd.spot_blend = 0.52
        if hasattr(sd, "shadow_soft_size"):
            sd.shadow_soft_size = 0.06
        so = bpy.data.objects.new(sname, sd)
        so.location = Vector(sloc)
        so.rotation_euler = (Vector(stgt) - Vector(sloc)).to_track_quat("-Z", "Y").to_euler()
        col_lights.objects.link(so)

    # 5. Gentle tall front-right gallery fill & rear-wall wash (sculpts continuous vertical reflections on right curvy lobes)
    add_area_light("Gallery_FrontRight_SoftFill", (1.95, -1.55, 1.12), (-0.35, 0.35, 0.62), 0.95, 1.95, 30.0, (0.98, 0.97, 0.95))
    add_area_light("Gallery_RearWall_Wash", (0.0, -2.60, CEILING_Z_M - 0.12), (0.0, -4.50, 1.50), 2.80, 1.00, 52.0, (1.0, 0.95, 0.88))

    return cam_obj, world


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


def configure_scene_render(scene, camera_obj, world, samples):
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
    vs.exposure = -0.10

    cscene = scene.cycles
    cscene.samples = samples
    cscene.use_adaptive_sampling = True
    cscene.adaptive_threshold = 0.01
    cscene.use_denoising = True
    if hasattr(cscene, "use_light_tree"):
        cscene.use_light_tree = True

    cscene.max_bounces = 14
    cscene.diffuse_bounces = 4
    cscene.glossy_bounces = 8
    cscene.transmission_bounces = 12
    if hasattr(cscene, "volume_bounces"):
        cscene.volume_bounces = 2
    cscene.transparent_max_bounces = 10
    if hasattr(cscene, "blur_glossy"):
        cscene.blur_glossy = 0.35
    cscene.sample_clamp_indirect = 10.0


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
    scene.name = "Phylla_Gallery_Museum_Collection"
    gpu_backend = enable_cycles_gpu()

    col_stools = make_collection("01_Phylla_Monolithic_Stools", scene.collection)
    col_gueridon = make_collection("02_Phylla_Gueridon_Black_Windowed", scene.collection)
    col_lowtable = make_collection("03_Phylla_Low_Table", scene.collection)
    col_vase = make_collection("04_Phylla_Vase_Trapeze_Crystal", scene.collection)
    col_wall_art = make_collection("05_Phylla_Mirror_And_Clock", scene.collection)
    col_suspension = make_collection("06_Phylla_Tube_Vase_Suspension", scene.collection)
    col_sofa = make_collection("07_Gallery_Sofa", scene.collection)
    col_arch = make_collection("08_Museum_Gallery_Architecture", scene.collection)
    col_lights = make_collection("09_Lights_And_Camera", scene.collection)

    cam_obj, world = setup_gallery_lighting_and_camera(col_lights)
    cam_xy = (cam_obj.location.x, cam_obj.location.y)

    build_museum_gallery_architecture(col_arch)
    build_gallery_sofa(col_sofa)
    build_stools(col_stools)
    vase_origin = build_low_table(col_lowtable)
    build_vase_trapeze_on_low_table(vase_origin, cam_xy, col_vase)
    build_gueridon_near_sofa(cam_xy, col_gueridon)
    build_mirror_and_clock_on_wall(col_wall_art)
    build_tube_vase_suspension_in_gallery(cam_xy, col_suspension, col_lights)

    configure_scene_render(scene, cam_obj, world, CYCLES_SAMPLES)
    if gpu_backend != "CPU":
        scene.cycles.device = "GPU"

    out_dir = resolve_output_directory()
    out_path = os.path.join(out_dir, f"{GALLERY_SLUG}_gallery_museum.png")
    scene.render.filepath = out_path

    bpy.context.view_layer.update()
    print(f"[Phylla Gallery Museum] Built complete 7-piece exhibition in {scene.name} using Cycles ({gpu_backend}).")
    print(f"  Render output: {out_path}")

    if AUTO_RENDER_IMAGE:
        bpy.ops.render.render(write_still=True, scene=scene.name)
        if os.path.isfile(out_path):
            img = bpy.data.images.load(out_path, check_existing=True)
            img.name = "Render_Phylla_Gallery_Museum"
        print("[Phylla Gallery Museum] Render complete!")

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
