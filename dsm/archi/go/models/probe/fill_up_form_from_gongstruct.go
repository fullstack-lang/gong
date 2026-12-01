// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/archi/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
)

func FillUpFormFromGongstruct(instance any, probe *Probe) {
	formStage := probe.formStage
	formStage.Reset()

	FillUpNamedFormFromGongstruct(instance, probe, formStage, FormName)
}

func FillUpNamedFormFromGongstruct(instance any, probe *Probe, formStage *form.Stage, formName string) {
	switch inst := instance.(type) {
	case *models.DataCorrespondence:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DataCorrespondence",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DataCorrespondence_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DataCorrespondence_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.DataCorrespondenceShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DataCorrespondenceShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DataCorrespondenceShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DataCorrespondenceShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.DiagramArchi:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DiagramArchi",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DiagramArchi_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DiagramArchi_Stage(probe)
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
	case *models.ProcessDataShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ProcessDataShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ProcessDataShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ProcessDataShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.ProcessParticipantShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ProcessParticipantShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ProcessParticipantShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ProcessParticipantShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.ProcessResourceShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ProcessResourceShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ProcessResourceShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ProcessResourceShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.ResourceAllocation:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ResourceAllocation",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ResourceAllocation_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ResourceAllocation_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.ResourceAllocationShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ResourceAllocationShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ResourceAllocationShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ResourceAllocationShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.StructureDataShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "StructureDataShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_StructureDataShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_StructureDataShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.StructurePartShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "StructurePartShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_StructurePartShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_StructurePartShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.StructureSystemShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "StructureSystemShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_StructureSystemShape_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.Commit()
				updateStageSetTable_StructureSystemShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.AllocatedResourceShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "AllocatedResourceShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_AllocatedResourceShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_AllocatedResourceShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.AllocatedSystemShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "AllocatedSystemShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_AllocatedSystemShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_AllocatedSystemShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.ControlFlow:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ControlFlow",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ControlFlow_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_ControlFlow_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.ControlFlowShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ControlFlowShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ControlFlowShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_ControlFlowShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.ControlPointShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ControlPointShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ControlPointShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_ControlPointShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.Data:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Data",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Data_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_Data_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.DataFlow:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DataFlow",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DataFlow_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_DataFlow_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.DataFlowShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DataFlowShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DataFlowShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_DataFlowShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.DataShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DataShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DataShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_DataShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.DiagramLayerState:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DiagramLayerState",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DiagramLayerState_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_DiagramLayerState_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.DiagramStructure:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DiagramStructure",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DiagramStructure_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_DiagramStructure_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.ExternalPartShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ExternalPartShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ExternalPartShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_ExternalPartShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.LayerDefinition:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "LayerDefinition",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_LayerDefinition_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_LayerDefinition_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.Library:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Library",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Library_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_Library_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.Note:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Note",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Note_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_Note_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.NoteDataFlowShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NoteDataFlowShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NoteDataFlowShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_NoteDataFlowShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.NotePartShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NotePartShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NotePartShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_NotePartShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.NotePortShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NotePortShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NotePortShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_NotePortShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.NoteShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NoteShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NoteShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_NoteShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.Part:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Part",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Part_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_Part_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.PartAnchoredPath:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "PartAnchoredPath",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_PartAnchoredPath_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_PartAnchoredPath_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.PartShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "PartShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_PartShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_PartShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.Port:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Port",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Port_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_Port_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.PortShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "PortShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_PortShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_PortShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.Protocol:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Protocol",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Protocol_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_Protocol_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.ProtocolLayer:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ProtocolLayer",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ProtocolLayer_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_ProtocolLayer_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.ProtocolLayerShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ProtocolLayerShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ProtocolLayerShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_ProtocolLayerShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.ProtocolShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ProtocolShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ProtocolShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_ProtocolShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.Resource:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Resource",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Resource_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_Resource_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.SemanticTag:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SemanticTag",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SemanticTag_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_SemanticTag_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.System:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "System",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_System_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_System_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *structure.SystemShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SystemShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.StructureStage.Lock()
				defer probe.stageOfInterest.StructureStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SystemShape_StructureStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.StructureStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.StructureStage.Commit()
				updateStageSetTable_SystemShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.AllocatedProcessShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "AllocatedProcessShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_AllocatedProcessShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_AllocatedProcessShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.AllocatedResourceShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "AllocatedResourceShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_AllocatedResourceShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_AllocatedResourceShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.ControlFlow:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ControlFlow",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ControlFlow_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_ControlFlow_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.ControlFlowShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ControlFlowShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ControlFlowShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_ControlFlowShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.Data:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Data",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Data_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_Data_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.DataFlow:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DataFlow",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DataFlow_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_DataFlow_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.DataFlowShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DataFlowShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DataFlowShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_DataFlowShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.DataShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DataShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DataShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_DataShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.DataStore:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DataStore",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DataStore_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_DataStore_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.DataStoreShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DataStoreShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DataStoreShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_DataStoreShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.DiagramProcess:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DiagramProcess",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DiagramProcess_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_DiagramProcess_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.ExternalParticipant:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ExternalParticipant",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ExternalParticipant_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_ExternalParticipant_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.ExternalParticipantShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ExternalParticipantShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ExternalParticipantShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_ExternalParticipantShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.Library:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Library",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Library_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_Library_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.Note:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Note",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Note_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_Note_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.NoteControlFlowShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NoteControlFlowShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NoteControlFlowShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_NoteControlFlowShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.NoteDataFlowShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NoteDataFlowShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NoteDataFlowShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_NoteDataFlowShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.NoteShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NoteShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NoteShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_NoteShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.NoteTaskShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "NoteTaskShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_NoteTaskShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_NoteTaskShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.Participant:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Participant",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Participant_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_Participant_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.ParticipantShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ParticipantShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ParticipantShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_ParticipantShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.Process:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Process",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Process_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_Process_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.ProcessShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ProcessShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ProcessShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_ProcessShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.Resource:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Resource",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Resource_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_Resource_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.Task:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Task",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Task_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_Task_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *process.TaskShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "TaskShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ProcessStage.Lock()
				defer probe.stageOfInterest.ProcessStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_TaskShape_ProcessStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ProcessStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.SyncReverseInterfaces()
				probe.stageOfInterest.ProcessStage.Commit()
				updateStageSetTable_TaskShape_ProcessStage(probe)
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
