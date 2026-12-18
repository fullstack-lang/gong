// generated code - do not edit
package models

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type Angle0Shape_WOP struct {
	// insertion point

	Name string
}

func (from *Angle0Shape) GongCopyBasicFields(to *Angle0Shape) {
	// insertion point
	*to = *from
}

type ArcNormalVectorShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64
}

func (from *ArcNormalVectorShape) GongCopyBasicFields(to *ArcNormalVectorShape) {
	// insertion point
	*to = *from
}

type ArcNormalVectorShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *ArcNormalVectorShapeGrid) GongCopyBasicFields(to *ArcNormalVectorShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type AxesShape_WOP struct {
	// insertion point

	Name string

	LengthX float64

	LengthY float64

	IsWithHiddenHandle bool
}

func (from *AxesShape) GongCopyBasicFields(to *AxesShape) {
	// insertion point
	*to = *from
}

type BaseVectorShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64
}

func (from *BaseVectorShape) GongCopyBasicFields(to *BaseVectorShape) {
	// insertion point
	*to = *from
}

type BaseVectorShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *BaseVectorShapeGrid) GongCopyBasicFields(to *BaseVectorShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type BottomCurvePlane1Shape_WOP struct {
	// insertion point

	Name string
}

func (from *BottomCurvePlane1Shape) GongCopyBasicFields(to *BottomCurvePlane1Shape) {
	// insertion point
	*to = *from
}

type BottomCurvePlane2Shape_WOP struct {
	// insertion point

	Name string
}

func (from *BottomCurvePlane2Shape) GongCopyBasicFields(to *BottomCurvePlane2Shape) {
	// insertion point
	*to = *from
}

type CarvedOutBottomCurvePlane1Shape_WOP struct {
	// insertion point

	Name string
}

func (from *CarvedOutBottomCurvePlane1Shape) GongCopyBasicFields(to *CarvedOutBottomCurvePlane1Shape) {
	// insertion point
	*to = *from
}

type CarvedOutTopCurvePlane1Shape_WOP struct {
	// insertion point

	Name string
}

func (from *CarvedOutTopCurvePlane1Shape) GongCopyBasicFields(to *CarvedOutTopCurvePlane1Shape) {
	// insertion point
	*to = *from
}

type CarvedOutVaseTrapezeRingShape_WOP struct {
	// insertion point

	Name string
}

func (from *CarvedOutVaseTrapezeRingShape) GongCopyBasicFields(to *CarvedOutVaseTrapezeRingShape) {
	// insertion point
	*to = *from
}

type CarvingTetons3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *CarvingTetons3DShape) GongCopyBasicFields(to *CarvingTetons3DShape) {
	// insertion point
	*to = *from
}

type CarvingTrunk3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *CarvingTrunk3DShape) GongCopyBasicFields(to *CarvingTrunk3DShape) {
	// insertion point
	*to = *from
}

type ChosenP1P2PairShape_WOP struct {
	// insertion point

	Name string

	P1X float64

	P1Y float64

	P2X float64

	P2Y float64

	PxX float64

	PxY float64

	DistanceP1Px float64

	DistanceP2Px float64

	DistanceSum float64
}

func (from *ChosenP1P2PairShape) GongCopyBasicFields(to *ChosenP1P2PairShape) {
	// insertion point
	*to = *from
}

type CircleGridShape_WOP struct {
	// insertion point

	Name string
}

func (from *CircleGridShape) GongCopyBasicFields(to *CircleGridShape) {
	// insertion point
	*to = *from
}

type Circumference3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *Circumference3DShape) GongCopyBasicFields(to *Circumference3DShape) {
	// insertion point
	*to = *from
}

type Clock2DDiagram_WOP struct {
	// insertion point

	Name string

	Zoom float64

	IsHiddenAxesShape bool

	IsChecked bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *Clock2DDiagram) GongCopyBasicFields(to *Clock2DDiagram) {
	// insertion point
	*to = *from
}

type Clock3DDiagram_WOP struct {
	// insertion point

	Name string

	IsHiddenClockOuterDisc3DShape bool

	IsHiddenClockHoursDisc3DShape bool

	IsHiddenClockMinutesDisc3DShape bool

	IsHiddenTiledFloor3DShape bool

	IsChecked bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *Clock3DDiagram) GongCopyBasicFields(to *Clock3DDiagram) {
	// insertion point
	to.Name = from.Name
	to.IsHiddenClockOuterDisc3DShape = from.IsHiddenClockOuterDisc3DShape
	to.IsHiddenClockHoursDisc3DShape = from.IsHiddenClockHoursDisc3DShape
	to.IsHiddenClockMinutesDisc3DShape = from.IsHiddenClockMinutesDisc3DShape
	to.IsHiddenTiledFloor3DShape = from.IsHiddenTiledFloor3DShape
	to.IsChecked = from.IsChecked
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type ClockHoursDisc3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *ClockHoursDisc3DShape) GongCopyBasicFields(to *ClockHoursDisc3DShape) {
	// insertion point
	*to = *from
}

type ClockLegacy3DDiagram_WOP struct {
	// insertion point

	Name string

	IsHiddenClockTopCurveShape bool

	IsHiddenTorus3DShape bool

	IsHiddenSampledPoints3DShape bool

	IsHiddenTiledFloor3DShape bool

	IsChecked bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *ClockLegacy3DDiagram) GongCopyBasicFields(to *ClockLegacy3DDiagram) {
	// insertion point
	to.Name = from.Name
	to.IsHiddenClockTopCurveShape = from.IsHiddenClockTopCurveShape
	to.IsHiddenTorus3DShape = from.IsHiddenTorus3DShape
	to.IsHiddenSampledPoints3DShape = from.IsHiddenSampledPoints3DShape
	to.IsHiddenTiledFloor3DShape = from.IsHiddenTiledFloor3DShape
	to.IsChecked = from.IsChecked
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type ClockMinutesDisc3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *ClockMinutesDisc3DShape) GongCopyBasicFields(to *ClockMinutesDisc3DShape) {
	// insertion point
	*to = *from
}

type ClockOuterDisc3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *ClockOuterDisc3DShape) GongCopyBasicFields(to *ClockOuterDisc3DShape) {
	// insertion point
	*to = *from
}

type ClockTopCurveShape_WOP struct {
	// insertion point

	Name string
}

func (from *ClockTopCurveShape) GongCopyBasicFields(to *ClockTopCurveShape) {
	// insertion point
	*to = *from
}

type CutLine3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *CutLine3DShape) GongCopyBasicFields(to *CutLine3DShape) {
	// insertion point
	*to = *from
}

type EndArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool

	RadiusX float64

	RadiusY float64
}

func (from *EndArcShape) GongCopyBasicFields(to *EndArcShape) {
	// insertion point
	*to = *from
}

type EndArcShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *EndArcShapeGrid) GongCopyBasicFields(to *EndArcShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type EndHalfwayArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	RadiusX float64

	RadiusY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool
}

func (from *EndHalfwayArcShape) GongCopyBasicFields(to *EndHalfwayArcShape) {
	// insertion point
	*to = *from
}

type EndHalfwayArcShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *EndHalfwayArcShapeGrid) GongCopyBasicFields(to *EndHalfwayArcShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type ExplanationTextShape_WOP struct {
	// insertion point

	Name string
}

func (from *ExplanationTextShape) GongCopyBasicFields(to *ExplanationTextShape) {
	// insertion point
	*to = *from
}

type Eye3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *Eye3DShape) GongCopyBasicFields(to *Eye3DShape) {
	// insertion point
	*to = *from
}

type EyeCornersSampledPoints3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *EyeCornersSampledPoints3DShape) GongCopyBasicFields(to *EyeCornersSampledPoints3DShape) {
	// insertion point
	*to = *from
}

type EyeSampledPoints3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *EyeSampledPoints3DShape) GongCopyBasicFields(to *EyeSampledPoints3DShape) {
	// insertion point
	*to = *from
}

type EyeSeatBottomCurveShape_WOP struct {
	// insertion point

	Name string
}

func (from *EyeSeatBottomCurveShape) GongCopyBasicFields(to *EyeSeatBottomCurveShape) {
	// insertion point
	*to = *from
}

