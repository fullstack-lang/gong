package vase

import (
	"fmt"
	"math"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	threejs "github.com/fullstack-lang/gong/lib/threejs/go/models"
)

func (u *ThreeJSStageUpdater) generateTelescopicStoolRing3DMeshes(
	stager *models.Stager,
	h int,
	stackHeight int,
	thetaOffset float64,
	dy float64,
	namePrefix string,
	plant *models.PlantAbstract,
	canvas *threejs.Canvas,
) {
	if plant == nil || plant.PlantType != models.TelescopicStool || plant.TubeVaseAbstract == nil {
		return
	}
	threejsStage := stager.GetThreejsStage()
	if threejsStage == nil {
		return
	}

	vase := plant.TubeVaseAbstract
	ringColor := models.GetVaseRingColor(vase.ColorCombination, h)
	opacity := math.Max(0.0, math.Min(1.0, 1.0-vase.Transparency))
	isTransparent := vase.Transparency > 0

	hasBottomHoriz := h == 0
	hasTopHoriz := h == stackHeight-1
	hasJ0Sockets := h < stackHeight-1 || stackHeight <= 1
	hasJ1Sockets := h > 0 || stackHeight <= 1

	type qKey [3]int64
	quant := func(p [3]float64) qKey {
		return qKey{
			int64(math.Round(p[0] * 1e4)),
			int64(math.Round(p[1] * 1e4)),
			int64(math.Round(p[2] * 1e4)),
		}
	}

	type groupBuilder struct {
		label string
		geom  *threejs.BufferGeometry
		vMap  map[qKey]int
	}

	newGroup := func(label string) *groupBuilder {
		return &groupBuilder{
			label: label,
			geom: (&threejs.BufferGeometry{
				Name: fmt.Sprintf("%s h%d %s BufferGeometry", namePrefix, h, label),
			}).Stage(threejsStage),
			vMap: make(map[qKey]int, 1024),
		}
	}

	addTri := func(g *groupBuilder, v1, v2, v3 [3]float64) {
		getIdx := func(p [3]float64) int {
			k := quant(p)
			if idx, ok := g.vMap[k]; ok {
				return idx
			}
			idx := len(g.geom.Vertices)
			g.geom.Vertices = append(g.geom.Vertices, (&threejs.Vector3{
				Name: fmt.Sprintf("%s h%d %s V%d", namePrefix, h, g.label, idx),
				X:    p[0], Y: p[1], Z: p[2],
			}).Stage(threejsStage))
			g.vMap[k] = idx
			return idx
		}
		i1 := getIdx(v1)
		i2 := getIdx(v2)
		i3 := getIdx(v3)
		if i1 == i2 || i2 == i3 || i3 == i1 {
			return
		}
		fIdx := len(g.geom.Faces)
		g.geom.Faces = append(g.geom.Faces, (&threejs.Triangle{
			Name: fmt.Sprintf("%s h%d %s F%d", namePrefix, h, g.label, fIdx),
			V1:   i1, V2: i2, V3: i3,
		}).Stage(threejsStage))
	}

	gOuter := newGroup("Outer")
	gInner := newGroup("Inner")
	gTop := newGroup("Top")
	gBottom := newGroup("Bottom")
	gSockets := newGroup("Sockets")

	ok := models.EmitTelescopicStoolRingFacets(
		plant,
		thetaOffset, dy,
		hasBottomHoriz, hasTopHoriz,
		hasJ0Sockets, hasJ1Sockets,
		1.5,
		func(kind models.TelescopicRingFacetKind, v1, v2, v3 [3]float64) {
			switch kind {
			case models.TelescopicFacetOuter:
				addTri(gOuter, v1, v2, v3)
			case models.TelescopicFacetInner:
				addTri(gInner, v1, v2, v3)
			case models.TelescopicFacetTop:
				addTri(gTop, v1, v2, v3)
			case models.TelescopicFacetBottom:
				addTri(gBottom, v1, v2, v3)
			case models.TelescopicFacetSocket:
				addTri(gSockets, v1, v2, v3)
			}
		},
	)
	if !ok {
		return
	}

	mat := (&threejs.MeshPhysicalMaterial{
		Name:                 fmt.Sprintf("%s h%d Ring Material", namePrefix, h),
		MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: ringColor},
		Transparent:          isTransparent,
		Opacity:              opacity,
	}).Stage(threejsStage)

	for _, g := range []*groupBuilder{gOuter, gInner, gTop, gBottom, gSockets} {
		if len(g.geom.Faces) == 0 {
			continue
		}
		mesh := (&threejs.Mesh{
			Name:                 fmt.Sprintf("%s h%d %s Mesh", namePrefix, h, g.label),
			BufferGeometry:       g.geom,
			MeshPhysicalMaterial: mat,
		}).Stage(threejsStage)
		canvas.Meshs = append(canvas.Meshs, mesh)
	}
}

