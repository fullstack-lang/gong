package models

const (
	DefaultTubeVaseVoidLampIntensity               = 1.0
	DefaultTubeVaseVoidLampDiameter                = 1.22
	DefaultTubeVaseVerticalThicknessVariation      = 0.50
	DefaultTubeVaseVerticalThicknessRandomSeed     = 42
	DefaultTelescopicStoolLinkCrossSectionDiameter = 3.5  // mm
	DefaultTelescopicStoolLinkHoleClearance        = 0.8  // mm
	DefaultTelescopicStoolLinkSnapTolerance        = 0.25 // mm
	DefaultTelescopicStoolLinkHoleChamfer          = 0.6  // mm

	DefaultTelescopicStoolCordDiameter        = 2.0 // mm (Ø 2 mm braided Dyneema / UHMWPE cord)
	DefaultTelescopicStoolCordHoleClearance   = 1.2 // mm (holeDiameter = 2.0 + 1.2 = 3.2 mm)
	DefaultTelescopicStoolCordHoleChamfer     = 1.0 // mm (generous fillet/chamfer to prevent fiber snagging)
	DefaultTelescopicStoolCordPeakDimpleDepth = 0.0 // mm (0 = seamless flush ring contact matching 2D; > 0 carves an optional top-rim pocket)
)

