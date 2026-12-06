// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/mmp/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	book "github.com/fullstack-lang/gong/dsm/book/go/models"
)

func FillUpFormFromGongstruct(instance any, probe *Probe) {
	formStage := probe.formStage
	formStage.Reset()

	FillUpNamedFormFromGongstruct(instance, probe, formStage, FormName)
}

func FillUpNamedFormFromGongstruct(instance any, probe *Probe, formStage *form.Stage, formName string) {
	switch inst := instance.(type) {
	case *models.BookTargetBookShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "BookTargetBookShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_BookTargetBookShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_BookTargetBookShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.BookTargetChapterShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "BookTargetChapterShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_BookTargetChapterShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_BookTargetChapterShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.BookTargetImageShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "BookTargetImageShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_BookTargetImageShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_BookTargetImageShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.BookTargetParagraphShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "BookTargetParagraphShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_BookTargetParagraphShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_BookTargetParagraphShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CaptureConceptSet:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CaptureConceptSet",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CaptureConceptSet_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CaptureConceptSet_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CaptureConceptSetShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CaptureConceptSetShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CaptureConceptSetShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CaptureConceptSetShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CaptureConceptShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CaptureConceptShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CaptureConceptShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CaptureConceptShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CaptureConcernShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CaptureConcernShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CaptureConcernShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CaptureConcernShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CaptureDeliverableShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CaptureDeliverableShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CaptureDeliverableShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CaptureDeliverableShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CaptureDiagramShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CaptureDiagramShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CaptureDiagramShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CaptureDiagramShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CaptureNoteShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CaptureNoteShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CaptureNoteShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CaptureNoteShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CaptureRequirementShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CaptureRequirementShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CaptureRequirementShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CaptureRequirementShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CaptureStakeholderShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CaptureStakeholderShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CaptureStakeholderShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CaptureStakeholderShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.CaptureViewShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "CaptureViewShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_CaptureViewShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_CaptureViewShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.ContentCorrespondence:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ContentCorrespondence",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ContentCorrespondence_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ContentCorrespondence_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.ContentCorrespondenceShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ContentCorrespondenceShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ContentCorrespondenceShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ContentCorrespondenceShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.DiagramCorrespondence:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DiagramCorrespondence",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DiagramCorrespondence_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DiagramCorrespondence_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.DiagramCorrespondenceShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DiagramCorrespondenceShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DiagramCorrespondenceShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DiagramCorrespondenceShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.DiagramMmp:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DiagramMmp",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DiagramMmp_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DiagramMmp_Stage(probe)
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
	case *capture.AnalysisNeed:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "AnalysisNeed",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_AnalysisNeed_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_AnalysisNeed_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.Concept:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Concept",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Concept_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_Concept_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.ConceptShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ConceptShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ConceptShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_ConceptShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.Concern:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Concern",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Concern_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_Concern_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.ConcernCompositionShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ConcernCompositionShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ConcernCompositionShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_ConcernCompositionShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.ConcernInputShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ConcernInputShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ConcernInputShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_ConcernInputShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.ConcernOutputShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ConcernOutputShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ConcernOutputShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_ConcernOutputShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.ConcernShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ConcernShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ConcernShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_ConcernShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.ControlPointShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ControlPointShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ControlPointShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_ControlPointShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.Deliverable:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Deliverable",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Deliverable_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_Deliverable_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.DeliverableCompositionShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DeliverableCompositionShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DeliverableCompositionShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_DeliverableCompositionShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.DeliverableConceptShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DeliverableConceptShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DeliverableConceptShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_DeliverableConceptShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.DeliverableShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DeliverableShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DeliverableShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_DeliverableShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.DeliverableViewShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DeliverableViewShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DeliverableViewShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_DeliverableViewShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.Diagram:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Diagram",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Diagram_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_Diagram_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.Library:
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
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Library_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_Library_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.LibraryShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "LibraryShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_LibraryShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_LibraryShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.Note:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Note",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Note_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_Note_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.NoteConceptShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NoteConceptShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NoteConceptShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_NoteConceptShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.NoteDeliverableShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NoteDeliverableShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NoteDeliverableShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_NoteDeliverableShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.NoteShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NoteShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NoteShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_NoteShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.NoteStakeholderShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NoteStakeholderShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NoteStakeholderShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_NoteStakeholderShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.NoteTaskShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NoteTaskShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NoteTaskShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_NoteTaskShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.NoteViewShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NoteViewShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NoteViewShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_NoteViewShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.Requirement:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Requirement",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Requirement_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_Requirement_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.RequirementConceptShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "RequirementConceptShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_RequirementConceptShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_RequirementConceptShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.RequirementConcernShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "RequirementConcernShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_RequirementConcernShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_RequirementConcernShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.RequirementShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "RequirementShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_RequirementShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_RequirementShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.RequirementViewShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "RequirementViewShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_RequirementViewShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_RequirementViewShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.Stakeholder:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Stakeholder",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Stakeholder_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_Stakeholder_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.StakeholderCompositionShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "StakeholderCompositionShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_StakeholderCompositionShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_StakeholderCompositionShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.StakeholderConcernShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "StakeholderConcernShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_StakeholderConcernShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_StakeholderConcernShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.StakeholderShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "StakeholderShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_StakeholderShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_StakeholderShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.SupportLevel:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SupportLevel",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SupportLevel_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_SupportLevel_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.Tool:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Tool",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Tool_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_Tool_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.View:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "View",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_View_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_View_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.ViewConceptShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ViewConceptShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ViewConceptShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_ViewConceptShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *capture.ViewShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ViewShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.CaptureStage.Lock()
				defer probe.stageOfInterest.CaptureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ViewShape_CaptureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.CaptureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.CaptureStage.Commit()
				updateStageSetTable_ViewShape_CaptureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *book.Book:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Book",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.BookStage.Lock()
				defer probe.stageOfInterest.BookStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Book_BookStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.BookStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.BookStage.Commit()
				updateStageSetTable_Book_BookStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *book.BookShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "BookShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.BookStage.Lock()
				defer probe.stageOfInterest.BookStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_BookShape_BookStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.BookStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.BookStage.Commit()
				updateStageSetTable_BookShape_BookStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *book.Chapter:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Chapter",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.BookStage.Lock()
				defer probe.stageOfInterest.BookStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Chapter_BookStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.BookStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.BookStage.Commit()
				updateStageSetTable_Chapter_BookStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *book.ChapterShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ChapterShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.BookStage.Lock()
				defer probe.stageOfInterest.BookStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ChapterShape_BookStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.BookStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.BookStage.Commit()
				updateStageSetTable_ChapterShape_BookStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *book.DiagramBook:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DiagramBook",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.BookStage.Lock()
				defer probe.stageOfInterest.BookStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DiagramBook_BookStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.BookStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.BookStage.Commit()
				updateStageSetTable_DiagramBook_BookStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *book.Image:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Image",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.BookStage.Lock()
				defer probe.stageOfInterest.BookStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Image_BookStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.BookStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.BookStage.Commit()
				updateStageSetTable_Image_BookStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *book.ImageShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ImageShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.BookStage.Lock()
				defer probe.stageOfInterest.BookStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ImageShape_BookStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.BookStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.BookStage.Commit()
				updateStageSetTable_ImageShape_BookStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *book.Library:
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
				probe.stageOfInterest.BookStage.Lock()
				defer probe.stageOfInterest.BookStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Library_BookStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.BookStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.BookStage.Commit()
				updateStageSetTable_Library_BookStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *book.Paragraph:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Paragraph",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.BookStage.Lock()
				defer probe.stageOfInterest.BookStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Paragraph_BookStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.BookStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.BookStage.Commit()
				updateStageSetTable_Paragraph_BookStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *book.ParagraphShape:
		if inst == nil {
			break
		}
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ParagraphShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.BookStage.Lock()
				defer probe.stageOfInterest.BookStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ParagraphShape_BookStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.BookStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.BookStage.Commit()
				updateStageSetTable_ParagraphShape_BookStage(probe)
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
