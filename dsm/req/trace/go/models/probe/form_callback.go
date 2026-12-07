// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"

	"github.com/fullstack-lang/gong/dsm/req/trace/go/models"
	req "github.com/fullstack-lang/gong/dsm/req/go/models"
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

func saveStageSet_ArchitecturalAllocation_Stage(
	inst *models.ArchitecturalAllocation,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Subsystem":
			FormDivBasicFieldToField(&inst.Subsystem, formDiv)
		case "Rationale":
			FormDivBasicFieldToField(&inst.Rationale, formDiv)
		case "Requirement":
			StageSetFormDivSelectFieldToField(&inst.Requirement, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), formDiv)
		}
	}
}

func saveStageSet_VerificationCase_Stage(
	inst *models.VerificationCase,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Method":
			StageSetFormDivEnumStringFieldToField(&inst.Method, formDiv)
		case "Procedure":
			FormDivBasicFieldToField(&inst.Procedure, formDiv)
		case "VerifiedRequirements":
			StageSetFormDivSliceOfPointersToField(inst, "VerifiedRequirements", &inst.VerifiedRequirements, func() []*req.SpecObject { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObject]() }, formDiv, probe)
		}
	}
}

func saveStageSet_AttributeDefinition_ReqStage(
	inst *req.AttributeDefinition,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&inst.Identifier, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&inst.LastChange, formDiv)
		case "Datatype":
			StageSetFormDivSelectFieldToField(&inst.Datatype, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.DatatypeDefinition](), formDiv)
		case "IsEditable":
			FormDivBasicFieldToField(&inst.IsEditable, formDiv)
		case "MultiValued":
			FormDivBasicFieldToField(&inst.MultiValued, formDiv)
		case "DefaultValue":
			FormDivBasicFieldToField(&inst.DefaultValue, formDiv)
		case "ShowInTable":
			FormDivBasicFieldToField(&inst.ShowInTable, formDiv)
		case "ShowInTitle":
			FormDivBasicFieldToField(&inst.ShowInTitle, formDiv)
		case "ShowInSubject":
			FormDivBasicFieldToField(&inst.ShowInSubject, formDiv)
		case "Rank":
			FormDivBasicFieldToField(&inst.Rank, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "req.SpecObjectType:SpecAttributes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecAttributes", func() []*req.SpecObjectType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObjectType]() }, func(owner *req.SpecObjectType) *[]*req.AttributeDefinition { return &owner.SpecAttributes }, formDiv, probe)
		case "req.SpecRelationType:SpecAttributes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecAttributes", func() []*req.SpecRelationType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelationType]() }, func(owner *req.SpecRelationType) *[]*req.AttributeDefinition { return &owner.SpecAttributes }, formDiv, probe)
		case "req.SpecificationType:SpecAttributes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecAttributes", func() []*req.SpecificationType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecificationType]() }, func(owner *req.SpecificationType) *[]*req.AttributeDefinition { return &owner.SpecAttributes }, formDiv, probe)
		}
	}
}

func saveStageSet_AttributeValue_ReqStage(
	inst *req.AttributeValue,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Definition":
			StageSetFormDivSelectFieldToField(&inst.Definition, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.AttributeDefinition](), formDiv)
		case "StringValue":
			FormDivBasicFieldToField(&inst.StringValue, formDiv)
		case "XHTMLValue":
			FormDivBasicFieldToField(&inst.XHTMLValue, formDiv)
		case "IntValue":
			FormDivBasicFieldToField(&inst.IntValue, formDiv)
		case "RealValue":
			FormDivBasicFieldToField(&inst.RealValue, formDiv)
		case "BoolValue":
			FormDivBasicFieldToField(&inst.BoolValue, formDiv)
		case "DateValue":
			FormDivBasicFieldToField(&inst.DateValue, formDiv)
		case "EnumValues":
			StageSetFormDivSliceOfPointersToField(inst, "EnumValues", &inst.EnumValues, func() []*req.EnumValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.EnumValue]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "req.SpecObject:Values":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Values", func() []*req.SpecObject { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObject]() }, func(owner *req.SpecObject) *[]*req.AttributeValue { return &owner.Values }, formDiv, probe)
		case "req.SpecRelation:Values":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Values", func() []*req.SpecRelation { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelation]() }, func(owner *req.SpecRelation) *[]*req.AttributeValue { return &owner.Values }, formDiv, probe)
		case "req.Specification:Values":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Values", func() []*req.Specification { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Specification]() }, func(owner *req.Specification) *[]*req.AttributeValue { return &owner.Values }, formDiv, probe)
		}
	}
}

