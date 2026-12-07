// generated code - do not edit
package probe

import (
	"sort"
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/req/trace/go/models"
	req "github.com/fullstack-lang/gong/dsm/req/go/models"
)

const FormName = "Form"

var (
	_ = sort.Strings
	_ = strings.Join
)

func FillUpForm(
	instance any,
	formGroup *form.FormGroup,
	probe *Probe,
) {
	switch inst := instance.(type) {
	case *models.ArchitecturalAllocation:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Subsystem", inst.Subsystem, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Rationale", inst.Rationale, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Requirement", inst.Requirement, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), probe.formStage)
	case *models.VerificationCase:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetEnumStringFieldToForm("Method", inst.Method, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("Procedure", inst.Procedure, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("VerifiedRequirements", &inst.VerifiedRequirements, func() []*req.SpecObject { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObject]() }, "req.SpecObject", formGroup, probe)
	case *req.AttributeDefinition:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Datatype", inst.Datatype, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.DatatypeDefinition](), probe.formStage)
		StageSetBasicFieldtoForm("IsEditable", inst.IsEditable, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("MultiValued", inst.MultiValued, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultValue", inst.DefaultValue, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ShowInTable", inst.ShowInTable, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ShowInTitle", inst.ShowInTitle, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ShowInSubject", inst.ShowInSubject, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Rank", inst.Rank, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.AttributeValues {
				if src.Definition == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.AttributeValue", "Definition", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("req.SpecObjectType", "SpecAttributes", inst, func() []*req.SpecObjectType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObjectType]() }, func(owner *req.SpecObjectType) *[]*req.AttributeDefinition { return &owner.SpecAttributes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.SpecRelationType", "SpecAttributes", inst, func() []*req.SpecRelationType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelationType]() }, func(owner *req.SpecRelationType) *[]*req.AttributeDefinition { return &owner.SpecAttributes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.SpecificationType", "SpecAttributes", inst, func() []*req.SpecificationType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecificationType]() }, func(owner *req.SpecificationType) *[]*req.AttributeDefinition { return &owner.SpecAttributes }, formGroup, probe)
	case *req.AttributeValue:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationFieldToForm("Definition", inst.Definition, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.AttributeDefinition](), probe.formStage)
		StageSetBasicFieldtoForm("StringValue", inst.StringValue, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("XHTMLValue", inst.XHTMLValue, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("IntValue", inst.IntValue, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RealValue", inst.RealValue, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("BoolValue", inst.BoolValue, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DateValue", inst.DateValue, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("EnumValues", &inst.EnumValues, func() []*req.EnumValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.EnumValue]() }, "req.EnumValue", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("req.SpecObject", "Values", inst, func() []*req.SpecObject { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObject]() }, func(owner *req.SpecObject) *[]*req.AttributeValue { return &owner.Values }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.SpecRelation", "Values", inst, func() []*req.SpecRelation { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelation]() }, func(owner *req.SpecRelation) *[]*req.AttributeValue { return &owner.Values }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Specification", "Values", inst, func() []*req.Specification { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Specification]() }, func(owner *req.Specification) *[]*req.AttributeValue { return &owner.Values }, formGroup, probe)
	case *req.DatatypeDefinition:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("Kind", inst.Kind, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("MaxLength", inst.MaxLength, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Min", inst.Min, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Max", inst.Max, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Accuracy", inst.Accuracy, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SpecifiedValues", &inst.SpecifiedValues, func() []*req.EnumValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.EnumValue]() }, "req.EnumValue", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.AttributeDefinitions {
				if src.Datatype == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.AttributeDefinition", "Datatype", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("req.Library", "DatatypeDefinitions", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.DatatypeDefinition { return &owner.DatatypeDefinitions }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Library", "DatatypesWhoseNodeIsExpanded", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.DatatypeDefinition { return &owner.DatatypesWhoseNodeIsExpanded }, formGroup, probe)
	case *req.DiagramReq:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsChecked", inst.IsChecked, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsEditable_", inst.IsEditable_, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsShowPrefix", inst.IsShowPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsInAutoLayoutMode", inst.IsInAutoLayoutMode, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultBoxWidth", inst.DefaultBoxWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultBoxHeigth", inst.DefaultBoxHeigth, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SpecObjects", &inst.SpecObjects, func() []*req.SpecObject { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObject]() }, "req.SpecObject", formGroup, probe)
		StageSetAssociationSliceToForm("SpecObject_Shapes", &inst.SpecObject_Shapes, func() []*req.SpecObjectShape { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObjectShape]() }, "req.SpecObjectShape", formGroup, probe)
		StageSetAssociationSliceToForm("SpecRelations", &inst.SpecRelations, func() []*req.SpecRelation { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelation]() }, "req.SpecRelation", formGroup, probe)
		StageSetAssociationSliceToForm("SpecRelation_Shapes", &inst.SpecRelation_Shapes, func() []*req.SpecRelationShape { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelationShape]() }, "req.SpecRelationShape", formGroup, probe)
		StageSetBasicFieldtoForm("IsSpecObjectsNodeExpanded", inst.IsSpecObjectsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsSpecRelationsNodeExpanded", inst.IsSpecRelationsNodeExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("req.Library", "Diagrams", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.DiagramReq { return &owner.Diagrams }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Library", "DiagramsWhoseNodeIsExpanded", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.DiagramReq { return &owner.DiagramsWhoseNodeIsExpanded }, formGroup, probe)
	case *req.EnumValue:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Key", inst.Key, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("OtherContent", inst.OtherContent, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("req.AttributeValue", "EnumValues", inst, func() []*req.AttributeValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeValue]() }, func(owner *req.AttributeValue) *[]*req.EnumValue { return &owner.EnumValues }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.DatatypeDefinition", "SpecifiedValues", inst, func() []*req.DatatypeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DatatypeDefinition]() }, func(owner *req.DatatypeDefinition) *[]*req.EnumValue { return &owner.SpecifiedValues }, formGroup, probe)
	case *req.Library:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Comment", inst.Comment, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CreationTime", inst.CreationTime, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RepositoryID", inst.RepositoryID, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ReqIFToolID", inst.ReqIFToolID, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ReqIFVersion", inst.ReqIFVersion, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SourceToolID", inst.SourceToolID, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SubLibraries", &inst.SubLibraries, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, "req.Library", formGroup, probe)
		StageSetAssociationSliceToForm("DatatypeDefinitions", &inst.DatatypeDefinitions, func() []*req.DatatypeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DatatypeDefinition]() }, "req.DatatypeDefinition", formGroup, probe)
		StageSetAssociationSliceToForm("SpecObjectTypes", &inst.SpecObjectTypes, func() []*req.SpecObjectType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObjectType]() }, "req.SpecObjectType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecificationTypes", &inst.SpecificationTypes, func() []*req.SpecificationType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecificationType]() }, "req.SpecificationType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecRelationTypes", &inst.SpecRelationTypes, func() []*req.SpecRelationType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelationType]() }, "req.SpecRelationType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecObjects", &inst.SpecObjects, func() []*req.SpecObject { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObject]() }, "req.SpecObject", formGroup, probe)
		StageSetAssociationSliceToForm("SpecRelations", &inst.SpecRelations, func() []*req.SpecRelation { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelation]() }, "req.SpecRelation", formGroup, probe)
		StageSetAssociationSliceToForm("Specifications", &inst.Specifications, func() []*req.Specification { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Specification]() }, "req.Specification", formGroup, probe)
		StageSetAssociationSliceToForm("Diagrams", &inst.Diagrams, func() []*req.DiagramReq { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DiagramReq]() }, "req.DiagramReq", formGroup, probe)
		StageSetBasicFieldtoForm("IsRootLibrary", inst.IsRootLibrary, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NbPixPerCharacter", inst.NbPixPerCharacter, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("LogoSVGFile", inst.LogoSVGFile, probe.formStage, formGroup, false, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("IsSubLibrariesNodeExpanded", inst.IsSubLibrariesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SubLibrariesWhoseNodeIsExpanded", &inst.SubLibrariesWhoseNodeIsExpanded, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, "req.Library", formGroup, probe)
		StageSetBasicFieldtoForm("IsSpecificationsNodeExpanded", inst.IsSpecificationsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SpecificationsWhoseNodeIsExpanded", &inst.SpecificationsWhoseNodeIsExpanded, func() []*req.Specification { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Specification]() }, "req.Specification", formGroup, probe)
		StageSetBasicFieldtoForm("IsSpecObjectsNodeExpanded", inst.IsSpecObjectsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SpecObjectsWhoseNodeIsExpanded", &inst.SpecObjectsWhoseNodeIsExpanded, func() []*req.SpecObject { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObject]() }, "req.SpecObject", formGroup, probe)
		StageSetBasicFieldtoForm("IsSpecRelationsNodeExpanded", inst.IsSpecRelationsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SpecRelationsWhoseNodeIsExpanded", &inst.SpecRelationsWhoseNodeIsExpanded, func() []*req.SpecRelation { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelation]() }, "req.SpecRelation", formGroup, probe)
		StageSetBasicFieldtoForm("IsSpecTypesNodeExpanded", inst.IsSpecTypesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SpecObjectTypesNodeExpanded", &inst.SpecObjectTypesNodeExpanded, func() []*req.SpecObjectType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObjectType]() }, "req.SpecObjectType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecificationTypesExpanded", &inst.SpecificationTypesExpanded, func() []*req.SpecificationType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecificationType]() }, "req.SpecificationType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecRelationTypesNodeExpanded", &inst.SpecRelationTypesNodeExpanded, func() []*req.SpecRelationType { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecRelationType]() }, "req.SpecRelationType", formGroup, probe)
		StageSetBasicFieldtoForm("IsDatatypesNodeExpanded", inst.IsDatatypesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DatatypesWhoseNodeIsExpanded", &inst.DatatypesWhoseNodeIsExpanded, func() []*req.DatatypeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DatatypeDefinition]() }, "req.DatatypeDefinition", formGroup, probe)
		StageSetBasicFieldtoForm("IsDiagramsNodeExpanded", inst.IsDiagramsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DiagramsWhoseNodeIsExpanded", &inst.DiagramsWhoseNodeIsExpanded, func() []*req.DiagramReq { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DiagramReq]() }, "req.DiagramReq", formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Library", "SubLibraries", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.Library { return &owner.SubLibraries }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Library", "SubLibrariesWhoseNodeIsExpanded", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.Library { return &owner.SubLibrariesWhoseNodeIsExpanded }, formGroup, probe)
	case *req.SpecHierarchy:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsEditable", inst.IsEditable, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsTableInternal", inst.IsTableInternal, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Object", inst.Object, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), probe.formStage)
		StageSetAssociationSliceToForm("Children", &inst.Children, func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, "req.SpecHierarchy", formGroup, probe)
		StageSetBasicFieldtoForm("IsChildrenNodeExpanded", inst.IsChildrenNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ChildrenWhoseNodeIsExpanded", &inst.ChildrenWhoseNodeIsExpanded, func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, "req.SpecHierarchy", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("req.SpecHierarchy", "Children", inst, func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, func(owner *req.SpecHierarchy) *[]*req.SpecHierarchy { return &owner.Children }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.SpecHierarchy", "ChildrenWhoseNodeIsExpanded", inst, func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, func(owner *req.SpecHierarchy) *[]*req.SpecHierarchy { return &owner.ChildrenWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Specification", "Children", inst, func() []*req.Specification { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Specification]() }, func(owner *req.Specification) *[]*req.SpecHierarchy { return &owner.Children }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Specification", "ChildrenWhoseNodeIsExpanded", inst, func() []*req.Specification { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Specification]() }, func(owner *req.Specification) *[]*req.SpecHierarchy { return &owner.ChildrenWhoseNodeIsExpanded }, formGroup, probe)
	case *req.SpecObject:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Type", inst.Type, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObjectType](), probe.formStage)
		StageSetBasicFieldtoForm("PUID", inst.PUID, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ChapterName", inst.ChapterName, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Text", inst.Text, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("Values", &inst.Values, func() []*req.AttributeValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeValue]() }, "req.AttributeValue", formGroup, probe)

		if len(inst.IF_to_allocations) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_allocations {
				if targetInst, ok := req.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_allocations"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_allocations",
					Label:      "IF_to_allocations",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_allocations",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		if len(inst.IF_to_verifications) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_verifications {
				if targetInst, ok := req.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_verifications"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_verifications",
					Label:      "IF_to_verifications",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_verifications",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetEnumIntFieldToForm("LayoutDirection", inst.LayoutDirection, formGroup, probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ArchitecturalAllocations {
				if src.Requirement == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.ArchitecturalAllocation", "Requirement", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.VerificationCase", "VerifiedRequirements", inst, func() []*models.VerificationCase { return probe.stageOfInterest.GetInstancesByOrder[*models.VerificationCase]() }, func(owner *models.VerificationCase) *[]*req.SpecObject { return &owner.VerifiedRequirements }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.DiagramReq", "SpecObjects", inst, func() []*req.DiagramReq { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DiagramReq]() }, func(owner *req.DiagramReq) *[]*req.SpecObject { return &owner.SpecObjects }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Library", "SpecObjects", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecObject { return &owner.SpecObjects }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Library", "SpecObjectsWhoseNodeIsExpanded", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecObject { return &owner.SpecObjectsWhoseNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecHierarchys {
				if src.Object == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecHierarchy", "Object", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecObjectShapes {
				if src.SpecObject == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecObjectShape", "SpecObject", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecRelations {
				if src.Source == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecRelation", "Source", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecRelations {
				if src.Target == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecRelation", "Target", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecRelationShapes {
				if src.Start == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecRelationShape", "Start", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecRelationShapes {
				if src.End == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecRelationShape", "End", refNames, formGroup, probe.formStage)
		}
	case *req.SpecObjectShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("SpecObject", inst.SpecObject, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsLayoutDirectionDifferent", inst.IsLayoutDirectionDifferent, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("req.DiagramReq", "SpecObject_Shapes", inst, func() []*req.DiagramReq { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DiagramReq]() }, func(owner *req.DiagramReq) *[]*req.SpecObjectShape { return &owner.SpecObject_Shapes }, formGroup, probe)
	case *req.SpecObjectType:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SpecAttributes", &inst.SpecAttributes, func() []*req.AttributeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeDefinition]() }, "req.AttributeDefinition", formGroup, probe)
		StageSetBasicFieldtoForm("IsNodeExpanded", inst.IsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ShowIdentifier", inst.ShowIdentifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ShowName", inst.ShowName, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ShowRelations", inst.ShowRelations, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHeading", inst.IsHeading, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("req.Library", "SpecObjectTypes", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecObjectType { return &owner.SpecObjectTypes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Library", "SpecObjectTypesNodeExpanded", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecObjectType { return &owner.SpecObjectTypesNodeExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecObjects {
				if src.Type == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecObject", "Type", refNames, formGroup, probe.formStage)
		}
	case *req.SpecRelation:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Type", inst.Type, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecRelationType](), probe.formStage)
		StageSetAssociationFieldToForm("Source", inst.Source, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), probe.formStage)
		StageSetAssociationFieldToForm("Target", inst.Target, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), probe.formStage)
		StageSetAssociationSliceToForm("Values", &inst.Values, func() []*req.AttributeValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeValue]() }, "req.AttributeValue", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("req.DiagramReq", "SpecRelations", inst, func() []*req.DiagramReq { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DiagramReq]() }, func(owner *req.DiagramReq) *[]*req.SpecRelation { return &owner.SpecRelations }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Library", "SpecRelations", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecRelation { return &owner.SpecRelations }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Library", "SpecRelationsWhoseNodeIsExpanded", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecRelation { return &owner.SpecRelationsWhoseNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecRelationShapes {
				if src.SpecRelation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecRelationShape", "SpecRelation", refNames, formGroup, probe.formStage)
		}
	case *req.SpecRelationShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("SpecRelation", inst.SpecRelation, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecRelation](), probe.formStage)
		StageSetAssociationFieldToForm("Start", inst.Start, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), probe.formStage)
		StageSetAssociationFieldToForm("End", inst.End, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), probe.formStage)
		StageSetBasicFieldtoForm("StartRatio", inst.StartRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EndRatio", inst.EndRatio, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("StartOrientation", inst.StartOrientation, formGroup, probe.formStage)
		StageSetEnumStringFieldToForm("EndOrientation", inst.EndOrientation, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("CornerOffsetRatio", inst.CornerOffsetRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("req.DiagramReq", "SpecRelation_Shapes", inst, func() []*req.DiagramReq { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.DiagramReq]() }, func(owner *req.DiagramReq) *[]*req.SpecRelationShape { return &owner.SpecRelation_Shapes }, formGroup, probe)
	case *req.SpecRelationType:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SpecAttributes", &inst.SpecAttributes, func() []*req.AttributeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeDefinition]() }, "req.AttributeDefinition", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("req.Library", "SpecRelationTypes", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecRelationType { return &owner.SpecRelationTypes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Library", "SpecRelationTypesNodeExpanded", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecRelationType { return &owner.SpecRelationTypesNodeExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecRelations {
				if src.Type == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecRelation", "Type", refNames, formGroup, probe.formStage)
		}
	case *req.Specification:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Type", inst.Type, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecificationType](), probe.formStage)
		StageSetAssociationSliceToForm("Children", &inst.Children, func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, "req.SpecHierarchy", formGroup, probe)
		StageSetAssociationSliceToForm("Values", &inst.Values, func() []*req.AttributeValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeValue]() }, "req.AttributeValue", formGroup, probe)
		StageSetBasicFieldtoForm("IsChildrenNodeExpanded", inst.IsChildrenNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ChildrenWhoseNodeIsExpanded", &inst.ChildrenWhoseNodeIsExpanded, func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, "req.SpecHierarchy", formGroup, probe)
		StageSetBasicFieldtoForm("IsNodeExpanded", inst.IsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsSelected", inst.IsSelected, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsWithHeadingNumbering", inst.IsWithHeadingNumbering, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("req.Library", "Specifications", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.Specification { return &owner.Specifications }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Library", "SpecificationsWhoseNodeIsExpanded", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.Specification { return &owner.SpecificationsWhoseNodeIsExpanded }, formGroup, probe)
	case *req.SpecificationType:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SpecAttributes", &inst.SpecAttributes, func() []*req.AttributeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeDefinition]() }, "req.AttributeDefinition", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("req.Library", "SpecificationTypes", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecificationType { return &owner.SpecificationTypes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("req.Library", "SpecificationTypesExpanded", inst, func() []*req.Library { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.Library]() }, func(owner *req.Library) *[]*req.SpecificationType { return &owner.SpecificationTypesExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Specifications {
				if src.Type == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Specification", "Type", refNames, formGroup, probe.formStage)
		}
	default:
		_ = inst
	}
}
