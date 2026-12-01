// generated code - do not edit
package clock

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type ClockAbstract_WOP struct {
	// insertion point

	Name string

	RadialRepetitions int

	IsReverseChirality bool

	Transparency float64

	Hour float64

	Minute float64

	ZeroHourAngle float64

	Scale float64

	MinutePlateScale float64

	ExtentExtraSpace float64

	HourHoleRadialPos float64

	HourHoleRadius float64

	MinuteHoleRadialPos float64

	MinuteHoleRadius float64

	ShaftRadius float64

	PlateThickness float64

	LayerSpacing float64

	HasHangingKeyhole bool

	HangingBumpTipY float64

	HangingBumpDiamMM float64

	HasCurvedVCutout bool

	VCutoutHalfAngleDeg float64

	VCutoutConvexity float64
}

func (from *ClockAbstract) GongCopyBasicFields(to *ClockAbstract) {
	// insertion point
	*to = *from
}

// end of insertion point