func saveStageSet_DatatypeDefinition_ReqStage(
	inst *req.DatatypeDefinition,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&inst.Identifier, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&inst.LastChange, formDiv)
		case "Kind":
			StageSetFormDivEnumStringFieldToField(&inst.Kind, formDiv)
		case "MaxLength":
			FormDivBasicFieldToField(&inst.MaxLength, formDiv)
		case "Min":
			FormDivBasicFieldToField(&inst.Min, formDiv)
		case "Max":
			FormDivBasicFieldToField(&inst.Max, formDiv)
		case "Accuracy":
			FormDivBasicFieldToField(&inst.Accuracy, formDiv)
		case "SpecifiedValues":
			StageSetFormDivSliceOfPointersToField(inst, "SpecifiedValues", &inst.SpecifiedValues, func() []*req.EnumValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.EnumValue]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "req.Library:DatatypeDefinitions":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DatatypeDefinitions", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.DatatypeDefinition { return &owner.DatatypeDefinitions }, formDiv, probe)
		case "req.Library:DatatypesWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DatatypesWhoseNodeIsExpanded", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.DatatypeDefinition { return &owner.DatatypesWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_DiagramReq_ReqStage(
	inst *req.DiagramReq,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "IsEditable_":
			FormDivBasicFieldToField(&inst.IsEditable_, formDiv)
		case "IsShowPrefix":
			FormDivBasicFieldToField(&inst.IsShowPrefix, formDiv)
		case "IsInAutoLayoutMode":
			FormDivBasicFieldToField(&inst.IsInAutoLayoutMode, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "DefaultBoxWidth":
			FormDivBasicFieldToField(&inst.DefaultBoxWidth, formDiv)
		case "DefaultBoxHeigth":
			FormDivBasicFieldToField(&inst.DefaultBoxHeigth, formDiv)
		case "SpecObjects":
			StageSetFormDivSliceOfPointersToField(inst, "SpecObjects", &inst.SpecObjects, func() []*req.SpecObject { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObject]() }, formDiv, probe)
		case "SpecObject_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecObject_Shapes", &inst.SpecObject_Shapes, func() []*req.SpecObjectShape { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObjectShape]() }, formDiv, probe)
		case "SpecRelations":
			StageSetFormDivSliceOfPointersToField(inst, "SpecRelations", &inst.SpecRelations, func() []*req.SpecRelation { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelation]() }, formDiv, probe)
		case "SpecRelation_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecRelation_Shapes", &inst.SpecRelation_Shapes, func() []*req.SpecRelationShape { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelationShape]() }, formDiv, probe)
		case "IsSpecObjectsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSpecObjectsNodeExpanded, formDiv)
		case "IsSpecRelationsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSpecRelationsNodeExpanded, formDiv)
		case "req.Library:Diagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Diagrams", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.DiagramReq { return &owner.Diagrams }, formDiv, probe)
		case "req.Library:DiagramsWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DiagramsWhoseNodeIsExpanded", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.DiagramReq { return &owner.DiagramsWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_EnumValue_ReqStage(
	inst *req.EnumValue,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&inst.Identifier, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&inst.LastChange, formDiv)
		case "Key":
			FormDivBasicFieldToField(&inst.Key, formDiv)
		case "OtherContent":
			FormDivBasicFieldToField(&inst.OtherContent, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "req.AttributeValue:EnumValues":
			StageSetFormDivReverseSliceOfPointersToField(inst, "EnumValues", func() []*req.AttributeValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeValue]() }, func(owner *req.AttributeValue) *[]*req.EnumValue { return &owner.EnumValues }, formDiv, probe)
		case "req.DatatypeDefinition:SpecifiedValues":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecifiedValues", func() []*req.DatatypeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DatatypeDefinition]() }, func(owner *req.DatatypeDefinition) *[]*req.EnumValue { return &owner.SpecifiedValues }, formDiv, probe)
		}
	}
}