type TubeVaseAbstract struct {
	Name string

	// Z_Ribbon x RhombusSideLength is the Z coordinate for the start of the 3D Ribbon (for Vase Trapeze).
	// The tiled floor will be on Z=0.
	Z_Ribbon float64

	// RibbonVerticalScale is the vertical scale applied to the 3D ribbon with origin at Z_Ribbon (for Vase Trapeze).
	RibbonVerticalScale float64

	// TopPlaneHeight x RhombusSideLength is the height of the first projection plane relative to Z_Ribbon (for Vase Trapeze).
	TopPlaneHeight float64

	// BottomPlaneHeight x RhombusSideLength is the height of the second projection plane relative to Z_Ribbon (for Vase Trapeze).
	BottomPlaneHeight float64

	// BaseRingBottomPlaneHeight x RhombusSideLength is the height of the bottom projection plane for the base ring (h == 0) relative to Z_Ribbon (for Vase Trapeze).
	BaseRingBottomPlaneHeight float64

	// ProjectionAngle is the constant projection angle in degrees (for Vase Trapeze).
	ProjectionAngle float64

	// BasePlateHeight x RhombusSideLength is the height of the plancher (base plate) for the vase wall (for Vase Trapeze).
	BasePlateHeight float64

	// CarvedOutTopRingsParameter is the depth ratio [0.0, 1.0] for the carved out top curves (for Vase Trapeze).
	// If 0.0, the carved out top curve is the same as the original top curve.
	// If 1.0, the carved out top curve reaches the bottom curve at the minimum radius.
	CarvedOutTopRingsParameter float64

	// BulbousStartTangentMagnitude x RhombusSideLength is the magnitude of the tangent vector to the bulbous base curve at the start (extending from the ring).
	BulbousStartTangentMagnitude float64

	// BulbousEndAngle is the angle in degrees relative to the vertical of the tangent vector at the bottom of the bulbous base curve.
	// Default value: 30 degrees.
	BulbousEndAngle float64

	// BulbousEndTangentMagnitude x RhombusSideLength is the magnitude of the tangent vector to the bulbous base curve at the end (at the floor).
	BulbousEndTangentMagnitude float64

	// HasConstantThickness when true adjusts the 3D ribbon curves (for Vase Trapeze) so that
	// the projected 3D rings have constant 3D wall thickness and surface-to-surface rotated contact.
	// When false, the original variable thickness from the 2D growth curves is used.
	HasConstantThickness bool

	// HasRingBottom when true adds a closed bottom (plancher) to Vase Trapeze rings,
	// with the same thickness as the bottom of the vase (BasePlateHeight).
	HasRingBottom bool

	// HasCurvedWall when true generates curved walls for Vase Trapeze rings instead of straight walls.
	HasCurvedWall bool

	// WallCurvature controls the curvature of Vase Trapeze ring walls when HasCurvedWall is true (<= 0.0).
	// If 0.0, no curvature (straight walls); if < 0.0, convex walls. Curvature cannot be above 0.0.
	WallCurvature float64

	// HasLip when true adds a load-bearing outer stacking lip around Vase Trapeze pots starting
	// at the top rim and extending down to the contact line with the lower pot,
	// keeping stacked pots balanced and horizontal without putting wedging stress on the lower pot.
	HasLip bool

	// IsSteppedLip when true (with HasLip true) replaces the thickened clay lip collar
	// with a uniform-thickness outward Z-step at the horizontal stacking contact line
	// for moulded plastic fabrication (both outer and inner walls step outward by LipWidth,
	// preserving constant wall thickness across the entire pot).
	IsSteppedLip bool

	// LipHeight x RhombusSideLength controls the anti-wedging clearance margin at the
	// lower-pot contact edge when HasLip is true (default 0.042, ~5mm at SideLength=120mm).
	LipHeight float64

	// LipWidth x RhombusSideLength is the outward horizontal width of the outer lip when HasLip is true.
	LipWidth float64

	// HasFillLevelLine when true carves a subtle recessed V-groove along the interior wall of closed-bottom
	// Vase Trapeze rings marking the maximum soil fill level that preserves rotated stacking clearance.
	HasFillLevelLine bool

	// HasDrainageHole when true punches a central vertical drainage hole (with a gentle 2° interior funnel
	// slope and 45° countersink chamfer) through the bottom slab of closed-bottom Vase Trapeze rings.
	HasDrainageHole bool

	// DrainageHoleRadius x RhombusSideLength is the radius of the central drainage hole when HasDrainageHole is true.
	DrainageHoleRadius float64

	// HasFootRim when true recesses the exterior underside of closed-bottom Vase Trapeze rings to leave
	// a thin ceramic-cup-style raised foot rim with 3 subtle drainage breather notches.
	HasFootRim bool

	// FootRimHeight x RhombusSideLength is the upward underside recess / foot rim height when HasFootRim is true.
	FootRimHeight float64

	// FootRimWidth x RhombusSideLength is the horizontal perpendicular width of the standing foot rim when HasFootRim is true.
	FootRimWidth float64

	// RelativeVerticalThickness of the growth curve. when growth curve are stacked, each is separate from the next
	// the vertical thickness is RelativeVerticalThickness x RhombusSideLength
	RelativeVerticalThickness float64

	// HasVariableVerticalThickness when true assigns each stacked ring h its own
	// deterministic pseudo-random vertical thickness around RelativeVerticalThickness
	// (used for Suspension luminaires to break visual regularity).
	HasVariableVerticalThickness bool

	// VerticalThicknessVariation in [0.0, 1.0] is the relative variation amplitude around
	// RelativeVerticalThickness when HasVariableVerticalThickness is true.
	VerticalThicknessVariation float64

	// VerticalThicknessRandomSeed (1..100, default 42) is the deterministic seed for
	// per-ring vertical thickness generation when HasVariableVerticalThickness is true.
	VerticalThicknessRandomSeed int

	// thickness allong the radius
	// radial with of the solid torus is RelativeRadialThickness x RhombusSideLength
	RelativeRadialThickness float64

	// For laser cutting the torus forms, they will be stack on top of another, without the rotation
	// RelativeCuttedStackFloorHeight x RhombusSideLength is the distance between each ribbon
	RelativeCuttedStackFloorHeight float64

	// 3D rotated torus stack on top of another, with 	 rotation
	// RelativeRotatedTorusSeparation x RhombusSideLength is an additionnal distance between each ribbon
	RelativeRotatedTorusSeparation float64

	// RotationRatio is the ratio of rotation between 0.0 and 1.0.
	// 0.0 means no rotation
	// 1.0 means the rotation of 2xPi x (GrowthVectorShape.X /  PlantCircumferenceShape.Length)
	RotationRatio float64

	heightAtRotRatio0 float64
	heightAtRotRatio1 float64

	// RadialRepetitions impacts the conversion from 2D ribbons to 3D torus.
	// The 3D torus  is construed by 2Pi/RadialRepetitions each time it ranges over the  GrowthCurve2DRibbon
	// If ThreeDModule is 1, the 3D torus wraps 360 degrees while ranging over the GrowthCurve2DRibbon
	RadialRepetitions int

	// Transparency of the 3D torus material (between 0.0 for opaque and 1.0 for transparent)
	Transparency float64

	// ColorCombination selects one of 10 designer color combinations (from 1 to 10) for the rings in the stack
	ColorCombination int

	// VoidLampIntensity controls the luminous intensity of the spherical white lamps
	// placed inside the suspension at each phyllotactic void of the TubeVase (default 1.0).
	VoidLampIntensity float64

	// VoidLampDiameter controls the diameter of each spherical white void lamp relative to the
	// void opening diameter (> 1.0 makes the sphere slightly larger than the void so it sits
	// inside the suspension resting against the rings; default 1.22).
	VoidLampDiameter float64

	// RelativeTrajectoryOffsetX x PlantCircumferenceShape.Length
	// RelativeTrajectoryOffsetY x PlantCircumferenceShape.Length
	// is taken into account for drawing the PartiallyGrowthCurve2DTrajectory
	RelativeTrajectoryOffsetX, RelativeTrajectoryOffsetY float64

	// NbStepP1P2 is the number of interpolation points for P1, P2 pairs
	NbStepP1P2 int

	// ChosenStep is
	ChosenStep int

	// RelativeHorizontalRingsHeight x RhombusSideLength is the manual height of the bottom/top horizontal rings.
	// If 0.0, the height automatically matches the wave amplitude of the bottom/top ring.
	RelativeHorizontalRingsHeight float64

	// IsTopBottomRingsVoidFilled when true (default) fills the void between the wavy ring band
	// and the flat horizontal floor/seat plane on the bottom and top rings.
	IsTopBottomRingsVoidFilled bool

	OffsetKeyX float64
	OffsetKeyY float64
	HeightKey  float64
	WidthKey   float64

	// 1.0 is full hey hole occupency
	RelativeKeySize float64

	// MovieNbFrames is the number of frames for movie recording.
	// The rotation increment per frame is 1.0 / MovieNbFrames.
	MovieNbFrames int

	// IsAutomaticStruts when true automatically computes optimal StrutBottomJointPos and StrutTopJointPos
	// for TelescopicStool so rings rest flush at both rotation 0 and rotation 1 with minimal lift.
	IsAutomaticStruts bool

	// StrutBottomJointPos in [0.0, 1.0] is the normalized circumferential position of the lower strut joint
	// along one radial repetition of the lower ring (on the ring centerline).
	StrutBottomJointPos float64

	// StrutTopJointPos in [0.0, 1.0] is the normalized circumferential position of the upper strut joint
	// along one radial repetition of the upper ring (on the ring centerline, in local unrotated coordinates).
	StrutTopJointPos float64

	// LinkCrossSectionDiameter is the diameter (mm) of the circular cross-section of the
	// snap-fit split links connecting consecutive rings of a TelescopicStool.
	LinkCrossSectionDiameter float64

	// LinkHoleClearance (mm) is added to LinkCrossSectionDiameter to get the diameter of the
	// radial through-holes cut in the ring walls (throat of the hole).
	LinkHoleClearance float64

	// LinkSnapTolerance (mm) is the FDM clearance between the male barb and the female recess
	// of the snap-fit latch across the split of each link.
	LinkSnapTolerance float64

	// LinkHoleChamfer (mm) is the 45° edge relief on the inner and outer openings of each ring hole.
	LinkHoleChamfer float64

	// IsLinkExportLaidFlat when true exports the split link STL laid flat on the XY print bed.
	IsLinkExportLaidFlat bool

	// IsDyneemaCord when true replaces rigid split links with smooth radial through-holes sized
	// for braided Dyneema (UHMWPE) cord loops (default Ø 2 mm) plus compressive wave-peak
	// indexing dimples for gravity self-locking when deployed.
	IsDyneemaCord bool

	// CordDiameter is the braided Dyneema cord diameter in mm (default 2.0 mm).
	CordDiameter float64

	// CordHoleClearance (mm) is added to CordDiameter to get the radial through-hole diameter
	// in Dyneema mode (default 1.2 mm -> 3.2 mm hole diameter).
	CordHoleClearance float64

	// CordHoleChamfer (mm) is the generous inner/outer edge fillet radius in Dyneema mode
	// (default 1.0 mm, recommended 1.0-1.5 mm) to prevent 3D-printed layer lines from fraying cord fibers.
	CordHoleChamfer float64

	// CordPeakDimpleDepth (mm) is the depth of the shallow indexing dimple carved at the deployed
	// top contact peaks of the wavy rings in Dyneema mode (default 1.2 mm, recommended 1.0-1.5 mm)
	// so stacked rings self-lock under compressive load.
	CordPeakDimpleDepth float64

	PerpendicularVectorGridHalfway *PerpendicularVectorGridHalfway

	// used to construe the xxxHalfwayArcShapeGrid (x)
	TopStartArcShapeGrid *TopStartArcShapeGrid
	TopEndArcShapeGrid   *TopEndArcShapeGrid

	ShiftedBottomTopStartArcShapeGrid *ShiftedBottomTopStartArcShapeGrid
	TopMidArcVectorShapeGrid          *TopMidArcVectorShapeGrid

	StartHalfwayArcShapeGrid    *StartHalfwayArcShapeGrid
	TopStartHalfwayArcShapeGrid *TopStartHalfwayArcShapeGrid
	EndHalfwayArcShapeGrid      *EndHalfwayArcShapeGrid
	TopEndHalfwayArcShapeGrid   *TopEndHalfwayArcShapeGrid

	StackOfRotatedGrowthCurve2D    *StackOfRotatedGrowthCurve2D
	TopStackOfRotatedGrowthCurve2D *TopStackOfRotatedGrowthCurve2D

	TopGrowthCurve2D *TopGrowthCurve2D

	StackOfGrowthCurve2D    *StackOfGrowthCurve2D
	TopStackOfGrowthCurve2D *TopStackOfGrowthCurve2D

	StackOfGrowthCurve2DRibbon        *StackOfGrowthCurve2DRibbon
	StackOfRotatedGrowthCurve2DRibbon *StackOfRotatedGrowthCurve2DRibbon
	GrowthCurve2DRibbon               *GrowthCurve2DRibbon
	ShiftedRightGrowthCurve2DRibbon   *ShiftedRightGrowthCurve2DRibbon
	ShiftedLeftGrowthCurve2DRibbon    *ShiftedLeftGrowthCurve2DRibbon

	PartiallyGrowthCurve2DRibbon            *PartiallyGrowthCurve2DRibbon
	ShiftedLeftPartiallyGrowthCurve2DRibbon *ShiftedLeftPartiallyGrowthCurve2DRibbon
	PartiallyGrowthCurve2DTrajectory        *PartiallyGrowthCurve2DTrajectory
	PartiallyGrowthCurve2DTrajectoryP1P2    *PartiallyGrowthCurve2DTrajectoryP1P2
	PxShape                                 *PxShape
	ChosenP1P2PairShape                     *ChosenP1P2PairShape
	KeyHoleShape                            *KeyHoleShape
	StrutShape                              *StrutShape
}

