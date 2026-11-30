// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"

	"github.com/fullstack-lang/gong/dsm/reqif/trace/go/models"
	reqif "github.com/fullstack-lang/gong/dsm/reqif/go/models"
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
			StageSetFormDivSelectFieldToField(&inst.Requirement, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.SpecObject](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "VerifiedRequirements", &inst.VerifiedRequirements, func() []*reqif.SpecObject { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecObject]() }, formDiv, probe)
		}
	}
}

func saveStageSet_AttributeDefinition_ReqifStage(
	inst *reqif.AttributeDefinition,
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
			StageSetFormDivSelectFieldToField(&inst.Datatype, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.DatatypeDefinition](), formDiv)
		case "IsEditable":
			FormDivBasicFieldToField(&inst.IsEditable, formDiv)
		case "MultiValued":
			FormDivBasicFieldToField(&inst.MultiValued, formDiv)
		case "DefaultValue":
			FormDivBasicFieldToField(&inst.DefaultValue, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_AttributeValue_ReqifStage(
	inst *reqif.AttributeValue,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Definition":
			StageSetFormDivSelectFieldToField(&inst.Definition, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.AttributeDefinition](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "EnumValues", &inst.EnumValues, func() []*reqif.EnumValue { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.EnumValue]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_DatatypeDefinition_ReqifStage(
	inst *reqif.DatatypeDefinition,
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
			StageSetFormDivSliceOfPointersToField(inst, "SpecifiedValues", &inst.SpecifiedValues, func() []*reqif.EnumValue { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.EnumValue]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_DiagramReqIF_ReqifStage(
	inst *reqif.DiagramReqIF,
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
			StageSetFormDivSliceOfPointersToField(inst, "SpecObjects", &inst.SpecObjects, func() []*reqif.SpecObject { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecObject]() }, formDiv, probe)
		case "SpecObject_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecObject_Shapes", &inst.SpecObject_Shapes, func() []*reqif.SpecObjectShape { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecObjectShape]() }, formDiv, probe)
		case "SpecRelations":
			StageSetFormDivSliceOfPointersToField(inst, "SpecRelations", &inst.SpecRelations, func() []*reqif.SpecRelation { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecRelation]() }, formDiv, probe)
		case "SpecRelation_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecRelation_Shapes", &inst.SpecRelation_Shapes, func() []*reqif.SpecRelationShape { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecRelationShape]() }, formDiv, probe)
		case "IsSpecObjectsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSpecObjectsNodeExpanded, formDiv)
		case "IsSpecRelationsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSpecRelationsNodeExpanded, formDiv)
		}
	}
}

func saveStageSet_EnumValue_ReqifStage(
	inst *reqif.EnumValue,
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
		}
	}
}

