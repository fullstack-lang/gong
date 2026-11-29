package lowtable

type TableAbstract struct {
	Name string

	RadialRepetitions  int
	IsReverseChirality bool
	Transparency       float64

	// Modular crescent table extensions (default 4, matching expo.ghx #379 Low Table 2)
	ExtensionCount  int
	IsStackedMode   bool
	ExplosionOffset float64

	// Tabletop & leg geometry (normalized units scaled by Scale)
	FirstCurveScale float64
	TipFilletRadius float64
	GapOffset       float64
	TableThickness  float64
	LegsHeight      float64
	LegRadius       float64
	InnerLegInset   float64
	ExtLegInset     float64
	Scale           float64
}
