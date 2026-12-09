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
	hasJ0Holes := h < stackHeight-1 || stackHeight <= 1
	hasJ1Holes := h > 0 || stackHeight <= 1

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
	gHoleBore := newGroup("HoleBore")

	ok := models.EmitTelescopicStoolRingFacets(
		plant,
		thetaOffset, dy,
		hasBottomHoriz, hasTopHoriz,
		hasJ0Holes, hasJ1Holes,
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
			case models.TelescopicFacetHoleBore:
				addTri(gHoleBore, v1, v2, v3)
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

	for _, g := range []*groupBuilder{gOuter, gInner, gTop, gBottom, gHoleBore} {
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

	strutMat := (&threejs.MeshPhysicalMaterial{
		Name:                 fmt.Sprintf("%s Telescopic Strut Rod Material", plant.Name),
		MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#2b3a4a"},
		Transparent:          isTransparent,
		Opacity:              opacity,
	}).Stage(threejsStage)

	stemMat := (&threejs.MeshPhysicalMaterial{
		Name:                 fmt.Sprintf("%s Telescopic Strut Stem Material", plant.Name),
		MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#48596a"},
		Transparent:          isTransparent,
		Opacity:              opacity,
	}).Stage(threejsStage)

	jointMat := (&threejs.MeshPhysicalMaterial{
		Name:                 fmt.Sprintf("%s Telescopic Swivel Joint Material", plant.Name),
		MeshMaterialAbstract: threejs.MeshMaterialAbstract{Color: "#d99b26"},
		Transparent:          isTransparent,
		Opacity:              opacity,
	}).Stage(threejsStage)

	jointSphereGeom := (&threejs.SphereGeometry{
		Name:           fmt.Sprintf("%s Telescopic Swivel Joint SphereGeometry", plant.Name),
		Radius:         kin.StrutRadius * 1.65,
		WidthSegments:  20,
		HeightSegments: 14,
		PhiLength:      2.0 * math.Pi,
		ThetaLength:    math.Pi,
	}).Stage(threejsStage)

	snapBulbSphereGeom := (&threejs.SphereGeometry{
		Name:           fmt.Sprintf("%s Telescopic SnapFit Bulb SphereGeometry", plant.Name),
		Radius:         kin.SnapRadius,
		WidthSegments:  16,
		HeightSegments: 12,
		PhiLength:      2.0 * math.Pi,
		ThetaLength:    math.Pi,
	}).Stage(threejsStage)

	makeSegmentTubeMesh := func(name string, p0, p1 [3]float64, radius float64, tubularSegs int, mat *threejs.MeshPhysicalMaterial) *threejs.Mesh {
		v0 := (&threejs.Vector3{
			Name: name + " P0",
			X:    p0[0], Y: p0[1], Z: p0[2],
		}).Stage(threejsStage)
		v1 := (&threejs.Vector3{
			Name: name + " P1",
			X:    p1[0], Y: p1[1], Z: p1[2],
		}).Stage(threejsStage)
		crv := (&threejs.Curve{
			Name:   name + " Curve",
			Points: []*threejs.Vector3{v0, v1},
		}).Stage(threejsStage)
		tGeom := (&threejs.TubeGeometry{
			Name:            name + " TubeGeom",
			Path:            crv,
			TubularSegments: tubularSegs,
			Radius:          radius,
			RadialSegments:  12,
			Closed:          false,
		}).Stage(threejsStage)
		return (&threejs.Mesh{
			Name:                 name + " Mesh",
			TubeGeometry:         tGeom,
			MeshPhysicalMaterial: mat,
		}).Stage(threejsStage)
	}

	makeSphereMesh := func(name string, pos [3]float64, geom *threejs.SphereGeometry, mat *threejs.MeshPhysicalMaterial) *threejs.Mesh {
		return (&threejs.Mesh{
			Name:                 name + " Mesh",
			Position:             threejs.Position{X: pos[0], Y: pos[1], Z: pos[2]},
			SphereGeometry:       geom,
			MeshPhysicalMaterial: mat,
		}).Stage(threejsStage)
	}

	lerp3 := func(a, b [3]float64, t float64) [3]float64 {
		return [3]float64{
			(1.0-t)*a[0] + t*b[0],
			(1.0-t)*a[1] + t*b[1],
			(1.0-t)*a[2] + t*b[2],
		}
	}

	for h, pair := range pairs {
		for rep := range kin.RadialReps {
			snapTip0, innerWall0, outerCollar0, joint0, snapTip1, innerWall1, outerCollar1, joint1 := kin.StrutSnapJoint3DPoints(
				pair[0].dx, pair[0].dy,
				pair[1].dx, pair[1].dy,
				rep,
			)
			prefix := fmt.Sprintf("%s Strut-h%d-r%d", plant.Name, h, rep)
			snapCenter0 := lerp3(innerWall0, snapTip0, 0.45)
			snapCenter1 := lerp3(innerWall1, snapTip1, 0.45)

			canvas.Meshs = append(canvas.Meshs,
				makeSegmentTubeMesh(prefix+"-Rod", joint0, joint1, kin.StrutRadius, 4, strutMat),
				makeSegmentTubeMesh(prefix+"-LowerStem", outerCollar0, joint0, kin.StrutRadius, 2, stemMat),
				makeSegmentTubeMesh(prefix+"-UpperStem", outerCollar1, joint1, kin.StrutRadius, 2, stemMat),
				makeSegmentTubeMesh(prefix+"-LowerPin", snapTip0, outerCollar0, kin.PinRadius, 2, stemMat),
				makeSegmentTubeMesh(prefix+"-UpperPin", snapTip1, outerCollar1, kin.PinRadius, 2, stemMat),
				makeSphereMesh(prefix+"-LowerJoint", joint0, jointSphereGeom, jointMat),
				makeSphereMesh(prefix+"-UpperJoint", joint1, jointSphereGeom, jointMat),
				makeSphereMesh(prefix+"-LowerSnapBulb", snapCenter0, snapBulbSphereGeom, jointMat),
				makeSphereMesh(prefix+"-UpperSnapBulb", snapCenter1, snapBulbSphereGeom, jointMat),
			)
		}
	}
}
