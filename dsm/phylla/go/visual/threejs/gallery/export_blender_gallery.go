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
// presenting all six curated Phylla objects in a luminous Decorative Arts Museum / Design Gallery setting:
//   1. Stool (450 mm monolithic carved solid walnut — foreground hero + stacked pair on museum plinth)
//   2. Low Table (central inner top + crescent extensions in front of the gallery sofa)
//   3. Vase Trapeze (25 cm East-of-France crystal base + multi-colored crystal rings + cut flowers on the Low Table)
//   4. Guéridon near the sofa (scaled-down 3 rotated/stacked Vase Trapeze rings in satin black with flush glass windows on all horizontal areas)
//   5. Mirror (organic core + crescent mirror petals mounted on the gallery exhibition wall)
//   6. Clock (3-disc phyllotactic wall clock mounted alongside the Mirror on the gallery wall)
func (e *GalleryExporter) GenerateGalleryMuseumBlenderPy(stager *models.Stager) string {
	return GenerateGalleryMuseumBlenderPy(stager)
}

func GenerateGalleryMuseumBlenderPy(stager *models.Stager) string {
	if stager == nil || stager.GetStage() == nil {
		return ""
	}

	plants := collectAllLibraryPlants(stager)
	var stoolPlant, tablePlant, mirrorPlant, clockPlant *models.PlantAbstract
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
				clockShaftRadiusM = math.Max(0.009, clockRes.ShaftRadius*sClock*1.55)
			}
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
     with flush architectural glass windows across all horizontal areas: top tabletop aperture + stepped crescents)
  5. Wall Mirror (silvered core + 11 Venetian rose-champagne crescent mirror petals mounted on exhibition wall)
  6. Wall Clock (3-disc phyllotactic clock — Outer, Minutes, Hours discs with circular time apertures)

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

# Curated gallery layout coordinates (X right, Y depth toward back wall, Z up)
GALLERY_WALL_Y_M = 1.920000
SOFA_CENTER_XY = (-0.84, 1.24)
LOW_TABLE_XY = (-0.64, 0.16)
LOW_TABLE_YAW_RAD = 0.22
LOW_TABLE_VASE_LOCAL_XY = (%.6f, %.6f)
GUERIDON_XY = (0.38, 1.02)
HERO_STOOL_XY = (0.84, 0.14)
PLINTH_STOOL_XY = (1.50, 0.92)
PLINTH_HEIGHT_M = 0.075000
MIRROR_WALL_XZ = (-0.76, 1.60)
CLOCK_WALL_XZ = (0.76, 1.60)

INCLUDE_PLINTH_STACKED_STOOLS = True
ADD_VASE_WATER_AND_FLOWERS = True
RANDOM_SEED = 42

# Render settings (override via PHYLLA_* env vars for fast headless previews)
AUTO_RENDER_IMAGE = os.environ.get("PHYLLA_NO_RENDER", "0") != "1"
RENDER_RESOLUTION_X = int(os.environ.get("PHYLLA_RES_X", "1920"))
RENDER_RESOLUTION_Y = int(os.environ.get("PHYLLA_RES_Y", "1200"))
CYCLES_SAMPLES = int(os.environ.get("PHYLLA_SAMPLES", "192"))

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

`,
		libName, slug,
		libName, slug,
		lowTableTargetHeightM, mirrorTargetSpanM, clockTargetSpanM,
		tableVaseOffX, tableVaseOffY,
		pyBoolLiteral(hasStool), stoolStackDZM, stoolStackDThetaRad, stoolHeroYawRad,
		pyBoolLiteral(hasTable),
		pyBoolLiteral(hasMirror), pyBoolLiteral(mirrorDistinctPetals),
		pyBoolLiteral(hasClock), clockFrontDepthM, clockShaftRadiusM,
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

	// Emit Vase Trapeze (crystal vase on Low Table) & Guéridon (3-ring black with windows on horizontal areas)
	models.WritePyGalleryCrystalVaseData(&sb, vaseTrapezePlant)
	models.WritePyGalleryGueridonData(&sb, gueridonPlant, 3)

	sb.WriteString(blenderGalleryMuseumEngine)
	return sb.String()
}

const blenderGalleryMuseumEngine = `# ==============================================================================
# PHYLLA DECORATIVE ARTS MUSEUM & DESIGN GALLERY ENGINE
# ==============================================================================

GOLDEN_ANGLE = math.radians(137.507764)