func saveStageSet_Library_ReqStage(
	inst *req.Library,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&inst.Identifier, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Comment":
			FormDivBasicFieldToField(&inst.Comment, formDiv)
		case "CreationTime":
			FormDivBasicFieldToField(&inst.CreationTime, formDiv)
		case "RepositoryID":
			FormDivBasicFieldToField(&inst.RepositoryID, formDiv)
		case "ReqIFToolID":
			FormDivBasicFieldToField(&inst.ReqIFToolID, formDiv)
		case "ReqIFVersion":
			FormDivBasicFieldToField(&inst.ReqIFVersion, formDiv)
		case "SourceToolID":
			FormDivBasicFieldToField(&inst.SourceToolID, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "SubLibraries":
			StageSetFormDivSliceOfPointersToField(inst, "SubLibraries", &inst.SubLibraries, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, formDiv, probe)
		case "DatatypeDefinitions":
			StageSetFormDivSliceOfPointersToField(inst, "DatatypeDefinitions", &inst.DatatypeDefinitions, func() []*req.DatatypeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DatatypeDefinition]() }, formDiv, probe)
		case "SpecObjectTypes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecObjectTypes", &inst.SpecObjectTypes, func() []*req.SpecObjectType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObjectType]() }, formDiv, probe)
		case "SpecificationTypes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecificationTypes", &inst.SpecificationTypes, func() []*req.SpecificationType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecificationType]() }, formDiv, probe)
		case "SpecRelationTypes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecRelationTypes", &inst.SpecRelationTypes, func() []*req.SpecRelationType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelationType]() }, formDiv, probe)
		case "SpecObjects":
			StageSetFormDivSliceOfPointersToField(inst, "SpecObjects", &inst.SpecObjects, func() []*req.SpecObject { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObject]() }, formDiv, probe)
		case "SpecRelations":
			StageSetFormDivSliceOfPointersToField(inst, "SpecRelations", &inst.SpecRelations, func() []*req.SpecRelation { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelation]() }, formDiv, probe)
		case "Specifications":
			StageSetFormDivSliceOfPointersToField(inst, "Specifications", &inst.Specifications, func() []*req.Specification { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Specification]() }, formDiv, probe)
		case "Diagrams":
			StageSetFormDivSliceOfPointersToField(inst, "Diagrams", &inst.Diagrams, func() []*req.DiagramReq { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DiagramReq]() }, formDiv, probe)
		case "IsRootLibrary":
			FormDivBasicFieldToField(&inst.IsRootLibrary, formDiv)
		case "NbPixPerCharacter":
			FormDivBasicFieldToField(&inst.NbPixPerCharacter, formDiv)
		case "LogoSVGFile":
			FormDivBasicFieldToField(&inst.LogoSVGFile, formDiv)
		case "IsSubLibrariesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSubLibrariesNodeExpanded, formDiv)
		case "SubLibrariesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SubLibrariesWhoseNodeIsExpanded", &inst.SubLibrariesWhoseNodeIsExpanded, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, formDiv, probe)
		case "IsSpecificationsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSpecificationsNodeExpanded, formDiv)
		case "SpecificationsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SpecificationsWhoseNodeIsExpanded", &inst.SpecificationsWhoseNodeIsExpanded, func() []*req.Specification { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Specification]() }, formDiv, probe)
		case "IsSpecObjectsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSpecObjectsNodeExpanded, formDiv)
		case "SpecObjectsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SpecObjectsWhoseNodeIsExpanded", &inst.SpecObjectsWhoseNodeIsExpanded, func() []*req.SpecObject { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObject]() }, formDiv, probe)
		case "IsSpecRelationsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSpecRelationsNodeExpanded, formDiv)
		case "SpecRelationsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SpecRelationsWhoseNodeIsExpanded", &inst.SpecRelationsWhoseNodeIsExpanded, func() []*req.SpecRelation { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelation]() }, formDiv, probe)
		case "IsSpecTypesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSpecTypesNodeExpanded, formDiv)
		case "SpecObjectTypesNodeExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SpecObjectTypesNodeExpanded", &inst.SpecObjectTypesNodeExpanded, func() []*req.SpecObjectType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObjectType]() }, formDiv, probe)
		case "SpecificationTypesExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SpecificationTypesExpanded", &inst.SpecificationTypesExpanded, func() []*req.SpecificationType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecificationType]() }, formDiv, probe)
		case "SpecRelationTypesNodeExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SpecRelationTypesNodeExpanded", &inst.SpecRelationTypesNodeExpanded, func() []*req.SpecRelationType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelationType]() }, formDiv, probe)
		case "IsDatatypesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDatatypesNodeExpanded, formDiv)
		case "DatatypesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DatatypesWhoseNodeIsExpanded", &inst.DatatypesWhoseNodeIsExpanded, func() []*req.DatatypeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DatatypeDefinition]() }, formDiv, probe)
		case "IsDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDiagramsNodeExpanded, formDiv)
		case "DiagramsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DiagramsWhoseNodeIsExpanded", &inst.DiagramsWhoseNodeIsExpanded, func() []*req.DiagramReq { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DiagramReq]() }, formDiv, probe)
		case "req.Library:SubLibraries":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SubLibraries", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.Library { return &owner.SubLibraries }, formDiv, probe)
		case "req.Library:SubLibrariesWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SubLibrariesWhoseNodeIsExpanded", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.Library { return &owner.SubLibrariesWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecHierarchy_ReqStage(
	inst *req.SpecHierarchy,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&inst.Identifier, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&inst.LastChange, formDiv)
		case "IsEditable":
			FormDivBasicFieldToField(&inst.IsEditable, formDiv)
		case "IsTableInternal":
			FormDivBasicFieldToField(&inst.IsTableInternal, formDiv)
		case "Object":
			StageSetFormDivSelectFieldToField(&inst.Object, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), formDiv)
		case "Children":
			StageSetFormDivSliceOfPointersToField(inst, "Children", &inst.Children, func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, formDiv, probe)
		case "IsChildrenNodeExpanded":
			FormDivBasicFieldToField(&inst.IsChildrenNodeExpanded, formDiv)
		case "ChildrenWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ChildrenWhoseNodeIsExpanded", &inst.ChildrenWhoseNodeIsExpanded, func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "req.SpecHierarchy:Children":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Children", func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, func(owner *req.SpecHierarchy) *[]*req.SpecHierarchy { return &owner.Children }, formDiv, probe)
		case "req.SpecHierarchy:ChildrenWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ChildrenWhoseNodeIsExpanded", func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, func(owner *req.SpecHierarchy) *[]*req.SpecHierarchy { return &owner.ChildrenWhoseNodeIsExpanded }, formDiv, probe)
		case "req.Specification:Children":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Children", func() []*req.Specification { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Specification]() }, func(owner *req.Specification) *[]*req.SpecHierarchy { return &owner.Children }, formDiv, probe)
		case "req.Specification:ChildrenWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ChildrenWhoseNodeIsExpanded", func() []*req.Specification { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Specification]() }, func(owner *req.Specification) *[]*req.SpecHierarchy { return &owner.ChildrenWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecObject_ReqStage(
	inst *req.SpecObject,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&inst.Identifier, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&inst.LastChange, formDiv)
		case "Type":
			StageSetFormDivSelectFieldToField(&inst.Type, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObjectType](), formDiv)
		case "PUID":
			FormDivBasicFieldToField(&inst.PUID, formDiv)
		case "ChapterName":
			FormDivBasicFieldToField(&inst.ChapterName, formDiv)
		case "Text":
			FormDivBasicFieldToField(&inst.Text, formDiv)
		case "Values":
			StageSetFormDivSliceOfPointersToField(inst, "Values", &inst.Values, func() []*req.AttributeValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeValue]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "LayoutDirection":
			StageSetFormDivEnumIntFieldToField(&inst.LayoutDirection, formDiv)
		case "models.VerificationCase:VerifiedRequirements":
			StageSetFormDivReverseSliceOfPointersToField(inst, "VerifiedRequirements", func() []*models.VerificationCase { return probe.stageOfInterest.GetInstancesByOrder[*models.VerificationCase]() }, func(owner *models.VerificationCase) *[]*req.SpecObject { return &owner.VerifiedRequirements }, formDiv, probe)
		case "req.DiagramReq:SpecObjects":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecObjects", func() []*req.DiagramReq { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DiagramReq]() }, func(owner *req.DiagramReq) *[]*req.SpecObject { return &owner.SpecObjects }, formDiv, probe)
		case "req.Library:SpecObjects":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecObjects", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecObject { return &owner.SpecObjects }, formDiv, probe)
		case "req.Library:SpecObjectsWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecObjectsWhoseNodeIsExpanded", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecObject { return &owner.SpecObjectsWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecObjectShape_ReqStage(
	inst *req.SpecObjectShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "SpecObject":
			StageSetFormDivSelectFieldToField(&inst.SpecObject, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		case "IsLayoutDirectionDifferent":
			FormDivBasicFieldToField(&inst.IsLayoutDirectionDifferent, formDiv)
		case "req.DiagramReq:SpecObject_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecObject_Shapes", func() []*req.DiagramReq { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DiagramReq]() }, func(owner *req.DiagramReq) *[]*req.SpecObjectShape { return &owner.SpecObject_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecObjectType_ReqStage(
	inst *req.SpecObjectType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&inst.Identifier, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&inst.LastChange, formDiv)
		case "SpecAttributes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecAttributes", &inst.SpecAttributes, func() []*req.AttributeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeDefinition]() }, formDiv, probe)
		case "IsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsNodeExpanded, formDiv)
		case "ShowIdentifier":
			FormDivBasicFieldToField(&inst.ShowIdentifier, formDiv)
		case "ShowName":
			FormDivBasicFieldToField(&inst.ShowName, formDiv)
		case "ShowRelations":
			FormDivBasicFieldToField(&inst.ShowRelations, formDiv)
		case "IsHeading":
			FormDivBasicFieldToField(&inst.IsHeading, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "req.Library:SpecObjectTypes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecObjectTypes", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecObjectType { return &owner.SpecObjectTypes }, formDiv, probe)
		case "req.Library:SpecObjectTypesNodeExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecObjectTypesNodeExpanded", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecObjectType { return &owner.SpecObjectTypesNodeExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecRelation_ReqStage(
	inst *req.SpecRelation,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&inst.Identifier, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&inst.LastChange, formDiv)
		case "Type":
			StageSetFormDivSelectFieldToField(&inst.Type, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecRelationType](), formDiv)
		case "Source":
			StageSetFormDivSelectFieldToField(&inst.Source, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), formDiv)
		case "Target":
			StageSetFormDivSelectFieldToField(&inst.Target, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), formDiv)
		case "Values":
			StageSetFormDivSliceOfPointersToField(inst, "Values", &inst.Values, func() []*req.AttributeValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeValue]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "req.DiagramReq:SpecRelations":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecRelations", func() []*req.DiagramReq { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DiagramReq]() }, func(owner *req.DiagramReq) *[]*req.SpecRelation { return &owner.SpecRelations }, formDiv, probe)
		case "req.Library:SpecRelations":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecRelations", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecRelation { return &owner.SpecRelations }, formDiv, probe)
		case "req.Library:SpecRelationsWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecRelationsWhoseNodeIsExpanded", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecRelation { return &owner.SpecRelationsWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecRelationShape_ReqStage(
	inst *req.SpecRelationShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "SpecRelation":
			StageSetFormDivSelectFieldToField(&inst.SpecRelation, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecRelation](), formDiv)
		case "Start":
			StageSetFormDivSelectFieldToField(&inst.Start, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), formDiv)
		case "End":
			StageSetFormDivSelectFieldToField(&inst.End, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), formDiv)
		case "StartRatio":
			FormDivBasicFieldToField(&inst.StartRatio, formDiv)
		case "EndRatio":
			FormDivBasicFieldToField(&inst.EndRatio, formDiv)
		case "StartOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.StartOrientation, formDiv)
		case "EndOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.EndOrientation, formDiv)
		case "CornerOffsetRatio":
			FormDivBasicFieldToField(&inst.CornerOffsetRatio, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		case "req.DiagramReq:SpecRelation_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecRelation_Shapes", func() []*req.DiagramReq { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DiagramReq]() }, func(owner *req.DiagramReq) *[]*req.SpecRelationShape { return &owner.SpecRelation_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecRelationType_ReqStage(
	inst *req.SpecRelationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&inst.Identifier, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&inst.LastChange, formDiv)
		case "SpecAttributes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecAttributes", &inst.SpecAttributes, func() []*req.AttributeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeDefinition]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "req.Library:SpecRelationTypes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecRelationTypes", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecRelationType { return &owner.SpecRelationTypes }, formDiv, probe)
		case "req.Library:SpecRelationTypesNodeExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecRelationTypesNodeExpanded", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecRelationType { return &owner.SpecRelationTypesNodeExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_Specification_ReqStage(
	inst *req.Specification,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&inst.Identifier, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&inst.LastChange, formDiv)
		case "Type":
			StageSetFormDivSelectFieldToField(&inst.Type, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecificationType](), formDiv)
		case "Children":
			StageSetFormDivSliceOfPointersToField(inst, "Children", &inst.Children, func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, formDiv, probe)
		case "Values":
			StageSetFormDivSliceOfPointersToField(inst, "Values", &inst.Values, func() []*req.AttributeValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeValue]() }, formDiv, probe)
		case "IsChildrenNodeExpanded":
			FormDivBasicFieldToField(&inst.IsChildrenNodeExpanded, formDiv)
		case "ChildrenWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ChildrenWhoseNodeIsExpanded", &inst.ChildrenWhoseNodeIsExpanded, func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, formDiv, probe)
		case "IsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsNodeExpanded, formDiv)
		case "IsSelected":
			FormDivBasicFieldToField(&inst.IsSelected, formDiv)
		case "IsWithHeadingNumbering":
			FormDivBasicFieldToField(&inst.IsWithHeadingNumbering, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "req.Library:Specifications":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Specifications", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.Specification { return &owner.Specifications }, formDiv, probe)
		case "req.Library:SpecificationsWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecificationsWhoseNodeIsExpanded", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.Specification { return &owner.SpecificationsWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecificationType_ReqStage(
	inst *req.SpecificationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&inst.Identifier, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&inst.LastChange, formDiv)
		case "SpecAttributes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecAttributes", &inst.SpecAttributes, func() []*req.AttributeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeDefinition]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "req.Library:SpecificationTypes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecificationTypes", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecificationType { return &owner.SpecificationTypes }, formDiv, probe)
		case "req.Library:SpecificationTypesExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecificationTypesExpanded", func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecificationType { return &owner.SpecificationTypesExpanded }, formDiv, probe)
		}
	}
}


