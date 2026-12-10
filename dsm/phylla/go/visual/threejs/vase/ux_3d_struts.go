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

	linkSteelMat := (&threejs.MeshPhysicalMaterial{
		Name:                 fmt.Sprintf("%s QuickLink Stainless Loop Material", plant.Name),
		MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#8c98a6"},
		Transparent:          isTransparent,
		Opacity:              opacity,
	}).Stage(threejsStage)

	hexNutMat := (&threejs.MeshPhysicalMaterial{
		Name:                 fmt.Sprintf("%s QuickLink Hex Sleeve Material", plant.Name),
		MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#4f5b67"},
		Transparent:          isTransparent,
		Opacity:              opacity,
	}).Stage(threejsStage)

	makeQuickLinkLoopMesh := func(name string, loopPts [][3]float64) *threejs.Mesh {
		crvPts := make([]*threejs.Vector3, 0, len(loopPts))
		for idx, pt := range loopPts {
			crvPts = append(crvPts, (&threejs.Vector3{
				Name: fmt.Sprintf("%s P%d", name, idx),
				X:    pt[0], Y: pt[1], Z: pt[2],
			}).Stage(threejsStage))
		}
		crv := (&threejs.Curve{
			Name:   name + " Curve",
			Points: crvPts,
		}).Stage(threejsStage)
		tGeom := (&threejs.TubeGeometry{
			Name:            name + " TubeGeom",
			Path:            crv,
			TubularSegments: 48,
			Radius:          kin.WireRadius,
			RadialSegments:  12,
			Closed:          true,
		}).Stage(threejsStage)
		return (&threejs.Mesh{
			Name:                 name + " Mesh",
			TubeGeometry:         tGeom,
			MeshPhysicalMaterial: linkSteelMat,
		}).Stage(threejsStage)
	}

	makeQuickLinkHexNutMesh := func(name string, nutP0, nutP1, eMajor, eWidth [3]float64) *threejs.Mesh {
		geom := (&threejs.BufferGeometry{
			Name: name + " BufferGeometry",
		}).Stage(threejsStage)

		addV := func(label string, p [3]float64) int {
			idx := len(geom.Vertices)
			geom.Vertices = append(geom.Vertices, (&threejs.Vector3{
				Name: fmt.Sprintf("%s %s", name, label),
				X:    p[0], Y: p[1], Z: p[2],
			}).Stage(threejsStage))
			return idx
		}
		addF := func(i1, i2, i3 int) {
			fIdx := len(geom.Faces)
			geom.Faces = append(geom.Faces, (&threejs.Triangle{
				Name: fmt.Sprintf("%s F%d", name, fIdx),
				V1:   i1, V2: i2, V3: i3,
			}).Stage(threejsStage))
		}

		// Right-handed basis (u1, u2, eMajor) with u1 x u2 = +eMajor
		u1 := eWidth
		u2 := [3]float64{
			eMajor[1]*u1[2] - eMajor[2]*u1[1],
			eMajor[2]*u1[0] - eMajor[0]*u1[2],
			eMajor[0]*u1[1] - eMajor[1]*u1[0],
		}
		rHex := math.Max(kin.NutOuterRadius, kin.WireRadius*1.45)

		var botRing [6][3]float64
		var topRing [6][3]float64
		for k := range 6 {
			phi := float64(k) * math.Pi / 3.0
			cp, sp := math.Cos(phi), math.Sin(phi)
			rx := rHex * (cp*u1[0] + sp*u2[0])
			ry := rHex * (cp*u1[1] + sp*u2[1])
			rz := rHex * (cp*u1[2] + sp*u2[2])
			botRing[k] = [3]float64{nutP0[0] + rx, nutP0[1] + ry, nutP0[2] + rz}
			topRing[k] = [3]float64{nutP1[0] + rx, nutP1[1] + ry, nutP1[2] + rz}
		}

		// Unshared per-side vertices give razor-sharp 60-degree flat wrench facets in Three.js
		for k := range 6 {
			nk := (k + 1) % 6
			b0 := addV(fmt.Sprintf("S%dB0", k), botRing[k])
			b1 := addV(fmt.Sprintf("S%dB1", k), botRing[nk])
			t0 := addV(fmt.Sprintf("S%dT0", k), topRing[k])
			t1 := addV(fmt.Sprintf("S%dT1", k), topRing[nk])
			addF(b0, b1, t0)
			addF(t0, b1, t1)
		}

		cBot := addV("CBot", nutP0)
		var bCap [6]int
		for k := range 6 {
			bCap[k] = addV(fmt.Sprintf("CapB%d", k), botRing[k])
		}
		for k := range 6 {
			addF(cBot, bCap[(k+1)%6], bCap[k])
		}

		cTop := addV("CTop", nutP1)
		var tCap [6]int
		for k := range 6 {
			tCap[k] = addV(fmt.Sprintf("CapT%d", k), topRing[k])
		}
		for k := range 6 {
			addF(cTop, tCap[k], tCap[(k+1)%6])
		}

		return (&threejs.Mesh{
			Name:                 name + " Mesh",
			BufferGeometry:       geom,
			MeshPhysicalMaterial: hexNutMat,
		}).Stage(threejsStage)
	}

	for h, pair := range pairs {
		for rep := range kin.RadialReps {
			loopPts, nutP0, nutP1, eMajor, eWidth, _ := kin.QuickLinkStadiumPoints(
				pair[0].dx, pair[0].dy,
				pair[1].dx, pair[1].dy,
				rep,
				10,
			)
			prefix := fmt.Sprintf("%s QuickLink-h%d-r%d", plant.Name, h, rep)

			canvas.Meshs = append(canvas.Meshs,
				makeQuickLinkLoopMesh(prefix+"-Loop", loopPts),
				makeQuickLinkHexNutMesh(prefix+"-HexNut", nutP0, nutP1, eMajor, eWidth),
			)
		}
	}
}
