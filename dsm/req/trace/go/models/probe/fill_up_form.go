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
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Subsystem", inst.Subsystem, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Rationale", inst.Rationale, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Requirement", inst.Requirement, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), probe.formStage)
	case *models.VerificationCase:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("Method", inst.Method, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("Procedure", inst.Procedure, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("VerifiedRequirements", &inst.VerifiedRequirements, func() []*req.SpecObject { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecObject]() }, "req.SpecObject", formGroup, probe)
	case *req.AttributeDefinition:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Datatype", inst.Datatype, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.DatatypeDefinition](), probe.formStage)
		StageSetBasicFieldtoForm("IsEditable", inst.IsEditable, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("MultiValued", inst.MultiValued, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultValue", inst.DefaultValue, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecObjectTypes {
				for _, target := range src.SpecAttributes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecObjectType", "SpecAttributes", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecRelationTypes {
				for _, target := range src.SpecAttributes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecRelationType", "SpecAttributes", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecificationTypes {
				for _, target := range src.SpecAttributes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecificationType", "SpecAttributes", refNames, formGroup, probe.formStage)
		}
	case *req.AttributeValue:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Definition", inst.Definition, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.AttributeDefinition](), probe.formStage)
		StageSetBasicFieldtoForm("StringValue", inst.StringValue, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("XHTMLValue", inst.XHTMLValue, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IntValue", inst.IntValue, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RealValue", inst.RealValue, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("BoolValue", inst.BoolValue, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DateValue", inst.DateValue, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("EnumValues", &inst.EnumValues, func() []*req.EnumValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.EnumValue]() }, "req.EnumValue", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecObjects {
				for _, target := range src.Values {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecObject", "Values", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecRelations {
				for _, target := range src.Values {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecRelation", "Values", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Specifications {
				for _, target := range src.Values {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Specification", "Values", refNames, formGroup, probe.formStage)
		}
	case *req.DatatypeDefinition:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.DatatypeDefinitions {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "DatatypeDefinitions", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.DatatypesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "DatatypesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
	case *req.DiagramReq:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.Diagrams {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "Diagrams", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.DiagramsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "DiagramsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
	case *req.EnumValue:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Key", inst.Key, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("OtherContent", inst.OtherContent, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.AttributeValues {
				for _, target := range src.EnumValues {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.AttributeValue", "EnumValues", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.DatatypeDefinitions {
				for _, target := range src.SpecifiedValues {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.DatatypeDefinition", "SpecifiedValues", refNames, formGroup, probe.formStage)
		}
	case *req.Library:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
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
		StageSetBasicFieldtoForm("LogoSVGFile", inst.LogoSVGFile, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SubLibraries {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SubLibraries", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SubLibrariesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SubLibrariesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
	case *req.SpecHierarchy:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecHierarchys {
				for _, target := range src.Children {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecHierarchy", "Children", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.SpecHierarchys {
				for _, target := range src.ChildrenWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.SpecHierarchy", "ChildrenWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Specifications {
				for _, target := range src.Children {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Specification", "Children", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Specifications {
				for _, target := range src.ChildrenWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Specification", "ChildrenWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
	case *req.SpecObject:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Type", inst.Type, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObjectType](), probe.formStage)
		StageSetBasicFieldtoForm("PUID", inst.PUID, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ChapterName", inst.ChapterName, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Text", inst.Text, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.VerificationCases {
				for _, target := range src.VerifiedRequirements {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.VerificationCase", "VerifiedRequirements", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.DiagramReqs {
				for _, target := range src.SpecObjects {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.DiagramReq", "SpecObjects", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SpecObjects {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SpecObjects", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SpecObjectsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SpecObjectsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.DiagramReqs {
				for _, target := range src.SpecObject_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.DiagramReq", "SpecObject_Shapes", refNames, formGroup, probe.formStage)
		}
	case *req.SpecObjectType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SpecAttributes", &inst.SpecAttributes, func() []*req.AttributeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeDefinition]() }, "req.AttributeDefinition", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SpecObjectTypes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SpecObjectTypes", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SpecObjectTypesNodeExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SpecObjectTypesNodeExpanded", refNames, formGroup, probe.formStage)
		}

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
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Type", inst.Type, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecRelationType](), probe.formStage)
		StageSetAssociationFieldToForm("Source", inst.Source, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), probe.formStage)
		StageSetAssociationFieldToForm("Target", inst.Target, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecObject](), probe.formStage)
		StageSetAssociationSliceToForm("Values", &inst.Values, func() []*req.AttributeValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeValue]() }, "req.AttributeValue", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.DiagramReqs {
				for _, target := range src.SpecRelations {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.DiagramReq", "SpecRelations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SpecRelations {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SpecRelations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SpecRelationsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SpecRelationsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.DiagramReqs {
				for _, target := range src.SpecRelation_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.DiagramReq", "SpecRelation_Shapes", refNames, formGroup, probe.formStage)
		}
	case *req.SpecRelationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SpecAttributes", &inst.SpecAttributes, func() []*req.AttributeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeDefinition]() }, "req.AttributeDefinition", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SpecRelationTypes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SpecRelationTypes", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SpecRelationTypesNodeExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SpecRelationTypesNodeExpanded", refNames, formGroup, probe.formStage)
		}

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
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Type", inst.Type, formGroup, probe.stageOfInterest.ReqStage.GetInstancesSet[*req.SpecificationType](), probe.formStage)
		StageSetAssociationSliceToForm("Children", &inst.Children, func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, "req.SpecHierarchy", formGroup, probe)
		StageSetAssociationSliceToForm("Values", &inst.Values, func() []*req.AttributeValue { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeValue]() }, "req.AttributeValue", formGroup, probe)
		StageSetBasicFieldtoForm("IsChildrenNodeExpanded", inst.IsChildrenNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ChildrenWhoseNodeIsExpanded", &inst.ChildrenWhoseNodeIsExpanded, func() []*req.SpecHierarchy { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() }, "req.SpecHierarchy", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.Specifications {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "Specifications", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SpecificationsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SpecificationsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
	case *req.SpecificationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Identifier", inst.Identifier, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("LastChange", inst.LastChange, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SpecAttributes", &inst.SpecAttributes, func() []*req.AttributeDefinition { return probe.stageOfInterest.ReqStage.GetInstancesByOrder[*req.AttributeDefinition]() }, "req.AttributeDefinition", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SpecificationTypes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SpecificationTypes", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ReqStage.Librarys {
				for _, target := range src.SpecificationTypesExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("req.Library", "SpecificationTypesExpanded", refNames, formGroup, probe.formStage)
		}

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
