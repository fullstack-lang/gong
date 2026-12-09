package models

import (
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/clock"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/clocklegacy"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/mirror"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/music"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/sofa"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/stool"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/lowtable"
)

// PlantAbstract
// In botanical phyllotaxy, N and M denote a contact parastichy pair, which represents
// the number of visible spirals winding in opposite directions around a plant's central
// axis. By standard convention, N and M are consecutive Fibonacci numbers ordered such
// that N < M (e.g., 8 and 13). These variables do not strictly dictate clockwise or
// counter-clockwise directions; rather, they quantify the two opposing sets of spirals.
type ViewType string

const (
	VIEW_PLANT_2D            ViewType = "Plant 2D"
	VIEW_PLANT_3D            ViewType = "Plant 3D"
	VIEW_VASE_FORM           ViewType = "Vase Form"
	VIEW_VASE_2D             ViewType = "Vase 2D"
	VIEW_SUSPENSION_2D       ViewType = "Suspension 2D"
	VIEW_SUSPENSION_3D       ViewType = "Suspension 3D"
	VIEW_TELESCOPIC_STOOL_2D ViewType = "Telescopic stool 2D"
	VIEW_TELESCOPIC_STOOL_3D ViewType = "Telescopic stool 3D"
	VIEW_VASE_TRAPEZE_2D     ViewType = "Vase Trapeze 2D"
	VIEW_VASE_TRAPEZE_3D     ViewType = "Vase Trapeze 3D"
	VIEW_STOOL_3D            ViewType = "Stool 3D"
	VIEW_CLOCK_LEGACY_3D     ViewType = "Clock Legacy 3D"
	VIEW_CLOCK_3D            ViewType = "Clock 3D"
	VIEW_MIRROR_3D           ViewType = "Mirror 3D"
	VIEW_TABLE_3D            ViewType = "Table 3D"
	VIEW_SOFA_3D             ViewType = "Sofa 3D"
	VIEW_ABOUT_SPIRAL_PLANTS ViewType = "About Spiral Plants"
	VIEW_RAYTRACED_RENDER    ViewType = "Raytraced Render"
	VIEW_MUSIC_SCORE         ViewType = "Music Score"
)

type PlantType string

const (
	Plant           PlantType = "Plant"
	Suspension      PlantType = "Suspension"
	TelescopicStool PlantType = "Telescopic stool"
	VaseTrapeze     PlantType = "Vase Trapeze"
	Stool           PlantType = "Stool"
	ClockLegacy     PlantType = "Clock Legacy"
	Clock           PlantType = "Clock"
	Mirror          PlantType = "Mirror"
	Table           PlantType = "Table"
	Sofa            PlantType = "Sofa"
	Music           PlantType = "Music"
)

const TrapezeVase = VaseTrapeze

// UsesTubeVaseAbstract reports whether this plant type uses TubeVaseAbstract,
// Vase2DDiagram, and TubeVase3DDiagram (Suspension, TelescopicStool, VaseTrapeze).
func (pt PlantType) UsesTubeVaseAbstract() bool {
	return pt == Suspension || pt == TelescopicStool || pt == VaseTrapeze
}

// IsCylindricalRingStack reports whether this plant type uses the cylindrical
// wave-ring stack architecture (Suspension or TelescopicStool).
func (pt PlantType) IsCylindricalRingStack() bool {
	return pt == Suspension || pt == TelescopicStool
}

// Depending on the specific chirality (handedness) of the plant specimen, N may
// represent the number of clockwise spirals while M represents the counter-clockwise
// spirals, or vice versa.
type PlantAbstract struct {
	//gong:text
	Name string

	N int
	M int

	StackHeight int // height of growth curve stack

	// RhombusInsideAngle is set by the user. It represents the inside angle (in degrees) of the
	// fundamental diamond (rhombus) shape that makes up the grid of leaves on the plant's surface.
	// This angle determines the geometric direction of the two main lattice paths (up-right and up-left).
	RhombusInsideAngle float64

	// RhombusSideLength is set by the user. It represents the physical length of the side of the
	// fundamental diamond (rhombus) shape. It acts as the scale or distance for each step
	// taken along the lattice paths.
	RhombusSideLength float64

	PlantType PlantType

	TubeVaseAbstract    *TubeVaseAbstract
	StoolAbstract       *stool.StoolAbstract
	ClockLegacyAbstract *clocklegacy.ClockLegacyAbstract
	ClockAbstract       *clock.ClockAbstract
	MirrorAbstract      *mirror.MirrorAbstract
	TableAbstract       *lowtable.TableAbstract
	SofaAbstract        *sofa.SofaAbstract
	MusicAbstract       *music.MusicAbstract

	CurrentView ViewType

	LibraryAbstractFields
	AbstractTypeFields

	IsSelected bool

	IsPlant2DDiagramsNodeExpanded bool
	Plant2DDiagrams               []*Plant2DDiagram

	IsPlant3DDiagramsNodeExpanded bool
	Plant3DDiagrams               []*Plant3DDiagram

	IsVase2DDiagramsNodeExpanded bool
	Vase2DDiagrams               []*Vase2DDiagram

	IsTubeVase3DDiagramsNodeExpanded bool
	TubeVase3DDiagrams               []*TubeVase3DDiagram

	IsStool2DDiagramsNodeExpanded bool
	Stool2DDiagrams               []*Stool2DDiagram

	IsStool3DDiagramsNodeExpanded bool
	Stool3DDiagrams               []*Stool3DDiagram

	IsClockLegacy3DDiagramsNodeExpanded bool
	ClockLegacy3DDiagrams               []*ClockLegacy3DDiagram

	IsClock2DDiagramsNodeExpanded bool
	Clock2DDiagrams               []*Clock2DDiagram

	IsClock3DDiagramsNodeExpanded bool
	Clock3DDiagrams               []*Clock3DDiagram

	IsMirror3DDiagramsNodeExpanded bool
	Mirror3DDiagrams               []*Mirror3DDiagram

	IsTable3DDiagramsNodeExpanded bool
	Table3DDiagrams               []*Table3DDiagram

	IsSofa3DDiagramsNodeExpanded bool
	Sofa3DDiagrams               []*Sofa3DDiagram

	AxesShape *AxesShape

	RhombusStuff *RhombusStuff

	GrowthVectorShape *GrowthVectorShape

	PerpendicularVectorGrid  *PerpendicularVectorGrid
	BaseVectorShapeGrid      *BaseVectorShapeGrid
	ArcNormalVectorShapeGrid *ArcNormalVectorShapeGrid

	StartArcShapeGrid     *StartArcShapeGrid
	MidArcVectorShapeGrid *MidArcVectorShapeGrid
	EndArcShapeGrid       *EndArcShapeGrid

	GrowthCurve2D *GrowthCurve2D

	// StackOfGrowthCurve2DByGrowthVector draws StackHeight copies of GrowthCurve2D,
	// each translated by the growth vector (k * GrowthVectorShape).
	StackOfGrowthCurve2DByGrowthVector *StackOfGrowthCurve2DByGrowthVector
}
