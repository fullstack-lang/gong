package models

import (
	"fmt"
	"strings"
)

// GenerateFlowerPotBriefBlenderPy generates a self-contained multi-scene Blender Python (.py)
// script for the Flower Pot Editor Brief PDF. It reuses the exact VaseTrapeze terrace planter
// geometry and terracotta PBR shader from GenerateVaseTrapezeTerraceBlenderPy, and renders
// 6 distinct Cycles views:
//  1. 01_mediterranean_garden.png — Stacked terracotta planter with Mediterranean plants on terrace
//  2. 02_empty_pot_high_angle.png — Single empty pot, elevated 3/4 hero profile (best profile)
//  3. 03_empty_pot_perspective.png — Single empty pot, classic 3/4 profile
//  4. 04_empty_pot_top.png — Single empty pot, top / interior view
//  5. 05_empty_pot_bottom.png — Single empty pot inverted, underside / foot-rim view
//  6. 06_empty_nested_shipping.png — 3 empty unrotated nested pots for compact shipping
func GenerateFlowerPotBriefBlenderPy(plant *PlantAbstract) string {
	basePy := GenerateVaseTrapezeTerraceBlenderPy(plant)
	if basePy == "" {
		return ""
	}

	const entryMarker = `if __name__ == "__main__":
    build_and_render()`
	idx := strings.LastIndex(basePy, entryMarker)
	if idx < 0 {
		return ""
	}

	shippingNestDYMM := 45.0
	if g, ok := extractFlowerPot2DGeometry(plant); ok && g.specs.ShippingNestPitchDYMM > 0 {
		shippingNestDYMM = g.specs.ShippingNestPitchDYMM
	}

	shippingConst := fmt.Sprintf("SHIPPING_NEST_DY_MM = %.6f\n\n", shippingNestDYMM)
	return basePy[:idx] + shippingConst + flowerPotBriefBlenderEntryPy
}

