// generated code - do not edit
package mirror

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type MirrorAbstract_WOP struct {
	// insertion point

	Name string

	RadialRepetitions int

	IsReverseChirality bool

	Transparency float64

	PetalCount int

	LogScaleA float64

	LogScaleB float64

	FirstCurveScale float64

	TipFilletRadius float64

	GapOffset float64

	Thickness float64

	Scale float64

	UseDistinctPetalColor bool

	SupportAltitude float64

	SupportBorderWidth float64

	SupportBackThickness float64
}

func (from *MirrorAbstract) GongCopyBasicFields(to *MirrorAbstract) {
	// insertion point
	*to = *from
}

// end of insertion point