type EyeStoolBottomCurveShape_WOP struct {
	// insertion point

	Name string
}

func (from *EyeStoolBottomCurveShape) GongCopyBasicFields(to *EyeStoolBottomCurveShape) {
	// insertion point
	*to = *from
}

type EyeVolume3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *EyeVolume3DShape) GongCopyBasicFields(to *EyeVolume3DShape) {
	// insertion point
	*to = *from
}

type GridPathShape_WOP struct {
	// insertion point

	Name string
}

func (from *GridPathShape) GongCopyBasicFields(to *GridPathShape) {
	// insertion point
	*to = *from
}

type GrowthCurve2D_WOP struct {
	// insertion point

	Name string
}

func (from *GrowthCurve2D) GongCopyBasicFields(to *GrowthCurve2D) {
	// insertion point
	to.Name = from.Name
}

type GrowthCurve2DRibbon_WOP struct {
	// insertion point

	Name string
}

func (from *GrowthCurve2DRibbon) GongCopyBasicFields(to *GrowthCurve2DRibbon) {
	// insertion point
	to.Name = from.Name
}

type GrowthCurve2DRibbonEndShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *GrowthCurve2DRibbonEndShape) GongCopyBasicFields(to *GrowthCurve2DRibbonEndShape) {
	// insertion point
	*to = *from
}

type GrowthCurve2DRibbonStartShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *GrowthCurve2DRibbonStartShape) GongCopyBasicFields(to *GrowthCurve2DRibbonStartShape) {
	// insertion point
	*to = *from
}

type GrowthCurveRhombusGridShape_WOP struct {
	// insertion point

	Name string
}

func (from *GrowthCurveRhombusGridShape) GongCopyBasicFields(to *GrowthCurveRhombusGridShape) {
	// insertion point
	to.Name = from.Name
}

type GrowthCurveRhombusShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64
}

func (from *GrowthCurveRhombusShape) GongCopyBasicFields(to *GrowthCurveRhombusShape) {
	// insertion point
	*to = *from
}

type GrowthVectorShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64
}

func (from *GrowthVectorShape) GongCopyBasicFields(to *GrowthVectorShape) {
	// insertion point
	*to = *from
}

type InitialRhombusGridShape_WOP struct {
	// insertion point

	Name string
}

func (from *InitialRhombusGridShape) GongCopyBasicFields(to *InitialRhombusGridShape) {
	// insertion point
	to.Name = from.Name
}

type InitialRhombusShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64
}

func (from *InitialRhombusShape) GongCopyBasicFields(to *InitialRhombusShape) {
	// insertion point
	*to = *from
}

type Key3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *Key3DShape) GongCopyBasicFields(to *Key3DShape) {
	// insertion point
	*to = *from
}

type KeyHole3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *KeyHole3DShape) GongCopyBasicFields(to *KeyHole3DShape) {
	// insertion point
	*to = *from
}

type KeyHoleShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64

	Width float64

	Height float64
}

func (from *KeyHoleShape) GongCopyBasicFields(to *KeyHoleShape) {
	// insertion point
	*to = *from
}

type Leaves3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *Leaves3DShape) GongCopyBasicFields(to *Leaves3DShape) {
	// insertion point
	*to = *from
}

type Library_WOP struct {
	// insertion point

	Name string

	NbPixPerCharacter float64

	LogoSVGFile string

	RenderingPrecision RenderingPrecision

	ComputedPrefix string

	IsExpanded bool

	IsRootLibrary bool
}

func (from *Library) GongCopyBasicFields(to *Library) {
	// insertion point
	to.Name = from.Name
	to.NbPixPerCharacter = from.NbPixPerCharacter
	to.LogoSVGFile = from.LogoSVGFile
	to.RenderingPrecision = from.RenderingPrecision
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsRootLibrary = from.IsRootLibrary
}

type MidArcVectorShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64
}

func (from *MidArcVectorShape) GongCopyBasicFields(to *MidArcVectorShape) {
	// insertion point
	*to = *from
}

type MidArcVectorShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *MidArcVectorShapeGrid) GongCopyBasicFields(to *MidArcVectorShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type Mirror3DDiagram_WOP struct {
	// insertion point

	Name string

	IsHiddenMirrorCore3DShape bool

	IsHiddenMirrorPetals3DShape bool

	IsHiddenMirrorSupport3DShape bool

	IsHiddenTiledFloor3DShape bool

	IsChecked bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *Mirror3DDiagram) GongCopyBasicFields(to *Mirror3DDiagram) {
	// insertion point
	to.Name = from.Name
	to.IsHiddenMirrorCore3DShape = from.IsHiddenMirrorCore3DShape
	to.IsHiddenMirrorPetals3DShape = from.IsHiddenMirrorPetals3DShape
	to.IsHiddenMirrorSupport3DShape = from.IsHiddenMirrorSupport3DShape
	to.IsHiddenTiledFloor3DShape = from.IsHiddenTiledFloor3DShape
	to.IsChecked = from.IsChecked
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type MirrorCore3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *MirrorCore3DShape) GongCopyBasicFields(to *MirrorCore3DShape) {
	// insertion point
	*to = *from
}

type MirrorPetals3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *MirrorPetals3DShape) GongCopyBasicFields(to *MirrorPetals3DShape) {
	// insertion point
	*to = *from
}

type MirrorSupport3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *MirrorSupport3DShape) GongCopyBasicFields(to *MirrorSupport3DShape) {
	// insertion point
	*to = *from
}

type OriginalPoints3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *OriginalPoints3DShape) GongCopyBasicFields(to *OriginalPoints3DShape) {
	// insertion point
	*to = *from
}

type ParastichyMCurves3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *ParastichyMCurves3DShape) GongCopyBasicFields(to *ParastichyMCurves3DShape) {
	// insertion point
	*to = *from
}

type ParastichyNCurves3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *ParastichyNCurves3DShape) GongCopyBasicFields(to *ParastichyNCurves3DShape) {
	// insertion point
	*to = *from
}

type PartiallyGrowthCurve2DRibbon_WOP struct {
	// insertion point

	Name string
}

func (from *PartiallyGrowthCurve2DRibbon) GongCopyBasicFields(to *PartiallyGrowthCurve2DRibbon) {
	// insertion point
	to.Name = from.Name
}

type PartiallyGrowthCurve2DRibbonEndShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *PartiallyGrowthCurve2DRibbonEndShape) GongCopyBasicFields(to *PartiallyGrowthCurve2DRibbonEndShape) {
	// insertion point
	*to = *from
}

type PartiallyGrowthCurve2DRibbonStartShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *PartiallyGrowthCurve2DRibbonStartShape) GongCopyBasicFields(to *PartiallyGrowthCurve2DRibbonStartShape) {
	// insertion point
	*to = *from
}

type PartiallyGrowthCurve2DTrajectory_WOP struct {
	// insertion point

	Name string
}

func (from *PartiallyGrowthCurve2DTrajectory) GongCopyBasicFields(to *PartiallyGrowthCurve2DTrajectory) {
	// insertion point
	to.Name = from.Name
}

type PartiallyGrowthCurve2DTrajectoryP1CurveShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64
}

func (from *PartiallyGrowthCurve2DTrajectoryP1CurveShape) GongCopyBasicFields(to *PartiallyGrowthCurve2DTrajectoryP1CurveShape) {
	// insertion point
	*to = *from
}

type PartiallyGrowthCurve2DTrajectoryP1P2_WOP struct {
	// insertion point

	Name string
}

func (from *PartiallyGrowthCurve2DTrajectoryP1P2) GongCopyBasicFields(to *PartiallyGrowthCurve2DTrajectoryP1P2) {
	// insertion point
	to.Name = from.Name
}

type PartiallyGrowthCurve2DTrajectoryP1P2PairLineShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64
}

func (from *PartiallyGrowthCurve2DTrajectoryP1P2PairLineShape) GongCopyBasicFields(to *PartiallyGrowthCurve2DTrajectoryP1P2PairLineShape) {
	// insertion point
	*to = *from
}

type PartiallyGrowthCurve2DTrajectoryP1PointShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64
}

