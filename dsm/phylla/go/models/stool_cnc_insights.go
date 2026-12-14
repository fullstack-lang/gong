package models

// StoolCNCInsights holds the exact geometric, wood-utilization, trunk-sizing,
// and sacrificial-téton solidarity metrics for carving a stack of rotated stools
// out of one single wooden trunk via multi-axis CNC milling.
type StoolCNCInsights struct {
	PlantName     string
	StoolCount    int
	RadialReps    int
	IsGrasshopper bool

	// Single stool & carving pitch geometry (mm & degrees)
	SingleStoolHeightMM      float64
	SeatHeightMM             float64
	CarvingSeparationRatio   float64
	CarvingSeparationMM      float64
	DryStackPitchMM          float64
	CarvingPitchMM           float64
	StackTwistDeg            float64
	RadialConicalClearanceMM float64
	NormalConicalClearanceMM float64

	// Sacrificial solidarity tétons (vertical seat-to-seat bridges near each leg root)
	HasCarvingTetons   bool
	TetonPerLevelCount int
	TotalTetonCount    int
	TetonDiameterMM    float64
	TetonHeightMM      float64
	TetonRadialPosMM   float64

	// Raw wooden trunk blank sizing (+6 mm radial & axial machining/truing allowance)
	MaxFinishedRadiusMM float64
	MaxFinishedDiamMM   float64
	TotalCarvedHeightMM float64
	RawTrunkDiamMM      float64
	RawTrunkLengthMM    float64
	RawTrunkVolumeDM3   float64

	// Wood utilization & ecological/economic insights
	SingleStoolNetVolCM3        float64
	AllStoolsNetVolDM3          float64
	AllTetonsVolCM3             float64
	TotalCarvedSolidVolDM3      float64
	AxialSeatUtilizationPct     float64 // SeatHeight / (SeatHeight + Separation) -> 83.3% at 20% separation (~80%)
	TrunkVolumetricYieldPct     float64 // 100 * AllStoolsNetVol / RawTrunkVolume
	SingleTrunkYieldPct         float64 // 100 * SingleStoolNetVol / SingleTrunkSliceVolume (1 stool alone)
	TrunkLengthSavedVsSinglePct float64 // % trunk length saved vs carving StoolCount separate trunk blocks
	SingleStoolOakMassKg        float64
	RawTrunkOakMassKg           float64
}