EAST_OF_FRANCE_CRYSTAL_PALETTE = [
    {"name": "Bleu_Cobalt_de_Saint_Louis", "absorb_rgb": (0.018, 0.165, 0.965), "shadow_rgb": (0.14, 0.34, 0.92), "optical_depth": 1.95},
    {"name": "Rouge_a_l_Or_de_Baccarat", "absorb_rgb": (0.965, 0.024, 0.075), "shadow_rgb": (0.92, 0.14, 0.22), "optical_depth": 2.05},
    {"name": "Ambre_Imperial_Daum_Nancy", "absorb_rgb": (0.975, 0.460, 0.025), "shadow_rgb": (0.95, 0.58, 0.14), "optical_depth": 1.80},
    {"name": "Vert_Chartreuse_de_Saint_Louis", "absorb_rgb": (0.055, 0.910, 0.280), "shadow_rgb": (0.18, 0.84, 0.36), "optical_depth": 1.85},
    {"name": "Amethyste_de_Lorraine", "absorb_rgb": (0.520, 0.055, 0.935), "shadow_rgb": (0.58, 0.20, 0.88), "optical_depth": 1.95},
    {"name": "Aigue_Marine_d_Alsace", "absorb_rgb": (0.045, 0.780, 0.945), "shadow_rgb": (0.20, 0.76, 0.90), "optical_depth": 1.65},
]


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
    set_socket(mp, "Rotation", (math.radians(5.0), math.radians(3.0), math.radians(angle_deg)))
    set_socket(mp, "Scale", (0.85, 2.6, 12.0))
    links.new(tc.outputs["Object"], mp.inputs["Vector"])

    wave = nodes.new("ShaderNodeTexWave")
    if hasattr(wave, "wave_type"):
        wave.wave_type = "BANDS"
    if hasattr(wave, "bands_direction"):
        wave.bands_direction = "Y"
    set_socket(wave, "Scale", 1.9)
    set_socket(wave, "Distortion", 3.2)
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
    Anti-reflective museum Starphire architectural window glass for the Guéridon's horizontal areas:
      • Controlled low-glare Fresnel so even at grazing 3/4 salon camera angles, the viewer sees
        crystal-clearly THROUGH the horizontal glass windows into the recessed interior cavity!
      • Subtle seafoam-emerald float-glass tint + crisp specular highlight strip
    """
    mat = bpy.data.materials.new("Gueridon_Horizontal_Window_Glass")
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (620, 40)

    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (60, 180)
    set_socket(bsdf, "Base Color", (0.86, 0.96, 0.93, 1.0))
    set_socket(bsdf, "Roughness", 0.015)
    set_socket(bsdf, "IOR", 1.38)
    set_socket(bsdf, ("Transmission Weight", "Transmission"), 0.98)
    set_socket(bsdf, ("Specular IOR Level", "Specular"), 0.35)

    transp_glass = nodes.new("ShaderNodeBsdfTransparent")
    transp_glass.location = (60, -120)
    set_socket(transp_glass, "Color", (0.76, 0.91, 0.87, 1.0))

    # Anti-reflective museum coating: 32% physical specular glass + 68% direct tinted transmission
    # (and 92% shadow-ray transmission) so the window pane reads unmistakably as clear tinted glass!
    lp = nodes.new("ShaderNodeLightPath")
    lp.location = (-220, -40)
    ar_mix_fac = nodes.new("ShaderNodeMath")
    ar_mix_fac.operation = "MAXIMUM"
    ar_mix_fac.location = (60, 20)
    ar_mix_fac.inputs[1].default_value = 0.68
    sh_scale = nodes.new("ShaderNodeMath")
    sh_scale.operation = "MULTIPLY"
    sh_scale.location = (-80, -40)
    sh_scale.inputs[1].default_value = 0.92
    links.new(lp.outputs["Is Shadow Ray"], sh_scale.inputs[0])
    links.new(sh_scale.outputs["Value"], ar_mix_fac.inputs[0])

    mix_sh = nodes.new("ShaderNodeMixShader")
    mix_sh.location = (360, 100)
    links.new(ar_mix_fac.outputs["Value"], mix_sh.inputs["Fac"])
    links.new(bsdf.outputs["BSDF"], mix_sh.inputs[1])
    links.new(transp_glass.outputs["BSDF"], mix_sh.inputs[2])
    links.new(mix_sh.outputs["Shader"], out.inputs["Surface"])

    vol = nodes.new("ShaderNodeVolumeAbsorption")
    vol.location = (340, -160)
    set_socket(vol, "Color", (0.42, 0.90, 0.80, 1.0))
    set_socket(vol, "Density", 3.2)
    links.new(vol.outputs["Volume"], out.inputs["Volume"])
    return mat


def create_east_france_crystal_material(piece_index, wall_thickness_m):
    spec = EAST_OF_FRANCE_CRYSTAL_PALETTE[piece_index % len(EAST_OF_FRANCE_CRYSTAL_PALETTE)]
    mat = bpy.data.materials.new(f"Gallery_Crystal_{piece_index:02d}_{spec['name']}")
    nt = ensure_node_tree(mat)
    nodes, links = nt.nodes, nt.links
    nodes.clear()

    out = nodes.new("ShaderNodeOutputMaterial")
    out.location = (620, 60)

    absorb_rgb = spec["absorb_rgb"]
    shadow_rgb = spec["shadow_rgb"]
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.location = (60, 180)
    set_socket(bsdf, "Base Color", (0.965 + 0.035 * absorb_rgb[0], 0.965 + 0.035 * absorb_rgb[1], 0.965 + 0.035 * absorb_rgb[2], 1.0))
    set_socket(bsdf, "Roughness", 0.012)
    set_socket(bsdf, "IOR", 1.565)
    set_socket(bsdf, ("Transmission Weight", "Transmission"), 1.0)
    set_socket(bsdf, ("Specular IOR Level", "Specular"), 0.58)
    set_socket(bsdf, ("Coat Weight", "Clearcoat"), 0.25)
    set_socket(bsdf, ("Coat Roughness", "Clearcoat Roughness"), 0.008)

    lp = nodes.new("ShaderNodeLightPath")
    shadow_fac = nodes.new("ShaderNodeMath")
    shadow_fac.operation = "MULTIPLY"
    shadow_fac.inputs[1].default_value = 0.65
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
    set_socket(vol, "Density", spec["optical_depth"] / (2.0 * eff_wall))
    links.new(vol.outputs["Volume"], out.inputs["Volume"])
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

    base_mat = create_east_france_crystal_material(0, mean_wall_m)
    base_mb.build_object("Phylla_VaseTrapeze_00_Base_25cm", col_vase, material=base_mat, smooth=True)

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
        ring_mat = create_east_france_crystal_material(h_idx, mean_wall_m)
        ring_mb.build_object(f"Phylla_VaseTrapeze_{h_idx:02d}_CrystalRing", col_vase, material=ring_mat, smooth=True)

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


def build_extruded_2d_loop_slab(name, loop_xy, z_bot, z_top, col, mat):
    """Builds a clean watertight horizontal slab for a star/crescent 2D polygon in XY."""
    n = len(loop_xy)
    if n < 3:
        return None
    # Ensure CCW winding in XY
    area2 = 0.0
    for i in range(n):
        x0, y0 = loop_xy[i]
        x1, y1 = loop_xy[(i + 1) % n]
        area2 += x0 * y1 - x1 * y0
    pts = list(loop_xy) if area2 >= 0.0 else list(reversed(loop_xy))

    # Ear-clipping 2D triangulation so concave crescent glass windows triangulate cleanly with zero self-intersection!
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

    verts = []
    faces = []
    # Top cap (+Z)
    for x, y in pts:
        verts.append((x, y, z_top))
    # Bottom cap (-Z)
    for x, y in pts:
        verts.append((x, y, z_bot))
    np = len(pts)
    for i0, i1, i2 in tris:
        faces.append((i0, i1, i2))
        faces.append((np + i0, np + i2, np + i1))

    # Sharp side walls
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


def build_bezel_rim_along_loop(name, loop_xy, z_center, half_w, half_h, col, mat):
    """Builds a fine metallic glazing bezel frame around each horizontal glass window."""
    n = len(loop_xy)
    if n < 3:
        return None
    mb = MeshBuilder()
    centers, normals, binormals, radii = [], [], [], []
    for i in range(n + 1):
        p = loop_xy[i % n]
        pn = loop_xy[(i + 1) % n]
        pp = loop_xy[(i - 1) % n]
        tx, ty = pn[0] - pp[0], pn[1] - pp[1]
        tl = math.hypot(tx, ty)
        if tl < 1e-8:
            tx, ty = 1.0, 0.0
        else:
            tx, ty = tx / tl, ty / tl
        centers.append(Vector((p[0], p[1], z_center)))
        normals.append(Vector((-ty, tx, 0.0)))
        binormals.append(Vector((0.0, 0.0, 1.0)))
        radii.append(max(half_w, half_h))
    mb.add_tube_along_frames(centers, normals, binormals, radii, segs=8, cap_start=False, cap_end=False)
    return mb.build_object(name, col, material=mat, smooth=True)


def build_gueridon_near_sofa(cam_xy, col_gueridon):
    """
    Builds the scaled-down 3-ring rotated/stacked black Guéridon beside the gallery sofa,
    fitting flush tempered-glass windows onto ALL horizontal areas:
      • Full top horizontal tabletop aperture of Ring 3
      • Stepped horizontal crescent shelf apertures of Ring 1 and Ring 2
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

    # Choose delta_alpha so the stepped crescent horizontal windows on Ring 1 & Ring 2
    # both face symmetrically toward the gallery camera!
    cam_az_from_g = math.atan2(cam_xy[1] - gy, cam_xy[0] - gx)

    # First locate maximum-radius bulge azimuth th_bulge in GUERIDON_RING_PROFILE
    bulge_i = max(range(len(GUERIDON_RING_PROFILE)), key=lambda idx: GUERIDON_RING_PROFILE[idx][5])
    th_bulge = GUERIDON_RING_PROFILE[bulge_i][0]
    if len(GUERIDON_LAYERS) >= 2:
        step_th = GUERIDON_LAYERS[1]["theta_rad"] - GUERIDON_LAYERS[0]["theta_rad"]
    else:
        step_th = 0.0
    # Ring 0 bulge in Blender phi is (-th_bulge + delta_alpha); Ring 1 bulge is (-(th_bulge + step_th) + delta_alpha).
    # Align their bisector toward cam_az_from_g so both horizontal crescent windows face the viewer!
    d_step = (( -step_th + math.pi) % (2.0 * math.pi)) - math.pi
    delta_alpha = cam_az_from_g + th_bulge - 0.5 * d_step

    m_pts = len(GUERIDON_RING_PROFILE)
    s_wall = max(8, GUERIDON_WALL_SUBDIVISIONS)
    y_contact_local = GUERIDON_P1_H_MM - GUERIDON_DELTA_Y_CONTACT_MM
    use_foot_rim = GUERIDON_HAS_FOOT_RIM and len(GUERIDON_FOOT_RIM_PROFILE) == m_pts

    # Warm softly backlit museum display well inside each black ring so looking through each horizontal
    # glass window unmistakably reveals the hollow interior cavity & warm natural oak/amber floor!
    interior_floor_mat = create_simple_pbr_material(
        "Gueridon_Interior_WarmDisplayWell",
        (0.46, 0.32, 0.17, 1.0),
        roughness=0.42,
        emission_rgb=(0.85, 0.62, 0.34),
        emission_strength=0.42,
    )
    window_glass_mat = create_gueridon_window_glass_material()
    bezel_mat = create_simple_pbr_material("Gueridon_Window_ChampagneBronzeBezel", (0.52, 0.39, 0.20, 1.0), roughness=0.22, metallic=0.90)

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
        bins_out_r_bot = [0.0] * 360
        bins_out_r_top = [0.0] * 360
        bins_out_z_top = [0.0] * 360
        bins_weight = [0.0] * 360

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
                b_lip = min(1.8, 0.22 * lip_w_bot, 0.22 * lip_h)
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

            rim_span_tot = max(0.5, r_rim_outer - r_in_top)
            b_in = min(1.8, 0.22 * rim_span_tot, 0.12 * max(1.0, y_in_top - y_in_pl))
            sec.append(pt_blend(0.5, 0.5 * (r_rim_outer + r_in_top + b_in), 0.5 * (y_out_top + y_in_top) + 0.35 * b_in))
            sec.append(pt_in(r_in_top + b_in, y_in_top))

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

            deg_f = math.degrees(phi_in) % 360.0
            b0 = int(math.floor(deg_f)) % 360
            b1 = (b0 + 1) % 360
            fr = deg_f - math.floor(deg_f)
            r_max_out_m = (r_lip_top if GUERIDON_HAS_LIP else r_out_top) * scale
            for b_idx, w in ((b0, 1.0 - fr), (b1, fr)):
                bins_in_r_rim[b_idx] += w * (r_in_top * scale)
                bins_in_z_rim[b_idx] += w * ((y_in_top - GUERIDON_P2_H_MM + dy_rel_mm) * scale)
                bins_in_r_plancher[b_idx] += w * (r_in_pl * scale)
                bins_out_r_bot[b_idx] += w * (r_out_p2 * scale)
                bins_out_r_top[b_idx] += w * r_max_out_m
                bins_out_z_top[b_idx] += w * ((y_out_top - GUERIDON_P2_H_MM + dy_rel_mm) * scale)
                bins_weight[b_idx] += w

        for _ in range(4):
            for b in range(360):
                if bins_weight[b] > 1e-5:
                    continue
                bp, bn = (b - 1) % 360, (b + 1) % 360
                wt = bins_weight[bp] + bins_weight[bn]
                if wt > 1e-5:
                    bins_in_r_rim[b] = bins_in_r_rim[bp] + bins_in_r_rim[bn]
                    bins_in_z_rim[b] = bins_in_z_rim[bp] + bins_in_z_rim[bn]
                    bins_in_r_plancher[b] = bins_in_r_plancher[bp] + bins_in_r_plancher[bn]
                    bins_out_r_bot[b] = bins_out_r_bot[bp] + bins_out_r_bot[bn]
                    bins_out_r_top[b] = bins_out_r_top[bp] + bins_out_r_top[bn]
                    bins_out_z_top[b] = bins_out_z_top[bp] + bins_out_z_top[bn]
                    bins_weight[b] = wt
        for b in range(360):
            inv = 1.0 / max(1e-6, bins_weight[b])
            bins_in_r_rim[b] *= inv
            bins_in_z_rim[b] *= inv
            bins_in_r_plancher[b] *= inv
            bins_out_r_bot[b] *= inv
            bins_out_r_top[b] *= inv
            bins_out_z_top[b] *= inv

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

        # Warm dark-slate interior liner disk so looking through each glass window reveals clean interior geometry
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
            "in_r_rim": bins_in_r_rim,
            "in_z_rim": bins_in_z_rim,
            "in_r_plancher": bins_in_r_plancher,
            "out_r_bot": bins_out_r_bot,
            "out_r_top": bins_out_r_top,
            "out_z_top": bins_out_z_top,
        })

    # --------------------------------------------------------------------------
    # FIT TEMPERED GLASS WINDOWS ON ALL HORIZONTAL AREAS OF THE 3 STACKED RINGS
    # --------------------------------------------------------------------------
    num_rings = len(ring_infos)
    for r_idx, rinfo in enumerate(ring_infos):
        z_rim_min = min(rinfo["in_z_rim"])
        z_win_top = z_rim_min - 0.0035
        z_win_bot = z_win_top - 0.0060

        if r_idx == num_rings - 1:
            # Top Ring (Ring 3): full horizontal glass tabletop window spanning the entire top aperture
            top_loop_xy = []
            for k in range(180):
                phi = math.radians(k * 2.0)
                r_in = max(0.015, gueridon_inner_radius_at(rinfo, phi, z_win_top) - 0.0018)
                top_loop_xy.append((gx + r_in * math.cos(phi), gy + r_in * math.sin(phi)))

            build_extruded_2d_loop_slab(
                "Phylla_Gueridon_Window_Top_Horizontal",
                top_loop_xy,
                z_win_bot,
                z_win_top,
                col_gueridon,
                window_glass_mat,
            )
            build_bezel_rim_along_loop(
                "Phylla_Gueridon_Window_Top_Bezel",
                top_loop_xy,
                z_win_top - 0.0012,
                0.0018,
                0.0018,
                col_gueridon,
                bezel_mat,
            )
        else:
            # Lower / Middle Rings (Ring 1 & Ring 2): horizontal crescent glass windows across exposed shelf pockets
            r_above = ring_infos[r_idx + 1]
            fine_n = 360
            gaps = []
            r_in_arr = []
            r_ab_arr = []
            for b in range(fine_n):
                phi = math.radians(b)
                ri = gueridon_inner_radius_at(rinfo, phi, z_win_top) - 0.0018
                ra = gueridon_outer_radius_at(r_above, phi, z_win_top) + 0.0018
                r_in_arr.append(ri)
                r_ab_arr.append(ra)
                gaps.append(ri - ra)

            min_gap_thresh = 0.0065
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
                    # Outer arc along lower ring inner wall (increasing phi)
                    for step in range(0, seg_len, 2):
                        b = (seg_start + step) % fine_n
                        phi = math.radians(b)
                        rr = r_in_arr[b]
                        cres_loop.append((gx + rr * math.cos(phi), gy + rr * math.sin(phi)))
                    b_end = (seg_start + seg_len - 1) % fine_n
                    phi_end = math.radians(b_end)
                    rm_end = 0.5 * (r_in_arr[b_end] + r_ab_arr[b_end])
                    cres_loop.append((gx + rm_end * math.cos(phi_end), gy + rm_end * math.sin(phi_end)))

                    # Inner arc along upper ring outer wall (decreasing phi)
                    for step in range(seg_len - 1, -1, -2):
                        b = (seg_start + step) % fine_n
                        phi = math.radians(b)
                        rr = r_ab_arr[b]
                        cres_loop.append((gx + rr * math.cos(phi), gy + rr * math.sin(phi)))
                    phi_st = math.radians(seg_start)
                    rm_st = 0.5 * (r_in_arr[seg_start] + r_ab_arr[seg_start])
                    cres_loop.append((gx + rm_st * math.cos(phi_st), gy + rm_st * math.sin(phi_st)))

                    build_extruded_2d_loop_slab(
                        f"Phylla_Gueridon_Window_Ring_{r_idx + 1:02d}_Crescent_{s_i + 1:02d}",
                        cres_loop,
                        z_win_bot,
                        z_win_top,
                        col_gueridon,
                        window_glass_mat,
                    )
                    build_bezel_rim_along_loop(
                        f"Phylla_Gueridon_Window_Ring_{r_idx + 1:02d}_Bezel_{s_i + 1:02d}",
                        cres_loop,
                        z_win_top - 0.0012,
                        0.0016,
                        0.0016,
                        col_gueridon,
                        bezel_mat,
                    )


