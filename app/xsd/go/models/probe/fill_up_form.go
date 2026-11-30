// generated code - do not edit
package probe

import (
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/app/xsd/go/models"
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
	case *models.All:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("OuterElementName", instanceWithInferedType.OuterElementName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Sequences", instanceWithInferedType, &instanceWithInferedType.Sequences, formGroup, probe)
		AssociationSliceToForm("Alls", instanceWithInferedType, &instanceWithInferedType.Alls, formGroup, probe)
		AssociationSliceToForm("Choices", instanceWithInferedType, &instanceWithInferedType.Choices, formGroup, probe)
		AssociationSliceToForm("Groups", instanceWithInferedType, &instanceWithInferedType.Groups, formGroup, probe)
		AssociationSliceToForm("Elements", instanceWithInferedType, &instanceWithInferedType.Elements, formGroup, probe)
		BasicFieldtoForm("Order", instanceWithInferedType.Order, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Depth", instanceWithInferedType.Depth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("Parent", instanceWithInferedType.Parent, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		InterfaceSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		BasicFieldtoForm("MinOccurs", instanceWithInferedType.MinOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("MaxOccurs", instanceWithInferedType.MaxOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"All",
			"Alls",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.All) []*models.All {
				return owner.Alls
			})
		AssociationReverseSliceToForm(
			"Choice",
			"Alls",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Choice) []*models.All {
				return owner.Alls
			})
		AssociationReverseSliceToForm(
			"ComplexType",
			"Alls",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ComplexType) []*models.All {
				return owner.Alls
			})
		AssociationReverseSliceToForm(
			"Extension",
			"Alls",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Extension) []*models.All {
				return owner.Alls
			})
		AssociationReverseSliceToForm(
			"Group",
			"Alls",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Group) []*models.All {
				return owner.Alls
			})
		AssociationReverseSliceToForm(
			"Restriction",
			"Alls",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Restriction) []*models.All {
				return owner.Alls
			})
		AssociationReverseSliceToForm(
			"Sequence",
			"Alls",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Sequence) []*models.All {
				return owner.Alls
			})

	case *models.Annotation:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Documentations", instanceWithInferedType, &instanceWithInferedType.Documentations, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.Attribute:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("NameXSD", instanceWithInferedType.NameXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Type", instanceWithInferedType.Type, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("HasNameConflict", instanceWithInferedType.HasNameConflict, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("GoIdentifier", instanceWithInferedType.GoIdentifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Default", instanceWithInferedType.Default, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Use", instanceWithInferedType.Use, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Form", instanceWithInferedType.Form, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Fixed", instanceWithInferedType.Fixed, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Ref", instanceWithInferedType.Ref, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("TargetNamespace", instanceWithInferedType.TargetNamespace, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("SimpleType", instanceWithInferedType.SimpleType, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("InnerSimpleType", instanceWithInferedType.InnerSimpleType, formGroup, probe)
		BasicFieldtoForm("IDXSD", instanceWithInferedType.IDXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Order", instanceWithInferedType.Order, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Depth", instanceWithInferedType.Depth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("Parent", instanceWithInferedType.Parent, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		InterfaceSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"AttributeGroup",
			"Attributes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.AttributeGroup) []*models.Attribute {
				return owner.Attributes
			})
		AssociationReverseSliceToForm(
			"ComplexType",
			"Attributes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ComplexType) []*models.Attribute {
				return owner.Attributes
			})
		AssociationReverseSliceToForm(
			"Extension",
			"Attributes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Extension) []*models.Attribute {
				return owner.Attributes
			})
		AssociationReverseSliceToForm(
			"Restriction",
			"Attributes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Restriction) []*models.Attribute {
				return owner.Attributes
			})
		AssociationReverseSliceToForm(
			"Schema",
			"Attributes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Schema) []*models.Attribute {
				return owner.Attributes
			})

	case *models.AttributeGroup:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("NameXSD", instanceWithInferedType.NameXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("HasNameConflict", instanceWithInferedType.HasNameConflict, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("GoIdentifier", instanceWithInferedType.GoIdentifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("AttributeGroups", instanceWithInferedType, &instanceWithInferedType.AttributeGroups, formGroup, probe)
		BasicFieldtoForm("Ref", instanceWithInferedType.Ref, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Attributes", instanceWithInferedType, &instanceWithInferedType.Attributes, formGroup, probe)
		BasicFieldtoForm("Order", instanceWithInferedType.Order, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Depth", instanceWithInferedType.Depth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("Parent", instanceWithInferedType.Parent, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		InterfaceSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"AttributeGroup",
			"AttributeGroups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.AttributeGroup) []*models.AttributeGroup {
				return owner.AttributeGroups
			})
		AssociationReverseSliceToForm(
			"ComplexType",
			"AttributeGroups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ComplexType) []*models.AttributeGroup {
				return owner.AttributeGroups
			})
		AssociationReverseSliceToForm(
			"Extension",
			"AttributeGroups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Extension) []*models.AttributeGroup {
				return owner.AttributeGroups
			})
		AssociationReverseSliceToForm(
			"Restriction",
			"AttributeGroups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Restriction) []*models.AttributeGroup {
				return owner.AttributeGroups
			})
		AssociationReverseSliceToForm(
			"Schema",
			"AttributeGroups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Schema) []*models.AttributeGroup {
				return owner.AttributeGroups
			})

	case *models.Choice:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("OuterElementName", instanceWithInferedType.OuterElementName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Sequences", instanceWithInferedType, &instanceWithInferedType.Sequences, formGroup, probe)
		AssociationSliceToForm("Alls", instanceWithInferedType, &instanceWithInferedType.Alls, formGroup, probe)
		AssociationSliceToForm("Choices", instanceWithInferedType, &instanceWithInferedType.Choices, formGroup, probe)
		AssociationSliceToForm("Groups", instanceWithInferedType, &instanceWithInferedType.Groups, formGroup, probe)
		AssociationSliceToForm("Elements", instanceWithInferedType, &instanceWithInferedType.Elements, formGroup, probe)
		BasicFieldtoForm("Order", instanceWithInferedType.Order, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Depth", instanceWithInferedType.Depth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("Parent", instanceWithInferedType.Parent, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		InterfaceSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		BasicFieldtoForm("MinOccurs", instanceWithInferedType.MinOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("MaxOccurs", instanceWithInferedType.MaxOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsDuplicatedInXSD", instanceWithInferedType.IsDuplicatedInXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("OuterParticle", instanceWithInferedType.OuterParticle, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"All",
			"Choices",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.All) []*models.Choice {
				return owner.Choices
			})
		AssociationReverseSliceToForm(
			"Choice",
			"Choices",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Choice) []*models.Choice {
				return owner.Choices
			})
		AssociationReverseSliceToForm(
			"ComplexType",
			"Choices",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ComplexType) []*models.Choice {
				return owner.Choices
			})
		AssociationReverseSliceToForm(
			"Extension",
			"Choices",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Extension) []*models.Choice {
				return owner.Choices
			})
		AssociationReverseSliceToForm(
			"Group",
			"Choices",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Group) []*models.Choice {
				return owner.Choices
			})
		AssociationReverseSliceToForm(
			"Restriction",
			"Choices",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Restriction) []*models.Choice {
				return owner.Choices
			})
		AssociationReverseSliceToForm(
			"Sequence",
			"Choices",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Sequence) []*models.Choice {
				return owner.Choices
			})

	case *models.ComplexContent:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Mixed", instanceWithInferedType.Mixed, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Extension", instanceWithInferedType.Extension, formGroup, probe)
		AssociationFieldToForm("Restriction", instanceWithInferedType.Restriction, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.ComplexType:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("HasNameConflict", instanceWithInferedType.HasNameConflict, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("GoIdentifier", instanceWithInferedType.GoIdentifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsAnonymous", instanceWithInferedType.IsAnonymous, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("OuterElement", instanceWithInferedType.OuterElement, formGroup, probe)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("NameXSD", instanceWithInferedType.NameXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("OuterElementName", instanceWithInferedType.OuterElementName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Sequences", instanceWithInferedType, &instanceWithInferedType.Sequences, formGroup, probe)
		AssociationSliceToForm("Alls", instanceWithInferedType, &instanceWithInferedType.Alls, formGroup, probe)
		AssociationSliceToForm("Choices", instanceWithInferedType, &instanceWithInferedType.Choices, formGroup, probe)
		AssociationSliceToForm("Groups", instanceWithInferedType, &instanceWithInferedType.Groups, formGroup, probe)
		AssociationSliceToForm("Elements", instanceWithInferedType, &instanceWithInferedType.Elements, formGroup, probe)
		BasicFieldtoForm("Order", instanceWithInferedType.Order, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Depth", instanceWithInferedType.Depth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("Parent", instanceWithInferedType.Parent, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		InterfaceSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		BasicFieldtoForm("MinOccurs", instanceWithInferedType.MinOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("MaxOccurs", instanceWithInferedType.MaxOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Extension", instanceWithInferedType.Extension, formGroup, probe)
		AssociationFieldToForm("SimpleContent", instanceWithInferedType.SimpleContent, formGroup, probe)
		AssociationFieldToForm("ComplexContent", instanceWithInferedType.ComplexContent, formGroup, probe)
		AssociationSliceToForm("Attributes", instanceWithInferedType, &instanceWithInferedType.Attributes, formGroup, probe)
		AssociationSliceToForm("AttributeGroups", instanceWithInferedType, &instanceWithInferedType.AttributeGroups, formGroup, probe)
		BasicFieldtoForm("IsDuplicatedInXSD", instanceWithInferedType.IsDuplicatedInXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("OuterParticle", instanceWithInferedType.OuterParticle, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Schema",
			"ComplexTypes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Schema) []*models.ComplexType {
				return owner.ComplexTypes
			})

	case *models.Documentation:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Text", instanceWithInferedType.Text, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Source", instanceWithInferedType.Source, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Lang", instanceWithInferedType.Lang, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Annotation",
			"Documentations",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Annotation) []*models.Documentation {
				return owner.Documentations
			})

	case *models.Element:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Order", instanceWithInferedType.Order, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Depth", instanceWithInferedType.Depth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("Parent", instanceWithInferedType.Parent, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		InterfaceSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		BasicFieldtoForm("HasNameConflict", instanceWithInferedType.HasNameConflict, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("GoIdentifier", instanceWithInferedType.GoIdentifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("NameXSD", instanceWithInferedType.NameXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Type", instanceWithInferedType.Type, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("MinOccurs", instanceWithInferedType.MinOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("MaxOccurs", instanceWithInferedType.MaxOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Default", instanceWithInferedType.Default, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Fixed", instanceWithInferedType.Fixed, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Nillable", instanceWithInferedType.Nillable, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Ref", instanceWithInferedType.Ref, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Abstract", instanceWithInferedType.Abstract, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Form", instanceWithInferedType.Form, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Block", instanceWithInferedType.Block, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Final", instanceWithInferedType.Final, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("SubstitutionGroup", instanceWithInferedType.SubstitutionGroup, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("SimpleType", instanceWithInferedType.SimpleType, formGroup, probe)
		AssociationFieldToForm("ComplexType", instanceWithInferedType.ComplexType, formGroup, probe)
		AssociationSliceToForm("Groups", instanceWithInferedType, &instanceWithInferedType.Groups, formGroup, probe)
		AssociationSliceToForm("Keys", instanceWithInferedType, &instanceWithInferedType.Keys, formGroup, probe)
		AssociationSliceToForm("Uniques", instanceWithInferedType, &instanceWithInferedType.Uniques, formGroup, probe)
		AssociationSliceToForm("KeyRefs", instanceWithInferedType, &instanceWithInferedType.KeyRefs, formGroup, probe)
		InterfaceFieldToForm("OuterParticle", instanceWithInferedType.OuterParticle, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		BasicFieldtoForm("IsDuplicatedInXSD", instanceWithInferedType.IsDuplicatedInXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"All",
			"Elements",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.All) []*models.Element {
				return owner.Elements
			})
		AssociationReverseSliceToForm(
			"Choice",
			"Elements",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Choice) []*models.Element {
				return owner.Elements
			})
		AssociationReverseSliceToForm(
			"ComplexType",
			"Elements",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ComplexType) []*models.Element {
				return owner.Elements
			})
		AssociationReverseSliceToForm(
			"Extension",
			"Elements",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Extension) []*models.Element {
				return owner.Elements
			})
		AssociationReverseSliceToForm(
			"Group",
			"Elements",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Group) []*models.Element {
				return owner.Elements
			})
		AssociationReverseSliceToForm(
			"Restriction",
			"Elements",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Restriction) []*models.Element {
				return owner.Elements
			})
		AssociationReverseSliceToForm(
			"Schema",
			"Elements",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Schema) []*models.Element {
				return owner.Elements
			})
		AssociationReverseSliceToForm(
			"Sequence",
			"Elements",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Sequence) []*models.Element {
				return owner.Elements
			})

	case *models.Enumeration:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Restriction",
			"Enumerations",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Restriction) []*models.Enumeration {
				return owner.Enumerations
			})

	case *models.Extension:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("OuterElementName", instanceWithInferedType.OuterElementName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Sequences", instanceWithInferedType, &instanceWithInferedType.Sequences, formGroup, probe)
		AssociationSliceToForm("Alls", instanceWithInferedType, &instanceWithInferedType.Alls, formGroup, probe)
		AssociationSliceToForm("Choices", instanceWithInferedType, &instanceWithInferedType.Choices, formGroup, probe)
		AssociationSliceToForm("Groups", instanceWithInferedType, &instanceWithInferedType.Groups, formGroup, probe)
		AssociationSliceToForm("Elements", instanceWithInferedType, &instanceWithInferedType.Elements, formGroup, probe)
		BasicFieldtoForm("Order", instanceWithInferedType.Order, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Depth", instanceWithInferedType.Depth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("Parent", instanceWithInferedType.Parent, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		InterfaceSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		BasicFieldtoForm("MinOccurs", instanceWithInferedType.MinOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("MaxOccurs", instanceWithInferedType.MaxOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Base", instanceWithInferedType.Base, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Ref", instanceWithInferedType.Ref, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Attributes", instanceWithInferedType, &instanceWithInferedType.Attributes, formGroup, probe)
		AssociationSliceToForm("AttributeGroups", instanceWithInferedType, &instanceWithInferedType.AttributeGroups, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.FieldXPath:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("XPath", instanceWithInferedType.XPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Key",
			"Fields",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Key) []*models.FieldXPath {
				return owner.Fields
			})
		AssociationReverseSliceToForm(
			"KeyRef",
			"Fields",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.KeyRef) []*models.FieldXPath {
				return owner.Fields
			})
		AssociationReverseSliceToForm(
			"Unique",
			"Fields",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Unique) []*models.FieldXPath {
				return owner.Fields
			})

	case *models.FractionDigit:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.Group:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("NameXSD", instanceWithInferedType.NameXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Ref", instanceWithInferedType.Ref, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsAnonymous", instanceWithInferedType.IsAnonymous, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("OuterElement", instanceWithInferedType.OuterElement, formGroup, probe)
		BasicFieldtoForm("HasNameConflict", instanceWithInferedType.HasNameConflict, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("GoIdentifier", instanceWithInferedType.GoIdentifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("OuterElementName", instanceWithInferedType.OuterElementName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Sequences", instanceWithInferedType, &instanceWithInferedType.Sequences, formGroup, probe)
		AssociationSliceToForm("Alls", instanceWithInferedType, &instanceWithInferedType.Alls, formGroup, probe)
		AssociationSliceToForm("Choices", instanceWithInferedType, &instanceWithInferedType.Choices, formGroup, probe)
		AssociationSliceToForm("Groups", instanceWithInferedType, &instanceWithInferedType.Groups, formGroup, probe)
		AssociationSliceToForm("Elements", instanceWithInferedType, &instanceWithInferedType.Elements, formGroup, probe)
		BasicFieldtoForm("Order", instanceWithInferedType.Order, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Depth", instanceWithInferedType.Depth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("Parent", instanceWithInferedType.Parent, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		InterfaceSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		BasicFieldtoForm("MinOccurs", instanceWithInferedType.MinOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("MaxOccurs", instanceWithInferedType.MaxOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"All",
			"Groups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.All) []*models.Group {
				return owner.Groups
			})
		AssociationReverseSliceToForm(
			"Choice",
			"Groups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Choice) []*models.Group {
				return owner.Groups
			})
		AssociationReverseSliceToForm(
			"ComplexType",
			"Groups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ComplexType) []*models.Group {
				return owner.Groups
			})
		AssociationReverseSliceToForm(
			"Element",
			"Groups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Element) []*models.Group {
				return owner.Groups
			})
		AssociationReverseSliceToForm(
			"Extension",
			"Groups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Extension) []*models.Group {
				return owner.Groups
			})
		AssociationReverseSliceToForm(
			"Group",
			"Groups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Group) []*models.Group {
				return owner.Groups
			})
		AssociationReverseSliceToForm(
			"Restriction",
			"Groups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Restriction) []*models.Group {
				return owner.Groups
			})
		AssociationReverseSliceToForm(
			"Schema",
			"Groups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Schema) []*models.Group {
				return owner.Groups
			})
		AssociationReverseSliceToForm(
			"Sequence",
			"Groups",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Sequence) []*models.Group {
				return owner.Groups
			})

	case *models.Key:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("NameXSD", instanceWithInferedType.NameXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Selector", instanceWithInferedType.Selector, formGroup, probe)
		AssociationSliceToForm("Fields", instanceWithInferedType, &instanceWithInferedType.Fields, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Element",
			"Keys",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Element) []*models.Key {
				return owner.Keys
			})
		AssociationReverseSliceToForm(
			"Schema",
			"Keys",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Schema) []*models.Key {
				return owner.Keys
			})

	case *models.KeyRef:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("NameXSD", instanceWithInferedType.NameXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Refer", instanceWithInferedType.Refer, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Selector", instanceWithInferedType.Selector, formGroup, probe)
		AssociationSliceToForm("Fields", instanceWithInferedType, &instanceWithInferedType.Fields, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Element",
			"KeyRefs",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Element) []*models.KeyRef {
				return owner.KeyRefs
			})
		AssociationReverseSliceToForm(
			"Schema",
			"KeyRefs",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Schema) []*models.KeyRef {
				return owner.KeyRefs
			})

	case *models.Length:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.List:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("ItemType", instanceWithInferedType.ItemType, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("SimpleType", instanceWithInferedType.SimpleType, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.MaxExclusive:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.MaxInclusive:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.MaxLength:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.MinExclusive:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.MinInclusive:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.MinLength:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.Pattern:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.Restriction:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Base", instanceWithInferedType.Base, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("SimpleType", instanceWithInferedType.SimpleType, formGroup, probe)
		AssociationSliceToForm("Enumerations", instanceWithInferedType, &instanceWithInferedType.Enumerations, formGroup, probe)
		AssociationFieldToForm("MinInclusive", instanceWithInferedType.MinInclusive, formGroup, probe)
		AssociationFieldToForm("MaxInclusive", instanceWithInferedType.MaxInclusive, formGroup, probe)
		AssociationFieldToForm("MinExclusive", instanceWithInferedType.MinExclusive, formGroup, probe)
		AssociationFieldToForm("MaxExclusive", instanceWithInferedType.MaxExclusive, formGroup, probe)
		AssociationFieldToForm("Pattern", instanceWithInferedType.Pattern, formGroup, probe)
		AssociationFieldToForm("WhiteSpace", instanceWithInferedType.WhiteSpace, formGroup, probe)
		AssociationFieldToForm("MinLength", instanceWithInferedType.MinLength, formGroup, probe)
		AssociationFieldToForm("MaxLength", instanceWithInferedType.MaxLength, formGroup, probe)
		AssociationFieldToForm("Length", instanceWithInferedType.Length, formGroup, probe)
		AssociationFieldToForm("TotalDigit", instanceWithInferedType.TotalDigit, formGroup, probe)
		AssociationFieldToForm("FractionDigit", instanceWithInferedType.FractionDigit, formGroup, probe)
		BasicFieldtoForm("OuterElementName", instanceWithInferedType.OuterElementName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Sequences", instanceWithInferedType, &instanceWithInferedType.Sequences, formGroup, probe)
		AssociationSliceToForm("Alls", instanceWithInferedType, &instanceWithInferedType.Alls, formGroup, probe)
		AssociationSliceToForm("Choices", instanceWithInferedType, &instanceWithInferedType.Choices, formGroup, probe)
		AssociationSliceToForm("Groups", instanceWithInferedType, &instanceWithInferedType.Groups, formGroup, probe)
		AssociationSliceToForm("Elements", instanceWithInferedType, &instanceWithInferedType.Elements, formGroup, probe)
		BasicFieldtoForm("Order", instanceWithInferedType.Order, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Depth", instanceWithInferedType.Depth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("Parent", instanceWithInferedType.Parent, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		InterfaceSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		BasicFieldtoForm("MinOccurs", instanceWithInferedType.MinOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("MaxOccurs", instanceWithInferedType.MaxOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Attributes", instanceWithInferedType, &instanceWithInferedType.Attributes, formGroup, probe)
		AssociationSliceToForm("AttributeGroups", instanceWithInferedType, &instanceWithInferedType.AttributeGroups, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.Schema:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Xs", instanceWithInferedType.Xs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("TargetNamespace", instanceWithInferedType.TargetNamespace, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ElementFormDefault", instanceWithInferedType.ElementFormDefault, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("AttributeFormDefault", instanceWithInferedType.AttributeFormDefault, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Version", instanceWithInferedType.Version, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FilePath", instanceWithInferedType.FilePath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("PackageName", instanceWithInferedType.PackageName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("PackageRelDir", instanceWithInferedType.PackageRelDir, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsRootSchema", instanceWithInferedType.IsRootSchema, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		AssociationSliceToForm("Imports", instanceWithInferedType, &instanceWithInferedType.Imports, formGroup, probe)
		AssociationSliceToForm("Includes", instanceWithInferedType, &instanceWithInferedType.Includes, formGroup, probe)
		AssociationSliceToForm("Elements", instanceWithInferedType, &instanceWithInferedType.Elements, formGroup, probe)
		AssociationSliceToForm("Attributes", instanceWithInferedType, &instanceWithInferedType.Attributes, formGroup, probe)
		AssociationSliceToForm("SimpleTypes", instanceWithInferedType, &instanceWithInferedType.SimpleTypes, formGroup, probe)
		AssociationSliceToForm("ComplexTypes", instanceWithInferedType, &instanceWithInferedType.ComplexTypes, formGroup, probe)
		AssociationSliceToForm("AttributeGroups", instanceWithInferedType, &instanceWithInferedType.AttributeGroups, formGroup, probe)
		AssociationSliceToForm("Groups", instanceWithInferedType, &instanceWithInferedType.Groups, formGroup, probe)
		AssociationSliceToForm("Keys", instanceWithInferedType, &instanceWithInferedType.Keys, formGroup, probe)
		AssociationSliceToForm("Uniques", instanceWithInferedType, &instanceWithInferedType.Uniques, formGroup, probe)
		AssociationSliceToForm("KeyRefs", instanceWithInferedType, &instanceWithInferedType.KeyRefs, formGroup, probe)
		BasicFieldtoForm("Order", instanceWithInferedType.Order, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Depth", instanceWithInferedType.Depth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("Parent", instanceWithInferedType.Parent, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		InterfaceSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.Selector:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("XPath", instanceWithInferedType.XPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.Sequence:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("OuterElementName", instanceWithInferedType.OuterElementName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Sequences", instanceWithInferedType, &instanceWithInferedType.Sequences, formGroup, probe)
		AssociationSliceToForm("Alls", instanceWithInferedType, &instanceWithInferedType.Alls, formGroup, probe)
		AssociationSliceToForm("Choices", instanceWithInferedType, &instanceWithInferedType.Choices, formGroup, probe)
		AssociationSliceToForm("Groups", instanceWithInferedType, &instanceWithInferedType.Groups, formGroup, probe)
		AssociationSliceToForm("Elements", instanceWithInferedType, &instanceWithInferedType.Elements, formGroup, probe)
		BasicFieldtoForm("Order", instanceWithInferedType.Order, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Depth", instanceWithInferedType.Depth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("Parent", instanceWithInferedType.Parent, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		InterfaceSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		BasicFieldtoForm("MinOccurs", instanceWithInferedType.MinOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("MaxOccurs", instanceWithInferedType.MaxOccurs, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("OuterParticle", instanceWithInferedType.OuterParticle, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"All",
			"Sequences",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.All) []*models.Sequence {
				return owner.Sequences
			})
		AssociationReverseSliceToForm(
			"Choice",
			"Sequences",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Choice) []*models.Sequence {
				return owner.Sequences
			})
		AssociationReverseSliceToForm(
			"ComplexType",
			"Sequences",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ComplexType) []*models.Sequence {
				return owner.Sequences
			})
		AssociationReverseSliceToForm(
			"Extension",
			"Sequences",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Extension) []*models.Sequence {
				return owner.Sequences
			})
		AssociationReverseSliceToForm(
			"Group",
			"Sequences",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Group) []*models.Sequence {
				return owner.Sequences
			})
		AssociationReverseSliceToForm(
			"Restriction",
			"Sequences",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Restriction) []*models.Sequence {
				return owner.Sequences
			})
		AssociationReverseSliceToForm(
			"Sequence",
			"Sequences",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Sequence) []*models.Sequence {
				return owner.Sequences
			})

	case *models.SimpleContent:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Extension", instanceWithInferedType.Extension, formGroup, probe)
		AssociationFieldToForm("Restriction", instanceWithInferedType.Restriction, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.SimpleType:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("NameXSD", instanceWithInferedType.NameXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Restriction", instanceWithInferedType.Restriction, formGroup, probe)
		AssociationFieldToForm("Union", instanceWithInferedType.Union, formGroup, probe)
		AssociationFieldToForm("List", instanceWithInferedType.List, formGroup, probe)
		BasicFieldtoForm("HasNameConflict", instanceWithInferedType.HasNameConflict, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("GoIdentifier", instanceWithInferedType.GoIdentifier, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Order", instanceWithInferedType.Order, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Depth", instanceWithInferedType.Depth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		InterfaceFieldToForm("Parent", instanceWithInferedType.Parent, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		InterfaceSliceToForm("Children", instanceWithInferedType, &instanceWithInferedType.Children, __gong__getCandidates_Particle, "Particle", formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Schema",
			"SimpleTypes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Schema) []*models.SimpleType {
				return owner.SimpleTypes
			})
		AssociationReverseSliceToForm(
			"Union",
			"SimpleTypes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Union) []*models.SimpleType {
				return owner.SimpleTypes
			})

	case *models.TotalDigit:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.Union:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("MemberTypes", instanceWithInferedType.MemberTypes, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SimpleTypes", instanceWithInferedType, &instanceWithInferedType.SimpleTypes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.Unique:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("NameXSD", instanceWithInferedType.NameXSD, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Selector", instanceWithInferedType.Selector, formGroup, probe)
		AssociationSliceToForm("Fields", instanceWithInferedType, &instanceWithInferedType.Fields, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Element",
			"Uniques",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Element) []*models.Unique {
				return owner.Uniques
			})
		AssociationReverseSliceToForm(
			"Schema",
			"Uniques",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Schema) []*models.Unique {
				return owner.Uniques
			})

	case *models.WhiteSpace:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.XSDImport:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("Namespace", instanceWithInferedType.Namespace, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("SchemaLocation", instanceWithInferedType.SchemaLocation, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Schema",
			"Imports",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Schema) []*models.XSDImport {
				return owner.Imports
			})

	case *models.XSDInclude:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Annotation", instanceWithInferedType.Annotation, formGroup, probe)
		BasicFieldtoForm("SchemaLocation", instanceWithInferedType.SchemaLocation, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Schema",
			"Includes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Schema) []*models.XSDInclude {
				return owner.Includes
			})

	default:
		_ = instanceWithInferedType
	}
}

