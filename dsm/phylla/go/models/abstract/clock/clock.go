package clock

type ClockAbstract struct {
	Name string

	RadialRepetitions  int
	IsReverseChirality bool
	Transparency       float64

	// Time & alignment (from expo.ghx #55 clock)
	Hour          float64
	Minute        float64
	ZeroHourAngle float64

	// Scale, minute handle plate scale (1.0..1.4) & outer back-plate extra space
	Scale            float64
	MinutePlateScale float64
	ExtentExtraSpace float64

	// Circular indicator holes & center shaft hole
	HourHoleRadialPos   float64
	HourHoleRadius      float64
	MinuteHoleRadialPos float64
	MinuteHoleRadius    float64
	ShaftRadius         float64

	// 3D extrusion thickness and inter-layer spacing (in mm)
	PlateThickness float64
	LayerSpacing   float64

	// Optional hanging keyhole on back outer disc
	HasHangingKeyhole bool
	HangingBumpTipY   float64
	HangingBumpDiamMM float64

	// Optional slight convex curved V handle cutouts (top of V on plate border, vertex at center)
	HasCurvedVCutout    bool
	VCutoutHalfAngleDeg float64
	VCutoutConvexity    float64
}