# ==============================================================================
# 4. WALL MIRROR & WALL CLOCK ON EXHIBITION WALL
# ==============================================================================

def build_mirror_and_clock_on_wall(col_wall_art):
    wall_y = GALLERY_WALL_Y_M
    cleat_mat = create_simple_pbr_material("Museum_Wall_Cleat_Black", (0.025, 0.025, 0.028, 1.0), roughness=0.55, metallic=0.50)
    brass_hub_mat = create_simple_pbr_material("Clock_Turned_Brass_Hub", (0.76, 0.56, 0.24, 1.0), roughness=0.22, metallic=0.94)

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

        # Concealed circular wall cleat behind mirror
        add_cylinder_rod("Phylla_Mirror_WallCleat", (mx, wall_y, mz), (mx, my + 0.001, mz), 0.16, 0.16, 32, col_wall_art, cleat_mat)

    if HAS_CLOCK_DATA and CLOCK_OUTER_VERTS:
        cx, cz = CLOCK_WALL_XZ
        cy = wall_y - 0.016
        mat_outer = create_simple_pbr_material("Phylla_Clock_Outer_ChampagneBrass", (0.64, 0.48, 0.23, 1.0), roughness=0.26, metallic=0.86)
        mat_minutes = create_simple_pbr_material("Phylla_Clock_Minutes_PrussianSlate", (0.032, 0.075, 0.165, 1.0), roughness=0.34, metallic=0.15, coat=0.22)
        mat_hours = create_simple_pbr_material("Phylla_Clock_Hours_MuseumIvory", (0.82, 0.79, 0.73, 1.0), roughness=0.30, metallic=0.0, coat=0.20)

        for cname, vlist, flist, cmat, extra_y in (
            ("Phylla_Clock_Outer_Disc", CLOCK_OUTER_VERTS, CLOCK_OUTER_FACES, mat_outer, 0.0),
            ("Phylla_Clock_Minutes_Disc", CLOCK_MINUTES_VERTS, CLOCK_MINUTES_FACES, mat_minutes, -0.006),
            ("Phylla_Clock_Hours_Disc", CLOCK_HOURS_VERTS, CLOCK_HOURS_FACES, mat_hours, -0.012),
        ):
            cobj = add_mesh_object(cname, vlist, flist, col_wall_art, material=cmat, smooth=False)
            if cobj is not None:
                for poly in cobj.data.polygons:
                    poly.use_smooth = abs(poly.normal.y) < 0.82
                cobj.location = Vector((cx, cy + extra_y, cz))

        # Central turned-brass movement shaft & wall standoff
        add_cylinder_rod(
            "Phylla_Clock_Central_Shaft_Pin",
            (cx, wall_y, cz),
            (cx, cy - CLOCK_FRONT_DEPTH_M - 0.016, cz),
            CLOCK_SHAFT_RADIUS_M,
            CLOCK_SHAFT_RADIUS_M * 0.88,
            28,
            col_wall_art,
            brass_hub_mat,
        )