func StageSetNewInstance_ArchitecturalAllocation_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ArchitecturalAllocation",
	}).Stage(probe.formStage)
	inst := new(models.ArchitecturalAllocation)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_ArchitecturalAllocation_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_ArchitecturalAllocation_Stage(probe)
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

func StageSetNewInstance_VerificationCase_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New VerificationCase",
	}).Stage(probe.formStage)
	inst := new(models.VerificationCase)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_VerificationCase_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_VerificationCase_Stage(probe)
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

func StageSetNewInstance_AttributeDefinition_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AttributeDefinition",
	}).Stage(probe.formStage)
	inst := new(req.AttributeDefinition)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_AttributeDefinition_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_AttributeDefinition_ReqStage(probe)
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

func StageSetNewInstance_AttributeValue_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AttributeValue",
	}).Stage(probe.formStage)
	inst := new(req.AttributeValue)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_AttributeValue_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_AttributeValue_ReqStage(probe)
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

func StageSetNewInstance_DatatypeDefinition_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DatatypeDefinition",
	}).Stage(probe.formStage)
	inst := new(req.DatatypeDefinition)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_DatatypeDefinition_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_DatatypeDefinition_ReqStage(probe)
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

func StageSetNewInstance_DiagramReq_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DiagramReq",
	}).Stage(probe.formStage)
	inst := new(req.DiagramReq)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_DiagramReq_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_DiagramReq_ReqStage(probe)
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

