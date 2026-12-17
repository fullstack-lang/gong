package models

import svg "github.com/fullstack-lang/gong/lib/svg/go/models"

// buildArchimateCornerIcon returns the top-right ArchiMate 3.2 vector glyph for et.
// All path coordinates lie inside a 14x14 icon box anchored to RECT_TOP_RIGHT.
func buildArchimateCornerIcon(shapeName string, et ElementType, strokeColor string, fillColor string) []*svg.RectAnchoredPath {
	if et == ElementJunction {
		return nil
	}
	if strokeColor == "" {
		strokeColor = "#333333"
	}
	if fillColor == "" {
		fillColor = "none"
	}

	const xOff = -20.0
	const yOff = 5.0

	mkStroke := func(suffix, d string) *svg.RectAnchoredPath {
		return &svg.RectAnchoredPath{
			Name:           shapeName + "_ico_" + suffix,
			Definition:     d,
			X_Offset:       xOff,
			Y_Offset:       yOff,
			RectAnchorType: svg.RECT_TOP_RIGHT,
			Presentation: svg.Presentation{
				Color:         "none",
				FillOpacity:   0.0,
				Stroke:        strokeColor,
				StrokeWidth:   1.25,
				StrokeOpacity: 1.0,
			},
		}
	}

	switch et {
	case ElementBusinessActor, ElementStakeholder:
		return []*svg.RectAnchoredPath{
			mkStroke("actor", "M 7 1.2 A 2 2 0 1 1 6.99 1.2 M 7 5.2 L 7 9.8 M 3.2 7 L 10.8 7 M 7 9.8 L 4 13.5 M 7 9.8 L 10 13.5"),
		}
	case ElementBusinessRole:
		return []*svg.RectAnchoredPath{
			mkStroke("role", "M 2.5 3.5 L 10 3.5 A 2 3.5 0 0 1 10 10.5 L 2.5 10.5 A 2 3.5 0 0 1 2.5 3.5 M 10 3.5 A 2 3.5 0 0 0 10 10.5"),
		}
	case ElementBusinessCollaboration, ElementApplicationCollaboration, ElementTechnologyCollaboration:
		return []*svg.RectAnchoredPath{
			mkStroke("collab", "M 5.2 3.8 A 3.2 3.2 0 1 1 5.19 3.8 M 8.8 3.8 A 3.2 3.2 0 1 1 8.79 3.8"),
		}
	case ElementBusinessInterface, ElementApplicationInterface, ElementTechnologyInterface:
		return []*svg.RectAnchoredPath{
			mkStroke("iface", "M 1.5 7 L 6.8 7 M 10 3.8 A 3.2 3.2 0 1 1 9.99 3.8"),
		}
	case ElementApplicationComponent:
		return []*svg.RectAnchoredPath{
			mkStroke("comp", "M 4 1.8 L 12.8 1.8 L 12.8 12.2 L 4 12.2 L 4 10 L 1.5 10 L 1.5 8 L 4 8 L 4 6 L 1.5 6 L 1.5 4 L 4 4 Z"),
		}
	case ElementBusinessProcess, ElementApplicationProcess, ElementTechnologyProcess:
		return []*svg.RectAnchoredPath{
			mkStroke("proc", "M 1.2 4.5 L 8 4.5 L 8 2 L 13 7 L 8 12 L 8 9.5 L 1.2 9.5 Z"),
		}
	case ElementBusinessFunction, ElementApplicationFunction, ElementTechnologyFunction:
		return []*svg.RectAnchoredPath{
			mkStroke("func", "M 2 12 L 2 5.2 L 7 1.8 L 12 5.2 L 12 12 L 7 8.8 Z"),
		}
	case ElementBusinessInteraction, ElementApplicationInteraction, ElementTechnologyInteraction:
		return []*svg.RectAnchoredPath{
			mkStroke("inter", "M 5.8 2 A 4.8 4.8 0 0 0 5.8 12 Z M 8.2 2 A 4.8 4.8 0 0 1 8.2 12 Z"),
		}
	case ElementBusinessEvent, ElementApplicationEvent, ElementTechnologyEvent, ElementImplementationEvent:
		return []*svg.RectAnchoredPath{
			mkStroke("evt", "M 1.2 3 L 9.2 3 L 13 7 L 9.2 11 L 1.2 11 L 4.2 7 Z"),
		}
	case ElementBusinessService, ElementApplicationService, ElementTechnologyService:
		return []*svg.RectAnchoredPath{
			mkStroke("svc", "M 4.5 3.2 L 9.5 3.2 A 3.8 3.8 0 0 1 9.5 10.8 L 4.5 10.8 A 3.8 3.8 0 0 1 4.5 3.2 Z"),
		}
	case ElementBusinessObject, ElementDataObject, ElementMaterial:
		return []*svg.RectAnchoredPath{
			mkStroke("obj", "M 1.5 2 L 12.5 2 L 12.5 12 L 1.5 12 Z M 1.5 5.2 L 12.5 5.2"),
		}
	case ElementContract:
		return []*svg.RectAnchoredPath{
			mkStroke("contract", "M 1.5 2 L 12.5 2 L 12.5 12 L 1.5 12 Z M 1.5 5 L 12.5 5 M 1.5 9.2 L 12.5 9.2"),
		}
	case ElementRepresentation, ElementDeliverable, ElementMeaning:
		return []*svg.RectAnchoredPath{
			mkStroke("rep", "M 1.5 2 L 12.5 2 L 12.5 10.2 Q 9.8 12.8 7 10.2 Q 4.2 7.6 1.5 10.2 Z"),
		}
	case ElementProduct:
		return []*svg.RectAnchoredPath{
			mkStroke("prod", "M 1.5 2 L 12.5 2 L 12.5 12 L 1.5 12 Z M 1.5 5.5 L 8 5.5 L 8 2"),
		}
	case ElementArtifact:
		return []*svg.RectAnchoredPath{
			mkStroke("art", "M 2.5 1.5 L 9 1.5 L 12 4.5 L 12 12.5 L 2.5 12.5 Z M 9 1.5 L 9 4.5 L 12 4.5"),
		}
	case ElementNode, ElementPlateau, ElementEquipment:
		return []*svg.RectAnchoredPath{
			mkStroke("node", "M 1.5 4.2 L 9.8 4.2 L 9.8 12.5 L 1.5 12.5 Z M 1.5 4.2 L 4.2 1.5 L 12.5 1.5 L 9.8 4.2 M 12.5 1.5 L 12.5 9.8 L 9.8 12.5"),
		}
	case ElementDevice:
		return []*svg.RectAnchoredPath{
			mkStroke("dev", "M 2 2 L 12 2 L 12 9 L 2 9 Z M 4.2 9 L 2 12.2 L 12 12.2 L 9.8 9"),
		}
	case ElementSystemSoftware:
		return []*svg.RectAnchoredPath{
			mkStroke("sys", "M 5.8 4.2 A 3.6 3.6 0 1 1 5.79 4.2 M 8.5 2.5 A 3.6 3.6 0 0 1 11.2 8.5"),
		}
	case ElementPath, ElementDistributionNetwork:
		return []*svg.RectAnchoredPath{
			mkStroke("path", "M 1.5 7 L 12.5 7 M 4.2 4.2 L 1.5 7 L 4.2 9.8 M 9.8 4.2 L 12.5 7 L 9.8 9.8"),
		}
	case ElementCommunicationNetwork:
		return []*svg.RectAnchoredPath{
			mkStroke("net", "M 2.5 10.5 L 5 3.5 L 12 3.5 L 9.5 10.5 Z"),
		}
	case ElementFacility:
		return []*svg.RectAnchoredPath{
			mkStroke("fac", "M 1.5 12.2 L 1.5 3.2 L 4 3.2 L 4 8 L 8 5.2 L 8 8 L 12.2 5.2 L 12.2 12.2 Z"),
		}
	case ElementResource:
		return []*svg.RectAnchoredPath{
			mkStroke("res", "M 1.5 3.2 L 11 3.2 L 11 10.8 L 1.5 10.8 Z M 11 5.5 L 12.8 5.5 L 12.8 8.5 L 11 8.5 M 4.2 5.2 L 4.2 8.8 M 7.2 5.2 L 7.2 8.8"),
		}
	case ElementCapability:
		return []*svg.RectAnchoredPath{
			mkStroke("cap", "M 1.5 8.5 L 5 8.5 L 5 12 L 1.5 12 Z M 5 8.5 L 8.5 8.5 L 8.5 12 L 5 12 Z M 5 5 L 8.5 5 L 8.5 8.5 L 5 8.5 Z M 8.5 5 L 12 5 L 12 12 L 8.5 12 Z M 8.5 1.5 L 12 1.5 L 12 5 L 8.5 5 Z"),
		}
	case ElementValueStream:
		return []*svg.RectAnchoredPath{
			mkStroke("vs", "M 1.2 3.2 L 9 3.2 L 12.8 7 L 9 10.8 L 1.2 10.8 L 4.8 7 Z"),
		}
	case ElementCourseOfAction, ElementGoal, ElementOutcome:
		return []*svg.RectAnchoredPath{
			mkStroke("goal", "M 7 1.5 A 5.5 5.5 0 1 1 6.99 1.5 M 7 4.2 A 2.8 2.8 0 1 1 6.99 4.2"),
		}
	case ElementDriver:
		return []*svg.RectAnchoredPath{
			mkStroke("drv", "M 7 3 A 4 4 0 1 1 6.99 3 M 7 1 L 7 13 M 1 7 L 13 7 M 2.8 2.8 L 11.2 11.2 M 11.2 2.8 L 2.8 11.2"),
		}
	case ElementAssessment:
		return []*svg.RectAnchoredPath{
			mkStroke("assess", "M 5.8 2 A 3.8 3.8 0 1 1 5.79 2 M 8.8 8.8 L 12.8 12.8"),
		}
	case ElementPrinciple:
		return []*svg.RectAnchoredPath{
			mkStroke("prin", "M 2.2 1.5 L 11.8 1.5 L 11.8 12.5 L 2.2 12.5 Z M 7 3.5 L 7 8.5 M 7 10.3 L 7 11.2"),
		}
	case ElementRequirement:
		return []*svg.RectAnchoredPath{
			mkStroke("req", "M 3.2 3.2 L 12.8 3.2 L 10.8 10.8 L 1.2 10.8 Z"),
		}
	case ElementConstraint:
		return []*svg.RectAnchoredPath{
			mkStroke("cstr", "M 3.2 3.2 L 12.8 3.2 L 10.8 10.8 L 1.2 10.8 Z M 5.4 3.2 L 3.4 10.8"),
		}
	case ElementValue:
		return []*svg.RectAnchoredPath{
			mkStroke("val", "M 7 3.2 A 5.5 3.8 0 1 1 6.99 3.2"),
		}
	case ElementWorkPackage:
		return []*svg.RectAnchoredPath{
			mkStroke("wp", "M 2.5 2.5 L 11.5 2.5 L 11.5 11.5 L 2.5 11.5 Z"),
		}
	case ElementGap:
		return []*svg.RectAnchoredPath{
			mkStroke("gap", "M 2.5 3.5 L 11.5 3.5 L 11.5 10.5 L 2.5 10.5 Z M 0.8 6 L 13.2 6 M 0.8 8.2 L 13.2 8.2"),
		}
	case ElementLocation:
		return []*svg.RectAnchoredPath{
			mkStroke("loc", "M 7 1.5 C 4.2 1.5 2.2 3.5 2.2 6.2 C 2.2 9.5 7 12.8 7 12.8 C 7 12.8 11.8 9.5 11.8 6.2 C 11.8 3.5 9.8 1.5 7 1.5 Z"),
		}
	case ElementGrouping:
		return []*svg.RectAnchoredPath{
			mkStroke("grp", "M 1.5 4.2 L 6 4.2 L 6 2 L 1.5 2 Z M 1.5 4.2 L 12.5 4.2 L 12.5 12 L 1.5 12 Z"),
		}
	default:
		return nil
	}
}