# ==============================================================================
# 5. GALLERY SOFA & CONTEMPORARY DECORATIVE ARTS MUSEUM ARCHITECTURE
# ==============================================================================

def build_gallery_sofa(col_sofa):
    """Curated low-slung contemporary French gallery sofa in warm ivory-oatmeal bouclé."""
    sx, sy = SOFA_CENTER_XY
    half_w = 0.92
    half_d = 0.43
    boucle_mat = create_boucle_textile_material("Gallery_Sofa_IvoryBoucle", (0.54, 0.49, 0.42), (0.68, 0.63, 0.55), scale=125.0)
    cushion_sage = create_boucle_textile_material("Gallery_Cushion_WarmUmber", (0.20, 0.14, 0.10), (0.30, 0.22, 0.16), scale=95.0)
    cushion_terracotta = create_boucle_textile_material("Gallery_Cushion_MutedOchre", (0.42, 0.24, 0.12), (0.56, 0.34, 0.18), scale=95.0)
    foot_mat = create_simple_pbr_material("Sofa_Recessed_Walnut_Feet", (0.045, 0.024, 0.012, 1.0), roughness=0.52)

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
    track_black = create_simple_pbr_material("Museum_Track_Rail_Black", (0.018, 0.018, 0.020, 1.0), roughness=0.36, metallic=0.65)
    spot_emit = create_simple_pbr_material("Museum_Spot_Lens_Glow", (1.0, 0.94, 0.84, 1.0), roughness=0.15, emission_rgb=(1.0, 0.90, 0.72), emission_strength=4.5)
    mullion_mat = create_simple_pbr_material("Museum_Window_BronzeMullion", (0.04, 0.036, 0.032, 1.0), roughness=0.36, metallic=0.75)
    cartel_card = create_simple_pbr_material("Museum_Cartel_Plaque", (0.72, 0.69, 0.64, 1.0), roughness=0.62)
    cartel_ink = create_simple_pbr_material("Museum_Cartel_Typography", (0.06, 0.06, 0.065, 1.0), roughness=0.55)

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
    add_beveled_box("Museum_BackWall_ShadowGap", -3.4, 3.4, wall_y + 0.015, wall_y + 0.16, 0.0, 0.055, 0.001, col_arch, shadow_gap_mat, smooth=False)
    add_beveled_box("Museum_BackWall_Main", -3.4, 3.4, wall_y, wall_y + 0.18, 0.048, 3.65, 0.003, col_arch, wall_plaster, smooth=False)
    add_beveled_box("Museum_Pilaster_Left", -2.22, -1.98, wall_y - 0.055, wall_y + 0.01, 0.048, 3.60, 0.003, col_arch, wall_plaster, smooth=False)
    add_beveled_box("Museum_Pilaster_Right", 1.98, 2.22, wall_y - 0.055, wall_y + 0.01, 0.048, 3.60, 0.003, col_arch, wall_plaster, smooth=False)

    # Discreet museum exhibition cartel / label plaque between Mirror & Clock
    cx_c, cz_c = 0.05, 1.36
    add_beveled_box("Museum_Wall_Cartel", cx_c - 0.095, cx_c + 0.095, wall_y - 0.006, wall_y, cz_c - 0.062, cz_c + 0.062, 0.001, col_arch, cartel_card, smooth=False)
    add_beveled_box("Museum_Cartel_TitleLine", cx_c - 0.072, cx_c + 0.045, wall_y - 0.007, wall_y - 0.0055, cz_c + 0.032, cz_c + 0.040, 0.0003, col_arch, cartel_ink, smooth=False)
    for li in range(4):
        z_l = cz_c + 0.010 - li * 0.014
        add_beveled_box(f"Museum_Cartel_Line_{li}", cx_c - 0.072, cx_c + 0.064, wall_y - 0.007, wall_y - 0.0055, z_l, z_l + 0.0038, 0.0002, col_arch, cartel_ink, smooth=False)

    # 5. Left Gallery Daylight Bay Window (X = -2.38 m) with architectural bronze mullions
    wx = -2.38
    add_beveled_box("Museum_LeftWall_RearPier", wx - 0.18, wx, 1.30, wall_y + 0.15, 0.0, 3.65, 0.003, col_arch, wall_plaster, smooth=False)
    add_beveled_box("Museum_LeftWall_FrontPier", wx - 0.18, wx, -4.60, -1.15, 0.0, 3.65, 0.003, col_arch, wall_plaster, smooth=False)
    add_beveled_box("Museum_LeftWall_Sill", wx - 0.20, wx + 0.04, -1.15, 1.30, 0.0, 0.26, 0.004, col_arch, plinth_stone, smooth=False)
    add_beveled_box("Museum_LeftWall_Header", wx - 0.18, wx, -1.15, 1.30, 2.85, 3.65, 0.003, col_arch, wall_plaster, smooth=False)
    for my_m in (-1.12, -0.32, 0.48, 1.27):
        add_beveled_box("Museum_Window_VertMullion", wx - 0.05, wx - 0.01, my_m - 0.018, my_m + 0.018, 0.26, 2.85, 0.002, col_arch, mullion_mat, smooth=False)
    for mz_m in (1.12, 1.98):
        add_beveled_box("Museum_Window_HorizMullion", wx - 0.05, wx - 0.01, -1.14, 1.29, mz_m - 0.015, mz_m + 0.015, 0.002, col_arch, mullion_mat, smooth=False)

    # 6. Right Gallery Wall with tall museum archway portal (X = +2.42 m)
    rx = 2.42
    add_beveled_box("Museum_RightWall_Rear", rx, rx + 0.18, 1.05, wall_y + 0.15, 0.0, 3.65, 0.003, col_arch, wall_plaster, smooth=False)
    add_beveled_box("Museum_RightWall_Front", rx, rx + 0.18, -4.60, -0.45, 0.0, 3.65, 0.003, col_arch, wall_plaster, smooth=False)
    add_beveled_box("Museum_RightWall_PortalHeader", rx, rx + 0.18, -0.45, 1.05, 2.55, 3.65, 0.003, col_arch, wall_plaster, smooth=False)

    # 7. Ceiling & visibly suspended matte-black museum spotlight track rail (Z = 2.38 m)
    add_beveled_box("Museum_Ceiling_Main", -3.4, 3.4, -4.6, wall_y + 0.18, 3.25, 3.45, 0.002, col_arch, wall_plaster, smooth=False)

    rail_y, rail_z = 0.62, 2.38
    add_beveled_box("Museum_Spotlight_Track", -1.72, 1.72, rail_y - 0.022, rail_y + 0.022, rail_z, rail_z + 0.036, 0.002, col_arch, track_black, smooth=False)
    for rx_h in (-1.45, 0.0, 1.45):
        add_cylinder_rod("Museum_Track_SuspensionWire", (rx_h, rail_y, rail_z + 0.036), (rx_h, rail_y, 3.26), 0.0038, 0.0038, 8, col_arch, track_black)

    spot_targets = [
        (-1.05, Vector((MIRROR_WALL_XZ[0], wall_y, MIRROR_WALL_XZ[1]))),
        (-0.32, Vector((LOW_TABLE_XY[0], LOW_TABLE_XY[1], LOW_TABLE_TOP_Z_M + 0.18))),
        (0.36, Vector((GUERIDON_XY[0], GUERIDON_XY[1], 0.42))),
        (1.02, Vector((CLOCK_WALL_XZ[0], wall_y, CLOCK_WALL_XZ[1]))),
    ]
    for s_idx, (sx_sp, tgt) in enumerate(spot_targets):
        p_head = Vector((sx_sp, rail_y, rail_z - 0.052))
        aim = (tgt - p_head).normalized()
        p_end = p_head + aim * 0.140
        add_cylinder_rod(f"Museum_Track_Stem_{s_idx}", (sx_sp, rail_y, rail_z), tuple(p_head + Vector((0, 0, 0.02))), 0.0085, 0.0085, 12, col_arch, track_black)
        add_cylinder_rod(f"Museum_Track_Can_{s_idx}", tuple(p_head), tuple(p_end), 0.035, 0.035, 20, col_arch, track_black)
        add_cylinder_rod(f"Museum_Track_Lens_{s_idx}", tuple(p_end - aim * 0.004), tuple(p_end + aim * 0.002), 0.029, 0.029, 20, col_arch, spot_emit)

    # 8. Opposite Gallery Wall behind camera (Y = -4.50 m) with harmonious architectural pilasters
    #    and subtle sunlit limestone niche reflected softly in the Mirror!
    add_beveled_box("Museum_RearCamera_Wall", -3.4, 3.4, -4.65, -4.50, 0.0, 3.40, 0.003, col_arch, wall_plaster, smooth=False)
    niche_stone = create_museum_stone_material("Reflected_Limestone_Niche", (0.44, 0.39, 0.33), (0.54, 0.48, 0.41), scale=2.0, roughness=0.78)
    add_beveled_box("Reflected_Gallery_ArchPanel_L", -2.10, -0.55, -4.50, -4.44, 0.40, 2.75, 0.006, col_arch, niche_stone, smooth=False)
    add_beveled_box("Reflected_Gallery_ArchPanel_R", 0.35, 1.95, -4.50, -4.44, 0.40, 2.75, 0.006, col_arch, niche_stone, smooth=False)