func __gong__getCandidates_Particle(stage *models.Stage) (res []models.Particle) {
	for _, inst := range stage.GetInstancesByOrder[*models.All]() {
		res = append(res, inst)
	}
	for _, inst := range stage.GetInstancesByOrder[*models.Attribute]() {
		res = append(res, inst)
	}
	for _, inst := range stage.GetInstancesByOrder[*models.AttributeGroup]() {
		res = append(res, inst)
	}
	for _, inst := range stage.GetInstancesByOrder[*models.Choice]() {
		res = append(res, inst)
	}
	for _, inst := range stage.GetInstancesByOrder[*models.ComplexType]() {
		res = append(res, inst)
	}
	for _, inst := range stage.GetInstancesByOrder[*models.Element]() {
		res = append(res, inst)
	}
	for _, inst := range stage.GetInstancesByOrder[*models.Extension]() {
		res = append(res, inst)
	}
	for _, inst := range stage.GetInstancesByOrder[*models.Group]() {
		res = append(res, inst)
	}
	for _, inst := range stage.GetInstancesByOrder[*models.Restriction]() {
		res = append(res, inst)
	}
	for _, inst := range stage.GetInstancesByOrder[*models.Schema]() {
		res = append(res, inst)
	}
	for _, inst := range stage.GetInstancesByOrder[*models.Sequence]() {
		res = append(res, inst)
	}
	for _, inst := range stage.GetInstancesByOrder[*models.SimpleType]() {
		res = append(res, inst)
	}
	return
}