func saveStageSet_Library_ReqifStage(
	inst *reqif.Library,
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
			StageSetFormDivSliceOfPointersToField(inst, "SubLibraries", &inst.SubLibraries, func() []*reqif.Library { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.Library]() }, formDiv, probe)
		case "DatatypeDefinitions":
			StageSetFormDivSliceOfPointersToField(inst, "DatatypeDefinitions", &inst.DatatypeDefinitions, func() []*reqif.DatatypeDefinition { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.DatatypeDefinition]() }, formDiv, probe)
		case "SpecObjectTypes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecObjectTypes", &inst.SpecObjectTypes, func() []*reqif.SpecObjectType { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecObjectType]() }, formDiv, probe)
		case "SpecificationTypes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecificationTypes", &inst.SpecificationTypes, func() []*reqif.SpecificationType { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecificationType]() }, formDiv, probe)
		case "SpecRelationTypes":
			StageSetFormDivSliceOfPointersToField(inst, "SpecRelationTypes", &inst.SpecRelationTypes, func() []*reqif.SpecRelationType { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecRelationType]() }, formDiv, probe)
		case "SpecObjects":
			StageSetFormDivSliceOfPointersToField(inst, "SpecObjects", &inst.SpecObjects, func() []*reqif.SpecObject { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecObject]() }, formDiv, probe)
		case "SpecRelations":
			StageSetFormDivSliceOfPointersToField(inst, "SpecRelations", &inst.SpecRelations, func() []*reqif.SpecRelation { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecRelation]() }, formDiv, probe)
		case "Specifications":
			StageSetFormDivSliceOfPointersToField(inst, "Specifications", &inst.Specifications, func() []*reqif.Specification { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.Specification]() }, formDiv, probe)
		case "Diagrams":
			StageSetFormDivSliceOfPointersToField(inst, "Diagrams", &inst.Diagrams, func() []*reqif.DiagramReqIF { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.DiagramReqIF]() }, formDiv, probe)
		case "IsRootLibrary":
			FormDivBasicFieldToField(&inst.IsRootLibrary, formDiv)
		case "NbPixPerCharacter":
			FormDivBasicFieldToField(&inst.NbPixPerCharacter, formDiv)
		case "LogoSVGFile":
			FormDivBasicFieldToField(&inst.LogoSVGFile, formDiv)
		case "IsSubLibrariesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSubLibrariesNodeExpanded, formDiv)
		case "SubLibrariesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SubLibrariesWhoseNodeIsExpanded", &inst.SubLibrariesWhoseNodeIsExpanded, func() []*reqif.Library { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.Library]() }, formDiv, probe)
		case "IsSpecificationsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSpecificationsNodeExpanded, formDiv)
		case "SpecificationsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SpecificationsWhoseNodeIsExpanded", &inst.SpecificationsWhoseNodeIsExpanded, func() []*reqif.Specification { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.Specification]() }, formDiv, probe)
		case "IsSpecObjectsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSpecObjectsNodeExpanded, formDiv)
		case "SpecObjectsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SpecObjectsWhoseNodeIsExpanded", &inst.SpecObjectsWhoseNodeIsExpanded, func() []*reqif.SpecObject { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecObject]() }, formDiv, probe)
		case "IsSpecRelationsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSpecRelationsNodeExpanded, formDiv)
		case "SpecRelationsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SpecRelationsWhoseNodeIsExpanded", &inst.SpecRelationsWhoseNodeIsExpanded, func() []*reqif.SpecRelation { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecRelation]() }, formDiv, probe)
		case "IsSpecTypesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSpecTypesNodeExpanded, formDiv)
		case "SpecObjectTypesNodeExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SpecObjectTypesNodeExpanded", &inst.SpecObjectTypesNodeExpanded, func() []*reqif.SpecObjectType { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecObjectType]() }, formDiv, probe)
		case "SpecificationTypesExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SpecificationTypesExpanded", &inst.SpecificationTypesExpanded, func() []*reqif.SpecificationType { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecificationType]() }, formDiv, probe)
		case "SpecRelationTypesNodeExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SpecRelationTypesNodeExpanded", &inst.SpecRelationTypesNodeExpanded, func() []*reqif.SpecRelationType { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecRelationType]() }, formDiv, probe)
		case "IsDatatypesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDatatypesNodeExpanded, formDiv)
		case "DatatypesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DatatypesWhoseNodeIsExpanded", &inst.DatatypesWhoseNodeIsExpanded, func() []*reqif.DatatypeDefinition { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.DatatypeDefinition]() }, formDiv, probe)
		case "IsDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDiagramsNodeExpanded, formDiv)
		case "DiagramsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DiagramsWhoseNodeIsExpanded", &inst.DiagramsWhoseNodeIsExpanded, func() []*reqif.DiagramReqIF { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.DiagramReqIF]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecHierarchy_ReqifStage(
	inst *reqif.SpecHierarchy,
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
			StageSetFormDivSelectFieldToField(&inst.Object, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.SpecObject](), formDiv)
		case "Children":
			StageSetFormDivSliceOfPointersToField(inst, "Children", &inst.Children, func() []*reqif.SpecHierarchy { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecHierarchy]() }, formDiv, probe)
		case "IsChildrenNodeExpanded":
			FormDivBasicFieldToField(&inst.IsChildrenNodeExpanded, formDiv)
		case "ChildrenWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ChildrenWhoseNodeIsExpanded", &inst.ChildrenWhoseNodeIsExpanded, func() []*reqif.SpecHierarchy { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecHierarchy]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_SpecObject_ReqifStage(
	inst *reqif.SpecObject,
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
			StageSetFormDivSelectFieldToField(&inst.Type, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.SpecObjectType](), formDiv)
		case "PUID":
			FormDivBasicFieldToField(&inst.PUID, formDiv)
		case "ChapterName":
			FormDivBasicFieldToField(&inst.ChapterName, formDiv)
		case "Text":
			FormDivBasicFieldToField(&inst.Text, formDiv)
		case "Values":
			StageSetFormDivSliceOfPointersToField(inst, "Values", &inst.Values, func() []*reqif.AttributeValue { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.AttributeValue]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_SpecObjectShape_ReqifStage(
	inst *reqif.SpecObjectShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "SpecObject":
			StageSetFormDivSelectFieldToField(&inst.SpecObject, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.SpecObject](), formDiv)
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
		}
	}
}