// VaseColorPalettes defines 10 designer color combinations (1-indexed: 1 to 10),
// mixing homogeneous palettes (white, black, Hella Jongerius tones) and
// heterogeneous palettes (Hella Jongerius multi-tone and bright crystal/glass colors).
var VaseColorPalettes = [10][]string{
	// 1. Porcelain White (Homogeneous) — warm gallery bisque porcelain
	{"#f4f1ea"},
	// 2. Anthracite Black (Homogeneous) — satin architectural charcoal/black
	{"#4a4e54"},
	// 3. Jongerius Celadon (Homogeneous) — Hella Jongerius mineral celadon green
	{"#9caf9e"},
	// 4. Jongerius Terracotta (Homogeneous) — Hella Jongerius warm oxblood/terracotta red
	{"#b84a39"},
	// 5. Jongerius Red & White Vase (Heterogeneous 2-tone) — porcelain white & vermilion terracotta
	{"#f8f6f0", "#c83e2b"},
	// 6. Jongerius Coloured Vases (Heterogeneous 4-tone) — chalk white, ochre amber, cobalt blue, celadon sage
	{"#f4efe6", "#d48c46", "#3b5978", "#8a9a86"},
	// 7. Jongerius Breathing Colour (Heterogeneous 4-tone) — petrol blue, dusty coral rose, mustard ochre, oxide green
	{"#2b3a4a", "#e07a5f", "#e9c46a", "#457b63"},
	// 8. Murano Crystal Jewel Glass (Heterogeneous 5-tone) — bright lagoon cyan, rubino fuchsia, amber citrine, amethyst, emerald aqua
	{"#00b4d8", "#ff007f", "#ffbe0b", "#7209b7", "#06d6a0"},
	// 9. Nordic Bright Art Glass (Heterogeneous 4-tone) — cobalt crystal blue, mandarin orange, cranberry rose, chartreuse green
	{"#0077b6", "#fb5607", "#ff006e", "#8ac926"},
	// 10. Bauhaus / Primary Pop Crystal (Heterogeneous 4-tone) — primary red, ultramarine blue, cadmium yellow, porcelain white
	{"#e63946", "#1d3557", "#ffb703", "#f8f6f0"},
}

// GetVaseRingColor returns the hex color for a given 1-based colorCombination (1..10) and ring index h.
func GetVaseRingColor(colorCombination int, ringIndex int) string {
	idx := colorCombination - 1
	if idx < 0 || idx >= len(VaseColorPalettes) {
		idx = 0
	}
	palette := VaseColorPalettes[idx]
	if ringIndex < 0 {
		ringIndex = 0
	}
	return palette[ringIndex%len(palette)]
}