func (from *PartiallyGrowthCurve2DTrajectoryP1PointShape) GongCopyBasicFields(to *PartiallyGrowthCurve2DTrajectoryP1PointShape) {
	// insertion point
	*to = *from
}

type PartiallyGrowthCurve2DTrajectoryP2CurveShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64
}

func (from *PartiallyGrowthCurve2DTrajectoryP2CurveShape) GongCopyBasicFields(to *PartiallyGrowthCurve2DTrajectoryP2CurveShape) {
	// insertion point
	*to = *from
}

type PartiallyGrowthCurve2DTrajectoryP2PointShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64
}

func (from *PartiallyGrowthCurve2DTrajectoryP2PointShape) GongCopyBasicFields(to *PartiallyGrowthCurve2DTrajectoryP2PointShape) {
	// insertion point
	*to = *from
}

type PartiallyGrowthCurve2DTrajectoryShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64
}

func (from *PartiallyGrowthCurve2DTrajectoryShape) GongCopyBasicFields(to *PartiallyGrowthCurve2DTrajectoryShape) {
	// insertion point
	*to = *from
}

type PartiallyRotatedSeatBottomCurveShape_WOP struct {
	// insertion point

	Name string
}

func (from *PartiallyRotatedSeatBottomCurveShape) GongCopyBasicFields(to *PartiallyRotatedSeatBottomCurveShape) {
	// insertion point
	*to = *from
}

type PartiallyRotatedSeatTopCurveShape_WOP struct {
	// insertion point

	Name string
}

func (from *PartiallyRotatedSeatTopCurveShape) GongCopyBasicFields(to *PartiallyRotatedSeatTopCurveShape) {
	// insertion point
	*to = *from
}

type PartiallyRotatedTorusShape_WOP struct {
	// insertion point

	Name string
}

func (from *PartiallyRotatedTorusShape) GongCopyBasicFields(to *PartiallyRotatedTorusShape) {
	// insertion point
	*to = *from
}

type PerpendicularVector_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64
}

func (from *PerpendicularVector) GongCopyBasicFields(to *PerpendicularVector) {
	// insertion point
	*to = *from
}

type PerpendicularVectorGrid_WOP struct {
	// insertion point

	Name string
}

func (from *PerpendicularVectorGrid) GongCopyBasicFields(to *PerpendicularVectorGrid) {
	// insertion point
	to.Name = from.Name
}

type PerpendicularVectorGridHalfway_WOP struct {
	// insertion point

	Name string
}

func (from *PerpendicularVectorGridHalfway) GongCopyBasicFields(to *PerpendicularVectorGridHalfway) {
	// insertion point
	to.Name = from.Name
}

type PerpendicularVectorHalfway_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64
}

func (from *PerpendicularVectorHalfway) GongCopyBasicFields(to *PerpendicularVectorHalfway) {
	// insertion point
	*to = *from
}

type Plant2DDiagram_WOP struct {
	// insertion point

	Name string

	OriginX float64

	OriginY float64

	Zoom float64

	IsRhombusNodesExpanded bool

	IsArcNodesExpanded bool

	IsHiddenAxesShape bool

	IsHiddenReferenceRhombus bool

	IsHiddenPlantCircumferenceShape bool

	IsHiddenGridPathShape bool

	IsHiddenRhombusGridShape bool

	IsHiddenExplanationTextShape bool

	IsHiddenRotatedReferenceRhombus bool

	IsHiddenRotatedPlantCircumferenceShape bool

	IsHiddenRotatedGridPathShape bool

	IsHiddenRotatedRhombusGridShape bool

	IsHiddenGrowthPathRhombusGridShape bool

	IsHiddenGrowthVectorShape bool

	IsHiddenPerpendicularVectorGrid bool

	IsHiddenBaseVectorShapeGrid bool

	IsHiddenArcNormalVectorShapeGrid bool

	IsHiddenStartArcShapeGrid bool

	IsHiddenMidArcVectorShapeGrid bool

	IsHiddenEndArcShapeGrid bool

	IsHiddenGrowthCurve2D bool

	IsHiddenStackOfGrowthCurve2DByGrowthVector bool

	IsChecked bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *Plant2DDiagram) GongCopyBasicFields(to *Plant2DDiagram) {
	// insertion point
	*to = *from
}

type Plant3DDiagram_WOP struct {
	// insertion point

	Name string

	IsHiddenStemCylinder3DShape bool

	IsHiddenParastichyNCurves3DShape bool

	IsHiddenParastichyMCurves3DShape bool

	IsHiddenCutLine3DShape bool

	IsHiddenCircumference3DShape bool

	IsHiddenTiledFloor3DShape bool

	IsHiddenLeaves3DShape bool

	IsChecked bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *Plant3DDiagram) GongCopyBasicFields(to *Plant3DDiagram) {
	// insertion point
	to.Name = from.Name
	to.IsHiddenStemCylinder3DShape = from.IsHiddenStemCylinder3DShape
	to.IsHiddenParastichyNCurves3DShape = from.IsHiddenParastichyNCurves3DShape
	to.IsHiddenParastichyMCurves3DShape = from.IsHiddenParastichyMCurves3DShape
	to.IsHiddenCutLine3DShape = from.IsHiddenCutLine3DShape
	to.IsHiddenCircumference3DShape = from.IsHiddenCircumference3DShape
	to.IsHiddenTiledFloor3DShape = from.IsHiddenTiledFloor3DShape
	to.IsHiddenLeaves3DShape = from.IsHiddenLeaves3DShape
	to.IsChecked = from.IsChecked
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type PlantAbstract_WOP struct {
	// insertion point

	Name string

	N int

	M int

	StackHeight int

	RhombusInsideAngle float64

	RhombusSideLength float64

	PlantType PlantType

	CurrentView ViewType

	ComputedPrefix string

	IsExpanded bool

	IsSelected bool

	IsPlant2DDiagramsNodeExpanded bool

	IsPlant3DDiagramsNodeExpanded bool

	IsVase2DDiagramsNodeExpanded bool

	IsTubeVase3DDiagramsNodeExpanded bool

	IsStool2DDiagramsNodeExpanded bool

	IsStool3DDiagramsNodeExpanded bool

	IsClockLegacy3DDiagramsNodeExpanded bool

	IsClock2DDiagramsNodeExpanded bool

	IsClock3DDiagramsNodeExpanded bool

	IsMirror3DDiagramsNodeExpanded bool

	IsTable3DDiagramsNodeExpanded bool

	IsSofa3DDiagramsNodeExpanded bool
}

func (from *PlantAbstract) GongCopyBasicFields(to *PlantAbstract) {
	// insertion point
	to.Name = from.Name
	to.N = from.N
	to.M = from.M
	to.StackHeight = from.StackHeight
	to.RhombusInsideAngle = from.RhombusInsideAngle
	to.RhombusSideLength = from.RhombusSideLength
	to.PlantType = from.PlantType
	to.CurrentView = from.CurrentView
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
	to.IsSelected = from.IsSelected
	to.IsPlant2DDiagramsNodeExpanded = from.IsPlant2DDiagramsNodeExpanded
	to.IsPlant3DDiagramsNodeExpanded = from.IsPlant3DDiagramsNodeExpanded
	to.IsVase2DDiagramsNodeExpanded = from.IsVase2DDiagramsNodeExpanded
	to.IsTubeVase3DDiagramsNodeExpanded = from.IsTubeVase3DDiagramsNodeExpanded
	to.IsStool2DDiagramsNodeExpanded = from.IsStool2DDiagramsNodeExpanded
	to.IsStool3DDiagramsNodeExpanded = from.IsStool3DDiagramsNodeExpanded
	to.IsClockLegacy3DDiagramsNodeExpanded = from.IsClockLegacy3DDiagramsNodeExpanded
	to.IsClock2DDiagramsNodeExpanded = from.IsClock2DDiagramsNodeExpanded
	to.IsClock3DDiagramsNodeExpanded = from.IsClock3DDiagramsNodeExpanded
	to.IsMirror3DDiagramsNodeExpanded = from.IsMirror3DDiagramsNodeExpanded
	to.IsTable3DDiagramsNodeExpanded = from.IsTable3DDiagramsNodeExpanded
	to.IsSofa3DDiagramsNodeExpanded = from.IsSofa3DDiagramsNodeExpanded
}

type PlantCircumferenceShape_WOP struct {
	// insertion point

	Name string

	AngleDegree float64

	Length float64
}

func (from *PlantCircumferenceShape) GongCopyBasicFields(to *PlantCircumferenceShape) {
	// insertion point
	*to = *from
}

type PointsAndLines3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *PointsAndLines3DShape) GongCopyBasicFields(to *PointsAndLines3DShape) {
	// insertion point
	*to = *from
}

type PxShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64
}

func (from *PxShape) GongCopyBasicFields(to *PxShape) {
	// insertion point
	*to = *from
}

type Rendered3DShape_WOP struct {
	// insertion point

	Name string

	ViewX float64

	ViewY float64

	ViewZ float64

	TargetX float64

	TargetY float64

	TargetZ float64

	Fov float64
}

func (from *Rendered3DShape) GongCopyBasicFields(to *Rendered3DShape) {
	// insertion point
	*to = *from
}

type RhombusShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64
}

func (from *RhombusShape) GongCopyBasicFields(to *RhombusShape) {
	// insertion point
	*to = *from
}

type RhombusStuff_WOP struct {
	// insertion point

	Name string
}

func (from *RhombusStuff) GongCopyBasicFields(to *RhombusStuff) {
	// insertion point
	to.Name = from.Name
}

type RotatedRhombusGridShape_WOP struct {
	// insertion point

	Name string
}

func (from *RotatedRhombusGridShape) GongCopyBasicFields(to *RotatedRhombusGridShape) {
	// insertion point
	to.Name = from.Name
}

type RotatedRhombusShape_WOP struct {
	// insertion point

	Name string

	X float64

	Y float64
}

func (from *RotatedRhombusShape) GongCopyBasicFields(to *RotatedRhombusShape) {
	// insertion point
	*to = *from
}

type RotatedSampledPoints3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *RotatedSampledPoints3DShape) GongCopyBasicFields(to *RotatedSampledPoints3DShape) {
	// insertion point
	*to = *from
}

type RotatedSeatAndLegs3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *RotatedSeatAndLegs3DShape) GongCopyBasicFields(to *RotatedSeatAndLegs3DShape) {
	// insertion point
	*to = *from
}

type SampledPoints3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *SampledPoints3DShape) GongCopyBasicFields(to *SampledPoints3DShape) {
	// insertion point
	*to = *from
}

type Seat3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *Seat3DShape) GongCopyBasicFields(to *Seat3DShape) {
	// insertion point
	*to = *from
}

type SeatAndLegs3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *SeatAndLegs3DShape) GongCopyBasicFields(to *SeatAndLegs3DShape) {
	// insertion point
	*to = *from
}

type SeatBottomCurveShape_WOP struct {
	// insertion point

	Name string
}

func (from *SeatBottomCurveShape) GongCopyBasicFields(to *SeatBottomCurveShape) {
	// insertion point
	*to = *from
}

type SeatTopCurveShape_WOP struct {
	// insertion point

	Name string
}

func (from *SeatTopCurveShape) GongCopyBasicFields(to *SeatTopCurveShape) {
	// insertion point
	*to = *from
}

type ShiftedBottomTopStartArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool

	RadiusX float64

	RadiusY float64
}

func (from *ShiftedBottomTopStartArcShape) GongCopyBasicFields(to *ShiftedBottomTopStartArcShape) {
	// insertion point
	*to = *from
}

type ShiftedBottomTopStartArcShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *ShiftedBottomTopStartArcShapeGrid) GongCopyBasicFields(to *ShiftedBottomTopStartArcShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type ShiftedLeftGrowthCurve2DRibbon_WOP struct {
	// insertion point

	Name string
}

func (from *ShiftedLeftGrowthCurve2DRibbon) GongCopyBasicFields(to *ShiftedLeftGrowthCurve2DRibbon) {
	// insertion point
	to.Name = from.Name
}

type ShiftedLeftGrowthCurve2DRibbonEndShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *ShiftedLeftGrowthCurve2DRibbonEndShape) GongCopyBasicFields(to *ShiftedLeftGrowthCurve2DRibbonEndShape) {
	// insertion point
	*to = *from
}

type ShiftedLeftGrowthCurve2DRibbonStartShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *ShiftedLeftGrowthCurve2DRibbonStartShape) GongCopyBasicFields(to *ShiftedLeftGrowthCurve2DRibbonStartShape) {
	// insertion point
	*to = *from
}

type ShiftedLeftPartiallyGrowthCurve2DRibbon_WOP struct {
	// insertion point

	Name string
}

func (from *ShiftedLeftPartiallyGrowthCurve2DRibbon) GongCopyBasicFields(to *ShiftedLeftPartiallyGrowthCurve2DRibbon) {
	// insertion point
	to.Name = from.Name
}

type ShiftedLeftPartiallyGrowthCurve2DRibbonEndShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *ShiftedLeftPartiallyGrowthCurve2DRibbonEndShape) GongCopyBasicFields(to *ShiftedLeftPartiallyGrowthCurve2DRibbonEndShape) {
	// insertion point
	*to = *from
}

type ShiftedLeftPartiallyGrowthCurve2DRibbonStartShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *ShiftedLeftPartiallyGrowthCurve2DRibbonStartShape) GongCopyBasicFields(to *ShiftedLeftPartiallyGrowthCurve2DRibbonStartShape) {
	// insertion point
	*to = *from
}

type ShiftedLeftStackGrowthCurveEndArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool

	RadiusX float64

	RadiusY float64
}

func (from *ShiftedLeftStackGrowthCurveEndArcShape) GongCopyBasicFields(to *ShiftedLeftStackGrowthCurveEndArcShape) {
	// insertion point
	*to = *from
}

type ShiftedLeftStackGrowthCurveStartArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool

	RadiusX float64

	RadiusY float64
}

func (from *ShiftedLeftStackGrowthCurveStartArcShape) GongCopyBasicFields(to *ShiftedLeftStackGrowthCurveStartArcShape) {
	// insertion point
	*to = *from
}

type ShiftedLeftStackNormalVector_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64
}

func (from *ShiftedLeftStackNormalVector) GongCopyBasicFields(to *ShiftedLeftStackNormalVector) {
	// insertion point
	*to = *from
}

type ShiftedLeftStackOfGrowthCurve_WOP struct {
	// insertion point

	Name string
}

func (from *ShiftedLeftStackOfGrowthCurve) GongCopyBasicFields(to *ShiftedLeftStackOfGrowthCurve) {
	// insertion point
	to.Name = from.Name
}

type ShiftedLeftStackOfNormalVector_WOP struct {
	// insertion point

	Name string
}

func (from *ShiftedLeftStackOfNormalVector) GongCopyBasicFields(to *ShiftedLeftStackOfNormalVector) {
	// insertion point
	to.Name = from.Name
}

type ShiftedRightGrowthCurve2DRibbon_WOP struct {
	// insertion point

	Name string
}

func (from *ShiftedRightGrowthCurve2DRibbon) GongCopyBasicFields(to *ShiftedRightGrowthCurve2DRibbon) {
	// insertion point
	to.Name = from.Name
}

type ShiftedRightGrowthCurve2DRibbonEndShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *ShiftedRightGrowthCurve2DRibbonEndShape) GongCopyBasicFields(to *ShiftedRightGrowthCurve2DRibbonEndShape) {
	// insertion point
	*to = *from
}

type ShiftedRightGrowthCurve2DRibbonStartShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *ShiftedRightGrowthCurve2DRibbonStartShape) GongCopyBasicFields(to *ShiftedRightGrowthCurve2DRibbonStartShape) {
	// insertion point
	*to = *from
}