func saveStageSet_SpecObjectType_ReqifStage(
	inst *reqif.SpecObjectType,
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
			StageSetFormDivSliceOfPointersToField(inst, "SpecAttributes", &inst.SpecAttributes, func() []*reqif.AttributeDefinition { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.AttributeDefinition]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_SpecRelation_ReqifStage(
	inst *reqif.SpecRelation,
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
			StageSetFormDivSelectFieldToField(&inst.Type, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.SpecRelationType](), formDiv)
		case "Source":
			StageSetFormDivSelectFieldToField(&inst.Source, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.SpecObject](), formDiv)
		case "Target":
			StageSetFormDivSelectFieldToField(&inst.Target, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.SpecObject](), formDiv)
		case "Values":
			StageSetFormDivSliceOfPointersToField(inst, "Values", &inst.Values, func() []*reqif.AttributeValue { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.AttributeValue]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_SpecRelationShape_ReqifStage(
	inst *reqif.SpecRelationShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "SpecRelation":
			StageSetFormDivSelectFieldToField(&inst.SpecRelation, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.SpecRelation](), formDiv)
		case "Start":
			StageSetFormDivSelectFieldToField(&inst.Start, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.SpecObject](), formDiv)
		case "End":
			StageSetFormDivSelectFieldToField(&inst.End, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.SpecObject](), formDiv)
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
		}
	}
}

func saveStageSet_SpecRelationType_ReqifStage(
	inst *reqif.SpecRelationType,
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
			StageSetFormDivSliceOfPointersToField(inst, "SpecAttributes", &inst.SpecAttributes, func() []*reqif.AttributeDefinition { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.AttributeDefinition]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_Specification_ReqifStage(
	inst *reqif.Specification,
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
			StageSetFormDivSelectFieldToField(&inst.Type, probe.stageOfInterest.ReqifStage.GetInstancesSet[*reqif.SpecificationType](), formDiv)
		case "Children":
			StageSetFormDivSliceOfPointersToField(inst, "Children", &inst.Children, func() []*reqif.SpecHierarchy { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecHierarchy]() }, formDiv, probe)
		case "Values":
			StageSetFormDivSliceOfPointersToField(inst, "Values", &inst.Values, func() []*reqif.AttributeValue { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.AttributeValue]() }, formDiv, probe)
		case "IsChildrenNodeExpanded":
			FormDivBasicFieldToField(&inst.IsChildrenNodeExpanded, formDiv)
		case "ChildrenWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ChildrenWhoseNodeIsExpanded", &inst.ChildrenWhoseNodeIsExpanded, func() []*reqif.SpecHierarchy { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.SpecHierarchy]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_SpecificationType_ReqifStage(
	inst *reqif.SpecificationType,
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
			StageSetFormDivSliceOfPointersToField(inst, "SpecAttributes", &inst.SpecAttributes, func() []*reqif.AttributeDefinition { return probe.stageOfInterest.ReqifStage.GetInstancesByOrder[*reqif.AttributeDefinition]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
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

func StageSetNewInstance_AttributeDefinition_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AttributeDefinition",
	}).Stage(probe.formStage)
	inst := new(reqif.AttributeDefinition)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_AttributeDefinition_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_AttributeDefinition_ReqifStage(probe)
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

func StageSetNewInstance_AttributeValue_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AttributeValue",
	}).Stage(probe.formStage)
	inst := new(reqif.AttributeValue)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_AttributeValue_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_AttributeValue_ReqifStage(probe)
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

