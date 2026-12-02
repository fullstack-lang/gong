// generated code - do not edit
package sofa

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type SofaAbstract_WOP struct {
	// insertion point

	Name string

	Transparency float64

	Width float64

	Depth float64

	SeatHeight float64

	ArmrestHeight float64

	BackrestHeight float64

	ArmrestWidth float64

	BackrestThickness float64

	SpectatorDistance float64

	SpectatorHeight float64

	Deformation float64

	RandomSeed int

	IsViewFromRightEye bool
}

func (from *SofaAbstract) GongCopyBasicFields(to *SofaAbstract) {
	// insertion point
	*to = *from
}

// end of insertion point
