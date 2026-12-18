package mirror

type MirrorAbstract struct {
	Name string

	RadialRepetitions  int
	IsReverseChirality bool
	Transparency       float64

	// Number of surrounding crescent petals (default 9, matching Series Count=10 in expo.ghx #425 Miror)
	PetalCount int

	// Logarithmic radial mapping r = LogScaleA * ln(LogScaleB * y_norm + 1)
	LogScaleA float64
	LogScaleB float64

	// Crescent intersection, tip fillet, gap offset, extrusion, and scale
	FirstCurveScale       float64
	TipFilletRadius       float64
	GapOffset             float64
	Thickness             float64
	Scale                 float64
	UseDistinctPetalColor bool

	// Sculpted support onto which all mirror pieces are glued (z = 0),
	// rising smoothly between the mirror pieces and along the outer bezel to SupportAltitude * Scale.
	SupportAltitude      float64
	SupportBorderWidth   float64
	SupportBackThickness float64
}
