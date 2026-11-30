// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/reqif/trace/go/models"
	reqif "github.com/fullstack-lang/gong/dsm/reqif/go/models"
)

func FillUpFormFromGongstruct(instance any, probe *Probe) {
	formStage := probe.formStage
	formStage.Reset()

	FillUpNamedFormFromGongstruct(instance, probe, formStage, FormName)
}

func FillUpNamedFormFromGongstruct(instance any, probe *Probe, formStage *form.Stage, formName string) {
	switch inst := instance.(type) {
	case *models.ArchitecturalAllocation:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "ArchitecturalAllocation",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_ArchitecturalAllocation_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.Commit()
				updateStageSetTable_ArchitecturalAllocation_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *models.VerificationCase:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "VerificationCase",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.Lock()
				defer probe.stageOfInterest.Unlock()
				probe.formStage.Checkout()
				saveStageSet_VerificationCase_Stage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.Commit()
				updateStageSetTable_VerificationCase_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.AttributeDefinition:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "AttributeDefinition",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_AttributeDefinition_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_AttributeDefinition_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.AttributeValue:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "AttributeValue",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_AttributeValue_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_AttributeValue_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.DatatypeDefinition:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DatatypeDefinition",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DatatypeDefinition_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_DatatypeDefinition_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.DiagramReqIF:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "DiagramReqIF",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_DiagramReqIF_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_DiagramReqIF_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.EnumValue:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "EnumValue",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_EnumValue_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_EnumValue_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.Library:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Library",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Library_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_Library_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.SpecHierarchy:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SpecHierarchy",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SpecHierarchy_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_SpecHierarchy_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.SpecObject:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SpecObject",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SpecObject_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_SpecObject_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.SpecObjectShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SpecObjectShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SpecObjectShape_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_SpecObjectShape_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.SpecObjectType:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SpecObjectType",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SpecObjectType_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_SpecObjectType_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.SpecRelation:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SpecRelation",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SpecRelation_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_SpecRelation_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.SpecRelationShape:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SpecRelationShape",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SpecRelationShape_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_SpecRelationShape_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.SpecRelationType:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SpecRelationType",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SpecRelationType_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_SpecRelationType_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.Specification:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "Specification",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_Specification_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_Specification_ReqifStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		FillUpForm(inst, formGroup, probe)
	case *reqif.SpecificationType:
		formGroup := (&form.FormGroup{
			Name:      formName,
			Label:     inst.GetName(),
			TypeLabel: "SpecificationType",
		}).Stage(formStage)
		formGroup.HasSuppressButton = true
		formGroup.OnSave = &functionalStageSetFormCallback{
			onSave: func() {
				probe.stageOfInterest.ReqifStage.Lock()
				defer probe.stageOfInterest.ReqifStage.Unlock()
				probe.formStage.Checkout()
				saveStageSet_SpecificationType_ReqifStage(inst, probe, formGroup)
				if formGroup.HasSuppressButtonBeenPressed {
					inst.UnstageVoid(probe.stageOfInterest.ReqifStage)
					probe.stageOfInterest.Clean()
				}
				probe.stageOfInterest.ReqifStage.Commit()
				updateStageSetTable_SpecificationType_ReqifStage(probe)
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