type Sofa3DDiagram_WOP struct {
	// insertion point

	Name string

	IsHiddenSofaBody3DShape bool

	IsHiddenSofaSpectatorRays3DShape bool

	IsHiddenSofaClassicalWireframe3DShape bool

	IsHiddenTiledFloor3DShape bool

	IsChecked bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *Sofa3DDiagram) GongCopyBasicFields(to *Sofa3DDiagram) {
	// insertion point
	to.Name = from.Name
	to.IsHiddenSofaBody3DShape = from.IsHiddenSofaBody3DShape
	to.IsHiddenSofaSpectatorRays3DShape = from.IsHiddenSofaSpectatorRays3DShape
	to.IsHiddenSofaClassicalWireframe3DShape = from.IsHiddenSofaClassicalWireframe3DShape
	to.IsHiddenTiledFloor3DShape = from.IsHiddenTiledFloor3DShape
	to.IsChecked = from.IsChecked
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type SofaBody3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *SofaBody3DShape) GongCopyBasicFields(to *SofaBody3DShape) {
	// insertion point
	*to = *from
}

type SofaClassicalWireframe3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *SofaClassicalWireframe3DShape) GongCopyBasicFields(to *SofaClassicalWireframe3DShape) {
	// insertion point
	*to = *from
}

type SofaSpectatorRays3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *SofaSpectatorRays3DShape) GongCopyBasicFields(to *SofaSpectatorRays3DShape) {
	// insertion point
	*to = *from
}

type StackGrowthCurve2DEndHalfwayArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	RadiusX float64

	RadiusY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool
}

func (from *StackGrowthCurve2DEndHalfwayArcShape) GongCopyBasicFields(to *StackGrowthCurve2DEndHalfwayArcShape) {
	// insertion point
	*to = *from
}

type StackGrowthCurve2DRibbonEndShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *StackGrowthCurve2DRibbonEndShape) GongCopyBasicFields(to *StackGrowthCurve2DRibbonEndShape) {
	// insertion point
	*to = *from
}

type StackGrowthCurve2DRibbonStartShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *StackGrowthCurve2DRibbonStartShape) GongCopyBasicFields(to *StackGrowthCurve2DRibbonStartShape) {
	// insertion point
	*to = *from
}

type StackGrowthCurve2DStartHalfwayArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	RadiusX float64

	RadiusY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool
}

func (from *StackGrowthCurve2DStartHalfwayArcShape) GongCopyBasicFields(to *StackGrowthCurve2DStartHalfwayArcShape) {
	// insertion point
	*to = *from
}

type StackOfGrowthCurve2D_WOP struct {
	// insertion point

	Name string
}

func (from *StackOfGrowthCurve2D) GongCopyBasicFields(to *StackOfGrowthCurve2D) {
	// insertion point
	to.Name = from.Name
}

type StackOfGrowthCurve2DByGrowthVector_WOP struct {
	// insertion point

	Name string
}

func (from *StackOfGrowthCurve2DByGrowthVector) GongCopyBasicFields(to *StackOfGrowthCurve2DByGrowthVector) {
	// insertion point
	*to = *from
}

type StackOfGrowthCurve2DRibbon_WOP struct {
	// insertion point

	Name string
}

func (from *StackOfGrowthCurve2DRibbon) GongCopyBasicFields(to *StackOfGrowthCurve2DRibbon) {
	// insertion point
	to.Name = from.Name
}

type StackOfPartiallyRotatedTorusShape_WOP struct {
	// insertion point

	Name string
}

func (from *StackOfPartiallyRotatedTorusShape) GongCopyBasicFields(to *StackOfPartiallyRotatedTorusShape) {
	// insertion point
	*to = *from
}

type StackOfRotatedCarvedOutVaseTrapezeRingsShape_WOP struct {
	// insertion point

	Name string
}

func (from *StackOfRotatedCarvedOutVaseTrapezeRingsShape) GongCopyBasicFields(to *StackOfRotatedCarvedOutVaseTrapezeRingsShape) {
	// insertion point
	*to = *from
}

type StackOfRotatedGrowthCurve2D_WOP struct {
	// insertion point

	Name string
}

func (from *StackOfRotatedGrowthCurve2D) GongCopyBasicFields(to *StackOfRotatedGrowthCurve2D) {
	// insertion point
	to.Name = from.Name
}

type StackOfRotatedGrowthCurve2DRibbon_WOP struct {
	// insertion point

	Name string
}

func (from *StackOfRotatedGrowthCurve2DRibbon) GongCopyBasicFields(to *StackOfRotatedGrowthCurve2DRibbon) {
	// insertion point
	to.Name = from.Name
}

type StackRotatedGrowthCurve2DEndArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool

	RadiusX float64

	RadiusY float64
}

func (from *StackRotatedGrowthCurve2DEndArcShape) GongCopyBasicFields(to *StackRotatedGrowthCurve2DEndArcShape) {
	// insertion point
	*to = *from
}

type StackRotatedGrowthCurve2DRibbonEndShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *StackRotatedGrowthCurve2DRibbonEndShape) GongCopyBasicFields(to *StackRotatedGrowthCurve2DRibbonEndShape) {
	// insertion point
	*to = *from
}

type StackRotatedGrowthCurve2DRibbonStartShape_WOP struct {
	// insertion point

	Name string

	BottomStartX float64

	BottomStartY float64

	BottomEndX float64

	BottomEndY float64

	BottomRadiusX float64

	BottomRadiusY float64

	BottomXAxisRotation float64

	BottomLargeArcFlag bool

	BottomSweepFlag bool

	TopStartX float64

	TopStartY float64

	TopEndX float64

	TopEndY float64

	TopRadiusX float64

	TopRadiusY float64

	TopXAxisRotation float64

	TopLargeArcFlag bool

	TopSweepFlag bool
}

func (from *StackRotatedGrowthCurve2DRibbonStartShape) GongCopyBasicFields(to *StackRotatedGrowthCurve2DRibbonStartShape) {
	// insertion point
	*to = *from
}

type StackRotatedGrowthCurve2DStartArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool

	RadiusX float64

	RadiusY float64
}

func (from *StackRotatedGrowthCurve2DStartArcShape) GongCopyBasicFields(to *StackRotatedGrowthCurve2DStartArcShape) {
	// insertion point
	*to = *from
}

type StartArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool

	RadiusX float64

	RadiusY float64
}

func (from *StartArcShape) GongCopyBasicFields(to *StartArcShape) {
	// insertion point
	*to = *from
}

type StartArcShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *StartArcShapeGrid) GongCopyBasicFields(to *StartArcShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type StartHalfwayArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	RadiusX float64

	RadiusY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool
}

func (from *StartHalfwayArcShape) GongCopyBasicFields(to *StartHalfwayArcShape) {
	// insertion point
	*to = *from
}

type StartHalfwayArcShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *StartHalfwayArcShapeGrid) GongCopyBasicFields(to *StartHalfwayArcShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type StemCylinder3DShape_WOP struct {
	// insertion point

	Name string

	Transparency float64
}

func (from *StemCylinder3DShape) GongCopyBasicFields(to *StemCylinder3DShape) {
	// insertion point
	*to = *from
}

type Stool2DDiagram_WOP struct {
	// insertion point

	Name string

	Zoom float64

	IsHiddenAxesShape bool

	IsChecked bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *Stool2DDiagram) GongCopyBasicFields(to *Stool2DDiagram) {
	// insertion point
	*to = *from
}

type Stool3DDiagram_WOP struct {
	// insertion point

	Name string

	IsHiddenSeatTopCurveShape bool

	IsHiddenRotatedSeatTopCurveShape bool

	IsHiddenSeatBottomCurveShape bool

	IsHiddenRotatedSeatBottomCurveShape bool

	IsHiddenTorus3DShape bool

	IsHiddenRotatedTorusShape bool

	IsHiddenSampledPoints3DShape bool

	IsHiddenRotatedSampledPoints3DShape bool

	IsHiddenEyeSampledPoints3DShape bool

	IsHiddenEyeCornersSampledPoints3DShape bool

	IsHiddenEye3DShape bool

	IsHiddenEyeSeatBottomCurveShape bool

	IsHiddenEyeStoolBottomCurveShape bool

	IsHiddenSeat3DShape bool

	IsHiddenEyeVolume3DShape bool

	IsHiddenSeatAndLegs3DShape bool

	IsHiddenRotatedSeatAndLegs3DShape bool

	IsHiddenCarvingTetons3DShape bool

	IsHiddenCarvingTrunk3DShape bool

	IsHiddenTiledFloor3DShape bool

	IsChecked bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *Stool3DDiagram) GongCopyBasicFields(to *Stool3DDiagram) {
	// insertion point
	to.Name = from.Name
	to.IsHiddenSeatTopCurveShape = from.IsHiddenSeatTopCurveShape
	to.IsHiddenRotatedSeatTopCurveShape = from.IsHiddenRotatedSeatTopCurveShape
	to.IsHiddenSeatBottomCurveShape = from.IsHiddenSeatBottomCurveShape
	to.IsHiddenRotatedSeatBottomCurveShape = from.IsHiddenRotatedSeatBottomCurveShape
	to.IsHiddenTorus3DShape = from.IsHiddenTorus3DShape
	to.IsHiddenRotatedTorusShape = from.IsHiddenRotatedTorusShape
	to.IsHiddenSampledPoints3DShape = from.IsHiddenSampledPoints3DShape
	to.IsHiddenRotatedSampledPoints3DShape = from.IsHiddenRotatedSampledPoints3DShape
	to.IsHiddenEyeSampledPoints3DShape = from.IsHiddenEyeSampledPoints3DShape
	to.IsHiddenEyeCornersSampledPoints3DShape = from.IsHiddenEyeCornersSampledPoints3DShape
	to.IsHiddenEye3DShape = from.IsHiddenEye3DShape
	to.IsHiddenEyeSeatBottomCurveShape = from.IsHiddenEyeSeatBottomCurveShape
	to.IsHiddenEyeStoolBottomCurveShape = from.IsHiddenEyeStoolBottomCurveShape
	to.IsHiddenSeat3DShape = from.IsHiddenSeat3DShape
	to.IsHiddenEyeVolume3DShape = from.IsHiddenEyeVolume3DShape
	to.IsHiddenSeatAndLegs3DShape = from.IsHiddenSeatAndLegs3DShape
	to.IsHiddenRotatedSeatAndLegs3DShape = from.IsHiddenRotatedSeatAndLegs3DShape
	to.IsHiddenCarvingTetons3DShape = from.IsHiddenCarvingTetons3DShape
	to.IsHiddenCarvingTrunk3DShape = from.IsHiddenCarvingTrunk3DShape
	to.IsHiddenTiledFloor3DShape = from.IsHiddenTiledFloor3DShape
	to.IsChecked = from.IsChecked
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type StrutShape_WOP struct {
	// insertion point

	Name string

	BottomJointX float64

	BottomJointY float64

	TopJointX float64

	TopJointY float64

	StrutLength float64

	GapAtRot0 float64

	GapAtRot1 float64

	MaxLift float64

	MaxTorsionDeg float64

	JointRadialStandoff float64
}

func (from *StrutShape) GongCopyBasicFields(to *StrutShape) {
	// insertion point
	*to = *from
}

type Struts3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *Struts3DShape) GongCopyBasicFields(to *Struts3DShape) {
	// insertion point
	*to = *from
}

type Table3DDiagram_WOP struct {
	// insertion point

	Name string

	IsHiddenTableInner3DShape bool

	IsHiddenTableExtensions3DShape bool

	IsHiddenTableLegs3DShape bool

	IsHiddenTiledFloor3DShape bool

	IsChecked bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *Table3DDiagram) GongCopyBasicFields(to *Table3DDiagram) {
	// insertion point
	to.Name = from.Name
	to.IsHiddenTableInner3DShape = from.IsHiddenTableInner3DShape
	to.IsHiddenTableExtensions3DShape = from.IsHiddenTableExtensions3DShape
	to.IsHiddenTableLegs3DShape = from.IsHiddenTableLegs3DShape
	to.IsHiddenTiledFloor3DShape = from.IsHiddenTiledFloor3DShape
	to.IsChecked = from.IsChecked
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type TableExtensions3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *TableExtensions3DShape) GongCopyBasicFields(to *TableExtensions3DShape) {
	// insertion point
	*to = *from
}

type TableInner3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *TableInner3DShape) GongCopyBasicFields(to *TableInner3DShape) {
	// insertion point
	*to = *from
}

type TableLegs3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *TableLegs3DShape) GongCopyBasicFields(to *TableLegs3DShape) {
	// insertion point
	*to = *from
}

type TiledFloor3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *TiledFloor3DShape) GongCopyBasicFields(to *TiledFloor3DShape) {
	// insertion point
	*to = *from
}

type TopCurvePlane1Shape_WOP struct {
	// insertion point

	Name string
}

func (from *TopCurvePlane1Shape) GongCopyBasicFields(to *TopCurvePlane1Shape) {
	// insertion point
	*to = *from
}

type TopCurvePlane2Shape_WOP struct {
	// insertion point

	Name string
}

func (from *TopCurvePlane2Shape) GongCopyBasicFields(to *TopCurvePlane2Shape) {
	// insertion point
	*to = *from
}

type TopEndArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool

	RadiusX float64

	RadiusY float64
}

func (from *TopEndArcShape) GongCopyBasicFields(to *TopEndArcShape) {
	// insertion point
	*to = *from
}

type TopEndArcShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *TopEndArcShapeGrid) GongCopyBasicFields(to *TopEndArcShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type TopEndHalfwayArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	RadiusX float64

	RadiusY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool
}

func (from *TopEndHalfwayArcShape) GongCopyBasicFields(to *TopEndHalfwayArcShape) {
	// insertion point
	*to = *from
}

type TopEndHalfwayArcShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *TopEndHalfwayArcShapeGrid) GongCopyBasicFields(to *TopEndHalfwayArcShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type TopGrowthCurve2D_WOP struct {
	// insertion point

	Name string
}

func (from *TopGrowthCurve2D) GongCopyBasicFields(to *TopGrowthCurve2D) {
	// insertion point
	to.Name = from.Name
}

type TopMidArcVectorShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64
}

func (from *TopMidArcVectorShape) GongCopyBasicFields(to *TopMidArcVectorShape) {
	// insertion point
	*to = *from
}

type TopMidArcVectorShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *TopMidArcVectorShapeGrid) GongCopyBasicFields(to *TopMidArcVectorShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type TopStackGrowthCurve2DEndHalfwayArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	RadiusX float64

	RadiusY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool
}

func (from *TopStackGrowthCurve2DEndHalfwayArcShape) GongCopyBasicFields(to *TopStackGrowthCurve2DEndHalfwayArcShape) {
	// insertion point
	*to = *from
}

type TopStackGrowthCurve2DStartHalfwayArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	RadiusX float64

	RadiusY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool
}

func (from *TopStackGrowthCurve2DStartHalfwayArcShape) GongCopyBasicFields(to *TopStackGrowthCurve2DStartHalfwayArcShape) {
	// insertion point
	*to = *from
}

type TopStackOfGrowthCurve2D_WOP struct {
	// insertion point

	Name string
}

func (from *TopStackOfGrowthCurve2D) GongCopyBasicFields(to *TopStackOfGrowthCurve2D) {
	// insertion point
	to.Name = from.Name
}

type TopStackOfRotatedGrowthCurve2D_WOP struct {
	// insertion point

	Name string
}

func (from *TopStackOfRotatedGrowthCurve2D) GongCopyBasicFields(to *TopStackOfRotatedGrowthCurve2D) {
	// insertion point
	to.Name = from.Name
}

type TopStackOfRotatedGrowthCurve2DEndArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool

	RadiusX float64

	RadiusY float64
}

func (from *TopStackOfRotatedGrowthCurve2DEndArcShape) GongCopyBasicFields(to *TopStackOfRotatedGrowthCurve2DEndArcShape) {
	// insertion point
	*to = *from
}

type TopStackOfRotatedGrowthCurve2DStartArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool

	RadiusX float64

	RadiusY float64
}

func (from *TopStackOfRotatedGrowthCurve2DStartArcShape) GongCopyBasicFields(to *TopStackOfRotatedGrowthCurve2DStartArcShape) {
	// insertion point
	*to = *from
}

type TopStartArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool

	RadiusX float64

	RadiusY float64
}

func (from *TopStartArcShape) GongCopyBasicFields(to *TopStartArcShape) {
	// insertion point
	*to = *from
}

type TopStartArcShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *TopStartArcShapeGrid) GongCopyBasicFields(to *TopStartArcShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type TopStartHalfwayArcShape_WOP struct {
	// insertion point

	Name string

	StartX float64

	StartY float64

	EndX float64

	EndY float64

	RadiusX float64

	RadiusY float64

	XAxisRotation float64

	LargeArcFlag bool

	SweepFlag bool
}

func (from *TopStartHalfwayArcShape) GongCopyBasicFields(to *TopStartHalfwayArcShape) {
	// insertion point
	*to = *from
}

type TopStartHalfwayArcShapeGrid_WOP struct {
	// insertion point

	Name string
}

func (from *TopStartHalfwayArcShapeGrid) GongCopyBasicFields(to *TopStartHalfwayArcShapeGrid) {
	// insertion point
	to.Name = from.Name
}

type Torus3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *Torus3DShape) GongCopyBasicFields(to *Torus3DShape) {
	// insertion point
	*to = *from
}

type TorusEdge3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *TorusEdge3DShape) GongCopyBasicFields(to *TorusEdge3DShape) {
	// insertion point
	*to = *from
}

type TorusStackShape_WOP struct {
	// insertion point

	Name string
}

func (from *TorusStackShape) GongCopyBasicFields(to *TorusStackShape) {
	// insertion point
	*to = *from
}

type TubeVase3DDiagram_WOP struct {
	// insertion point

	Name string

	IsHiddenStackOfPartiallyRotatedGrowthCurve2DRibbon bool

	IsHiddenTorusStackShape bool

	IsHiddenVerticalTorusStackShape bool

	IsHiddenPartiallyRotatedTorusShape bool

	IsHiddenStackOfPartiallyRotatedTorusShape bool

	IsHiddenPointsAndLines3DShape bool

	IsHiddenKeyHole3DShape bool

	IsHiddenKey3DShape bool

	IsHiddenVolumeKey3DShape bool

	IsHiddenTorusEdge3DShape bool

	IsHiddenSampledPoints3DShape bool

	IsHiddenOriginalPoints3DShape bool

	IsHiddenAngle0Shape bool

	IsHiddenTiledFloor3DShape bool

	IsHiddenTopCurvePlane1Shape bool

	IsHiddenBottomCurvePlane1Shape bool

	IsHiddenTopCurvePlane2Shape bool

	IsHiddenBottomCurvePlane2Shape bool

	IsHiddenCarvedOutTopCurvePlane1Shape bool

	IsHiddenCarvedOutBottomCurvePlane1Shape bool

	IsHiddenVaseTrapezeRingShape bool

	IsHiddenCarvedOutVaseTrapezeRingShape bool

	IsHiddenStackOfRotatedCarvedOutVaseTrapezeRingsShape bool

	IsHiddenVaseTrapezeBasePlateShape bool

	IsHiddenVoidLamps3DShape bool

	IsHiddenStruts3DShape bool

	AmbientLightLevel float64

	IsCutoffEnabled bool

	IsCutoffHelperVisible bool

	IsCutoffFlipped bool

	CutoffAxis CutoffAxis

	CutoffOffset float64

	IsChecked bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *TubeVase3DDiagram) GongCopyBasicFields(to *TubeVase3DDiagram) {
	// insertion point
	to.Name = from.Name
	to.IsHiddenStackOfPartiallyRotatedGrowthCurve2DRibbon = from.IsHiddenStackOfPartiallyRotatedGrowthCurve2DRibbon
	to.IsHiddenTorusStackShape = from.IsHiddenTorusStackShape
	to.IsHiddenVerticalTorusStackShape = from.IsHiddenVerticalTorusStackShape
	to.IsHiddenPartiallyRotatedTorusShape = from.IsHiddenPartiallyRotatedTorusShape
	to.IsHiddenStackOfPartiallyRotatedTorusShape = from.IsHiddenStackOfPartiallyRotatedTorusShape
	to.IsHiddenPointsAndLines3DShape = from.IsHiddenPointsAndLines3DShape
	to.IsHiddenKeyHole3DShape = from.IsHiddenKeyHole3DShape
	to.IsHiddenKey3DShape = from.IsHiddenKey3DShape
	to.IsHiddenVolumeKey3DShape = from.IsHiddenVolumeKey3DShape
	to.IsHiddenTorusEdge3DShape = from.IsHiddenTorusEdge3DShape
	to.IsHiddenSampledPoints3DShape = from.IsHiddenSampledPoints3DShape
	to.IsHiddenOriginalPoints3DShape = from.IsHiddenOriginalPoints3DShape
	to.IsHiddenAngle0Shape = from.IsHiddenAngle0Shape
	to.IsHiddenTiledFloor3DShape = from.IsHiddenTiledFloor3DShape
	to.IsHiddenTopCurvePlane1Shape = from.IsHiddenTopCurvePlane1Shape
	to.IsHiddenBottomCurvePlane1Shape = from.IsHiddenBottomCurvePlane1Shape
	to.IsHiddenTopCurvePlane2Shape = from.IsHiddenTopCurvePlane2Shape
	to.IsHiddenBottomCurvePlane2Shape = from.IsHiddenBottomCurvePlane2Shape
	to.IsHiddenCarvedOutTopCurvePlane1Shape = from.IsHiddenCarvedOutTopCurvePlane1Shape
	to.IsHiddenCarvedOutBottomCurvePlane1Shape = from.IsHiddenCarvedOutBottomCurvePlane1Shape
	to.IsHiddenVaseTrapezeRingShape = from.IsHiddenVaseTrapezeRingShape
	to.IsHiddenCarvedOutVaseTrapezeRingShape = from.IsHiddenCarvedOutVaseTrapezeRingShape
	to.IsHiddenStackOfRotatedCarvedOutVaseTrapezeRingsShape = from.IsHiddenStackOfRotatedCarvedOutVaseTrapezeRingsShape
	to.IsHiddenVaseTrapezeBasePlateShape = from.IsHiddenVaseTrapezeBasePlateShape
	to.IsHiddenVoidLamps3DShape = from.IsHiddenVoidLamps3DShape
	to.IsHiddenStruts3DShape = from.IsHiddenStruts3DShape
	to.AmbientLightLevel = from.AmbientLightLevel
	to.IsCutoffEnabled = from.IsCutoffEnabled
	to.IsCutoffHelperVisible = from.IsCutoffHelperVisible
	to.IsCutoffFlipped = from.IsCutoffFlipped
	to.CutoffAxis = from.CutoffAxis
	to.CutoffOffset = from.CutoffOffset
	to.IsChecked = from.IsChecked
	to.ComputedPrefix = from.ComputedPrefix
	to.IsExpanded = from.IsExpanded
}

type TubeVaseAbstract_WOP struct {
	// insertion point

	Name string

	Z_Ribbon float64

	RibbonVerticalScale float64

	TopPlaneHeight float64

	BottomPlaneHeight float64

	BaseRingBottomPlaneHeight float64

	ProjectionAngle float64

	BasePlateHeight float64

	CarvedOutTopRingsParameter float64

	BulbousStartTangentMagnitude float64

	BulbousEndAngle float64

	BulbousEndTangentMagnitude float64

	HasConstantThickness bool

	HasRingBottom bool

	HasCurvedWall bool

	WallCurvature float64

	HasLip bool

	IsSteppedLip bool

	LipHeight float64

	LipWidth float64

	HasFillLevelLine bool

	HasDrainageHole bool

	DrainageHoleRadius float64

	HasFootRim bool

	FootRimHeight float64

	FootRimWidth float64

	RelativeVerticalThickness float64

	HasVariableVerticalThickness bool

	VerticalThicknessVariation float64

	VerticalThicknessRandomSeed int

	RelativeRadialThickness float64

	RelativeCuttedStackFloorHeight float64

	RelativeRotatedTorusSeparation float64

	RotationRatio float64

	RadialRepetitions int

	Transparency float64

	ColorCombination int

	VoidLampIntensity float64

	VoidLampDiameter float64

	RelativeTrajectoryOffsetX float64

	RelativeTrajectoryOffsetY float64

	NbStepP1P2 int

	ChosenStep int

	RelativeHorizontalRingsHeight float64

	IsTopBottomRingsVoidFilled bool

	OffsetKeyX float64

	OffsetKeyY float64

	HeightKey float64

	WidthKey float64

	RelativeKeySize float64

	MovieNbFrames int

	IsAutomaticStruts bool

	StrutBottomJointPos float64

	StrutTopJointPos float64

	LinkCrossSectionDiameter float64

	LinkHoleClearance float64

	LinkSnapTolerance float64

	LinkHoleChamfer float64

	IsLinkExportLaidFlat bool

	IsDyneemaCord bool

	CordDiameter float64

	CordHoleClearance float64

	CordHoleChamfer float64

	CordPeakDimpleDepth float64
}

