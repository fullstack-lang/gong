// generated code - do not edit
package probe

import (
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/req/go/models"
)

const FormName = "Form"

var _ = strings.Join

func FillUpForm(
	instance any,
	formGroup *form.FormGroup,
	probe *Probe,
) {

	switch instanceWithInferedType := any(instance).(type) {
	// insertion point
	case *models.AttributeDefinition:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Identifier", instanceWithInferedType.Identifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("LastChange", instanceWithInferedType.LastChange, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Datatype", instanceWithInferedType.Datatype, formGroup, probe)
		BasicFieldtoForm("IsEditable", instanceWithInferedType.IsEditable, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("MultiValued", instanceWithInferedType.MultiValued, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("DefaultValue", instanceWithInferedType.DefaultValue, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ShowInTable", instanceWithInferedType.ShowInTable, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ShowInTitle", instanceWithInferedType.ShowInTitle, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ShowInSubject", instanceWithInferedType.ShowInSubject, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Rank", instanceWithInferedType.Rank, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"SpecObjectType",
			"SpecAttributes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.SpecObjectType) []*models.AttributeDefinition {
				return owner.SpecAttributes
			})
		AssociationReverseSliceToForm(
			"SpecRelationType",
			"SpecAttributes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.SpecRelationType) []*models.AttributeDefinition {
				return owner.SpecAttributes
			})
		AssociationReverseSliceToForm(
			"SpecificationType",
			"SpecAttributes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.SpecificationType) []*models.AttributeDefinition {
				return owner.SpecAttributes
			})

	case *models.AttributeValue:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationFieldToForm("Definition", instanceWithInferedType.Definition, formGroup, probe)
		BasicFieldtoForm("StringValue", instanceWithInferedType.StringValue, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("XHTMLValue", instanceWithInferedType.XHTMLValue, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("IntValue", instanceWithInferedType.IntValue, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("RealValue", instanceWithInferedType.RealValue, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("BoolValue", instanceWithInferedType.BoolValue, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("DateValue", instanceWithInferedType.DateValue, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("EnumValues", instanceWithInferedType, &instanceWithInferedType.EnumValues, formGroup, probe)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"SpecObject",
			"Values",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.SpecObject) []*models.AttributeValue {
				return owner.Values
			})
		AssociationReverseSliceToForm(
			"SpecRelation",
			"Values",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.SpecRelation) []*models.AttributeValue {
				return owner.Values
			})
		AssociationReverseSliceToForm(
			"Specification",
			"Values",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Specification) []*models.AttributeValue {
				return owner.Values
			})

	case *models.DatatypeDefinition:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Identifier", instanceWithInferedType.Identifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("LastChange", instanceWithInferedType.LastChange, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("Kind", instanceWithInferedType.Kind, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("MaxLength", instanceWithInferedType.MaxLength, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Min", instanceWithInferedType.Min, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Max", instanceWithInferedType.Max, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Accuracy", instanceWithInferedType.Accuracy, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SpecifiedValues", instanceWithInferedType, &instanceWithInferedType.SpecifiedValues, formGroup, probe)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Library",
			"DatatypeDefinitions",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.DatatypeDefinition {
				return owner.DatatypeDefinitions
			})
		AssociationReverseSliceToForm(
			"Library",
			"DatatypesWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.DatatypeDefinition {
				return owner.DatatypesWhoseNodeIsExpanded
			})

	case *models.DiagramReq:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsChecked", instanceWithInferedType.IsChecked, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsEditable_", instanceWithInferedType.IsEditable_, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsShowPrefix", instanceWithInferedType.IsShowPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsInAutoLayoutMode", instanceWithInferedType.IsInAutoLayoutMode, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Width", instanceWithInferedType.Width, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Height", instanceWithInferedType.Height, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("DefaultBoxWidth", instanceWithInferedType.DefaultBoxWidth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("DefaultBoxHeigth", instanceWithInferedType.DefaultBoxHeigth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SpecObjects", instanceWithInferedType, &instanceWithInferedType.SpecObjects, formGroup, probe)
		AssociationSliceToForm("SpecObject_Shapes", instanceWithInferedType, &instanceWithInferedType.SpecObject_Shapes, formGroup, probe)
		AssociationSliceToForm("SpecRelations", instanceWithInferedType, &instanceWithInferedType.SpecRelations, formGroup, probe)
		AssociationSliceToForm("SpecRelation_Shapes", instanceWithInferedType, &instanceWithInferedType.SpecRelation_Shapes, formGroup, probe)
		BasicFieldtoForm("IsSpecObjectsNodeExpanded", instanceWithInferedType.IsSpecObjectsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsSpecRelationsNodeExpanded", instanceWithInferedType.IsSpecRelationsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Library",
			"Diagrams",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.DiagramReq {
				return owner.Diagrams
			})
		AssociationReverseSliceToForm(
			"Library",
			"DiagramsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.DiagramReq {
				return owner.DiagramsWhoseNodeIsExpanded
			})

	case *models.EnumValue:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Identifier", instanceWithInferedType.Identifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("LastChange", instanceWithInferedType.LastChange, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Key", instanceWithInferedType.Key, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("OtherContent", instanceWithInferedType.OtherContent, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"AttributeValue",
			"EnumValues",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.AttributeValue) []*models.EnumValue {
				return owner.EnumValues
			})
		AssociationReverseSliceToForm(
			"DatatypeDefinition",
			"SpecifiedValues",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DatatypeDefinition) []*models.EnumValue {
				return owner.SpecifiedValues
			})

	case *models.Library:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Identifier", instanceWithInferedType.Identifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Title", instanceWithInferedType.Title, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Comment", instanceWithInferedType.Comment, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("CreationTime", instanceWithInferedType.CreationTime, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("RepositoryID", instanceWithInferedType.RepositoryID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ReqIFToolID", instanceWithInferedType.ReqIFToolID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ReqIFVersion", instanceWithInferedType.ReqIFVersion, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("SourceToolID", instanceWithInferedType.SourceToolID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SubLibraries", instanceWithInferedType, &instanceWithInferedType.SubLibraries, formGroup, probe)
		AssociationSliceToForm("DatatypeDefinitions", instanceWithInferedType, &instanceWithInferedType.DatatypeDefinitions, formGroup, probe)
		AssociationSliceToForm("SpecObjectTypes", instanceWithInferedType, &instanceWithInferedType.SpecObjectTypes, formGroup, probe)
		AssociationSliceToForm("SpecificationTypes", instanceWithInferedType, &instanceWithInferedType.SpecificationTypes, formGroup, probe)
		AssociationSliceToForm("SpecRelationTypes", instanceWithInferedType, &instanceWithInferedType.SpecRelationTypes, formGroup, probe)
		AssociationSliceToForm("SpecObjects", instanceWithInferedType, &instanceWithInferedType.SpecObjects, formGroup, probe)
		AssociationSliceToForm("SpecRelations", instanceWithInferedType, &instanceWithInferedType.SpecRelations, formGroup, probe)
		AssociationSliceToForm("Specifications", instanceWithInferedType, &instanceWithInferedType.Specifications, formGroup, probe)
		AssociationSliceToForm("Diagrams", instanceWithInferedType, &instanceWithInferedType.Diagrams, formGroup, probe)
		BasicFieldtoForm("IsRootLibrary", instanceWithInferedType.IsRootLibrary, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("NbPixPerCharacter", instanceWithInferedType.NbPixPerCharacter, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("LogoSVGFile", instanceWithInferedType.LogoSVGFile, instanceWithInferedType, probe.formStage, formGroup,
			false, true, 600, true, 300, false)
		BasicFieldtoForm("IsSubLibrariesNodeExpanded", instanceWithInferedType.IsSubLibrariesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SubLibrariesWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.SubLibrariesWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsSpecificationsNodeExpanded", instanceWithInferedType.IsSpecificationsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SpecificationsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.SpecificationsWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsSpecObjectsNodeExpanded", instanceWithInferedType.IsSpecObjectsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SpecObjectsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.SpecObjectsWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsSpecRelationsNodeExpanded", instanceWithInferedType.IsSpecRelationsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SpecRelationsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.SpecRelationsWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsSpecTypesNodeExpanded", instanceWithInferedType.IsSpecTypesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SpecObjectTypesNodeExpanded", instanceWithInferedType, &instanceWithInferedType.SpecObjectTypesNodeExpanded, formGroup, probe)
		AssociationSliceToForm("SpecificationTypesExpanded", instanceWithInferedType, &instanceWithInferedType.SpecificationTypesExpanded, formGroup, probe)
		AssociationSliceToForm("SpecRelationTypesNodeExpanded", instanceWithInferedType, &instanceWithInferedType.SpecRelationTypesNodeExpanded, formGroup, probe)
		BasicFieldtoForm("IsDatatypesNodeExpanded", instanceWithInferedType.IsDatatypesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("DatatypesWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.DatatypesWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsDiagramsNodeExpanded", instanceWithInferedType.IsDiagramsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("DiagramsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.DiagramsWhoseNodeIsExpanded, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Library",
			"SubLibraries",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Library {
				return owner.SubLibraries
			})
		AssociationReverseSliceToForm(
			"Library",
			"SubLibrariesWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Library {
				return owner.SubLibrariesWhoseNodeIsExpanded
			})

	case *models.SpecHierarchy:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Identifier", instanceWithInferedType.Identifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("LastChange", instanceWithInferedType.LastChange, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsEditable", instanceWithInferedType.IsEditable, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsTableInternal", instanceWithInferedType.IsTableInternal, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Object", instanceWithInferedType.Object, formGroup, probe)
		AssociationSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, formGroup, probe)
		BasicFieldtoForm("IsChildrenNodeExpanded", instanceWithInferedType.IsChildrenNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("ChildrenWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ChildrenWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"SpecHierarchy",
			"Children",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.SpecHierarchy) []*models.SpecHierarchy {
				return owner.Children
			})
		AssociationReverseSliceToForm(
			"SpecHierarchy",
			"ChildrenWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.SpecHierarchy) []*models.SpecHierarchy {
				return owner.ChildrenWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Specification",
			"Children",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Specification) []*models.SpecHierarchy {
				return owner.Children
			})
		AssociationReverseSliceToForm(
			"Specification",
			"ChildrenWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Specification) []*models.SpecHierarchy {
				return owner.ChildrenWhoseNodeIsExpanded
			})

	case *models.SpecObject:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Identifier", instanceWithInferedType.Identifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("LastChange", instanceWithInferedType.LastChange, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Type", instanceWithInferedType.Type, formGroup, probe)
		BasicFieldtoForm("PUID", instanceWithInferedType.PUID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ChapterName", instanceWithInferedType.ChapterName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Text", instanceWithInferedType.Text, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationSliceToForm("Values", instanceWithInferedType, &instanceWithInferedType.Values, formGroup, probe)
		if len(instanceWithInferedType.IF_to_allocations) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_allocations {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_allocations"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_allocations",
					Label:      "IF_to_allocations",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_allocations",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		if len(instanceWithInferedType.IF_to_verifications) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_verifications {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_verifications"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_verifications",
					Label:      "IF_to_verifications",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_verifications",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeIntToForm("LayoutDirection", instanceWithInferedType.LayoutDirection, instanceWithInferedType, probe.formStage, formGroup)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"DiagramReq",
			"SpecObjects",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramReq) []*models.SpecObject {
				return owner.SpecObjects
			})
		AssociationReverseSliceToForm(
			"Library",
			"SpecObjects",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.SpecObject {
				return owner.SpecObjects
			})
		AssociationReverseSliceToForm(
			"Library",
			"SpecObjectsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.SpecObject {
				return owner.SpecObjectsWhoseNodeIsExpanded
			})

	case *models.SpecObjectShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("SpecObject", instanceWithInferedType.SpecObject, formGroup, probe)
		BasicFieldtoForm("X", instanceWithInferedType.X, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Y", instanceWithInferedType.Y, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Width", instanceWithInferedType.Width, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Height", instanceWithInferedType.Height, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsHidden", instanceWithInferedType.IsHidden, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsPresentationOverridden", instanceWithInferedType.IsPresentationOverridden, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Color", instanceWithInferedType.Color, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FillOpacity", instanceWithInferedType.FillOpacity, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Stroke", instanceWithInferedType.Stroke, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeWidth", instanceWithInferedType.StrokeWidth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeOpacity", instanceWithInferedType.StrokeOpacity, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeDashArray", instanceWithInferedType.StrokeDashArray, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("RX", instanceWithInferedType.RX, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontSize", instanceWithInferedType.FontSize, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontWeight", instanceWithInferedType.FontWeight, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontColor", instanceWithInferedType.FontColor, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsLayoutDirectionDifferent", instanceWithInferedType.IsLayoutDirectionDifferent, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"DiagramReq",
			"SpecObject_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramReq) []*models.SpecObjectShape {
				return owner.SpecObject_Shapes
			})

	case *models.SpecObjectType:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Identifier", instanceWithInferedType.Identifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("LastChange", instanceWithInferedType.LastChange, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SpecAttributes", instanceWithInferedType, &instanceWithInferedType.SpecAttributes, formGroup, probe)
		BasicFieldtoForm("IsNodeExpanded", instanceWithInferedType.IsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ShowIdentifier", instanceWithInferedType.ShowIdentifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ShowName", instanceWithInferedType.ShowName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ShowRelations", instanceWithInferedType.ShowRelations, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsHeading", instanceWithInferedType.IsHeading, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Library",
			"SpecObjectTypes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.SpecObjectType {
				return owner.SpecObjectTypes
			})
		AssociationReverseSliceToForm(
			"Library",
			"SpecObjectTypesNodeExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.SpecObjectType {
				return owner.SpecObjectTypesNodeExpanded
			})

	case *models.SpecRelation:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Identifier", instanceWithInferedType.Identifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("LastChange", instanceWithInferedType.LastChange, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Type", instanceWithInferedType.Type, formGroup, probe)
		AssociationFieldToForm("Source", instanceWithInferedType.Source, formGroup, probe)
		AssociationFieldToForm("Target", instanceWithInferedType.Target, formGroup, probe)
		AssociationSliceToForm("Values", instanceWithInferedType, &instanceWithInferedType.Values, formGroup, probe)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"DiagramReq",
			"SpecRelations",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramReq) []*models.SpecRelation {
				return owner.SpecRelations
			})
		AssociationReverseSliceToForm(
			"Library",
			"SpecRelations",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.SpecRelation {
				return owner.SpecRelations
			})
		AssociationReverseSliceToForm(
			"Library",
			"SpecRelationsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.SpecRelation {
				return owner.SpecRelationsWhoseNodeIsExpanded
			})

	case *models.SpecRelationShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("SpecRelation", instanceWithInferedType.SpecRelation, formGroup, probe)
		AssociationFieldToForm("Start", instanceWithInferedType.Start, formGroup, probe)
		AssociationFieldToForm("End", instanceWithInferedType.End, formGroup, probe)
		BasicFieldtoForm("StartRatio", instanceWithInferedType.StartRatio, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("EndRatio", instanceWithInferedType.EndRatio, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("StartOrientation", instanceWithInferedType.StartOrientation, instanceWithInferedType, probe.formStage, formGroup)
		EnumTypeStringToForm("EndOrientation", instanceWithInferedType.EndOrientation, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("CornerOffsetRatio", instanceWithInferedType.CornerOffsetRatio, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsHidden", instanceWithInferedType.IsHidden, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsPresentationOverridden", instanceWithInferedType.IsPresentationOverridden, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Stroke", instanceWithInferedType.Stroke, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeWidth", instanceWithInferedType.StrokeWidth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeOpacity", instanceWithInferedType.StrokeOpacity, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeDashArray", instanceWithInferedType.StrokeDashArray, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontSize", instanceWithInferedType.FontSize, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontColor", instanceWithInferedType.FontColor, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"DiagramReq",
			"SpecRelation_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramReq) []*models.SpecRelationShape {
				return owner.SpecRelation_Shapes
			})

	case *models.SpecRelationType:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Identifier", instanceWithInferedType.Identifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("LastChange", instanceWithInferedType.LastChange, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SpecAttributes", instanceWithInferedType, &instanceWithInferedType.SpecAttributes, formGroup, probe)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Library",
			"SpecRelationTypes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.SpecRelationType {
				return owner.SpecRelationTypes
			})
		AssociationReverseSliceToForm(
			"Library",
			"SpecRelationTypesNodeExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.SpecRelationType {
				return owner.SpecRelationTypesNodeExpanded
			})

	case *models.Specification:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Identifier", instanceWithInferedType.Identifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("LastChange", instanceWithInferedType.LastChange, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Type", instanceWithInferedType.Type, formGroup, probe)
		AssociationSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, formGroup, probe)
		AssociationSliceToForm("Values", instanceWithInferedType, &instanceWithInferedType.Values, formGroup, probe)
		BasicFieldtoForm("IsChildrenNodeExpanded", instanceWithInferedType.IsChildrenNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("ChildrenWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ChildrenWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsNodeExpanded", instanceWithInferedType.IsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsSelected", instanceWithInferedType.IsSelected, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsWithHeadingNumbering", instanceWithInferedType.IsWithHeadingNumbering, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Library",
			"Specifications",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Specification {
				return owner.Specifications
			})
		AssociationReverseSliceToForm(
			"Library",
			"SpecificationsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Specification {
				return owner.SpecificationsWhoseNodeIsExpanded
			})

	case *models.SpecificationType:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Identifier", instanceWithInferedType.Identifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("LastChange", instanceWithInferedType.LastChange, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SpecAttributes", instanceWithInferedType, &instanceWithInferedType.SpecAttributes, formGroup, probe)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Library",
			"SpecificationTypes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.SpecificationType {
				return owner.SpecificationTypes
			})
		AssociationReverseSliceToForm(
			"Library",
			"SpecificationTypesExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.SpecificationType {
				return owner.SpecificationTypesExpanded
			})

	default:
		_ = instanceWithInferedType
	}
}
