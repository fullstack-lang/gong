package sofa

type SofaAbstract struct {
	Name string

	Transparency float64

	// Base 2-seater sofa geometry in meters (armrests flush with the front face)
	Width             float64
	Depth             float64
	SeatHeight        float64
	ArmrestHeight     float64
	BackrestHeight    float64
	ArmrestWidth      float64
	BackrestThickness float64

	// Spectator standing in front of the sofa (default: 3.0 m in front, 1.72 m tall)
	SpectatorDistance float64
	SpectatorHeight   float64

	// Anamorphic deformation parameter along right-eye corner sightlines (default: 0.0)
	Deformation       float64
	RandomSeed        int
	IsViewFromRightEye bool
}
