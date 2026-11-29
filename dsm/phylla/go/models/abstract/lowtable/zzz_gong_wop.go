// generated code - do not edit
package lowtable

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type TableAbstract_WOP struct {
	// insertion point

	Name string

	RadialRepetitions int

	IsReverseChirality bool

	Transparency float64

	ExtensionCount int

	IsStackedMode bool

	ExplosionOffset float64

	FirstCurveScale float64

	TipFilletRadius float64

	GapOffset float64

	TableThickness float64

	LegsHeight float64

	LegRadius float64

	InnerLegInset float64

	ExtLegInset float64

	Scale float64
}

func (from *TableAbstract) GongCopyBasicFields(to *TableAbstract) {
	// insertion point
	*to = *from
}

// end of insertion point
