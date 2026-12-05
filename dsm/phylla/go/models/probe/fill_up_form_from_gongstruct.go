// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/stool"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/sofa"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/music"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/mirror"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/lowtable"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/clocklegacy"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/clock"
)

func FillUpFormFromGongstruct(instance any, probe *Probe) {
	formStage := probe.formStage
	formStage.Reset()

	FillUpNamedFormFromGongstruct(instance, probe, formStage, FormName)
}

func FillUpNamedFormFromGongstruct(instance any, probe *Probe, formStage *form.Stage, formName string) {
	switch inst := instance.(type) {
	case *models.Angle0Shape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Angle0Shape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Angle0Shape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Angle0Shape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.BottomCurvePlane1Shape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "BottomCurvePlane1Shape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_BottomCurvePlane1Shape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_BottomCurvePlane1Shape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.BottomCurvePlane2Shape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "BottomCurvePlane2Shape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_BottomCurvePlane2Shape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_BottomCurvePlane2Shape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CarvedOutBottomCurvePlane1Shape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CarvedOutBottomCurvePlane1Shape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CarvedOutBottomCurvePlane1Shape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CarvedOutBottomCurvePlane1Shape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CarvedOutTopCurvePlane1Shape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CarvedOutTopCurvePlane1Shape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CarvedOutTopCurvePlane1Shape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CarvedOutTopCurvePlane1Shape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CarvedOutVaseTrapezeRingShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CarvedOutVaseTrapezeRingShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CarvedOutVaseTrapezeRingShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CarvedOutVaseTrapezeRingShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Circumference3DShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Circumference3DShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Circumference3DShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Circumference3DShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Clock2DDiagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Clock2DDiagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Clock2DDiagram_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Clock2DDiagram_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Clock3DDiagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Clock3DDiagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Clock3DDiagram_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Clock3DDiagram_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.ClockLegacy3DDiagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ClockLegacy3DDiagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ClockLegacy3DDiagram_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ClockLegacy3DDiagram_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CutLine3DShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CutLine3DShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CutLine3DShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CutLine3DShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Leaves3DShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Leaves3DShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Leaves3DShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Leaves3DShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Library:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Library",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Library_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Library_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Mirror3DDiagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Mirror3DDiagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Mirror3DDiagram_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Mirror3DDiagram_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.OriginalPoints3DShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "OriginalPoints3DShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_OriginalPoints3DShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_OriginalPoints3DShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.ParastichyMCurves3DShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ParastichyMCurves3DShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ParastichyMCurves3DShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ParastichyMCurves3DShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.ParastichyNCurves3DShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ParastichyNCurves3DShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ParastichyNCurves3DShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ParastichyNCurves3DShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Plant2DDiagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Plant2DDiagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Plant2DDiagram_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Plant2DDiagram_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Plant3DDiagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Plant3DDiagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Plant3DDiagram_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Plant3DDiagram_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.PlantAbstract:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "PlantAbstract",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_PlantAbstract_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_PlantAbstract_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Rendered3DShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Rendered3DShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Rendered3DShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Rendered3DShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.SampledPoints3DShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SampledPoints3DShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SampledPoints3DShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_SampledPoints3DShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Sofa3DDiagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Sofa3DDiagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Sofa3DDiagram_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Sofa3DDiagram_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.StackOfRotatedCarvedOutVaseTrapezeRingsShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "StackOfRotatedCarvedOutVaseTrapezeRingsShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_StackOfRotatedCarvedOutVaseTrapezeRingsShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_StackOfRotatedCarvedOutVaseTrapezeRingsShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.StemCylinder3DShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "StemCylinder3DShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_StemCylinder3DShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_StemCylinder3DShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Stool2DDiagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Stool2DDiagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Stool2DDiagram_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Stool2DDiagram_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Stool3DDiagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Stool3DDiagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Stool3DDiagram_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Stool3DDiagram_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Table3DDiagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Table3DDiagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Table3DDiagram_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Table3DDiagram_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.TopCurvePlane1Shape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "TopCurvePlane1Shape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_TopCurvePlane1Shape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_TopCurvePlane1Shape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.TopCurvePlane2Shape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "TopCurvePlane2Shape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_TopCurvePlane2Shape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_TopCurvePlane2Shape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.TubeVase3DDiagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "TubeVase3DDiagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_TubeVase3DDiagram_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_TubeVase3DDiagram_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.TubeVaseAbstract:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "TubeVaseAbstract",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_TubeVaseAbstract_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_TubeVaseAbstract_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.Vase2DDiagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Vase2DDiagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Vase2DDiagram_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Vase2DDiagram_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.VaseTrapezeBasePlateShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "VaseTrapezeBasePlateShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_VaseTrapezeBasePlateShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_VaseTrapezeBasePlateShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.VaseTrapezeRingShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "VaseTrapezeRingShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_VaseTrapezeRingShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_VaseTrapezeRingShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *stool.StoolAbstract:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "StoolAbstract",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StoolStage.Lock()
				defer probe.stageOfInterest.StoolStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_StoolAbstract_StoolStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StoolStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StoolStage.Commit()
				updateStageSetTable_StoolAbstract_StoolStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *sofa.SofaAbstract:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SofaAbstract",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.SofaStage.Lock()
				defer probe.stageOfInterest.SofaStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SofaAbstract_SofaStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.SofaStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.SofaStage.Commit()
				updateStageSetTable_SofaAbstract_SofaStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *music.MusicAbstract:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "MusicAbstract",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.MusicStage.Lock()
				defer probe.stageOfInterest.MusicStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_MusicAbstract_MusicStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.MusicStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.MusicStage.Commit()
				updateStageSetTable_MusicAbstract_MusicStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *mirror.MirrorAbstract:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "MirrorAbstract",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.MirrorStage.Lock()
				defer probe.stageOfInterest.MirrorStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_MirrorAbstract_MirrorStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.MirrorStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.MirrorStage.Commit()
				updateStageSetTable_MirrorAbstract_MirrorStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *lowtable.TableAbstract:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "TableAbstract",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.LowtableStage.Lock()
				defer probe.stageOfInterest.LowtableStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_TableAbstract_LowtableStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.LowtableStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.LowtableStage.Commit()
				updateStageSetTable_TableAbstract_LowtableStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *clocklegacy.ClockLegacyAbstract:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ClockLegacyAbstract",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ClocklegacyStage.Lock()
				defer probe.stageOfInterest.ClocklegacyStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ClockLegacyAbstract_ClocklegacyStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ClocklegacyStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ClocklegacyStage.Commit()
				updateStageSetTable_ClockLegacyAbstract_ClocklegacyStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *clock.ClockAbstract:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ClockAbstract",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ClockStage.Lock()
				defer probe.stageOfInterest.ClockStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ClockAbstract_ClockStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ClockStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ClockStage.Commit()
				updateStageSetTable_ClockAbstract_ClockStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	default:
		_ = inst
	}

	if probe.GetCommitMode() {
		formStage.Commit()
	}
}