const flowerPotBriefBlenderEntryPy = `# ==============================================================================
# EDITOR BRIEF MULTI-VIEW STUDIO & GARDEN ORCHESTRATOR (5 SCENES)
# ==============================================================================

def create_studio_cyclorama_material():
    mat = bpy.data.materials.new("Brief_Studio_Cyclorama")
    mat.use_nodes = True
    nt = ensure_node_tree(mat)
    nt.nodes.clear()

    out = nt.nodes.new("ShaderNodeOutputMaterial")
    bsdf = nt.nodes.new("ShaderNodeBsdfPrincipled")
    set_socket(bsdf, "Base Color", (0.86, 0.84, 0.80, 1.0))
    set_socket(bsdf, "Roughness", 0.88)
    set_socket(bsdf, ["Specular IOR Level", "Specular"], 0.18)
    nt.links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])
    return mat


def build_studio_cyclorama(col_studio, radius=3.5, back_y=2.2, wall_h=3.6, cove_r=0.95):
    """Build a seamless curved L-shaped architectural photography cyclorama."""
    mat = create_studio_cyclorama_material()
    half_w = radius
    verts = []
    faces = []

    # Profile along Y-Z: flat floor from y=-radius to y=back_y-cove_r, quarter-circle cove, vertical wall
    prof_yz = [(-radius, 0.0), (back_y - cove_r, 0.0)]
    cove_steps = 16
    for i in range(1, cove_steps + 1):
        ang = -math.pi * 0.5 + (math.pi * 0.5) * (i / float(cove_steps))
        y = (back_y - cove_r) + cove_r * math.cos(ang)
        z = cove_r + cove_r * math.sin(ang)
        prof_yz.append((y, z))
    prof_yz.append((back_y, wall_h))

    n_x = 12
    n_p = len(prof_yz)
    for ix in range(n_x + 1):
        x = -half_w + (2.0 * half_w) * (ix / float(n_x))
        for y, z in prof_yz:
            verts.append((x, y, z))

    for ix in range(n_x):
        for ip in range(n_p - 1):
            a = ix * n_p + ip
            b = (ix + 1) * n_p + ip
            c = (ix + 1) * n_p + ip + 1
            d = ix * n_p + ip + 1
            faces.append((a, b, c, d))

    return add_mesh_object("Studio_Cyclorama", verts, faces, col_studio, material=mat, smooth=True)


def setup_studio_world_and_lights(col_lights, target_z=0.18, spread=1.0):
    """Clean neutral-warm architectural 3-point softbox lighting for product photography."""
    world = bpy.data.worlds.new("Brief_Studio_World")
    world.use_nodes = True
    nt = ensure_node_tree(world)
    nt.nodes.clear()
    out = nt.nodes.new("ShaderNodeOutputWorld")
    bg = nt.nodes.new("ShaderNodeBackground")
    set_socket(bg, "Color", (0.74, 0.72, 0.69, 1.0))
    set_socket(bg, "Strength", 0.42)
    nt.links.new(bg.outputs["Background"], out.inputs["Surface"])

    def add_softbox(name, loc, target, energy, size_x, size_y, color):
        ld = bpy.data.lights.new(name, type="AREA")
        ld.shape = "RECTANGLE"
        ld.size = size_x
        ld.size_y = size_y
        ld.energy = energy
        ld.color = color
        lo = bpy.data.objects.new(name, ld)
        lo.location = Vector(loc)
        lo.rotation_euler = (Vector(target) - Vector(loc)).to_track_quat("-Z", "Y").to_euler()
        col_lights.objects.link(lo)
        return lo

    tgt = (0.0, 0.0, target_z)
    # Warm architectural key softbox (front-left high)
    add_softbox(
        "Studio_Key_Softbox",
        (-1.65 * spread, -1.55 * spread, 1.85 * spread + target_z),
        tgt,
        energy=220.0 * spread * spread,
        size_x=1.55 * spread,
        size_y=1.25 * spread,
        color=(1.0, 0.96, 0.90),
    )
    # Soft cool-neutral fill softbox (front-right)
    add_softbox(
        "Studio_Fill_Softbox",
        (1.90 * spread, -1.25 * spread, 1.10 * spread + target_z),
        tgt,
        energy=85.0 * spread * spread,
        size_x=1.80 * spread,
        size_y=1.30 * spread,
        color=(0.91, 0.95, 1.0),
    )
    # Subtle overhead/back rim softbox to sculpt undulating terracotta wall & lip
    add_softbox(
        "Studio_Rim_Softbox",
        (0.55 * spread, 1.65 * spread, 1.75 * spread + target_z),
        tgt,
        energy=115.0 * spread * spread,
        size_x=1.60 * spread,
        size_y=0.90 * spread,
        color=(1.0, 0.95, 0.88),
    )
    return world


def create_aimed_camera(name, col_lights, loc, target, lens=62.0, fstop=5.6):
    cam_data = bpy.data.cameras.new(name)
    cam_data.lens = lens
    cam_data.sensor_fit = "HORIZONTAL"
    cam_data.sensor_width = 36.0
    cam_data.clip_start = 0.02
    cam_data.clip_end = 100.0
    cam_data.dof.use_dof = True
    cam_data.dof.focus_distance = (Vector(target) - Vector(loc)).length
    cam_data.dof.aperture_fstop = fstop

    cam_obj = bpy.data.objects.new(name, cam_data)
    cam_obj.location = Vector(loc)
    cam_obj.rotation_euler = (Vector(target) - Vector(loc)).to_track_quat("-Z", "Y").to_euler()
    col_lights.objects.link(cam_obj)
    return cam_obj


def compute_object_bbox_world(objs):
    min_x = min_y = min_z = 1e9
    max_x = max_y = max_z = -1e9
    for obj in objs:
        for corner in obj.bound_box:
            w = obj.matrix_world @ Vector(corner)
            min_x = min(min_x, w.x)
            min_y = min(min_y, w.y)
            min_z = min(min_z, w.z)
            max_x = max(max_x, w.x)
            max_y = max(max_y, w.y)
            max_z = max(max_z, w.z)
    return (min_x, min_y, min_z), (max_x, max_y, max_z)


def center_objects_on_floor(objs):
    bpy.context.view_layer.update()
    bmin, bmax = compute_object_bbox_world(objs)
    cx = 0.5 * (bmin[0] + bmax[0])
    cy = 0.5 * (bmin[1] + bmax[1])
    cz = bmin[2]
    for obj in objs:
        obj.location.x -= cx
        obj.location.y -= cy
        obj.location.z -= cz
    bpy.context.view_layer.update()
    return compute_object_bbox_world(objs)


def render_brief_scene(scene, cam_obj, world, samples, res_x, res_y, out_path, gpu_backend):
    configure_scene_render(scene, cam_obj, world, samples)
    scene.render.resolution_x = res_x
    scene.render.resolution_y = res_y
    if gpu_backend != "CPU":
        scene.cycles.device = "GPU"
    scene.render.filepath = out_path
    if AUTO_RENDER_IMAGE:
        bpy.ops.render.render(write_still=True, scene=scene.name)


def build_and_render_brief():
    out_dir = resolve_output_directory()
    gpu_backend = enable_cycles_gpu()

    # Keep studio views crisp and fast relative to the hero garden render
    hero_res_x = max(900, int(RENDER_RESOLUTION_X * 0.90))
    hero_res_y = max(900, int(RENDER_RESOLUTION_Y * 0.90))
    hero_samples = max(48, int(CYCLES_SAMPLES * 0.75))

    # Landscape 1.38:1 matches the 2-per-page frames on Pages 2 & 3;
    # Portrait 1:1.48 matches the full-page shipping stack frame on Page 4.
    studio_res_x = max(920, int(RENDER_RESOLUTION_X * 0.84))
    studio_res_y = int(studio_res_x / 1.38)
    ship_res_x = max(780, int(RENDER_RESOLUTION_X * 0.70))
    ship_res_y = int(ship_res_x * 1.48)
    studio_samples = max(40, int(CYCLES_SAMPLES * 0.55))

    # ------------------------------------------------------------------
    # SCENE 1: Mediterranean Garden Hero (stacked & planted terracotta)
    # ------------------------------------------------------------------
    scene1 = clear_all_datablocks()
    scene1.name = "01_Mediterranean_Garden"
    col_pots = make_collection("01_Stacked_TerraCotta_Pots", scene1.collection)
    col_earth = make_collection("02_Pot_Earth_And_Mulch", scene1.collection)
    col_plants = make_collection("03_Mediterranean_Plants", scene1.collection)
    col_terrace = make_collection("04_Terrace_Architecture", scene1.collection)
    col_garden = make_collection("05_Garden_Background", scene1.collection)
    col_lights = make_collection("06_Lights_And_Camera", scene1.collection)

    prov_cam_xy = (-0.38, -2.15)
    _, pot_infos = build_stacked_pots(col_pots, prov_cam_xy)
    stack_top_z = max(max(p["out_z_top"]) for p in pot_infos) if pot_infos else 0.75
    if ADD_EARTH_AND_PLANTS and pot_infos:
        build_pot_earth_and_plants(pot_infos, col_earth, col_plants)
    build_terrace_and_garden(col_terrace, col_garden)

    cam1 = create_terrace_camera(col_lights, stack_top_z)
    world1 = setup_mediterranean_sky_and_lights(col_lights)
    out1 = os.path.join(out_dir, "01_mediterranean_garden.png")
    print(f"[Phylla Brief 1/6] Rendering Mediterranean Garden Hero -> {out1}", flush=True)
    render_brief_scene(scene1, cam1, world1, hero_samples, hero_res_x, hero_res_y, out1, gpu_backend)

    # ------------------------------------------------------------------
    # SCENE 2: Empty Single Pot — Elevated 3/4 Hero Profile (Best Profile)
    # ------------------------------------------------------------------
    scene2 = clear_all_datablocks()
    scene2.name = "02_Empty_Pot_High_Angle"
    col_pots2 = make_collection("01_Empty_Pot", scene2.collection)
    col_studio2 = make_collection("02_Studio", scene2.collection)
    col_lights2 = make_collection("03_Lights_And_Camera", scene2.collection)

    build_stacked_pots(col_pots2, (-0.38, -2.15))
    pot_objs2 = sorted(list(col_pots2.objects), key=lambda o: o.name)
    # Keep only the first pot for single-unit studio views
    for extra in pot_objs2[1:]:
        bpy.data.objects.remove(extra, do_unlink=True)
    single_pot = pot_objs2[0]
    bmin, bmax = center_objects_on_floor([single_pot])
    pot_w = max(bmax[0] - bmin[0], bmax[1] - bmin[1], 0.25)
    pot_h = max(bmax[2] - bmin[2], 0.15)

    build_studio_cyclorama(col_studio2, radius=3.0, back_y=1.65, wall_h=2.8, cove_r=0.75)
    world2 = setup_studio_world_and_lights(col_lights2, target_z=pot_h * 0.48, spread=0.95)

    dist2 = max(pot_w * 2.55, pot_h * 3.55)
    cam_high = create_aimed_camera(
        "Cam_Empty_Pot_High_Angle",
        col_lights2,
        loc=(-dist2 * 0.28, -dist2 * 0.82, pot_h * 3.15),
        target=(0.0, 0.0, pot_h * 0.44),
        lens=62.0,
        fstop=6.3,
    )
    out2 = os.path.join(out_dir, "02_empty_pot_high_angle.png")
    print(f"[Phylla Brief 2/6] Rendering Empty Pot Elevated 3/4 Profile -> {out2}", flush=True)
    render_brief_scene(scene2, cam_high, world2, studio_samples, studio_res_x, studio_res_y, out2, gpu_backend)

    # ------------------------------------------------------------------
    # SCENE 3: Empty Single Pot — Classic 3/4 Perspective
    # ------------------------------------------------------------------
    scene2.name = "03_Empty_Pot_Perspective"
    cam2 = create_aimed_camera(
        "Cam_Empty_Pot_Perspective",
        col_lights2,
        loc=(-dist2 * 0.24, -dist2 * 0.94, pot_h * 1.55),
        target=(0.0, 0.0, pot_h * 0.48),
        lens=65.0,
        fstop=6.3,
    )
    out3 = os.path.join(out_dir, "03_empty_pot_perspective.png")
    print(f"[Phylla Brief 3/6] Rendering Empty Pot 3/4 Perspective -> {out3}", flush=True)
    render_brief_scene(scene2, cam2, world2, studio_samples, studio_res_x, studio_res_y, out3, gpu_backend)

    # ------------------------------------------------------------------
    # SCENE 4: Empty Single Pot — Top / Interior View
    # ------------------------------------------------------------------
    scene2.name = "04_Empty_Pot_Top"
    cam3 = create_aimed_camera(
        "Cam_Empty_Pot_Top",
        col_lights2,
        loc=(0.0, -pot_w * 0.56, pot_h + pot_w * 2.45),
        target=(0.0, 0.0, pot_h * 0.35),
        lens=60.0,
        fstop=8.0,
    )
    out4 = os.path.join(out_dir, "04_empty_pot_top.png")
    print(f"[Phylla Brief 4/6] Rendering Empty Pot Top Interior -> {out4}", flush=True)
    render_brief_scene(scene2, cam3, world2, studio_samples, studio_res_x, studio_res_y, out4, gpu_backend)

    # ------------------------------------------------------------------
    # SCENE 5: Empty Single Pot — Underside / Raised Foot Rim View
    # ------------------------------------------------------------------
    scene2.name = "05_Empty_Pot_Underside"
    single_pot.rotation_euler = (math.pi, 0.0, math.radians(22.0))
    bmin4, bmax4 = center_objects_on_floor([single_pot])
    pot_h4 = max(bmax4[2] - bmin4[2], 0.15)
    cam4 = create_aimed_camera(
        "Cam_Empty_Pot_Underside",
        col_lights2,
        loc=(dist2 * 0.22, -dist2 * 0.90, pot_h4 * 1.85),
        target=(0.0, 0.0, pot_h4 * 0.50),
        lens=65.0,
        fstop=6.3,
    )
    out5 = os.path.join(out_dir, "05_empty_pot_bottom.png")
    print(f"[Phylla Brief 5/6] Rendering Empty Pot Underside / Foot Rim -> {out5}", flush=True)
    render_brief_scene(scene2, cam4, world2, studio_samples, studio_res_x, studio_res_y, out5, gpu_backend)

    # ------------------------------------------------------------------
    # SCENE 6: 3 Empty Unrotated Nested Pots (Compact Shipping Stack)
    # ------------------------------------------------------------------
    scene5 = clear_all_datablocks()
    scene5.name = "06_Empty_Nested_Shipping"
    col_pots5 = make_collection("01_Empty_Shipping_Stack", scene5.collection)
    col_studio5 = make_collection("02_Studio", scene5.collection)
    col_lights5 = make_collection("03_Lights_And_Camera", scene5.collection)

    orig_upper_layers = list(UPPER_LAYERS)
    try:
        base_theta = orig_upper_layers[0]["theta_rad"] if orig_upper_layers else 0.0
        base_hex = orig_upper_layers[0]["palette_hex"] if orig_upper_layers else "#c83e2b"
        UPPER_LAYERS[:] = [
            {"ring_index": k + 1, "dy_rel_mm": k * SHIPPING_NEST_DY_MM, "theta_rad": base_theta, "palette_hex": base_hex}
            for k in range(3)
        ]
        build_stacked_pots(col_pots5, (-0.38, -2.15))
    finally:
        UPPER_LAYERS[:] = orig_upper_layers

    ship_objs = list(col_pots5.objects)
    bmin5, bmax5 = center_objects_on_floor(ship_objs)
    ship_w = max(bmax5[0] - bmin5[0], bmax5[1] - bmin5[1], 0.30)
    ship_h = max(bmax5[2] - bmin5[2], 0.25)

    build_studio_cyclorama(col_studio5, radius=3.5, back_y=1.95, wall_h=3.2, cove_r=0.85)
    world5 = setup_studio_world_and_lights(col_lights5, target_z=ship_h * 0.48, spread=1.10)

    dist5 = max(ship_w * 2.85, ship_h * 3.15)
    cam5 = create_aimed_camera(
        "Cam_Empty_Nested_Shipping",
        col_lights5,
        loc=(-dist5 * 0.24, -dist5 * 0.94, ship_h * 1.18),
        target=(0.0, 0.0, ship_h * 0.48),
        lens=65.0,
        fstop=6.3,
    )
    out6 = os.path.join(out_dir, "06_empty_nested_shipping.png")
    print(f"[Phylla Brief 6/6] Rendering 3-Pot Unrotated Shipping Stack -> {out6}", flush=True)
    render_brief_scene(scene5, cam5, world5, studio_samples, ship_res_x, ship_res_y, out6, gpu_backend)

    print("[Phylla Brief] All 6 renders complete!", flush=True)


if __name__ == "__main__":
    build_and_render_brief()
`
