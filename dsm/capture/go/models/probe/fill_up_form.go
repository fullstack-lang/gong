// generated code - do not edit
package probe

import (
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/capture/go/models"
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
	case *models.AnalysisNeed:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		if len(instanceWithInferedType.IF_to_book_correspondences) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_book_correspondences {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Library",
			"AnalysisNeeds",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.AnalysisNeed {
				return owner.AnalysisNeeds
			})

	case *models.Concept:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Tools", instanceWithInferedType, &instanceWithInferedType.Tools, formGroup, probe)
		if len(instanceWithInferedType.IF_to_book_correspondences) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_book_correspondences {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Deliverable",
			"Concepts",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Deliverable) []*models.Concept {
				return owner.Concepts
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ConceptsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Concept {
				return owner.ConceptsWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ConceptsWhoseViewsNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Concept {
				return owner.ConceptsWhoseViewsNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ConceptsWhoseDeliverablesNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Concept {
				return owner.ConceptsWhoseDeliverablesNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ConceptsWhoseRequirementsNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Concept {
				return owner.ConceptsWhoseRequirementsNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ConceptsWhoseNotesNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Concept {
				return owner.ConceptsWhoseNotesNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Library",
			"RootConcepts",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Concept {
				return owner.RootConcepts
			})
		AssociationReverseSliceToForm(
			"Note",
			"Concepts",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Note) []*models.Concept {
				return owner.Concepts
			})
		AssociationReverseSliceToForm(
			"Requirement",
			"Concepts",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Requirement) []*models.Concept {
				return owner.Concepts
			})
		AssociationReverseSliceToForm(
			"View",
			"Concepts",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.View) []*models.Concept {
				return owner.Concepts
			})

	case *models.ConceptShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Concept", instanceWithInferedType.Concept, formGroup, probe)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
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
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Concept_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.ConceptShape {
				return owner.Concept_Shapes
			})

	case *models.Concern:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("IDAirbus", instanceWithInferedType.IDAirbus, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("Priority", instanceWithInferedType.Priority, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationSliceToForm("SubConcerns", instanceWithInferedType, &instanceWithInferedType.SubConcerns, formGroup, probe)
		AssociationSliceToForm("Inputs", instanceWithInferedType, &instanceWithInferedType.Inputs, formGroup, probe)
		BasicFieldtoForm("IsInputsNodeExpanded", instanceWithInferedType.IsInputsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Outputs", instanceWithInferedType, &instanceWithInferedType.Outputs, formGroup, probe)
		BasicFieldtoForm("IsOutputsNodeExpanded", instanceWithInferedType.IsOutputsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsWithCompletion", instanceWithInferedType.IsWithCompletion, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("Completion", instanceWithInferedType.Completion, instanceWithInferedType, probe.formStage, formGroup)
		if len(instanceWithInferedType.IF_to_book_correspondences) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_book_correspondences {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Concern",
			"SubConcerns",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Concern) []*models.Concern {
				return owner.SubConcerns
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ConcernsWhoseRequirementsNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Concern {
				return owner.ConcernsWhoseRequirementsNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ConcernsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Concern {
				return owner.ConcernsWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ConcernsWhoseInputNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Concern {
				return owner.ConcernsWhoseInputNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ConcernsWhoseStakeholderNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Concern {
				return owner.ConcernsWhoseStakeholderNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ConcernssWhoseOutputNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Concern {
				return owner.ConcernssWhoseOutputNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Library",
			"RootConcerns",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Concern {
				return owner.RootConcerns
			})
		AssociationReverseSliceToForm(
			"Note",
			"Tasks",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Note) []*models.Concern {
				return owner.Tasks
			})
		AssociationReverseSliceToForm(
			"Requirement",
			"Concerns",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Requirement) []*models.Concern {
				return owner.Concerns
			})
		AssociationReverseSliceToForm(
			"Stakeholder",
			"Concerns",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Stakeholder) []*models.Concern {
				return owner.Concerns
			})

	case *models.ConcernCompositionShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Concern", instanceWithInferedType.Concern, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"ConcernComposition_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.ConcernCompositionShape {
				return owner.ConcernComposition_Shapes
			})

	case *models.ConcernInputShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Deliverable", instanceWithInferedType.Deliverable, formGroup, probe)
		AssociationFieldToForm("Concern", instanceWithInferedType.Concern, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"ConcernInputShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.ConcernInputShape {
				return owner.ConcernInputShapes
			})

	case *models.ConcernOutputShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Concern", instanceWithInferedType.Concern, formGroup, probe)
		AssociationFieldToForm("Deliverable", instanceWithInferedType.Deliverable, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"ConcernOutputShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.ConcernOutputShape {
				return owner.ConcernOutputShapes
			})

	case *models.ConcernShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Concern", instanceWithInferedType.Concern, formGroup, probe)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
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
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Concern_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.ConcernShape {
				return owner.Concern_Shapes
			})

	case *models.ControlPointShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("X_Relative", instanceWithInferedType.X_Relative, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Y_Relative", instanceWithInferedType.Y_Relative, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsStartShapeTheClosestShape", instanceWithInferedType.IsStartShapeTheClosestShape, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"ConcernCompositionShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ConcernCompositionShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"ConcernInputShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ConcernInputShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"ConcernOutputShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ConcernOutputShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"DeliverableCompositionShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DeliverableCompositionShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"DeliverableConceptShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DeliverableConceptShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"DeliverableViewShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DeliverableViewShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"NoteConceptShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.NoteConceptShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"NoteDeliverableShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.NoteDeliverableShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"NoteStakeholderShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.NoteStakeholderShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"NoteTaskShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.NoteTaskShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"NoteViewShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.NoteViewShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"RequirementConceptShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.RequirementConceptShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"RequirementConcernShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.RequirementConcernShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"RequirementViewShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.RequirementViewShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"StakeholderCompositionShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.StakeholderCompositionShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"StakeholderConcernShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.StakeholderConcernShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})
		AssociationReverseSliceToForm(
			"ViewConceptShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ViewConceptShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})

	case *models.Deliverable:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationSliceToForm("SubDeliverables", instanceWithInferedType, &instanceWithInferedType.SubDeliverables, formGroup, probe)
		BasicFieldtoForm("IsProducersNodeExpanded", instanceWithInferedType.IsProducersNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsConsumersNodeExpanded", instanceWithInferedType.IsConsumersNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Views", instanceWithInferedType, &instanceWithInferedType.Views, formGroup, probe)
		AssociationSliceToForm("Concepts", instanceWithInferedType, &instanceWithInferedType.Concepts, formGroup, probe)
		if len(instanceWithInferedType.IF_to_book_correspondences) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_book_correspondences {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Concern",
			"Inputs",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Concern) []*models.Deliverable {
				return owner.Inputs
			})
		AssociationReverseSliceToForm(
			"Concern",
			"Outputs",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Concern) []*models.Deliverable {
				return owner.Outputs
			})
		AssociationReverseSliceToForm(
			"Deliverable",
			"SubDeliverables",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Deliverable) []*models.Deliverable {
				return owner.SubDeliverables
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"DeliverablesWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Deliverable {
				return owner.DeliverablesWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"DeliverablesWhoseViewsNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Deliverable {
				return owner.DeliverablesWhoseViewsNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"DeliverablesWhoseConceptsNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Deliverable {
				return owner.DeliverablesWhoseConceptsNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Library",
			"RootDeliverables",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Deliverable {
				return owner.RootDeliverables
			})
		AssociationReverseSliceToForm(
			"Note",
			"Deliverables",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Note) []*models.Deliverable {
				return owner.Deliverables
			})

	case *models.DeliverableCompositionShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Deliverable", instanceWithInferedType.Deliverable, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"DeliverableComposition_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.DeliverableCompositionShape {
				return owner.DeliverableComposition_Shapes
			})

	case *models.DeliverableConceptShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Deliverable", instanceWithInferedType.Deliverable, formGroup, probe)
		AssociationFieldToForm("Concept", instanceWithInferedType.Concept, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"DeliverableConceptShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.DeliverableConceptShape {
				return owner.DeliverableConceptShapes
			})

	case *models.DeliverableShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Deliverable", instanceWithInferedType.Deliverable, formGroup, probe)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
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
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Deliverable_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.DeliverableShape {
				return owner.Deliverable_Shapes
			})

	case *models.DeliverableViewShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Deliverable", instanceWithInferedType.Deliverable, formGroup, probe)
		AssociationFieldToForm("View", instanceWithInferedType.View, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"DeliverableViewShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.DeliverableViewShape {
				return owner.DeliverableViewShapes
			})

	case *models.Diagram:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsChecked", instanceWithInferedType.IsChecked, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsEditable_", instanceWithInferedType.IsEditable_, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsShowPivotCorrespondences", instanceWithInferedType.IsShowPivotCorrespondences, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ShowPrefix", instanceWithInferedType.ShowPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		if len(instanceWithInferedType.IF_to_book_correspondences) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_book_correspondences {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		BasicFieldtoForm("DefaultBoxWidth", instanceWithInferedType.DefaultBoxWidth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("DefaultBoxHeigth", instanceWithInferedType.DefaultBoxHeigth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Width", instanceWithInferedType.Width, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Height", instanceWithInferedType.Height, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("ConcernsWhoseRequirementsNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ConcernsWhoseRequirementsNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsRequirementsNodeExpanded", instanceWithInferedType.IsRequirementsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsViewsNodeExpanded", instanceWithInferedType.IsViewsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsConceptsNodeExpanded", instanceWithInferedType.IsConceptsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Deliverable_Shapes", instanceWithInferedType, &instanceWithInferedType.Deliverable_Shapes, formGroup, probe)
		AssociationSliceToForm("DeliverablesWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.DeliverablesWhoseNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("DeliverablesWhoseViewsNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.DeliverablesWhoseViewsNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("DeliverablesWhoseConceptsNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.DeliverablesWhoseConceptsNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsPBSNodeExpanded", instanceWithInferedType.IsPBSNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("DeliverableComposition_Shapes", instanceWithInferedType, &instanceWithInferedType.DeliverableComposition_Shapes, formGroup, probe)
		BasicFieldtoForm("IsConcernsNodeExpanded", instanceWithInferedType.IsConcernsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Concern_Shapes", instanceWithInferedType, &instanceWithInferedType.Concern_Shapes, formGroup, probe)
		AssociationSliceToForm("ConcernsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ConcernsWhoseNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ConcernsWhoseInputNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ConcernsWhoseInputNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ConcernsWhoseStakeholderNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ConcernsWhoseStakeholderNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ConcernssWhoseOutputNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ConcernssWhoseOutputNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ConcernComposition_Shapes", instanceWithInferedType, &instanceWithInferedType.ConcernComposition_Shapes, formGroup, probe)
		AssociationSliceToForm("ConcernInputShapes", instanceWithInferedType, &instanceWithInferedType.ConcernInputShapes, formGroup, probe)
		AssociationSliceToForm("ConcernOutputShapes", instanceWithInferedType, &instanceWithInferedType.ConcernOutputShapes, formGroup, probe)
		AssociationSliceToForm("Note_Shapes", instanceWithInferedType, &instanceWithInferedType.Note_Shapes, formGroup, probe)
		AssociationSliceToForm("NotesWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.NotesWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsNotesNodeExpanded", instanceWithInferedType.IsNotesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("NoteDeliverableShapes", instanceWithInferedType, &instanceWithInferedType.NoteDeliverableShapes, formGroup, probe)
		AssociationSliceToForm("NoteTaskShapes", instanceWithInferedType, &instanceWithInferedType.NoteTaskShapes, formGroup, probe)
		AssociationSliceToForm("NoteResourceShapes", instanceWithInferedType, &instanceWithInferedType.NoteResourceShapes, formGroup, probe)
		AssociationSliceToForm("NoteViewShapes", instanceWithInferedType, &instanceWithInferedType.NoteViewShapes, formGroup, probe)
		AssociationSliceToForm("NoteConceptShapes", instanceWithInferedType, &instanceWithInferedType.NoteConceptShapes, formGroup, probe)
		AssociationSliceToForm("Stakeholder_Shapes", instanceWithInferedType, &instanceWithInferedType.Stakeholder_Shapes, formGroup, probe)
		AssociationSliceToForm("ResourcesWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ResourcesWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsStakeholdersNodeExpanded", instanceWithInferedType.IsStakeholdersNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("ResourceComposition_Shapes", instanceWithInferedType, &instanceWithInferedType.ResourceComposition_Shapes, formGroup, probe)
		AssociationSliceToForm("StakeholderConcernShapes", instanceWithInferedType, &instanceWithInferedType.StakeholderConcernShapes, formGroup, probe)
		AssociationSliceToForm("Requirement_Shapes", instanceWithInferedType, &instanceWithInferedType.Requirement_Shapes, formGroup, probe)
		AssociationSliceToForm("RequirementsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.RequirementsWhoseNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("RequirementsWhoseConcernsNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.RequirementsWhoseConcernsNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("RequirementsWhoseViewsNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.RequirementsWhoseViewsNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("RequirementsWhoseConceptsNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.RequirementsWhoseConceptsNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("RequirementConcernShapes", instanceWithInferedType, &instanceWithInferedType.RequirementConcernShapes, formGroup, probe)
		AssociationSliceToForm("RequirementViewShapes", instanceWithInferedType, &instanceWithInferedType.RequirementViewShapes, formGroup, probe)
		AssociationSliceToForm("RequirementConceptShapes", instanceWithInferedType, &instanceWithInferedType.RequirementConceptShapes, formGroup, probe)
		AssociationSliceToForm("View_Shapes", instanceWithInferedType, &instanceWithInferedType.View_Shapes, formGroup, probe)
		AssociationSliceToForm("ViewsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ViewsWhoseNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ViewsWhoseDeliverablesNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ViewsWhoseDeliverablesNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ViewsWhoseConceptsNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ViewsWhoseConceptsNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ViewsWhoseRequirementsNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ViewsWhoseRequirementsNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ViewsWhoseNotesNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ViewsWhoseNotesNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("DeliverableViewShapes", instanceWithInferedType, &instanceWithInferedType.DeliverableViewShapes, formGroup, probe)
		AssociationSliceToForm("ViewConceptShapes", instanceWithInferedType, &instanceWithInferedType.ViewConceptShapes, formGroup, probe)
		AssociationSliceToForm("Concept_Shapes", instanceWithInferedType, &instanceWithInferedType.Concept_Shapes, formGroup, probe)
		AssociationSliceToForm("ConceptsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ConceptsWhoseNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ConceptsWhoseViewsNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ConceptsWhoseViewsNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ConceptsWhoseDeliverablesNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ConceptsWhoseDeliverablesNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ConceptsWhoseRequirementsNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ConceptsWhoseRequirementsNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ConceptsWhoseNotesNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ConceptsWhoseNotesNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("DeliverableConceptShapes", instanceWithInferedType, &instanceWithInferedType.DeliverableConceptShapes, formGroup, probe)
		AssociationSliceToForm("Library_Shapes", instanceWithInferedType, &instanceWithInferedType.Library_Shapes, formGroup, probe)
		BasicFieldtoForm("IsLibrariesNodeExpanded", instanceWithInferedType.IsLibrariesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("LibrariesWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.LibrariesWhoseNodeIsExpanded, formGroup, probe)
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
			func(owner *models.Library) []*models.Diagram {
				return owner.Diagrams
			})

	case *models.Library:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("IsRootLibrary", instanceWithInferedType.IsRootLibrary, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("RootDeliverables", instanceWithInferedType, &instanceWithInferedType.RootDeliverables, formGroup, probe)
		AssociationSliceToForm("RootConcerns", instanceWithInferedType, &instanceWithInferedType.RootConcerns, formGroup, probe)
		AssociationSliceToForm("RootStakeholders", instanceWithInferedType, &instanceWithInferedType.RootStakeholders, formGroup, probe)
		AssociationSliceToForm("RootRequirements", instanceWithInferedType, &instanceWithInferedType.RootRequirements, formGroup, probe)
		AssociationSliceToForm("RootViews", instanceWithInferedType, &instanceWithInferedType.RootViews, formGroup, probe)
		AssociationSliceToForm("RootConcepts", instanceWithInferedType, &instanceWithInferedType.RootConcepts, formGroup, probe)
		AssociationSliceToForm("AnalysisNeeds", instanceWithInferedType, &instanceWithInferedType.AnalysisNeeds, formGroup, probe)
		AssociationSliceToForm("Notes", instanceWithInferedType, &instanceWithInferedType.Notes, formGroup, probe)
		AssociationSliceToForm("Diagrams", instanceWithInferedType, &instanceWithInferedType.Diagrams, formGroup, probe)
		AssociationSliceToForm("SubLibraries", instanceWithInferedType, &instanceWithInferedType.SubLibraries, formGroup, probe)
		BasicFieldtoForm("NbPixPerCharacter", instanceWithInferedType.NbPixPerCharacter, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"LibrariesWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Library {
				return owner.LibrariesWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Library",
			"SubLibraries",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Library {
				return owner.SubLibraries
			})

	case *models.LibraryShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Library", instanceWithInferedType.Library, formGroup, probe)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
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
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Library_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.LibraryShape {
				return owner.Library_Shapes
			})

	case *models.Note:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Deliverables", instanceWithInferedType, &instanceWithInferedType.Deliverables, formGroup, probe)
		AssociationSliceToForm("Tasks", instanceWithInferedType, &instanceWithInferedType.Tasks, formGroup, probe)
		AssociationSliceToForm("Resources", instanceWithInferedType, &instanceWithInferedType.Resources, formGroup, probe)
		AssociationSliceToForm("Views", instanceWithInferedType, &instanceWithInferedType.Views, formGroup, probe)
		AssociationSliceToForm("Concepts", instanceWithInferedType, &instanceWithInferedType.Concepts, formGroup, probe)
		if len(instanceWithInferedType.IF_to_book_correspondences) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_book_correspondences {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"NotesWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Note {
				return owner.NotesWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Library",
			"Notes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Note {
				return owner.Notes
			})

	case *models.NoteConceptShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Note", instanceWithInferedType.Note, formGroup, probe)
		AssociationFieldToForm("Concept", instanceWithInferedType.Concept, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"NoteConceptShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.NoteConceptShape {
				return owner.NoteConceptShapes
			})

	case *models.NoteDeliverableShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Note", instanceWithInferedType.Note, formGroup, probe)
		AssociationFieldToForm("Deliverable", instanceWithInferedType.Deliverable, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"NoteDeliverableShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.NoteDeliverableShape {
				return owner.NoteDeliverableShapes
			})

	case *models.NoteShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Note", instanceWithInferedType.Note, formGroup, probe)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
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
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Note_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.NoteShape {
				return owner.Note_Shapes
			})

	case *models.NoteStakeholderShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Note", instanceWithInferedType.Note, formGroup, probe)
		AssociationFieldToForm("Stakeholder", instanceWithInferedType.Stakeholder, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"NoteResourceShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.NoteStakeholderShape {
				return owner.NoteResourceShapes
			})

	case *models.NoteTaskShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Note", instanceWithInferedType.Note, formGroup, probe)
		AssociationFieldToForm("Task", instanceWithInferedType.Task, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"NoteTaskShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.NoteTaskShape {
				return owner.NoteTaskShapes
			})

	case *models.NoteViewShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Note", instanceWithInferedType.Note, formGroup, probe)
		AssociationFieldToForm("View", instanceWithInferedType.View, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"NoteViewShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.NoteViewShape {
				return owner.NoteViewShapes
			})

	case *models.Requirement:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SupportLevels", instanceWithInferedType, &instanceWithInferedType.SupportLevels, formGroup, probe)
		AssociationSliceToForm("Concerns", instanceWithInferedType, &instanceWithInferedType.Concerns, formGroup, probe)
		AssociationSliceToForm("Views", instanceWithInferedType, &instanceWithInferedType.Views, formGroup, probe)
		AssociationSliceToForm("Concepts", instanceWithInferedType, &instanceWithInferedType.Concepts, formGroup, probe)
		if len(instanceWithInferedType.IF_to_book_correspondences) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_book_correspondences {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"RequirementsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Requirement {
				return owner.RequirementsWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"RequirementsWhoseConcernsNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Requirement {
				return owner.RequirementsWhoseConcernsNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"RequirementsWhoseViewsNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Requirement {
				return owner.RequirementsWhoseViewsNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"RequirementsWhoseConceptsNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Requirement {
				return owner.RequirementsWhoseConceptsNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Library",
			"RootRequirements",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Requirement {
				return owner.RootRequirements
			})

	case *models.RequirementConceptShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Requirement", instanceWithInferedType.Requirement, formGroup, probe)
		AssociationFieldToForm("Concept", instanceWithInferedType.Concept, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"RequirementConceptShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.RequirementConceptShape {
				return owner.RequirementConceptShapes
			})

	case *models.RequirementConcernShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Requirement", instanceWithInferedType.Requirement, formGroup, probe)
		AssociationFieldToForm("Concern", instanceWithInferedType.Concern, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"RequirementConcernShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.RequirementConcernShape {
				return owner.RequirementConcernShapes
			})

	case *models.RequirementShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Requirement", instanceWithInferedType.Requirement, formGroup, probe)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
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
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Requirement_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.RequirementShape {
				return owner.Requirement_Shapes
			})

	case *models.RequirementViewShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Requirement", instanceWithInferedType.Requirement, formGroup, probe)
		AssociationFieldToForm("View", instanceWithInferedType.View, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"RequirementViewShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.RequirementViewShape {
				return owner.RequirementViewShapes
			})

	case *models.Stakeholder:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("IDAirbus", instanceWithInferedType.IDAirbus, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationSliceToForm("Concerns", instanceWithInferedType, &instanceWithInferedType.Concerns, formGroup, probe)
		AssociationSliceToForm("SubStakeholders", instanceWithInferedType, &instanceWithInferedType.SubStakeholders, formGroup, probe)
		if len(instanceWithInferedType.IF_to_book_correspondences) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_book_correspondences {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"ResourcesWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Stakeholder {
				return owner.ResourcesWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Library",
			"RootStakeholders",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Stakeholder {
				return owner.RootStakeholders
			})
		AssociationReverseSliceToForm(
			"Note",
			"Resources",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Note) []*models.Stakeholder {
				return owner.Resources
			})
		AssociationReverseSliceToForm(
			"Stakeholder",
			"SubStakeholders",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Stakeholder) []*models.Stakeholder {
				return owner.SubStakeholders
			})

	case *models.StakeholderCompositionShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Stakeholder", instanceWithInferedType.Stakeholder, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"ResourceComposition_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.StakeholderCompositionShape {
				return owner.ResourceComposition_Shapes
			})

	case *models.StakeholderConcernShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Stakeholder", instanceWithInferedType.Stakeholder, formGroup, probe)
		AssociationFieldToForm("Concern", instanceWithInferedType.Concern, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"StakeholderConcernShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.StakeholderConcernShape {
				return owner.StakeholderConcernShapes
			})

	case *models.StakeholderShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Stakeholder", instanceWithInferedType.Stakeholder, formGroup, probe)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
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
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Stakeholder_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.StakeholderShape {
				return owner.Stakeholder_Shapes
			})

	case *models.SupportLevel:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationFieldToForm("Tool", instanceWithInferedType.Tool, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Requirement",
			"SupportLevels",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Requirement) []*models.SupportLevel {
				return owner.SupportLevels
			})

	case *models.Tool:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Concept",
			"Tools",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Concept) []*models.Tool {
				return owner.Tools
			})

	case *models.View:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationSliceToForm("Concepts", instanceWithInferedType, &instanceWithInferedType.Concepts, formGroup, probe)
		if len(instanceWithInferedType.IF_to_book_correspondences) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_book_correspondences {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Deliverable",
			"Views",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Deliverable) []*models.View {
				return owner.Views
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ViewsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.View {
				return owner.ViewsWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ViewsWhoseDeliverablesNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.View {
				return owner.ViewsWhoseDeliverablesNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ViewsWhoseConceptsNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.View {
				return owner.ViewsWhoseConceptsNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ViewsWhoseRequirementsNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.View {
				return owner.ViewsWhoseRequirementsNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ViewsWhoseNotesNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.View {
				return owner.ViewsWhoseNotesNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Library",
			"RootViews",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.View {
				return owner.RootViews
			})
		AssociationReverseSliceToForm(
			"Note",
			"Views",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Note) []*models.View {
				return owner.Views
			})
		AssociationReverseSliceToForm(
			"Requirement",
			"Views",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Requirement) []*models.View {
				return owner.Views
			})

	case *models.ViewConceptShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("View", instanceWithInferedType.View, formGroup, probe)
		AssociationFieldToForm("Concept", instanceWithInferedType.Concept, formGroup, probe)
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
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"ViewConceptShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.ViewConceptShape {
				return owner.ViewConceptShapes
			})

	case *models.ViewShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("View", instanceWithInferedType.View, formGroup, probe)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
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
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"View_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.ViewShape {
				return owner.View_Shapes
			})

	default:
		_ = instanceWithInferedType
	}
}