func StageSetNewInstance_DatatypeDefinition_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DatatypeDefinition",
	}).Stage(probe.formStage)
	inst := new(reqif.DatatypeDefinition)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_DatatypeDefinition_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_DatatypeDefinition_ReqifStage(probe)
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

func StageSetNewInstance_DiagramReqIF_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DiagramReqIF",
	}).Stage(probe.formStage)
	inst := new(reqif.DiagramReqIF)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_DiagramReqIF_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_DiagramReqIF_ReqifStage(probe)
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

func StageSetNewInstance_EnumValue_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New EnumValue",
	}).Stage(probe.formStage)
	inst := new(reqif.EnumValue)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_EnumValue_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_EnumValue_ReqifStage(probe)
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

func StageSetNewInstance_Library_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Library",
	}).Stage(probe.formStage)
	inst := new(reqif.Library)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_Library_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_Library_ReqifStage(probe)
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

func StageSetNewInstance_SpecHierarchy_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecHierarchy",
	}).Stage(probe.formStage)
	inst := new(reqif.SpecHierarchy)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_SpecHierarchy_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_SpecHierarchy_ReqifStage(probe)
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

func StageSetNewInstance_SpecObject_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecObject",
	}).Stage(probe.formStage)
	inst := new(reqif.SpecObject)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_SpecObject_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_SpecObject_ReqifStage(probe)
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

func StageSetNewInstance_SpecObjectShape_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecObjectShape",
	}).Stage(probe.formStage)
	inst := new(reqif.SpecObjectShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_SpecObjectShape_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_SpecObjectShape_ReqifStage(probe)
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

func StageSetNewInstance_SpecObjectType_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecObjectType",
	}).Stage(probe.formStage)
	inst := new(reqif.SpecObjectType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_SpecObjectType_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_SpecObjectType_ReqifStage(probe)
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

func StageSetNewInstance_SpecRelation_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecRelation",
	}).Stage(probe.formStage)
	inst := new(reqif.SpecRelation)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_SpecRelation_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_SpecRelation_ReqifStage(probe)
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

func StageSetNewInstance_SpecRelationShape_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecRelationShape",
	}).Stage(probe.formStage)
	inst := new(reqif.SpecRelationShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_SpecRelationShape_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_SpecRelationShape_ReqifStage(probe)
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

func StageSetNewInstance_SpecRelationType_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecRelationType",
	}).Stage(probe.formStage)
	inst := new(reqif.SpecRelationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_SpecRelationType_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_SpecRelationType_ReqifStage(probe)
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

func StageSetNewInstance_Specification_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Specification",
	}).Stage(probe.formStage)
	inst := new(reqif.Specification)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_Specification_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_Specification_ReqifStage(probe)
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

func StageSetNewInstance_SpecificationType_ReqifStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecificationType",
	}).Stage(probe.formStage)
	inst := new(reqif.SpecificationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ReqifStage.Lock()
			defer probe.stageOfInterest.ReqifStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ReqifStage)
			saveStageSet_SpecificationType_ReqifStage(inst, probe, formGroup)
			probe.stageOfInterest.ReqifStage.Commit()
			updateStageSetTable_SpecificationType_ReqifStage(probe)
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