func StageSetNewInstance_EnumValue_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New EnumValue",
	}).Stage(probe.formStage)
	inst := new(req.EnumValue)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_EnumValue_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_EnumValue_ReqStage(probe)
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

func StageSetNewInstance_Library_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Library",
	}).Stage(probe.formStage)
	inst := new(req.Library)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_Library_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_Library_ReqStage(probe)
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

func StageSetNewInstance_SpecHierarchy_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecHierarchy",
	}).Stage(probe.formStage)
	inst := new(req.SpecHierarchy)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_SpecHierarchy_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_SpecHierarchy_ReqStage(probe)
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

func StageSetNewInstance_SpecObject_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecObject",
	}).Stage(probe.formStage)
	inst := new(req.SpecObject)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_SpecObject_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_SpecObject_ReqStage(probe)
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

func StageSetNewInstance_SpecObjectShape_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecObjectShape",
	}).Stage(probe.formStage)
	inst := new(req.SpecObjectShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_SpecObjectShape_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_SpecObjectShape_ReqStage(probe)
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

func StageSetNewInstance_SpecObjectType_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecObjectType",
	}).Stage(probe.formStage)
	inst := new(req.SpecObjectType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_SpecObjectType_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_SpecObjectType_ReqStage(probe)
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

func StageSetNewInstance_SpecRelation_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecRelation",
	}).Stage(probe.formStage)
	inst := new(req.SpecRelation)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_SpecRelation_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_SpecRelation_ReqStage(probe)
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

func StageSetNewInstance_SpecRelationShape_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecRelationShape",
	}).Stage(probe.formStage)
	inst := new(req.SpecRelationShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_SpecRelationShape_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_SpecRelationShape_ReqStage(probe)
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

func StageSetNewInstance_SpecRelationType_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecRelationType",
	}).Stage(probe.formStage)
	inst := new(req.SpecRelationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_SpecRelationType_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_SpecRelationType_ReqStage(probe)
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

func StageSetNewInstance_Specification_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Specification",
	}).Stage(probe.formStage)
	inst := new(req.Specification)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_Specification_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_Specification_ReqStage(probe)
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

func StageSetNewInstance_SpecificationType_ReqStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecificationType",
	}).Stage(probe.formStage)
	inst := new(req.SpecificationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqStage.Lock()
			defer probe.stageOfInterest.ReqStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqStage)
			saveStageSet_SpecificationType_ReqStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.ReqStage.Commit()
			updateStageSetTable_SpecificationType_ReqStage(probe)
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

