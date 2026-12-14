package stool

const (
	DefaultCarvingSeparationRatio = 0.20
	DefaultTetonDiameterRatio     = 0.25
)

type StoolAbstract struct {
	Name string

	// RadialRepetitions impacts the conversion from 2D ribbons to 3D torus.
	// The 3D torus  is construed by 2Pi/RadialRepetitions each time it ranges over the  GrowthCurve2DRibbon
	// If ThreeDModule is 1, the 3D torus wraps 360 degrees while ranging over the GrowthCurve2DRibbon
	RadialRepetitions int

	// Transparency of the stool (between 0.0 for opaque and 1.0 for transparent)
	Transparency float64

	// RelativeTubeDiameter of the 3D tube (default is 0.01)
	RelativeTubeDiameter float64

	RelativeHeight3DTorus float64

	// scale applied to 3D Torus sample points
	StoolTorusVerticalScale float64

	// height to the top of the seat (standard is 45 cm)
	RelativeHeight        float64
	RelativeSeatThickness float64 // 5 cm ?

	// angle use to go from the 3D curve on the cylinder to the 2D curves for the seat top, seat bottom and feet bottom
	ProjectionAngle float64

	// Defines what are the points for the eye and those that are not
	RelativeEyeSeparationCriteria float64

	// Strength of the control vector at the eye corner connecting points (default 0.55)
	RelativeEyeCornerControlVectorStrength float64

	// IsGrasshopperMode enables the Rhino/Grasshopper (stool_vt) thin-shell crescent leg
	// and filleted seat generation instead of the legacy eye-threshold mode.
	IsGrasshopperMode bool

	// InnerLegOffset offsets the interior curve of each foot outward (in Grasshopper cm units,
	// scaled to 45 cm reference stool height) to create stacking clearance and trim sharp cusps (default 0.1).
	InnerLegOffset float64

	// LegFilletRadius fillets the two vertical side tips of each crescent leg (in Grasshopper cm units,
	// matching 'rayon du chanfrein du pied' = 0.2).
	LegFilletRadius float64

	// SeatTopFilletRadius fillets the top perimeter edge of the seat (in Grasshopper cm units, default 0.5).
	SeatTopFilletRadius float64

	// IsLegsReachTop lets the legs extend up to the seat top plane instead of stopping at the seat bottom plane.
	IsLegsReachTop bool

	// CarvingSeparationRatio defines the vertical separation between consecutive carved stools
	// in a single wooden trunk during CNC milling, expressed as a ratio of the seat height/thickness
	// (default 0.20 = 20% of seat height, yielding ~80%+ axial wood utilization).
	CarvingSeparationRatio float64

	// HasCarvingTetons enables one sacrificial vertical solidarity téton (holding bridge) near each leg
	// connecting consecutive stools across the carving separation gap during CNC milling.
	HasCarvingTetons bool

	// TetonDiameterRatio defines the cylindrical diameter of each sacrificial téton as a ratio
	// of the seat height/thickness (default 0.25).
	TetonDiameterRatio float64
}
