// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/stool"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/sofa"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/music"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/mirror"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/lowtable"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/clocklegacy"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/clock"
)

type FormCallbackIF = gongprobe.FormCallbackIF

type functionalStageSetFormCallback struct {
	onSave func()
}

func (cb *functionalStageSetFormCallback) OnSave() {
	if cb.onSave != nil {
		cb.onSave()
	}
}

func saveStageSet_Angle0Shape_Stage(
	inst *models.Angle0Shape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_BottomCurvePlane1Shape_Stage(
	inst *models.BottomCurvePlane1Shape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_BottomCurvePlane2Shape_Stage(
	inst *models.BottomCurvePlane2Shape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_CarvedOutBottomCurvePlane1Shape_Stage(
	inst *models.CarvedOutBottomCurvePlane1Shape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_CarvedOutTopCurvePlane1Shape_Stage(
	inst *models.CarvedOutTopCurvePlane1Shape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_CarvedOutVaseTrapezeRingShape_Stage(
	inst *models.CarvedOutVaseTrapezeRingShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_Circumference3DShape_Stage(
	inst *models.Circumference3DShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_Clock2DDiagram_Stage(
	inst *models.Clock2DDiagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Zoom":
			FormDivBasicFieldToField(&inst.Zoom, formDiv)
		case "IsHiddenAxesShape":
			FormDivBasicFieldToField(&inst.IsHiddenAxesShape, formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.PlantAbstract:Clock2DDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Clock2DDiagrams", func() []*models.PlantAbstract { return probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]() }, func(owner *models.PlantAbstract) *[]*models.Clock2DDiagram { return &owner.Clock2DDiagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_Clock3DDiagram_Stage(
	inst *models.Clock3DDiagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsHiddenClockOuterDisc3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenClockOuterDisc3DShape, formDiv)
		case "IsHiddenClockHoursDisc3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenClockHoursDisc3DShape, formDiv)
		case "IsHiddenClockMinutesDisc3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenClockMinutesDisc3DShape, formDiv)
		case "IsHiddenTiledFloor3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTiledFloor3DShape, formDiv)
		case "Rendered3DShape":
			StageSetFormDivSelectFieldToField(&inst.Rendered3DShape, probe.stageOfInterest.GetInstancesSet[*models.Rendered3DShape](), formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.PlantAbstract:Clock3DDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Clock3DDiagrams", func() []*models.PlantAbstract { return probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]() }, func(owner *models.PlantAbstract) *[]*models.Clock3DDiagram { return &owner.Clock3DDiagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_ClockLegacy3DDiagram_Stage(
	inst *models.ClockLegacy3DDiagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsHiddenClockTopCurveShape":
			FormDivBasicFieldToField(&inst.IsHiddenClockTopCurveShape, formDiv)
		case "IsHiddenTorus3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTorus3DShape, formDiv)
		case "IsHiddenSampledPoints3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenSampledPoints3DShape, formDiv)
		case "SampledPoints3DShape":
			StageSetFormDivSelectFieldToField(&inst.SampledPoints3DShape, probe.stageOfInterest.GetInstancesSet[*models.SampledPoints3DShape](), formDiv)
		case "IsHiddenTiledFloor3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTiledFloor3DShape, formDiv)
		case "Rendered3DShape":
			StageSetFormDivSelectFieldToField(&inst.Rendered3DShape, probe.stageOfInterest.GetInstancesSet[*models.Rendered3DShape](), formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.PlantAbstract:ClockLegacy3DDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ClockLegacy3DDiagrams", func() []*models.PlantAbstract { return probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]() }, func(owner *models.PlantAbstract) *[]*models.ClockLegacy3DDiagram { return &owner.ClockLegacy3DDiagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_CutLine3DShape_Stage(
	inst *models.CutLine3DShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_Leaves3DShape_Stage(
	inst *models.Leaves3DShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_Library_Stage(
	inst *models.Library,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Plants":
			FormDivSliceOfPointersToField(inst, "Plants", &inst.Plants, formDiv, probe)
		case "SubLibraries":
			FormDivSliceOfPointersToField(inst, "SubLibraries", &inst.SubLibraries, formDiv, probe)
		case "NbPixPerCharacter":
			FormDivBasicFieldToField(&inst.NbPixPerCharacter, formDiv)
		case "LogoSVGFile":
			FormDivBasicFieldToField(&inst.LogoSVGFile, formDiv)
		case "RenderingPrecision":
			StageSetFormDivEnumStringFieldToField(&inst.RenderingPrecision, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsRootLibrary":
			FormDivBasicFieldToField(&inst.IsRootLibrary, formDiv)
		case "models.Library:SubLibraries":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SubLibraries", func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.Library { return &owner.SubLibraries }, formDiv, probe)
		}
	}
}

func saveStageSet_Mirror3DDiagram_Stage(
	inst *models.Mirror3DDiagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsHiddenMirrorCore3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenMirrorCore3DShape, formDiv)
		case "IsHiddenMirrorPetals3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenMirrorPetals3DShape, formDiv)
		case "IsHiddenMirrorSupport3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenMirrorSupport3DShape, formDiv)
		case "IsHiddenTiledFloor3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTiledFloor3DShape, formDiv)
		case "Rendered3DShape":
			StageSetFormDivSelectFieldToField(&inst.Rendered3DShape, probe.stageOfInterest.GetInstancesSet[*models.Rendered3DShape](), formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.PlantAbstract:Mirror3DDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Mirror3DDiagrams", func() []*models.PlantAbstract { return probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]() }, func(owner *models.PlantAbstract) *[]*models.Mirror3DDiagram { return &owner.Mirror3DDiagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_OriginalPoints3DShape_Stage(
	inst *models.OriginalPoints3DShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_ParastichyMCurves3DShape_Stage(
	inst *models.ParastichyMCurves3DShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_ParastichyNCurves3DShape_Stage(
	inst *models.ParastichyNCurves3DShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_Plant2DDiagram_Stage(
	inst *models.Plant2DDiagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "OriginX":
			FormDivBasicFieldToField(&inst.OriginX, formDiv)
		case "OriginY":
			FormDivBasicFieldToField(&inst.OriginY, formDiv)
		case "Zoom":
			FormDivBasicFieldToField(&inst.Zoom, formDiv)
		case "IsRhombusNodesExpanded":
			FormDivBasicFieldToField(&inst.IsRhombusNodesExpanded, formDiv)
		case "IsArcNodesExpanded":
			FormDivBasicFieldToField(&inst.IsArcNodesExpanded, formDiv)
		case "IsHiddenAxesShape":
			FormDivBasicFieldToField(&inst.IsHiddenAxesShape, formDiv)
		case "IsHiddenReferenceRhombus":
			FormDivBasicFieldToField(&inst.IsHiddenReferenceRhombus, formDiv)
		case "IsHiddenPlantCircumferenceShape":
			FormDivBasicFieldToField(&inst.IsHiddenPlantCircumferenceShape, formDiv)
		case "IsHiddenGridPathShape":
			FormDivBasicFieldToField(&inst.IsHiddenGridPathShape, formDiv)
		case "IsHiddenRhombusGridShape":
			FormDivBasicFieldToField(&inst.IsHiddenRhombusGridShape, formDiv)
		case "IsHiddenExplanationTextShape":
			FormDivBasicFieldToField(&inst.IsHiddenExplanationTextShape, formDiv)
		case "IsHiddenRotatedReferenceRhombus":
			FormDivBasicFieldToField(&inst.IsHiddenRotatedReferenceRhombus, formDiv)
		case "IsHiddenRotatedPlantCircumferenceShape":
			FormDivBasicFieldToField(&inst.IsHiddenRotatedPlantCircumferenceShape, formDiv)
		case "IsHiddenRotatedGridPathShape":
			FormDivBasicFieldToField(&inst.IsHiddenRotatedGridPathShape, formDiv)
		case "IsHiddenRotatedRhombusGridShape":
			FormDivBasicFieldToField(&inst.IsHiddenRotatedRhombusGridShape, formDiv)
		case "IsHiddenGrowthPathRhombusGridShape":
			FormDivBasicFieldToField(&inst.IsHiddenGrowthPathRhombusGridShape, formDiv)
		case "IsHiddenGrowthVectorShape":
			FormDivBasicFieldToField(&inst.IsHiddenGrowthVectorShape, formDiv)
		case "IsHiddenPerpendicularVectorGrid":
			FormDivBasicFieldToField(&inst.IsHiddenPerpendicularVectorGrid, formDiv)
		case "IsHiddenBaseVectorShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenBaseVectorShapeGrid, formDiv)
		case "IsHiddenArcNormalVectorShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenArcNormalVectorShapeGrid, formDiv)
		case "IsHiddenStartArcShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenStartArcShapeGrid, formDiv)
		case "IsHiddenMidArcVectorShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenMidArcVectorShapeGrid, formDiv)
		case "IsHiddenEndArcShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenEndArcShapeGrid, formDiv)
		case "IsHiddenGrowthCurve2D":
			FormDivBasicFieldToField(&inst.IsHiddenGrowthCurve2D, formDiv)
		case "IsHiddenStackOfGrowthCurve2DByGrowthVector":
			FormDivBasicFieldToField(&inst.IsHiddenStackOfGrowthCurve2DByGrowthVector, formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.PlantAbstract:Plant2DDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Plant2DDiagrams", func() []*models.PlantAbstract { return probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]() }, func(owner *models.PlantAbstract) *[]*models.Plant2DDiagram { return &owner.Plant2DDiagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_Plant3DDiagram_Stage(
	inst *models.Plant3DDiagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsHiddenStemCylinder3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenStemCylinder3DShape, formDiv)
		case "StemCylinder3DShape":
			StageSetFormDivSelectFieldToField(&inst.StemCylinder3DShape, probe.stageOfInterest.GetInstancesSet[*models.StemCylinder3DShape](), formDiv)
		case "IsHiddenParastichyNCurves3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenParastichyNCurves3DShape, formDiv)
		case "ParastichyNCurves3DShape":
			StageSetFormDivSelectFieldToField(&inst.ParastichyNCurves3DShape, probe.stageOfInterest.GetInstancesSet[*models.ParastichyNCurves3DShape](), formDiv)
		case "IsHiddenParastichyMCurves3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenParastichyMCurves3DShape, formDiv)
		case "ParastichyMCurves3DShape":
			StageSetFormDivSelectFieldToField(&inst.ParastichyMCurves3DShape, probe.stageOfInterest.GetInstancesSet[*models.ParastichyMCurves3DShape](), formDiv)
		case "IsHiddenCutLine3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenCutLine3DShape, formDiv)
		case "CutLine3DShape":
			StageSetFormDivSelectFieldToField(&inst.CutLine3DShape, probe.stageOfInterest.GetInstancesSet[*models.CutLine3DShape](), formDiv)
		case "IsHiddenCircumference3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenCircumference3DShape, formDiv)
		case "Circumference3DShape":
			StageSetFormDivSelectFieldToField(&inst.Circumference3DShape, probe.stageOfInterest.GetInstancesSet[*models.Circumference3DShape](), formDiv)
		case "IsHiddenTiledFloor3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTiledFloor3DShape, formDiv)
		case "IsHiddenLeaves3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenLeaves3DShape, formDiv)
		case "Leaves3DShape":
			StageSetFormDivSelectFieldToField(&inst.Leaves3DShape, probe.stageOfInterest.GetInstancesSet[*models.Leaves3DShape](), formDiv)
		case "Rendered3DShape":
			StageSetFormDivSelectFieldToField(&inst.Rendered3DShape, probe.stageOfInterest.GetInstancesSet[*models.Rendered3DShape](), formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.PlantAbstract:Plant3DDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Plant3DDiagrams", func() []*models.PlantAbstract { return probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]() }, func(owner *models.PlantAbstract) *[]*models.Plant3DDiagram { return &owner.Plant3DDiagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_PlantAbstract_Stage(
	inst *models.PlantAbstract,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "N":
			FormDivBasicFieldToField(&inst.N, formDiv)
		case "M":
			FormDivBasicFieldToField(&inst.M, formDiv)
		case "StackHeight":
			FormDivBasicFieldToField(&inst.StackHeight, formDiv)
		case "RhombusInsideAngle":
			FormDivBasicFieldToField(&inst.RhombusInsideAngle, formDiv)
		case "RhombusSideLength":
			FormDivBasicFieldToField(&inst.RhombusSideLength, formDiv)
		case "PlantType":
			StageSetFormDivEnumStringFieldToField(&inst.PlantType, formDiv)
		case "TubeVaseAbstract":
			StageSetFormDivSelectFieldToField(&inst.TubeVaseAbstract, probe.stageOfInterest.GetInstancesSet[*models.TubeVaseAbstract](), formDiv)
		case "StoolAbstract":
			StageSetFormDivSelectFieldToField(&inst.StoolAbstract, probe.stageOfInterest.StoolStage.GetInstancesSet[*stool.StoolAbstract](), formDiv)
		case "ClockLegacyAbstract":
			StageSetFormDivSelectFieldToField(&inst.ClockLegacyAbstract, probe.stageOfInterest.ClocklegacyStage.GetInstancesSet[*clocklegacy.ClockLegacyAbstract](), formDiv)
		case "ClockAbstract":
			StageSetFormDivSelectFieldToField(&inst.ClockAbstract, probe.stageOfInterest.ClockStage.GetInstancesSet[*clock.ClockAbstract](), formDiv)
		case "MirrorAbstract":
			StageSetFormDivSelectFieldToField(&inst.MirrorAbstract, probe.stageOfInterest.MirrorStage.GetInstancesSet[*mirror.MirrorAbstract](), formDiv)
		case "TableAbstract":
			StageSetFormDivSelectFieldToField(&inst.TableAbstract, probe.stageOfInterest.LowtableStage.GetInstancesSet[*lowtable.TableAbstract](), formDiv)
		case "SofaAbstract":
			StageSetFormDivSelectFieldToField(&inst.SofaAbstract, probe.stageOfInterest.SofaStage.GetInstancesSet[*sofa.SofaAbstract](), formDiv)
		case "MusicAbstract":
			StageSetFormDivSelectFieldToField(&inst.MusicAbstract, probe.stageOfInterest.MusicStage.GetInstancesSet[*music.MusicAbstract](), formDiv)
		case "CurrentView":
			StageSetFormDivEnumStringFieldToField(&inst.CurrentView, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsSelected":
			FormDivBasicFieldToField(&inst.IsSelected, formDiv)
		case "IsPlant2DDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsPlant2DDiagramsNodeExpanded, formDiv)
		case "Plant2DDiagrams":
			FormDivSliceOfPointersToField(inst, "Plant2DDiagrams", &inst.Plant2DDiagrams, formDiv, probe)
		case "IsPlant3DDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsPlant3DDiagramsNodeExpanded, formDiv)
		case "Plant3DDiagrams":
			FormDivSliceOfPointersToField(inst, "Plant3DDiagrams", &inst.Plant3DDiagrams, formDiv, probe)
		case "IsVase2DDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsVase2DDiagramsNodeExpanded, formDiv)
		case "Vase2DDiagrams":
			FormDivSliceOfPointersToField(inst, "Vase2DDiagrams", &inst.Vase2DDiagrams, formDiv, probe)
		case "IsTubeVase3DDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsTubeVase3DDiagramsNodeExpanded, formDiv)
		case "TubeVase3DDiagrams":
			FormDivSliceOfPointersToField(inst, "TubeVase3DDiagrams", &inst.TubeVase3DDiagrams, formDiv, probe)
		case "IsStool2DDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsStool2DDiagramsNodeExpanded, formDiv)
		case "Stool2DDiagrams":
			FormDivSliceOfPointersToField(inst, "Stool2DDiagrams", &inst.Stool2DDiagrams, formDiv, probe)
		case "IsStool3DDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsStool3DDiagramsNodeExpanded, formDiv)
		case "Stool3DDiagrams":
			FormDivSliceOfPointersToField(inst, "Stool3DDiagrams", &inst.Stool3DDiagrams, formDiv, probe)
		case "IsClockLegacy3DDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsClockLegacy3DDiagramsNodeExpanded, formDiv)
		case "ClockLegacy3DDiagrams":
			FormDivSliceOfPointersToField(inst, "ClockLegacy3DDiagrams", &inst.ClockLegacy3DDiagrams, formDiv, probe)
		case "IsClock2DDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsClock2DDiagramsNodeExpanded, formDiv)
		case "Clock2DDiagrams":
			FormDivSliceOfPointersToField(inst, "Clock2DDiagrams", &inst.Clock2DDiagrams, formDiv, probe)
		case "IsClock3DDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsClock3DDiagramsNodeExpanded, formDiv)
		case "Clock3DDiagrams":
			FormDivSliceOfPointersToField(inst, "Clock3DDiagrams", &inst.Clock3DDiagrams, formDiv, probe)
		case "IsMirror3DDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsMirror3DDiagramsNodeExpanded, formDiv)
		case "Mirror3DDiagrams":
			FormDivSliceOfPointersToField(inst, "Mirror3DDiagrams", &inst.Mirror3DDiagrams, formDiv, probe)
		case "IsTable3DDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsTable3DDiagramsNodeExpanded, formDiv)
		case "Table3DDiagrams":
			FormDivSliceOfPointersToField(inst, "Table3DDiagrams", &inst.Table3DDiagrams, formDiv, probe)
		case "IsSofa3DDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSofa3DDiagramsNodeExpanded, formDiv)
		case "Sofa3DDiagrams":
			FormDivSliceOfPointersToField(inst, "Sofa3DDiagrams", &inst.Sofa3DDiagrams, formDiv, probe)
		case "models.Library:Plants":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Plants", func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.PlantAbstract { return &owner.Plants }, formDiv, probe)
		}
	}
}

func saveStageSet_Rendered3DShape_Stage(
	inst *models.Rendered3DShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ViewX":
			FormDivBasicFieldToField(&inst.ViewX, formDiv)
		case "ViewY":
			FormDivBasicFieldToField(&inst.ViewY, formDiv)
		case "ViewZ":
			FormDivBasicFieldToField(&inst.ViewZ, formDiv)
		case "TargetX":
			FormDivBasicFieldToField(&inst.TargetX, formDiv)
		case "TargetY":
			FormDivBasicFieldToField(&inst.TargetY, formDiv)
		case "TargetZ":
			FormDivBasicFieldToField(&inst.TargetZ, formDiv)
		case "Fov":
			FormDivBasicFieldToField(&inst.Fov, formDiv)
		}
	}
}

func saveStageSet_SampledPoints3DShape_Stage(
	inst *models.SampledPoints3DShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_Sofa3DDiagram_Stage(
	inst *models.Sofa3DDiagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsHiddenSofaBody3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenSofaBody3DShape, formDiv)
		case "IsHiddenSofaSpectatorRays3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenSofaSpectatorRays3DShape, formDiv)
		case "IsHiddenSofaClassicalWireframe3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenSofaClassicalWireframe3DShape, formDiv)
		case "IsHiddenTiledFloor3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTiledFloor3DShape, formDiv)
		case "Rendered3DShape":
			StageSetFormDivSelectFieldToField(&inst.Rendered3DShape, probe.stageOfInterest.GetInstancesSet[*models.Rendered3DShape](), formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.PlantAbstract:Sofa3DDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Sofa3DDiagrams", func() []*models.PlantAbstract { return probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]() }, func(owner *models.PlantAbstract) *[]*models.Sofa3DDiagram { return &owner.Sofa3DDiagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_StackOfRotatedCarvedOutVaseTrapezeRingsShape_Stage(
	inst *models.StackOfRotatedCarvedOutVaseTrapezeRingsShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_StemCylinder3DShape_Stage(
	inst *models.StemCylinder3DShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Transparency":
			FormDivBasicFieldToField(&inst.Transparency, formDiv)
		}
	}
}

func saveStageSet_Stool2DDiagram_Stage(
	inst *models.Stool2DDiagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Zoom":
			FormDivBasicFieldToField(&inst.Zoom, formDiv)
		case "IsHiddenAxesShape":
			FormDivBasicFieldToField(&inst.IsHiddenAxesShape, formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.PlantAbstract:Stool2DDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Stool2DDiagrams", func() []*models.PlantAbstract { return probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]() }, func(owner *models.PlantAbstract) *[]*models.Stool2DDiagram { return &owner.Stool2DDiagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_Stool3DDiagram_Stage(
	inst *models.Stool3DDiagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsHiddenSeatTopCurveShape":
			FormDivBasicFieldToField(&inst.IsHiddenSeatTopCurveShape, formDiv)
		case "IsHiddenRotatedSeatTopCurveShape":
			FormDivBasicFieldToField(&inst.IsHiddenRotatedSeatTopCurveShape, formDiv)
		case "IsHiddenSeatBottomCurveShape":
			FormDivBasicFieldToField(&inst.IsHiddenSeatBottomCurveShape, formDiv)
		case "IsHiddenRotatedSeatBottomCurveShape":
			FormDivBasicFieldToField(&inst.IsHiddenRotatedSeatBottomCurveShape, formDiv)
		case "IsHiddenTorus3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTorus3DShape, formDiv)
		case "IsHiddenRotatedTorusShape":
			FormDivBasicFieldToField(&inst.IsHiddenRotatedTorusShape, formDiv)
		case "IsHiddenSampledPoints3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenSampledPoints3DShape, formDiv)
		case "SampledPoints3DShape":
			StageSetFormDivSelectFieldToField(&inst.SampledPoints3DShape, probe.stageOfInterest.GetInstancesSet[*models.SampledPoints3DShape](), formDiv)
		case "IsHiddenRotatedSampledPoints3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenRotatedSampledPoints3DShape, formDiv)
		case "IsHiddenEyeSampledPoints3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenEyeSampledPoints3DShape, formDiv)
		case "IsHiddenEyeCornersSampledPoints3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenEyeCornersSampledPoints3DShape, formDiv)
		case "IsHiddenEye3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenEye3DShape, formDiv)
		case "IsHiddenEyeSeatBottomCurveShape":
			FormDivBasicFieldToField(&inst.IsHiddenEyeSeatBottomCurveShape, formDiv)
		case "IsHiddenEyeStoolBottomCurveShape":
			FormDivBasicFieldToField(&inst.IsHiddenEyeStoolBottomCurveShape, formDiv)
		case "IsHiddenSeat3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenSeat3DShape, formDiv)
		case "IsHiddenEyeVolume3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenEyeVolume3DShape, formDiv)
		case "IsHiddenSeatAndLegs3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenSeatAndLegs3DShape, formDiv)
		case "IsHiddenRotatedSeatAndLegs3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenRotatedSeatAndLegs3DShape, formDiv)
		case "IsHiddenCarvingTetons3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenCarvingTetons3DShape, formDiv)
		case "IsHiddenCarvingTrunk3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenCarvingTrunk3DShape, formDiv)
		case "IsHiddenTiledFloor3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTiledFloor3DShape, formDiv)
		case "Rendered3DShape":
			StageSetFormDivSelectFieldToField(&inst.Rendered3DShape, probe.stageOfInterest.GetInstancesSet[*models.Rendered3DShape](), formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.PlantAbstract:Stool3DDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Stool3DDiagrams", func() []*models.PlantAbstract { return probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]() }, func(owner *models.PlantAbstract) *[]*models.Stool3DDiagram { return &owner.Stool3DDiagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_Table3DDiagram_Stage(
	inst *models.Table3DDiagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsHiddenTableInner3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTableInner3DShape, formDiv)
		case "IsHiddenTableExtensions3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTableExtensions3DShape, formDiv)
		case "IsHiddenTableLegs3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTableLegs3DShape, formDiv)
		case "IsHiddenTiledFloor3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTiledFloor3DShape, formDiv)
		case "Rendered3DShape":
			StageSetFormDivSelectFieldToField(&inst.Rendered3DShape, probe.stageOfInterest.GetInstancesSet[*models.Rendered3DShape](), formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.PlantAbstract:Table3DDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Table3DDiagrams", func() []*models.PlantAbstract { return probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]() }, func(owner *models.PlantAbstract) *[]*models.Table3DDiagram { return &owner.Table3DDiagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_TopCurvePlane1Shape_Stage(
	inst *models.TopCurvePlane1Shape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_TopCurvePlane2Shape_Stage(
	inst *models.TopCurvePlane2Shape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_TubeVase3DDiagram_Stage(
	inst *models.TubeVase3DDiagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsHiddenStackOfPartiallyRotatedGrowthCurve2DRibbon":
			FormDivBasicFieldToField(&inst.IsHiddenStackOfPartiallyRotatedGrowthCurve2DRibbon, formDiv)
		case "IsHiddenTorusStackShape":
			FormDivBasicFieldToField(&inst.IsHiddenTorusStackShape, formDiv)
		case "IsHiddenVerticalTorusStackShape":
			FormDivBasicFieldToField(&inst.IsHiddenVerticalTorusStackShape, formDiv)
		case "IsHiddenPartiallyRotatedTorusShape":
			FormDivBasicFieldToField(&inst.IsHiddenPartiallyRotatedTorusShape, formDiv)
		case "IsHiddenStackOfPartiallyRotatedTorusShape":
			FormDivBasicFieldToField(&inst.IsHiddenStackOfPartiallyRotatedTorusShape, formDiv)
		case "IsHiddenPointsAndLines3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenPointsAndLines3DShape, formDiv)
		case "IsHiddenKeyHole3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenKeyHole3DShape, formDiv)
		case "IsHiddenKey3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenKey3DShape, formDiv)
		case "IsHiddenVolumeKey3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenVolumeKey3DShape, formDiv)
		case "IsHiddenTorusEdge3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTorusEdge3DShape, formDiv)
		case "IsHiddenSampledPoints3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenSampledPoints3DShape, formDiv)
		case "IsHiddenOriginalPoints3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenOriginalPoints3DShape, formDiv)
		case "IsHiddenAngle0Shape":
			FormDivBasicFieldToField(&inst.IsHiddenAngle0Shape, formDiv)
		case "IsHiddenTiledFloor3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenTiledFloor3DShape, formDiv)
		case "IsHiddenTopCurvePlane1Shape":
			FormDivBasicFieldToField(&inst.IsHiddenTopCurvePlane1Shape, formDiv)
		case "IsHiddenBottomCurvePlane1Shape":
			FormDivBasicFieldToField(&inst.IsHiddenBottomCurvePlane1Shape, formDiv)
		case "IsHiddenTopCurvePlane2Shape":
			FormDivBasicFieldToField(&inst.IsHiddenTopCurvePlane2Shape, formDiv)
		case "IsHiddenBottomCurvePlane2Shape":
			FormDivBasicFieldToField(&inst.IsHiddenBottomCurvePlane2Shape, formDiv)
		case "IsHiddenCarvedOutTopCurvePlane1Shape":
			FormDivBasicFieldToField(&inst.IsHiddenCarvedOutTopCurvePlane1Shape, formDiv)
		case "IsHiddenCarvedOutBottomCurvePlane1Shape":
			FormDivBasicFieldToField(&inst.IsHiddenCarvedOutBottomCurvePlane1Shape, formDiv)
		case "IsHiddenVaseTrapezeRingShape":
			FormDivBasicFieldToField(&inst.IsHiddenVaseTrapezeRingShape, formDiv)
		case "IsHiddenCarvedOutVaseTrapezeRingShape":
			FormDivBasicFieldToField(&inst.IsHiddenCarvedOutVaseTrapezeRingShape, formDiv)
		case "IsHiddenStackOfRotatedCarvedOutVaseTrapezeRingsShape":
			FormDivBasicFieldToField(&inst.IsHiddenStackOfRotatedCarvedOutVaseTrapezeRingsShape, formDiv)
		case "IsHiddenVaseTrapezeBasePlateShape":
			FormDivBasicFieldToField(&inst.IsHiddenVaseTrapezeBasePlateShape, formDiv)
		case "IsHiddenVoidLamps3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenVoidLamps3DShape, formDiv)
		case "IsHiddenStruts3DShape":
			FormDivBasicFieldToField(&inst.IsHiddenStruts3DShape, formDiv)
		case "AmbientLightLevel":
			FormDivBasicFieldToField(&inst.AmbientLightLevel, formDiv)
		case "IsCutoffEnabled":
			FormDivBasicFieldToField(&inst.IsCutoffEnabled, formDiv)
		case "IsCutoffHelperVisible":
			FormDivBasicFieldToField(&inst.IsCutoffHelperVisible, formDiv)
		case "IsCutoffFlipped":
			FormDivBasicFieldToField(&inst.IsCutoffFlipped, formDiv)
		case "CutoffAxis":
			StageSetFormDivEnumStringFieldToField(&inst.CutoffAxis, formDiv)
		case "CutoffOffset":
			FormDivBasicFieldToField(&inst.CutoffOffset, formDiv)
		case "Rendered3DShape":
			StageSetFormDivSelectFieldToField(&inst.Rendered3DShape, probe.stageOfInterest.GetInstancesSet[*models.Rendered3DShape](), formDiv)
		case "SampledPoints3DShape":
			StageSetFormDivSelectFieldToField(&inst.SampledPoints3DShape, probe.stageOfInterest.GetInstancesSet[*models.SampledPoints3DShape](), formDiv)
		case "OriginalPoints3DShape":
			StageSetFormDivSelectFieldToField(&inst.OriginalPoints3DShape, probe.stageOfInterest.GetInstancesSet[*models.OriginalPoints3DShape](), formDiv)
		case "Angle0Shape":
			StageSetFormDivSelectFieldToField(&inst.Angle0Shape, probe.stageOfInterest.GetInstancesSet[*models.Angle0Shape](), formDiv)
		case "TopCurvePlane1Shape":
			StageSetFormDivSelectFieldToField(&inst.TopCurvePlane1Shape, probe.stageOfInterest.GetInstancesSet[*models.TopCurvePlane1Shape](), formDiv)
		case "BottomCurvePlane1Shape":
			StageSetFormDivSelectFieldToField(&inst.BottomCurvePlane1Shape, probe.stageOfInterest.GetInstancesSet[*models.BottomCurvePlane1Shape](), formDiv)
		case "TopCurvePlane2Shape":
			StageSetFormDivSelectFieldToField(&inst.TopCurvePlane2Shape, probe.stageOfInterest.GetInstancesSet[*models.TopCurvePlane2Shape](), formDiv)
		case "BottomCurvePlane2Shape":
			StageSetFormDivSelectFieldToField(&inst.BottomCurvePlane2Shape, probe.stageOfInterest.GetInstancesSet[*models.BottomCurvePlane2Shape](), formDiv)
		case "CarvedOutTopCurvePlane1Shape":
			StageSetFormDivSelectFieldToField(&inst.CarvedOutTopCurvePlane1Shape, probe.stageOfInterest.GetInstancesSet[*models.CarvedOutTopCurvePlane1Shape](), formDiv)
		case "CarvedOutBottomCurvePlane1Shape":
			StageSetFormDivSelectFieldToField(&inst.CarvedOutBottomCurvePlane1Shape, probe.stageOfInterest.GetInstancesSet[*models.CarvedOutBottomCurvePlane1Shape](), formDiv)
		case "VaseTrapezeRingShape":
			StageSetFormDivSelectFieldToField(&inst.VaseTrapezeRingShape, probe.stageOfInterest.GetInstancesSet[*models.VaseTrapezeRingShape](), formDiv)
		case "CarvedOutVaseTrapezeRingShape":
			StageSetFormDivSelectFieldToField(&inst.CarvedOutVaseTrapezeRingShape, probe.stageOfInterest.GetInstancesSet[*models.CarvedOutVaseTrapezeRingShape](), formDiv)
		case "StackOfRotatedCarvedOutVaseTrapezeRingsShape":
			StageSetFormDivSelectFieldToField(&inst.StackOfRotatedCarvedOutVaseTrapezeRingsShape, probe.stageOfInterest.GetInstancesSet[*models.StackOfRotatedCarvedOutVaseTrapezeRingsShape](), formDiv)
		case "VaseTrapezeBasePlateShape":
			StageSetFormDivSelectFieldToField(&inst.VaseTrapezeBasePlateShape, probe.stageOfInterest.GetInstancesSet[*models.VaseTrapezeBasePlateShape](), formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.PlantAbstract:TubeVase3DDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TubeVase3DDiagrams", func() []*models.PlantAbstract { return probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]() }, func(owner *models.PlantAbstract) *[]*models.TubeVase3DDiagram { return &owner.TubeVase3DDiagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_TubeVaseAbstract_Stage(
	inst *models.TubeVaseAbstract,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Z_Ribbon":
			FormDivBasicFieldToField(&inst.Z_Ribbon, formDiv)
		case "RibbonVerticalScale":
			FormDivBasicFieldToField(&inst.RibbonVerticalScale, formDiv)
		case "TopPlaneHeight":
			FormDivBasicFieldToField(&inst.TopPlaneHeight, formDiv)
		case "BottomPlaneHeight":
			FormDivBasicFieldToField(&inst.BottomPlaneHeight, formDiv)
		case "BaseRingBottomPlaneHeight":
			FormDivBasicFieldToField(&inst.BaseRingBottomPlaneHeight, formDiv)
		case "ProjectionAngle":
			FormDivBasicFieldToField(&inst.ProjectionAngle, formDiv)
		case "BasePlateHeight":
			FormDivBasicFieldToField(&inst.BasePlateHeight, formDiv)
		case "CarvedOutTopRingsParameter":
			FormDivBasicFieldToField(&inst.CarvedOutTopRingsParameter, formDiv)
		case "BulbousStartTangentMagnitude":
			FormDivBasicFieldToField(&inst.BulbousStartTangentMagnitude, formDiv)
		case "BulbousEndAngle":
			FormDivBasicFieldToField(&inst.BulbousEndAngle, formDiv)
		case "BulbousEndTangentMagnitude":
			FormDivBasicFieldToField(&inst.BulbousEndTangentMagnitude, formDiv)
		case "HasConstantThickness":
			FormDivBasicFieldToField(&inst.HasConstantThickness, formDiv)
		case "HasRingBottom":
			FormDivBasicFieldToField(&inst.HasRingBottom, formDiv)
		case "HasCurvedWall":
			FormDivBasicFieldToField(&inst.HasCurvedWall, formDiv)
		case "WallCurvature":
			FormDivBasicFieldToField(&inst.WallCurvature, formDiv)
		case "HasLip":
			FormDivBasicFieldToField(&inst.HasLip, formDiv)
		case "IsSteppedLip":
			FormDivBasicFieldToField(&inst.IsSteppedLip, formDiv)
		case "LipHeight":
			FormDivBasicFieldToField(&inst.LipHeight, formDiv)
		case "LipWidth":
			FormDivBasicFieldToField(&inst.LipWidth, formDiv)
		case "HasFillLevelLine":
			FormDivBasicFieldToField(&inst.HasFillLevelLine, formDiv)
		case "HasDrainageHole":
			FormDivBasicFieldToField(&inst.HasDrainageHole, formDiv)
		case "DrainageHoleRadius":
			FormDivBasicFieldToField(&inst.DrainageHoleRadius, formDiv)
		case "HasFootRim":
			FormDivBasicFieldToField(&inst.HasFootRim, formDiv)
		case "FootRimHeight":
			FormDivBasicFieldToField(&inst.FootRimHeight, formDiv)
		case "FootRimWidth":
			FormDivBasicFieldToField(&inst.FootRimWidth, formDiv)
		case "RelativeVerticalThickness":
			FormDivBasicFieldToField(&inst.RelativeVerticalThickness, formDiv)
		case "HasVariableVerticalThickness":
			FormDivBasicFieldToField(&inst.HasVariableVerticalThickness, formDiv)
		case "VerticalThicknessVariation":
			FormDivBasicFieldToField(&inst.VerticalThicknessVariation, formDiv)
		case "VerticalThicknessRandomSeed":
			FormDivBasicFieldToField(&inst.VerticalThicknessRandomSeed, formDiv)
		case "RelativeRadialThickness":
			FormDivBasicFieldToField(&inst.RelativeRadialThickness, formDiv)
		case "RelativeCuttedStackFloorHeight":
			FormDivBasicFieldToField(&inst.RelativeCuttedStackFloorHeight, formDiv)
		case "RelativeRotatedTorusSeparation":
			FormDivBasicFieldToField(&inst.RelativeRotatedTorusSeparation, formDiv)
		case "RotationRatio":
			FormDivBasicFieldToField(&inst.RotationRatio, formDiv)
		case "RadialRepetitions":
			FormDivBasicFieldToField(&inst.RadialRepetitions, formDiv)
		case "Transparency":
			FormDivBasicFieldToField(&inst.Transparency, formDiv)
		case "ColorCombination":
			FormDivBasicFieldToField(&inst.ColorCombination, formDiv)
		case "VoidLampIntensity":
			FormDivBasicFieldToField(&inst.VoidLampIntensity, formDiv)
		case "VoidLampDiameter":
			FormDivBasicFieldToField(&inst.VoidLampDiameter, formDiv)
		case "RelativeTrajectoryOffsetX":
			FormDivBasicFieldToField(&inst.RelativeTrajectoryOffsetX, formDiv)
		case "RelativeTrajectoryOffsetY":
			FormDivBasicFieldToField(&inst.RelativeTrajectoryOffsetY, formDiv)
		case "NbStepP1P2":
			FormDivBasicFieldToField(&inst.NbStepP1P2, formDiv)
		case "ChosenStep":
			FormDivBasicFieldToField(&inst.ChosenStep, formDiv)
		case "RelativeHorizontalRingsHeight":
			FormDivBasicFieldToField(&inst.RelativeHorizontalRingsHeight, formDiv)
		case "IsTopBottomRingsVoidFilled":
			FormDivBasicFieldToField(&inst.IsTopBottomRingsVoidFilled, formDiv)
		case "OffsetKeyX":
			FormDivBasicFieldToField(&inst.OffsetKeyX, formDiv)
		case "OffsetKeyY":
			FormDivBasicFieldToField(&inst.OffsetKeyY, formDiv)
		case "HeightKey":
			FormDivBasicFieldToField(&inst.HeightKey, formDiv)
		case "WidthKey":
			FormDivBasicFieldToField(&inst.WidthKey, formDiv)
		case "RelativeKeySize":
			FormDivBasicFieldToField(&inst.RelativeKeySize, formDiv)
		case "MovieNbFrames":
			FormDivBasicFieldToField(&inst.MovieNbFrames, formDiv)
		case "IsAutomaticStruts":
			FormDivBasicFieldToField(&inst.IsAutomaticStruts, formDiv)
		case "StrutBottomJointPos":
			FormDivBasicFieldToField(&inst.StrutBottomJointPos, formDiv)
		case "StrutTopJointPos":
			FormDivBasicFieldToField(&inst.StrutTopJointPos, formDiv)
		case "LinkCrossSectionDiameter":
			FormDivBasicFieldToField(&inst.LinkCrossSectionDiameter, formDiv)
		case "LinkHoleClearance":
			FormDivBasicFieldToField(&inst.LinkHoleClearance, formDiv)
		case "LinkSnapTolerance":
			FormDivBasicFieldToField(&inst.LinkSnapTolerance, formDiv)
		case "LinkHoleChamfer":
			FormDivBasicFieldToField(&inst.LinkHoleChamfer, formDiv)
		case "IsLinkExportLaidFlat":
			FormDivBasicFieldToField(&inst.IsLinkExportLaidFlat, formDiv)
		case "IsDyneemaCord":
			FormDivBasicFieldToField(&inst.IsDyneemaCord, formDiv)
		case "CordDiameter":
			FormDivBasicFieldToField(&inst.CordDiameter, formDiv)
		case "CordHoleClearance":
			FormDivBasicFieldToField(&inst.CordHoleClearance, formDiv)
		case "CordHoleChamfer":
			FormDivBasicFieldToField(&inst.CordHoleChamfer, formDiv)
		case "CordPeakDimpleDepth":
			FormDivBasicFieldToField(&inst.CordPeakDimpleDepth, formDiv)
		}
	}
}

func saveStageSet_Vase2DDiagram_Stage(
	inst *models.Vase2DDiagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Zoom":
			FormDivBasicFieldToField(&inst.Zoom, formDiv)
		case "IsVaseArcNodesExpanded":
			FormDivBasicFieldToField(&inst.IsVaseArcNodesExpanded, formDiv)
		case "IsVaseClampingNodesExpanded":
			FormDivBasicFieldToField(&inst.IsVaseClampingNodesExpanded, formDiv)
		case "IsHiddenAxesShape":
			FormDivBasicFieldToField(&inst.IsHiddenAxesShape, formDiv)
		case "IsHiddenBottomStartArcShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenBottomStartArcShapeGrid, formDiv)
		case "IsHiddenBottomEndArcShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenBottomEndArcShapeGrid, formDiv)
		case "IsHiddenBottomStackOfGrowthCurve":
			FormDivBasicFieldToField(&inst.IsHiddenBottomStackOfGrowthCurve, formDiv)
		case "IsHiddenShiftedLeftStackOfGrowthCurve":
			FormDivBasicFieldToField(&inst.IsHiddenShiftedLeftStackOfGrowthCurve, formDiv)
		case "IsHiddenShiftedLeftStackOfNormalVector":
			FormDivBasicFieldToField(&inst.IsHiddenShiftedLeftStackOfNormalVector, formDiv)
		case "IsHiddenPerpendicularVectorGridHalfway":
			FormDivBasicFieldToField(&inst.IsHiddenPerpendicularVectorGridHalfway, formDiv)
		case "IsHiddenTopStartArcShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenTopStartArcShapeGrid, formDiv)
		case "IsHiddenShiftedBottomTopStartArcShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenShiftedBottomTopStartArcShapeGrid, formDiv)
		case "IsHiddenTopMidArcVectorShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenTopMidArcVectorShapeGrid, formDiv)
		case "IsHiddenStartHalfwayArcShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenStartHalfwayArcShapeGrid, formDiv)
		case "IsHiddenTopStartHalfwayArcShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenTopStartHalfwayArcShapeGrid, formDiv)
		case "IsHiddenEndHalfwayArcShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenEndHalfwayArcShapeGrid, formDiv)
		case "IsHiddenTopEndHalfwayArcShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenTopEndHalfwayArcShapeGrid, formDiv)
		case "IsHiddenTopEndArcShapeGrid":
			FormDivBasicFieldToField(&inst.IsHiddenTopEndArcShapeGrid, formDiv)
		case "IsHiddenStackOfGrowthCurve":
			FormDivBasicFieldToField(&inst.IsHiddenStackOfGrowthCurve, formDiv)
		case "IsHiddenTopStackOfGrowthCurve":
			FormDivBasicFieldToField(&inst.IsHiddenTopStackOfGrowthCurve, formDiv)
		case "IsHiddenTopGrowthCurve2D":
			FormDivBasicFieldToField(&inst.IsHiddenTopGrowthCurve2D, formDiv)
		case "IsHiddenStackOfGrowthCurve2D":
			FormDivBasicFieldToField(&inst.IsHiddenStackOfGrowthCurve2D, formDiv)
		case "IsHiddenTopStackOfGrowthCurve2D":
			FormDivBasicFieldToField(&inst.IsHiddenTopStackOfGrowthCurve2D, formDiv)
		case "IsHiddenGrowthCurve2DRibbon":
			FormDivBasicFieldToField(&inst.IsHiddenGrowthCurve2DRibbon, formDiv)
		case "IsHiddenShiftedRightGrowthCurve2DRibbon":
			FormDivBasicFieldToField(&inst.IsHiddenShiftedRightGrowthCurve2DRibbon, formDiv)
		case "IsHiddenShiftedLeftGrowthCurve2DRibbon":
			FormDivBasicFieldToField(&inst.IsHiddenShiftedLeftGrowthCurve2DRibbon, formDiv)
		case "IsHiddenStackOfGrowthCurve2DRibbon":
			FormDivBasicFieldToField(&inst.IsHiddenStackOfGrowthCurve2DRibbon, formDiv)
		case "IsHiddenStackOfRotatedGrowthCurve2DRibbon":
			FormDivBasicFieldToField(&inst.IsHiddenStackOfRotatedGrowthCurve2DRibbon, formDiv)
		case "IsHiddenPartiallyGrowthCurve2DRibbon":
			FormDivBasicFieldToField(&inst.IsHiddenPartiallyGrowthCurve2DRibbon, formDiv)
		case "IsHiddenShiftedLeftPartiallyGrowthCurve2DRibbon":
			FormDivBasicFieldToField(&inst.IsHiddenShiftedLeftPartiallyGrowthCurve2DRibbon, formDiv)
		case "IsHiddenPartiallyGrowthCurve2DTrajectory":
			FormDivBasicFieldToField(&inst.IsHiddenPartiallyGrowthCurve2DTrajectory, formDiv)
		case "IsHiddenPartiallyGrowthCurve2DTrajectoryP1P2":
			FormDivBasicFieldToField(&inst.IsHiddenPartiallyGrowthCurve2DTrajectoryP1P2, formDiv)
		case "IsHiddenPxShape":
			FormDivBasicFieldToField(&inst.IsHiddenPxShape, formDiv)
		case "IsHiddenChosenP1P2PairShape":
			FormDivBasicFieldToField(&inst.IsHiddenChosenP1P2PairShape, formDiv)
		case "IsHiddenKeyHoleShape":
			FormDivBasicFieldToField(&inst.IsHiddenKeyHoleShape, formDiv)
		case "IsHiddenStrutShape":
			FormDivBasicFieldToField(&inst.IsHiddenStrutShape, formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.PlantAbstract:Vase2DDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Vase2DDiagrams", func() []*models.PlantAbstract { return probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]() }, func(owner *models.PlantAbstract) *[]*models.Vase2DDiagram { return &owner.Vase2DDiagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_VaseTrapezeBasePlateShape_Stage(
	inst *models.VaseTrapezeBasePlateShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_VaseTrapezeRingShape_Stage(
	inst *models.VaseTrapezeRingShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_StoolAbstract_StoolStage(
	inst *stool.StoolAbstract,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "RadialRepetitions":
			FormDivBasicFieldToField(&inst.RadialRepetitions, formDiv)
		case "Transparency":
			FormDivBasicFieldToField(&inst.Transparency, formDiv)
		case "RelativeTubeDiameter":
			FormDivBasicFieldToField(&inst.RelativeTubeDiameter, formDiv)
		case "RelativeHeight3DTorus":
			FormDivBasicFieldToField(&inst.RelativeHeight3DTorus, formDiv)
		case "StoolTorusVerticalScale":
			FormDivBasicFieldToField(&inst.StoolTorusVerticalScale, formDiv)
		case "RelativeHeight":
			FormDivBasicFieldToField(&inst.RelativeHeight, formDiv)
		case "RelativeSeatThickness":
			FormDivBasicFieldToField(&inst.RelativeSeatThickness, formDiv)
		case "ProjectionAngle":
			FormDivBasicFieldToField(&inst.ProjectionAngle, formDiv)
		case "RelativeEyeSeparationCriteria":
			FormDivBasicFieldToField(&inst.RelativeEyeSeparationCriteria, formDiv)
		case "RelativeEyeCornerControlVectorStrength":
			FormDivBasicFieldToField(&inst.RelativeEyeCornerControlVectorStrength, formDiv)
		case "IsGrasshopperMode":
			FormDivBasicFieldToField(&inst.IsGrasshopperMode, formDiv)
		case "InnerLegOffset":
			FormDivBasicFieldToField(&inst.InnerLegOffset, formDiv)
		case "LegFilletRadius":
			FormDivBasicFieldToField(&inst.LegFilletRadius, formDiv)
		case "SeatTopFilletRadius":
			FormDivBasicFieldToField(&inst.SeatTopFilletRadius, formDiv)
		case "IsLegsReachTop":
			FormDivBasicFieldToField(&inst.IsLegsReachTop, formDiv)
		case "CarvingSeparationRatio":
			FormDivBasicFieldToField(&inst.CarvingSeparationRatio, formDiv)
		case "HasCarvingTetons":
			FormDivBasicFieldToField(&inst.HasCarvingTetons, formDiv)
		case "TetonDiameterRatio":
			FormDivBasicFieldToField(&inst.TetonDiameterRatio, formDiv)
		}
	}
}

func saveStageSet_SofaAbstract_SofaStage(
	inst *sofa.SofaAbstract,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Transparency":
			FormDivBasicFieldToField(&inst.Transparency, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Depth":
			FormDivBasicFieldToField(&inst.Depth, formDiv)
		case "SeatHeight":
			FormDivBasicFieldToField(&inst.SeatHeight, formDiv)
		case "ArmrestHeight":
			FormDivBasicFieldToField(&inst.ArmrestHeight, formDiv)
		case "BackrestHeight":
			FormDivBasicFieldToField(&inst.BackrestHeight, formDiv)
		case "ArmrestWidth":
			FormDivBasicFieldToField(&inst.ArmrestWidth, formDiv)
		case "BackrestThickness":
			FormDivBasicFieldToField(&inst.BackrestThickness, formDiv)
		case "SpectatorDistance":
			FormDivBasicFieldToField(&inst.SpectatorDistance, formDiv)
		case "SpectatorHeight":
			FormDivBasicFieldToField(&inst.SpectatorHeight, formDiv)
		case "Deformation":
			FormDivBasicFieldToField(&inst.Deformation, formDiv)
		case "RandomSeed":
			FormDivBasicFieldToField(&inst.RandomSeed, formDiv)
		case "IsViewFromRightEye":
			FormDivBasicFieldToField(&inst.IsViewFromRightEye, formDiv)
		}
	}
}

func saveStageSet_MusicAbstract_MusicStage(
	inst *music.MusicAbstract,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "PitchHeight":
			FormDivBasicFieldToField(&inst.PitchHeight, formDiv)
		case "NbOfBeatsInTheme":
			FormDivBasicFieldToField(&inst.NbOfBeatsInTheme, formDiv)
		case "BeatsPerSecond":
			FormDivBasicFieldToField(&inst.BeatsPerSecond, formDiv)
		case "FirstVoiceShiftX":
			FormDivBasicFieldToField(&inst.FirstVoiceShiftX, formDiv)
		case "FirstVoiceShiftY":
			FormDivBasicFieldToField(&inst.FirstVoiceShiftY, formDiv)
		case "PitchDifference":
			FormDivBasicFieldToField(&inst.PitchDifference, formDiv)
		case "Level":
			FormDivBasicFieldToField(&inst.Level, formDiv)
		case "ActualBeatsTemporalShift":
			FormDivBasicFieldToField(&inst.ActualBeatsTemporalShift, formDiv)
		case "IsMinor":
			FormDivBasicFieldToField(&inst.IsMinor, formDiv)
		case "ThemeBinaryEncoding":
			FormDivBasicFieldToField(&inst.ThemeBinaryEncoding, formDiv)
		case "BezierControlLengthRatio":
			FormDivBasicFieldToField(&inst.BezierControlLengthRatio, formDiv)
		case "NbPitchLines":
			FormDivBasicFieldToField(&inst.NbPitchLines, formDiv)
		case "NbBeatLines":
			FormDivBasicFieldToField(&inst.NbBeatLines, formDiv)
		case "OriginX":
			FormDivBasicFieldToField(&inst.OriginX, formDiv)
		case "OriginY":
			FormDivBasicFieldToField(&inst.OriginY, formDiv)
		case "ScoreScale":
			FormDivBasicFieldToField(&inst.ScoreScale, formDiv)
		case "ShowFirstVoice":
			FormDivBasicFieldToField(&inst.ShowFirstVoice, formDiv)
		case "ShowFirstVoiceShiftRight":
			FormDivBasicFieldToField(&inst.ShowFirstVoiceShiftRight, formDiv)
		case "ShowSecondVoice":
			FormDivBasicFieldToField(&inst.ShowSecondVoice, formDiv)
		case "ShowSecondVoiceShiftRight":
			FormDivBasicFieldToField(&inst.ShowSecondVoiceShiftRight, formDiv)
		case "ShowFirstVoiceNotes":
			FormDivBasicFieldToField(&inst.ShowFirstVoiceNotes, formDiv)
		case "ShowFirstVoiceNotesShiftRight":
			FormDivBasicFieldToField(&inst.ShowFirstVoiceNotesShiftRight, formDiv)
		case "ShowSecondVoiceNotes":
			FormDivBasicFieldToField(&inst.ShowSecondVoiceNotes, formDiv)
		case "ShowSecondVoiceNotesShiftRight":
			FormDivBasicFieldToField(&inst.ShowSecondVoiceNotesShiftRight, formDiv)
		case "IsComposerNodeExpanded":
			FormDivBasicFieldToField(&inst.IsComposerNodeExpanded, formDiv)
		}
	}
}

func saveStageSet_MirrorAbstract_MirrorStage(
	inst *mirror.MirrorAbstract,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "RadialRepetitions":
			FormDivBasicFieldToField(&inst.RadialRepetitions, formDiv)
		case "IsReverseChirality":
			FormDivBasicFieldToField(&inst.IsReverseChirality, formDiv)
		case "Transparency":
			FormDivBasicFieldToField(&inst.Transparency, formDiv)
		case "PetalCount":
			FormDivBasicFieldToField(&inst.PetalCount, formDiv)
		case "LogScaleA":
			FormDivBasicFieldToField(&inst.LogScaleA, formDiv)
		case "LogScaleB":
			FormDivBasicFieldToField(&inst.LogScaleB, formDiv)
		case "FirstCurveScale":
			FormDivBasicFieldToField(&inst.FirstCurveScale, formDiv)
		case "TipFilletRadius":
			FormDivBasicFieldToField(&inst.TipFilletRadius, formDiv)
		case "GapOffset":
			FormDivBasicFieldToField(&inst.GapOffset, formDiv)
		case "Thickness":
			FormDivBasicFieldToField(&inst.Thickness, formDiv)
		case "Scale":
			FormDivBasicFieldToField(&inst.Scale, formDiv)
		case "UseDistinctPetalColor":
			FormDivBasicFieldToField(&inst.UseDistinctPetalColor, formDiv)
		case "SupportAltitude":
			FormDivBasicFieldToField(&inst.SupportAltitude, formDiv)
		case "SupportBorderWidth":
			FormDivBasicFieldToField(&inst.SupportBorderWidth, formDiv)
		case "SupportBackThickness":
			FormDivBasicFieldToField(&inst.SupportBackThickness, formDiv)
		}
	}
}

func saveStageSet_TableAbstract_LowtableStage(
	inst *lowtable.TableAbstract,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "RadialRepetitions":
			FormDivBasicFieldToField(&inst.RadialRepetitions, formDiv)
		case "IsReverseChirality":
			FormDivBasicFieldToField(&inst.IsReverseChirality, formDiv)
		case "Transparency":
			FormDivBasicFieldToField(&inst.Transparency, formDiv)
		case "ExtensionCount":
			FormDivBasicFieldToField(&inst.ExtensionCount, formDiv)
		case "IsStackedMode":
			FormDivBasicFieldToField(&inst.IsStackedMode, formDiv)
		case "ExplosionOffset":
			FormDivBasicFieldToField(&inst.ExplosionOffset, formDiv)
		case "FirstCurveScale":
			FormDivBasicFieldToField(&inst.FirstCurveScale, formDiv)
		case "TipFilletRadius":
			FormDivBasicFieldToField(&inst.TipFilletRadius, formDiv)
		case "GapOffset":
			FormDivBasicFieldToField(&inst.GapOffset, formDiv)
		case "TableThickness":
			FormDivBasicFieldToField(&inst.TableThickness, formDiv)
		case "LegsHeight":
			FormDivBasicFieldToField(&inst.LegsHeight, formDiv)
		case "LegRadius":
			FormDivBasicFieldToField(&inst.LegRadius, formDiv)
		case "InnerLegInset":
			FormDivBasicFieldToField(&inst.InnerLegInset, formDiv)
		case "ExtLegInset":
			FormDivBasicFieldToField(&inst.ExtLegInset, formDiv)
		case "Scale":
			FormDivBasicFieldToField(&inst.Scale, formDiv)
		}
	}
}

func saveStageSet_ClockLegacyAbstract_ClocklegacyStage(
	inst *clocklegacy.ClockLegacyAbstract,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "RadialRepetitions":
			FormDivBasicFieldToField(&inst.RadialRepetitions, formDiv)
		case "Transparency":
			FormDivBasicFieldToField(&inst.Transparency, formDiv)
		case "RelativeTubeDiameter":
			FormDivBasicFieldToField(&inst.RelativeTubeDiameter, formDiv)
		case "RelativeHeight3DTorus":
			FormDivBasicFieldToField(&inst.RelativeHeight3DTorus, formDiv)
		case "ClockTorusVerticalScale":
			FormDivBasicFieldToField(&inst.ClockTorusVerticalScale, formDiv)
		case "RelativeHeight":
			FormDivBasicFieldToField(&inst.RelativeHeight, formDiv)
		case "ProjectionAngle":
			FormDivBasicFieldToField(&inst.ProjectionAngle, formDiv)
		}
	}
}

func saveStageSet_ClockAbstract_ClockStage(
	inst *clock.ClockAbstract,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "RadialRepetitions":
			FormDivBasicFieldToField(&inst.RadialRepetitions, formDiv)
		case "IsReverseChirality":
			FormDivBasicFieldToField(&inst.IsReverseChirality, formDiv)
		case "Transparency":
			FormDivBasicFieldToField(&inst.Transparency, formDiv)
		case "Hour":
			FormDivBasicFieldToField(&inst.Hour, formDiv)
		case "Minute":
			FormDivBasicFieldToField(&inst.Minute, formDiv)
		case "ZeroHourAngle":
			FormDivBasicFieldToField(&inst.ZeroHourAngle, formDiv)
		case "Scale":
			FormDivBasicFieldToField(&inst.Scale, formDiv)
		case "MinutePlateScale":
			FormDivBasicFieldToField(&inst.MinutePlateScale, formDiv)
		case "ExtentExtraSpace":
			FormDivBasicFieldToField(&inst.ExtentExtraSpace, formDiv)
		case "HourHoleRadialPos":
			FormDivBasicFieldToField(&inst.HourHoleRadialPos, formDiv)
		case "HourHoleRadius":
			FormDivBasicFieldToField(&inst.HourHoleRadius, formDiv)
		case "MinuteHoleRadialPos":
			FormDivBasicFieldToField(&inst.MinuteHoleRadialPos, formDiv)
		case "MinuteHoleRadius":
			FormDivBasicFieldToField(&inst.MinuteHoleRadius, formDiv)
		case "ShaftRadius":
			FormDivBasicFieldToField(&inst.ShaftRadius, formDiv)
		case "PlateThickness":
			FormDivBasicFieldToField(&inst.PlateThickness, formDiv)
		case "LayerSpacing":
			FormDivBasicFieldToField(&inst.LayerSpacing, formDiv)
		case "HasHangingKeyhole":
			FormDivBasicFieldToField(&inst.HasHangingKeyhole, formDiv)
		case "HangingBumpTipY":
			FormDivBasicFieldToField(&inst.HangingBumpTipY, formDiv)
		case "HangingBumpDiamMM":
			FormDivBasicFieldToField(&inst.HangingBumpDiamMM, formDiv)
		case "HasCurvedVCutout":
			FormDivBasicFieldToField(&inst.HasCurvedVCutout, formDiv)
		case "VCutoutHalfAngleDeg":
			FormDivBasicFieldToField(&inst.VCutoutHalfAngleDeg, formDiv)
		case "VCutoutConvexity":
			FormDivBasicFieldToField(&inst.VCutoutConvexity, formDiv)
		}
	}
}


func StageSetNewInstance_Angle0Shape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Angle0Shape",
	}).Stage(probe.formStage)
	inst := new(models.Angle0Shape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Angle0Shape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Angle0Shape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_BottomCurvePlane1Shape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New BottomCurvePlane1Shape",
	}).Stage(probe.formStage)
	inst := new(models.BottomCurvePlane1Shape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_BottomCurvePlane1Shape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_BottomCurvePlane1Shape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_BottomCurvePlane2Shape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New BottomCurvePlane2Shape",
	}).Stage(probe.formStage)
	inst := new(models.BottomCurvePlane2Shape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_BottomCurvePlane2Shape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_BottomCurvePlane2Shape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CarvedOutBottomCurvePlane1Shape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CarvedOutBottomCurvePlane1Shape",
	}).Stage(probe.formStage)
	inst := new(models.CarvedOutBottomCurvePlane1Shape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CarvedOutBottomCurvePlane1Shape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CarvedOutBottomCurvePlane1Shape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CarvedOutTopCurvePlane1Shape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CarvedOutTopCurvePlane1Shape",
	}).Stage(probe.formStage)
	inst := new(models.CarvedOutTopCurvePlane1Shape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CarvedOutTopCurvePlane1Shape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CarvedOutTopCurvePlane1Shape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CarvedOutVaseTrapezeRingShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CarvedOutVaseTrapezeRingShape",
	}).Stage(probe.formStage)
	inst := new(models.CarvedOutVaseTrapezeRingShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CarvedOutVaseTrapezeRingShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CarvedOutVaseTrapezeRingShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Circumference3DShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Circumference3DShape",
	}).Stage(probe.formStage)
	inst := new(models.Circumference3DShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Circumference3DShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Circumference3DShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Clock2DDiagram_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Clock2DDiagram",
	}).Stage(probe.formStage)
	inst := new(models.Clock2DDiagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Clock2DDiagram_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Clock2DDiagram_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Clock3DDiagram_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Clock3DDiagram",
	}).Stage(probe.formStage)
	inst := new(models.Clock3DDiagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Clock3DDiagram_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Clock3DDiagram_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ClockLegacy3DDiagram_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ClockLegacy3DDiagram",
	}).Stage(probe.formStage)
	inst := new(models.ClockLegacy3DDiagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_ClockLegacy3DDiagram_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_ClockLegacy3DDiagram_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CutLine3DShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CutLine3DShape",
	}).Stage(probe.formStage)
	inst := new(models.CutLine3DShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CutLine3DShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CutLine3DShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Leaves3DShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Leaves3DShape",
	}).Stage(probe.formStage)
	inst := new(models.Leaves3DShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Leaves3DShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Leaves3DShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Library_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Library",
	}).Stage(probe.formStage)
	inst := new(models.Library)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Library_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Library_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Mirror3DDiagram_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Mirror3DDiagram",
	}).Stage(probe.formStage)
	inst := new(models.Mirror3DDiagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Mirror3DDiagram_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Mirror3DDiagram_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_OriginalPoints3DShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New OriginalPoints3DShape",
	}).Stage(probe.formStage)
	inst := new(models.OriginalPoints3DShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_OriginalPoints3DShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_OriginalPoints3DShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ParastichyMCurves3DShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ParastichyMCurves3DShape",
	}).Stage(probe.formStage)
	inst := new(models.ParastichyMCurves3DShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_ParastichyMCurves3DShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_ParastichyMCurves3DShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ParastichyNCurves3DShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ParastichyNCurves3DShape",
	}).Stage(probe.formStage)
	inst := new(models.ParastichyNCurves3DShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_ParastichyNCurves3DShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_ParastichyNCurves3DShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Plant2DDiagram_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Plant2DDiagram",
	}).Stage(probe.formStage)
	inst := new(models.Plant2DDiagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Plant2DDiagram_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Plant2DDiagram_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Plant3DDiagram_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Plant3DDiagram",
	}).Stage(probe.formStage)
	inst := new(models.Plant3DDiagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Plant3DDiagram_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Plant3DDiagram_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PlantAbstract_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PlantAbstract",
	}).Stage(probe.formStage)
	inst := new(models.PlantAbstract)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_PlantAbstract_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_PlantAbstract_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Rendered3DShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Rendered3DShape",
	}).Stage(probe.formStage)
	inst := new(models.Rendered3DShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Rendered3DShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Rendered3DShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SampledPoints3DShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SampledPoints3DShape",
	}).Stage(probe.formStage)
	inst := new(models.SampledPoints3DShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_SampledPoints3DShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_SampledPoints3DShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Sofa3DDiagram_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Sofa3DDiagram",
	}).Stage(probe.formStage)
	inst := new(models.Sofa3DDiagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Sofa3DDiagram_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Sofa3DDiagram_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_StackOfRotatedCarvedOutVaseTrapezeRingsShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New StackOfRotatedCarvedOutVaseTrapezeRingsShape",
	}).Stage(probe.formStage)
	inst := new(models.StackOfRotatedCarvedOutVaseTrapezeRingsShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_StackOfRotatedCarvedOutVaseTrapezeRingsShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_StackOfRotatedCarvedOutVaseTrapezeRingsShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_StemCylinder3DShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New StemCylinder3DShape",
	}).Stage(probe.formStage)
	inst := new(models.StemCylinder3DShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_StemCylinder3DShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_StemCylinder3DShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Stool2DDiagram_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Stool2DDiagram",
	}).Stage(probe.formStage)
	inst := new(models.Stool2DDiagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Stool2DDiagram_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Stool2DDiagram_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Stool3DDiagram_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Stool3DDiagram",
	}).Stage(probe.formStage)
	inst := new(models.Stool3DDiagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Stool3DDiagram_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Stool3DDiagram_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Table3DDiagram_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Table3DDiagram",
	}).Stage(probe.formStage)
	inst := new(models.Table3DDiagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Table3DDiagram_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Table3DDiagram_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TopCurvePlane1Shape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TopCurvePlane1Shape",
	}).Stage(probe.formStage)
	inst := new(models.TopCurvePlane1Shape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_TopCurvePlane1Shape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_TopCurvePlane1Shape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TopCurvePlane2Shape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TopCurvePlane2Shape",
	}).Stage(probe.formStage)
	inst := new(models.TopCurvePlane2Shape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_TopCurvePlane2Shape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_TopCurvePlane2Shape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TubeVase3DDiagram_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TubeVase3DDiagram",
	}).Stage(probe.formStage)
	inst := new(models.TubeVase3DDiagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_TubeVase3DDiagram_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_TubeVase3DDiagram_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TubeVaseAbstract_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TubeVaseAbstract",
	}).Stage(probe.formStage)
	inst := new(models.TubeVaseAbstract)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_TubeVaseAbstract_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_TubeVaseAbstract_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Vase2DDiagram_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Vase2DDiagram",
	}).Stage(probe.formStage)
	inst := new(models.Vase2DDiagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Vase2DDiagram_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_Vase2DDiagram_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_VaseTrapezeBasePlateShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New VaseTrapezeBasePlateShape",
	}).Stage(probe.formStage)
	inst := new(models.VaseTrapezeBasePlateShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_VaseTrapezeBasePlateShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_VaseTrapezeBasePlateShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_VaseTrapezeRingShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New VaseTrapezeRingShape",
	}).Stage(probe.formStage)
	inst := new(models.VaseTrapezeRingShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_VaseTrapezeRingShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_VaseTrapezeRingShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_StoolAbstract_StoolStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New StoolAbstract",
	}).Stage(probe.formStage)
	inst := new(stool.StoolAbstract)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StoolStage.Lock()
			defer probe.stageOfInterest.StoolStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StoolStage)
			saveStageSet_StoolAbstract_StoolStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.StoolStage.Commit()
			updateStageSetTable_StoolAbstract_StoolStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SofaAbstract_SofaStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SofaAbstract",
	}).Stage(probe.formStage)
	inst := new(sofa.SofaAbstract)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.SofaStage.Lock()
			defer probe.stageOfInterest.SofaStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.SofaStage)
			saveStageSet_SofaAbstract_SofaStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.SofaStage.Commit()
			updateStageSetTable_SofaAbstract_SofaStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_MusicAbstract_MusicStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New MusicAbstract",
	}).Stage(probe.formStage)
	inst := new(music.MusicAbstract)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.MusicStage.Lock()
			defer probe.stageOfInterest.MusicStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.MusicStage)
			saveStageSet_MusicAbstract_MusicStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.MusicStage.Commit()
			updateStageSetTable_MusicAbstract_MusicStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_MirrorAbstract_MirrorStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New MirrorAbstract",
	}).Stage(probe.formStage)
	inst := new(mirror.MirrorAbstract)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.MirrorStage.Lock()
			defer probe.stageOfInterest.MirrorStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.MirrorStage)
			saveStageSet_MirrorAbstract_MirrorStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.MirrorStage.Commit()
			updateStageSetTable_MirrorAbstract_MirrorStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TableAbstract_LowtableStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TableAbstract",
	}).Stage(probe.formStage)
	inst := new(lowtable.TableAbstract)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.LowtableStage.Lock()
			defer probe.stageOfInterest.LowtableStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.LowtableStage)
			saveStageSet_TableAbstract_LowtableStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.LowtableStage.Commit()
			updateStageSetTable_TableAbstract_LowtableStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ClockLegacyAbstract_ClocklegacyStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ClockLegacyAbstract",
	}).Stage(probe.formStage)
	inst := new(clocklegacy.ClockLegacyAbstract)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ClocklegacyStage.Lock()
			defer probe.stageOfInterest.ClocklegacyStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ClocklegacyStage)
			saveStageSet_ClockLegacyAbstract_ClocklegacyStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ClocklegacyStage.Commit()
			updateStageSetTable_ClockLegacyAbstract_ClocklegacyStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ClockAbstract_ClockStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ClockAbstract",
	}).Stage(probe.formStage)
	inst := new(clock.ClockAbstract)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ClockStage.Lock()
			defer probe.stageOfInterest.ClockStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ClockStage)
			saveStageSet_ClockAbstract_ClockStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ClockStage.Commit()
			updateStageSetTable_ClockAbstract_ClockStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