func (u *ThreeJSStageUpdater) addTelescopicStoolStruts(
	stager *models.Stager,
	plant *models.PlantAbstract,
	checkedDiagram *models.TubeVase3DDiagram,
	canvas *threejs.Canvas,
) {
	if plant == nil || plant.PlantType != models.TelescopicStool || plant.TubeVaseAbstract == nil {
		return
	}
	if checkedDiagram == nil || checkedDiagram.IsHiddenStruts3DShape {
		return
	}

	kin := models.ComputeTelescopicStoolStrutKinematics(plant)
	if kin == nil || !kin.Valid || kin.RadialReps <= 0 {
		return
	}

	type ringShift struct {
		dx, dy float64
	}

	computeTelescopicPairs := func(stackHeight int, rotRatio float64) [][2]ringShift {
		if stackHeight <= 1 {
			return nil
		}
		numSteps := stackHeight - 1
		dxs := make([]float64, stackHeight)
		dys := make([]float64, stackHeight)
		totalProgress := rotRatio * float64(numSteps)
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
			stepDX, stepDY, _ := models.ComputePartiallyGrowthCurveDYForRatio(plant, rK)
			cumDX += stepDX
			cumDY += stepDY
			dxs[k] = cumDX
			dys[k] = cumDY
		}

		res := make([][2]ringShift, 0, numSteps)
		for h := 0; h < numSteps; h++ {
			res = append(res, [2]ringShift{
				{dx: dxs[h], dy: dys[h]},
				{dx: dxs[h+1], dy: dys[h+1]},
			})
		}
		return res
	}

	stackHeight := plant.StackHeight
	rotRatio := plant.TubeVaseAbstract.RotationRatio
	var pairs [][2]ringShift

	if !checkedDiagram.IsHiddenStackOfPartiallyRotatedTorusShape && stackHeight > 1 {
		pairs = computeTelescopicPairs(stackHeight, rotRatio)
	} else if !checkedDiagram.IsHiddenPartiallyRotatedTorusShape {
		dx, dy, _ := models.ComputePartiallyGrowthCurveDY(plant)
		pairs = append(pairs, [2]ringShift{{dx: 0, dy: 0}, {dx: dx, dy: dy}})
	} else if !checkedDiagram.IsHiddenTorusStackShape && stackHeight > 1 {
		stepDX, stepDY, _ := models.ComputePartiallyGrowthCurveDYForRatio(plant, 1.0)
		for h := 0; h < stackHeight-1; h++ {
			pairs = append(pairs, [2]ringShift{
				{dx: float64(h) * stepDX, dy: float64(h) * stepDY},
				{dx: float64(h+1) * stepDX, dy: float64(h+1) * stepDY},
			})
		}
	} else if stackHeight > 1 {
		pairs = computeTelescopicPairs(stackHeight, rotRatio)
	} else {
		dx, dy, _ := models.ComputePartiallyGrowthCurveDY(plant)
		pairs = append(pairs, [2]ringShift{{dx: 0, dy: 0}, {dx: dx, dy: dy}})
	}

	if len(pairs) == 0 {
		return
	}

	threejsStage := stager.GetThreejsStage()
	if threejsStage == nil {
		return
	}

	transparency := plant.TubeVaseAbstract.Transparency
	opacity := math.Max(0.0, math.Min(1.0, 1.0-transparency))
	isTransparent := transparency > 0

	linkGeom := kin.ResolveSplitLinkGeometry()

	if kin.IsDyneemaCord {
		cordMat := (&threejs.MeshPhysicalMaterial{
			Name:                 fmt.Sprintf("%s Telescopic Dyneema Cord Material", plant.Name),
			MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#dce4ec"},
			Transparent:          isTransparent,
			Opacity:              opacity,
		}).Stage(threejsStage)

		makeWorldTube := func(name string, pts [][3]float64, segsPerPt int) *threejs.Mesh {
			if len(pts) < 2 {
				return nil
			}
			crv := (&threejs.Curve{Name: name + " Curve"}).Stage(threejsStage)
			for i, p := range pts {
				crv.Points = append(crv.Points, (&threejs.Vector3{
					Name: fmt.Sprintf("%s P%d", name, i),
					X:    p[0], Y: p[1], Z: p[2],
				}).Stage(threejsStage))
			}
			tGeom := (&threejs.TubeGeometry{
				Name:            name + " TubeGeom",
				Path:            crv,
				TubularSegments: segsPerPt * len(pts),
				Radius:          linkGeom.WireRadius,
				RadialSegments:  10,
				Closed:          false,
			}).Stage(threejsStage)
			return (&threejs.Mesh{
				Name:                 name + " Mesh",
				TubeGeometry:         tGeom,
				MeshPhysicalMaterial: cordMat,
			}).Stage(threejsStage)
		}

		for h, pair := range pairs {
			for rep := range kin.RadialReps {
				asm, ok := models.ComputeDyneemaCord3DAssembly(
					kin, plant,
					pair[0].dx, pair[0].dy,
					pair[1].dx, pair[1].dy,
					rep,
				)
				if !ok {
					continue
				}
				baseName := fmt.Sprintf("%s DyneemaCord-h%d-r%d", plant.Name, h, rep)
				if m := makeWorldTube(baseName, asm.MainStrand, 3); m != nil {
					canvas.Meshs = append(canvas.Meshs, m)
				}
				if m := makeWorldTube(baseName+"-KnotL", asm.KnotLeft, 4); m != nil {
					canvas.Meshs = append(canvas.Meshs, m)
				}
				if m := makeWorldTube(baseName+"-KnotR", asm.KnotRight, 4); m != nil {
					canvas.Meshs = append(canvas.Meshs, m)
				}
			}
		}
		return
	}

	localPts := models.SplitLinkCenterlinePoints(linkGeom)
	if len(localPts) < 2 {
		return
	}

	linkMat := (&threejs.MeshPhysicalMaterial{
		Name:                 fmt.Sprintf("%s Telescopic Split Link Material", plant.Name),
		MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#2b3a4a"},
		Transparent:          isTransparent,
		Opacity:              opacity,
	}).Stage(threejsStage)

	makeLinkMesh := func(name string, joint0, joint1 [3]float64) *threejs.Mesh {
		origin, uAx, wAx, nAx, ok := models.LinkFrame3D(joint0, joint1)
		if !ok {
			return nil
		}
		crv := (&threejs.Curve{Name: name + " Curve"}).Stage(threejsStage)
		for i, lp := range localPts {
			p := models.LinkLocalToWorld(lp, origin, uAx, wAx, nAx)
			crv.Points = append(crv.Points, (&threejs.Vector3{
				Name: fmt.Sprintf("%s P%d", name, i),
				X:    p[0], Y: p[1], Z: p[2],
			}).Stage(threejsStage))
		}
		tGeom := (&threejs.TubeGeometry{
			Name:            name + " TubeGeom",
			Path:            crv,
			TubularSegments: 4 * len(localPts),
			Radius:          linkGeom.WireRadius,
			RadialSegments:  10,
			Closed:          false,
		}).Stage(threejsStage)
		return (&threejs.Mesh{
			Name:                 name + " Mesh",
			TubeGeometry:         tGeom,
			MeshPhysicalMaterial: linkMat,
		}).Stage(threejsStage)
	}

	for h, pair := range pairs {
		for rep := range kin.RadialReps {
			_, joint0, _, joint1 := kin.Joint3DPositions(
				pair[0].dx, pair[0].dy,
				pair[1].dx, pair[1].dy,
				rep,
			)
			name := fmt.Sprintf("%s SplitLink-h%d-r%d", plant.Name, h, rep)
			if m := makeLinkMesh(name, joint0, joint1); m != nil {
				canvas.Meshs = append(canvas.Meshs, m)
			}
		}
	}
}