func (from *TubeVaseAbstract) GongCopyBasicFields(to *TubeVaseAbstract) {
	// insertion point
	to.Name = from.Name
	to.Z_Ribbon = from.Z_Ribbon
	to.RibbonVerticalScale = from.RibbonVerticalScale
	to.TopPlaneHeight = from.TopPlaneHeight
	to.BottomPlaneHeight = from.BottomPlaneHeight
	to.BaseRingBottomPlaneHeight = from.BaseRingBottomPlaneHeight
	to.ProjectionAngle = from.ProjectionAngle
	to.BasePlateHeight = from.BasePlateHeight
	to.CarvedOutTopRingsParameter = from.CarvedOutTopRingsParameter
	to.BulbousStartTangentMagnitude = from.BulbousStartTangentMagnitude
	to.BulbousEndAngle = from.BulbousEndAngle
	to.BulbousEndTangentMagnitude = from.BulbousEndTangentMagnitude
	to.HasConstantThickness = from.HasConstantThickness
	to.HasRingBottom = from.HasRingBottom
	to.HasCurvedWall = from.HasCurvedWall
	to.WallCurvature = from.WallCurvature
	to.HasLip = from.HasLip
	to.IsSteppedLip = from.IsSteppedLip
	to.LipHeight = from.LipHeight
	to.LipWidth = from.LipWidth
	to.HasFillLevelLine = from.HasFillLevelLine
	to.HasDrainageHole = from.HasDrainageHole
	to.DrainageHoleRadius = from.DrainageHoleRadius
	to.HasFootRim = from.HasFootRim
	to.FootRimHeight = from.FootRimHeight
	to.FootRimWidth = from.FootRimWidth
	to.RelativeVerticalThickness = from.RelativeVerticalThickness
	to.HasVariableVerticalThickness = from.HasVariableVerticalThickness
	to.VerticalThicknessVariation = from.VerticalThicknessVariation
	to.VerticalThicknessRandomSeed = from.VerticalThicknessRandomSeed
	to.RelativeRadialThickness = from.RelativeRadialThickness
	to.RelativeCuttedStackFloorHeight = from.RelativeCuttedStackFloorHeight
	to.RelativeRotatedTorusSeparation = from.RelativeRotatedTorusSeparation
	to.RotationRatio = from.RotationRatio
	to.RadialRepetitions = from.RadialRepetitions
	to.Transparency = from.Transparency
	to.ColorCombination = from.ColorCombination
	to.VoidLampIntensity = from.VoidLampIntensity
	to.VoidLampDiameter = from.VoidLampDiameter
	to.RelativeTrajectoryOffsetX = from.RelativeTrajectoryOffsetX
	to.RelativeTrajectoryOffsetY = from.RelativeTrajectoryOffsetY
	to.NbStepP1P2 = from.NbStepP1P2
	to.ChosenStep = from.ChosenStep
	to.RelativeHorizontalRingsHeight = from.RelativeHorizontalRingsHeight
	to.IsTopBottomRingsVoidFilled = from.IsTopBottomRingsVoidFilled
	to.OffsetKeyX = from.OffsetKeyX
	to.OffsetKeyY = from.OffsetKeyY
	to.HeightKey = from.HeightKey
	to.WidthKey = from.WidthKey
	to.RelativeKeySize = from.RelativeKeySize
	to.MovieNbFrames = from.MovieNbFrames
	to.IsAutomaticStruts = from.IsAutomaticStruts
	to.StrutBottomJointPos = from.StrutBottomJointPos
	to.StrutTopJointPos = from.StrutTopJointPos
	to.LinkCrossSectionDiameter = from.LinkCrossSectionDiameter
	to.LinkHoleClearance = from.LinkHoleClearance
	to.LinkSnapTolerance = from.LinkSnapTolerance
	to.LinkHoleChamfer = from.LinkHoleChamfer
	to.IsLinkExportLaidFlat = from.IsLinkExportLaidFlat
	to.IsDyneemaCord = from.IsDyneemaCord
	to.CordDiameter = from.CordDiameter
	to.CordHoleClearance = from.CordHoleClearance
	to.CordHoleChamfer = from.CordHoleChamfer
	to.CordPeakDimpleDepth = from.CordPeakDimpleDepth
}

type Vase2DDiagram_WOP struct {
	// insertion point

	Name string

	Zoom float64

	IsVaseArcNodesExpanded bool

	IsVaseClampingNodesExpanded bool

	IsHiddenAxesShape bool

	IsHiddenBottomStartArcShapeGrid bool

	IsHiddenBottomEndArcShapeGrid bool

	IsHiddenBottomStackOfGrowthCurve bool

	IsHiddenShiftedLeftStackOfGrowthCurve bool

	IsHiddenShiftedLeftStackOfNormalVector bool

	IsHiddenPerpendicularVectorGridHalfway bool

	IsHiddenTopStartArcShapeGrid bool

	IsHiddenShiftedBottomTopStartArcShapeGrid bool

	IsHiddenTopMidArcVectorShapeGrid bool

	IsHiddenStartHalfwayArcShapeGrid bool

	IsHiddenTopStartHalfwayArcShapeGrid bool

	IsHiddenEndHalfwayArcShapeGrid bool

	IsHiddenTopEndHalfwayArcShapeGrid bool

	IsHiddenTopEndArcShapeGrid bool

	IsHiddenStackOfGrowthCurve bool

	IsHiddenTopStackOfGrowthCurve bool

	IsHiddenTopGrowthCurve2D bool

	IsHiddenStackOfGrowthCurve2D bool

	IsHiddenTopStackOfGrowthCurve2D bool

	IsHiddenGrowthCurve2DRibbon bool

	IsHiddenShiftedRightGrowthCurve2DRibbon bool

	IsHiddenShiftedLeftGrowthCurve2DRibbon bool

	IsHiddenStackOfGrowthCurve2DRibbon bool

	IsHiddenStackOfRotatedGrowthCurve2DRibbon bool

	IsHiddenPartiallyGrowthCurve2DRibbon bool

	IsHiddenShiftedLeftPartiallyGrowthCurve2DRibbon bool

	IsHiddenPartiallyGrowthCurve2DTrajectory bool

	IsHiddenPartiallyGrowthCurve2DTrajectoryP1P2 bool

	IsHiddenPxShape bool

	IsHiddenChosenP1P2PairShape bool

	IsHiddenKeyHoleShape bool

	IsHiddenStrutShape bool

	IsChecked bool

	ComputedPrefix string

	IsExpanded bool
}

func (from *Vase2DDiagram) GongCopyBasicFields(to *Vase2DDiagram) {
	// insertion point
	*to = *from
}

type VaseTrapezeBasePlateShape_WOP struct {
	// insertion point

	Name string
}

func (from *VaseTrapezeBasePlateShape) GongCopyBasicFields(to *VaseTrapezeBasePlateShape) {
	// insertion point
	*to = *from
}

type VaseTrapezeRingShape_WOP struct {
	// insertion point

	Name string
}

func (from *VaseTrapezeRingShape) GongCopyBasicFields(to *VaseTrapezeRingShape) {
	// insertion point
	*to = *from
}

type VerticalTorusStackShape_WOP struct {
	// insertion point

	Name string
}

func (from *VerticalTorusStackShape) GongCopyBasicFields(to *VerticalTorusStackShape) {
	// insertion point
	*to = *from
}

type VoidLamps3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *VoidLamps3DShape) GongCopyBasicFields(to *VoidLamps3DShape) {
	// insertion point
	*to = *from
}

type VolumeKey3DShape_WOP struct {
	// insertion point

	Name string
}

func (from *VolumeKey3DShape) GongCopyBasicFields(to *VolumeKey3DShape) {
	// insertion point
	*to = *from
}

// end of insertion point
