// generated code - do not edit
package probe

import (
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/book/go/models"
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
	case *models.Book:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Subtitle", instanceWithInferedType.Subtitle, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Authors", instanceWithInferedType.Authors, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("VersionInfo", instanceWithInferedType.VersionInfo, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Introduction", instanceWithInferedType.Introduction, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("LogoSVG", instanceWithInferedType.LogoSVG, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationSliceToForm("Chapters", instanceWithInferedType, &instanceWithInferedType.Chapters, formGroup, probe)
		if len(instanceWithInferedType.IF_to_sources) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_sources {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_sources"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_sources",
					Label:      "IF_to_sources",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_sources",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		BasicFieldtoForm("IsChaptersNodeExpanded", instanceWithInferedType.IsChaptersNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("ChaptersWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ChaptersWhoseNodeIsExpanded, formGroup, probe)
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
			"DiagramBook",
			"Books",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramBook) []*models.Book {
				return owner.Books
			})
		AssociationReverseSliceToForm(
			"Library",
			"Books",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Book {
				return owner.Books
			})
		AssociationReverseSliceToForm(
			"Library",
			"BooksWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Book {
				return owner.BooksWhoseNodeIsExpanded
			})

	case *models.BookShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Book", instanceWithInferedType.Book, formGroup, probe)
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
			"DiagramBook",
			"Book_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramBook) []*models.BookShape {
				return owner.Book_Shapes
			})

	case *models.Chapter:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("PrefixCode", instanceWithInferedType.PrefixCode, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Summary", instanceWithInferedType.Summary, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationSliceToForm("Paragraphs", instanceWithInferedType, &instanceWithInferedType.Paragraphs, formGroup, probe)
		AssociationSliceToForm("Images", instanceWithInferedType, &instanceWithInferedType.Images, formGroup, probe)
		AssociationSliceToForm("SubChapters", instanceWithInferedType, &instanceWithInferedType.SubChapters, formGroup, probe)
		if len(instanceWithInferedType.IF_to_sources) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_sources {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_sources"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_sources",
					Label:      "IF_to_sources",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_sources",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		BasicFieldtoForm("IsParagraphsNodeExpanded", instanceWithInferedType.IsParagraphsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsImagesNodeExpanded", instanceWithInferedType.IsImagesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsSubChaptersNodeExpanded", instanceWithInferedType.IsSubChaptersNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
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
			"Book",
			"Chapters",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Book) []*models.Chapter {
				return owner.Chapters
			})
		AssociationReverseSliceToForm(
			"Book",
			"ChaptersWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Book) []*models.Chapter {
				return owner.ChaptersWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Chapter",
			"SubChapters",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Chapter) []*models.Chapter {
				return owner.SubChapters
			})
		AssociationReverseSliceToForm(
			"DiagramBook",
			"Chapters",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramBook) []*models.Chapter {
				return owner.Chapters
			})

	case *models.ChapterShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Chapter", instanceWithInferedType.Chapter, formGroup, probe)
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
			"DiagramBook",
			"Chapter_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramBook) []*models.ChapterShape {
				return owner.Chapter_Shapes
			})

	case *models.DiagramBook:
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
		BasicFieldtoForm("IsShowPivotCorrespondences", instanceWithInferedType.IsShowPivotCorrespondences, instanceWithInferedType, probe.formStage, formGroup,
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
		AssociationSliceToForm("Books", instanceWithInferedType, &instanceWithInferedType.Books, formGroup, probe)
		AssociationSliceToForm("Book_Shapes", instanceWithInferedType, &instanceWithInferedType.Book_Shapes, formGroup, probe)
		AssociationSliceToForm("Chapters", instanceWithInferedType, &instanceWithInferedType.Chapters, formGroup, probe)
		AssociationSliceToForm("Chapter_Shapes", instanceWithInferedType, &instanceWithInferedType.Chapter_Shapes, formGroup, probe)
		AssociationSliceToForm("Paragraphs", instanceWithInferedType, &instanceWithInferedType.Paragraphs, formGroup, probe)
		AssociationSliceToForm("Paragraph_Shapes", instanceWithInferedType, &instanceWithInferedType.Paragraph_Shapes, formGroup, probe)
		AssociationSliceToForm("Images", instanceWithInferedType, &instanceWithInferedType.Images, formGroup, probe)
		AssociationSliceToForm("Image_Shapes", instanceWithInferedType, &instanceWithInferedType.Image_Shapes, formGroup, probe)
		BasicFieldtoForm("IsBooksNodeExpanded", instanceWithInferedType.IsBooksNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsChaptersNodeExpanded", instanceWithInferedType.IsChaptersNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsParagraphsNodeExpanded", instanceWithInferedType.IsParagraphsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsImagesNodeExpanded", instanceWithInferedType.IsImagesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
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
			func(owner *models.Library) []*models.DiagramBook {
				return owner.Diagrams
			})
		AssociationReverseSliceToForm(
			"Library",
			"DiagramsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.DiagramBook {
				return owner.DiagramsWhoseNodeIsExpanded
			})

	case *models.Image:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Caption", instanceWithInferedType.Caption, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		EnumTypeStringToForm("Format", instanceWithInferedType.Format, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("SvgContent", instanceWithInferedType.SvgContent, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Base64Content", instanceWithInferedType.Base64Content, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		if len(instanceWithInferedType.IF_to_sources) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_sources {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_sources"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_sources",
					Label:      "IF_to_sources",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_sources",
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
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Chapter",
			"Images",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Chapter) []*models.Image {
				return owner.Images
			})
		AssociationReverseSliceToForm(
			"DiagramBook",
			"Images",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramBook) []*models.Image {
				return owner.Images
			})
		AssociationReverseSliceToForm(
			"Library",
			"Images",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Image {
				return owner.Images
			})
		AssociationReverseSliceToForm(
			"Library",
			"ImagesWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Image {
				return owner.ImagesWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Paragraph",
			"Images",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Paragraph) []*models.Image {
				return owner.Images
			})

	case *models.ImageShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Image", instanceWithInferedType.Image, formGroup, probe)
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
			"DiagramBook",
			"Image_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramBook) []*models.ImageShape {
				return owner.Image_Shapes
			})

	case *models.Library:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Description", instanceWithInferedType.Description, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SubLibraries", instanceWithInferedType, &instanceWithInferedType.SubLibraries, formGroup, probe)
		AssociationSliceToForm("Books", instanceWithInferedType, &instanceWithInferedType.Books, formGroup, probe)
		AssociationSliceToForm("Images", instanceWithInferedType, &instanceWithInferedType.Images, formGroup, probe)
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
		BasicFieldtoForm("IsBooksNodeExpanded", instanceWithInferedType.IsBooksNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("BooksWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.BooksWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsImagesNodeExpanded", instanceWithInferedType.IsImagesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("ImagesWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ImagesWhoseNodeIsExpanded, formGroup, probe)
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

	case *models.Paragraph:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("IsShowNameInMarkdown", instanceWithInferedType.IsShowNameInMarkdown, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("Style", instanceWithInferedType.Style, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("MarkdownText", instanceWithInferedType.MarkdownText, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationSliceToForm("Images", instanceWithInferedType, &instanceWithInferedType.Images, formGroup, probe)
		if len(instanceWithInferedType.IF_to_sources) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.IF_to_sources {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "IF_to_sources"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "IF_to_sources",
					Label:      "IF_to_sources",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_sources",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}
		BasicFieldtoForm("IsImagesNodeExpanded", instanceWithInferedType.IsImagesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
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
			"Chapter",
			"Paragraphs",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Chapter) []*models.Paragraph {
				return owner.Paragraphs
			})
		AssociationReverseSliceToForm(
			"DiagramBook",
			"Paragraphs",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramBook) []*models.Paragraph {
				return owner.Paragraphs
			})

	case *models.ParagraphShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Paragraph", instanceWithInferedType.Paragraph, formGroup, probe)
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
			"DiagramBook",
			"Paragraph_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramBook) []*models.ParagraphShape {
				return owner.Paragraph_Shapes
			})

	default:
		_ = instanceWithInferedType
	}
}