# ==============================================================================
# 6. MUSEUM DAYLIGHT, GALLERY TRACK SPOTLIGHTS & EDITORIAL CAMERA
# ==============================================================================

def setup_gallery_lighting_and_camera(col_lights):
    # Full-frame gallery perspective capturing floor-to-track-rail with zero foot or petal cropping
    cam_loc = Vector((0.12, -3.55, 1.30))
    cam_target = Vector((0.02, 0.82, 0.98))

    cam_data = bpy.data.cameras.new("Phylla_Gallery_Camera")
    cam_data.lens = 32.0
    cam_data.sensor_width = 36.0
    cam_data.clip_start = 0.08
    cam_data.clip_end = 50.0
    cam_data.dof.use_dof = True
    cam_data.dof.focus_distance = (Vector((0.0, 0.65, 0.75)) - cam_loc).length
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
    set_socket(bg, "Strength", 0.16)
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

    # 1. Left Gallery Daylight Bay Window (natural raking museum light; paints a crisp diagonal window reflection across the Guéridon glass!)
    add_area_light("Gallery_Window_Daylight", (-2.30, 0.08, 1.56), (0.30, 0.65, 0.60), 2.20, 2.45, 95.0, (0.94, 0.97, 1.0))

    # 2. Narrow Front-Offset Ceiling Ribbon Light (keeps Guéridon horizontal glass windows mostly transparent while catching a clean specular edge!)
    add_area_light("Museum_Front_Skylight_Slot", (-0.10, -1.35, 3.12), (0.10, 0.55, 0.45), 2.10, 0.55, 62.0, (1.0, 0.98, 0.94))

    # 3. Warm Morning Sunbeam through Left Gallery Window (casts multi-colored crystal caustics onto the Low Table!)
    sun_data = bpy.data.lights.new("Museum_Morning_Sun", type="SUN")
    sun_data.energy = 1.25
    sun_data.color = (1.0, 0.92, 0.80)
    if hasattr(sun_data, "angle"):
        sun_data.angle = math.radians(2.0)
    sun_obj = bpy.data.objects.new("Museum_Morning_Sun", sun_data)
    sun_dir_from = Vector((-2.4, -0.85, 1.75))
    sun_obj.location = Vector((0.0, 0.5, 0.5)) + sun_dir_from
    sun_obj.rotation_euler = (-sun_dir_from).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(sun_obj)

    # 4. Aimed Warm 3300K Museum Track Spotlights for Mirror, Clock, Guéridon & Low Table/Stool
    spot_specs = [
        ("Museum_Spot_Mirror", (-1.05, 0.62, 2.46), (MIRROR_WALL_XZ[0], GALLERY_WALL_Y_M, MIRROR_WALL_XZ[1]), 52.0, 38.0),
        ("Museum_Spot_Clock", (1.02, 0.62, 2.46), (CLOCK_WALL_XZ[0], GALLERY_WALL_Y_M, CLOCK_WALL_XZ[1]), 58.0, 34.0),
        ("Museum_Spot_Gueridon", (0.36, 0.62, 2.46), (GUERIDON_XY[0], GUERIDON_XY[1], 0.30), 68.0, 32.0),
        ("Museum_Spot_Vase_And_Stool", (-0.15, -0.35, 2.85), (0.05, 0.14, 0.35), 55.0, 46.0),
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

    # 5. Gentle front-right fill & rear-wall wash for Mirror reflection
    add_area_light("Gallery_FrontRight_SoftFill", (2.10, -1.95, 1.55), (-0.10, 0.65, 0.70), 1.50, 1.60, 28.0, (1.0, 0.96, 0.91))
    add_area_light("Gallery_RearWall_Wash", (0.0, -2.60, 2.65), (0.0, -4.50, 1.65), 2.80, 1.10, 58.0, (1.0, 0.95, 0.88))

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
    col_sofa = make_collection("06_Gallery_Sofa", scene.collection)
    col_arch = make_collection("07_Museum_Gallery_Architecture", scene.collection)
    col_lights = make_collection("08_Lights_And_Camera", scene.collection)

    cam_obj, world = setup_gallery_lighting_and_camera(col_lights)
    cam_xy = (cam_obj.location.x, cam_obj.location.y)

    build_museum_gallery_architecture(col_arch)
    build_gallery_sofa(col_sofa)
    build_stools(col_stools)
    vase_origin = build_low_table(col_lowtable)
    build_vase_trapeze_on_low_table(vase_origin, cam_xy, col_vase)
    build_gueridon_near_sofa(cam_xy, col_gueridon)
    build_mirror_and_clock_on_wall(col_wall_art)

    configure_scene_render(scene, cam_obj, world, CYCLES_SAMPLES)
    if gpu_backend != "CPU":
        scene.cycles.device = "GPU"

    out_dir = resolve_output_directory()
    out_path = os.path.join(out_dir, f"{GALLERY_SLUG}_gallery_museum.png")
    scene.render.filepath = out_path

    bpy.context.view_layer.update()
    print(f"[Phylla Gallery Museum] Built complete 6-piece exhibition in {scene.name} using Cycles ({gpu_backend}).")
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
