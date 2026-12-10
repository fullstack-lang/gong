// generated code - do not edit
package models

// insertion point of enum utility functions
// Utility function for CutoffAxis
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (cutoffaxis CutoffAxis) ToString() (res string) {

	// migration of former implementation of enum
	switch cutoffaxis {
	// insertion code per enum code
	case CutoffAxisX:
		res = "X"
	case CutoffAxisY:
		res = "Y"
	case CutoffAxisZ:
		res = "Z"
	}
	return
}

func (cutoffaxis *CutoffAxis) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "X":
		*cutoffaxis = CutoffAxisX
		return
	case "Y":
		*cutoffaxis = CutoffAxisY
		return
	case "Z":
		*cutoffaxis = CutoffAxisZ
		return
	default:
		return errUnkownEnum
	}
}

func (cutoffaxis *CutoffAxis) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "CutoffAxisX":
		*cutoffaxis = CutoffAxisX
	case "CutoffAxisY":
		*cutoffaxis = CutoffAxisY
	case "CutoffAxisZ":
		*cutoffaxis = CutoffAxisZ
	default:
		err = errUnkownEnum
	}
	return
}

func (cutoffaxis *CutoffAxis) ToCodeString() (res string) {

	switch *cutoffaxis {
	// insertion code per enum code
	case CutoffAxisX:
		res = "CutoffAxisX"
	case CutoffAxisY:
		res = "CutoffAxisY"
	case CutoffAxisZ:
		res = "CutoffAxisZ"
	}
	return
}

func (cutoffaxis CutoffAxis) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "CutoffAxisX")
	res = append(res, "CutoffAxisY")
	res = append(res, "CutoffAxisZ")

	return
}

func (cutoffaxis CutoffAxis) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "X")
	res = append(res, "Y")
	res = append(res, "Z")

	return
}

// Utility function for LayoutDirection
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (layoutdirection LayoutDirection) ToInt() (res int) {

	// migration of former implementation of enum
	switch layoutdirection {
	// insertion code per enum code
	case Vertical:
		res = 0
	case Horizontal:
		res = 1
	}
	return
}

func (layoutdirection *LayoutDirection) FromInt(input int) (err error) {

	switch input {
	// insertion code per enum code
	case 0:
		*layoutdirection = Vertical
		return
	case 1:
		*layoutdirection = Horizontal
		return
	default:
		return errUnkownEnum
	}
}

func (layoutdirection *LayoutDirection) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Vertical":
		*layoutdirection = Vertical
	case "Horizontal":
		*layoutdirection = Horizontal
	default:
		err = errUnkownEnum
	}
	return
}

func (layoutdirection *LayoutDirection) ToCodeString() (res string) {

	switch *layoutdirection {
	// insertion code per enum code
	case Vertical:
		res = "Vertical"
	case Horizontal:
		res = "Horizontal"
	}
	return
}

func (layoutdirection LayoutDirection) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Vertical")
	res = append(res, "Horizontal")

	return
}

func (layoutdirection LayoutDirection) CodeValues() (res []int) {

	res = make([]int, 0)

	// insertion code per enum code
	res = append(res, 0)
	res = append(res, 1)

	return
}

// Utility function for OrientationType
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (orientationtype OrientationType) ToString() (res string) {

	// migration of former implementation of enum
	switch orientationtype {
	// insertion code per enum code
	case ORIENTATION_HORIZONTAL:
		res = "ORIENTATION_HORIZONTAL"
	case ORIENTATION_VERTICAL:
		res = "ORIENTATION_VERTICAL"
	}
	return
}

func (orientationtype *OrientationType) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "ORIENTATION_HORIZONTAL":
		*orientationtype = ORIENTATION_HORIZONTAL
		return
	case "ORIENTATION_VERTICAL":
		*orientationtype = ORIENTATION_VERTICAL
		return
	default:
		return errUnkownEnum
	}
}

func (orientationtype *OrientationType) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "ORIENTATION_HORIZONTAL":
		*orientationtype = ORIENTATION_HORIZONTAL
	case "ORIENTATION_VERTICAL":
		*orientationtype = ORIENTATION_VERTICAL
	default:
		err = errUnkownEnum
	}
	return
}

func (orientationtype *OrientationType) ToCodeString() (res string) {

	switch *orientationtype {
	// insertion code per enum code
	case ORIENTATION_HORIZONTAL:
		res = "ORIENTATION_HORIZONTAL"
	case ORIENTATION_VERTICAL:
		res = "ORIENTATION_VERTICAL"
	}
	return
}

func (orientationtype OrientationType) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "ORIENTATION_HORIZONTAL")
	res = append(res, "ORIENTATION_VERTICAL")

	return
}

func (orientationtype OrientationType) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "ORIENTATION_HORIZONTAL")
	res = append(res, "ORIENTATION_VERTICAL")

	return
}

// Utility function for PlantType
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (planttype PlantType) ToString() (res string) {

	// migration of former implementation of enum
	switch planttype {
	// insertion code per enum code
	case Plant:
		res = "Plant"
	case Suspension:
		res = "Suspension"
	case TelescopicStool:
		res = "Telescopic stool"
	case VaseTrapeze:
		res = "Vase Trapeze"
	case Stool:
		res = "Stool"
	case ClockLegacy:
		res = "Clock Legacy"
	case Clock:
		res = "Clock"
	case Mirror:
		res = "Mirror"
	case Table:
		res = "Table"
	case Sofa:
		res = "Sofa"
	case Music:
		res = "Music"
	}
	return
}

func (planttype *PlantType) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Plant":
		*planttype = Plant
		return
	case "Suspension":
		*planttype = Suspension
		return
	case "Telescopic stool":
		*planttype = TelescopicStool
		return
	case "Vase Trapeze":
		*planttype = VaseTrapeze
		return
	case "Stool":
		*planttype = Stool
		return
	case "Clock Legacy":
		*planttype = ClockLegacy
		return
	case "Clock":
		*planttype = Clock
		return
	case "Mirror":
		*planttype = Mirror
		return
	case "Table":
		*planttype = Table
		return
	case "Sofa":
		*planttype = Sofa
		return
	case "Music":
		*planttype = Music
		return
	default:
		return errUnkownEnum
	}
}

func (planttype *PlantType) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Plant":
		*planttype = Plant
	case "Suspension":
		*planttype = Suspension
	case "TelescopicStool":
		*planttype = TelescopicStool
	case "VaseTrapeze":
		*planttype = VaseTrapeze
	case "Stool":
		*planttype = Stool
	case "ClockLegacy":
		*planttype = ClockLegacy
	case "Clock":
		*planttype = Clock
	case "Mirror":
		*planttype = Mirror
	case "Table":
		*planttype = Table
	case "Sofa":
		*planttype = Sofa
	case "Music":
		*planttype = Music
	default:
		err = errUnkownEnum
	}
	return
}

func (planttype *PlantType) ToCodeString() (res string) {

	switch *planttype {
	// insertion code per enum code
	case Plant:
		res = "Plant"
	case Suspension:
		res = "Suspension"
	case TelescopicStool:
		res = "TelescopicStool"
	case VaseTrapeze:
		res = "VaseTrapeze"
	case Stool:
		res = "Stool"
	case ClockLegacy:
		res = "ClockLegacy"
	case Clock:
		res = "Clock"
	case Mirror:
		res = "Mirror"
	case Table:
		res = "Table"
	case Sofa:
		res = "Sofa"
	case Music:
		res = "Music"
	}
	return
}

func (planttype PlantType) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Plant")
	res = append(res, "Suspension")
	res = append(res, "TelescopicStool")
	res = append(res, "VaseTrapeze")
	res = append(res, "Stool")
	res = append(res, "ClockLegacy")
	res = append(res, "Clock")
	res = append(res, "Mirror")
	res = append(res, "Table")
	res = append(res, "Sofa")
	res = append(res, "Music")

	return
}

func (planttype PlantType) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Plant")
	res = append(res, "Suspension")
	res = append(res, "Telescopic stool")
	res = append(res, "Vase Trapeze")
	res = append(res, "Stool")
	res = append(res, "Clock Legacy")
	res = append(res, "Clock")
	res = append(res, "Mirror")
	res = append(res, "Table")
	res = append(res, "Sofa")
	res = append(res, "Music")

	return
}

// Utility function for QuickLinkPreset
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (quicklinkpreset QuickLinkPreset) ToString() (res string) {

	// migration of former implementation of enum
	switch quicklinkpreset {
	// insertion code per enum code
	case QuickLinkAuto:
		res = "Auto (Nearest GO)"
	case QuickLinkGO3_0:
		res = "3.0 mm GO (L=33.5, O=8.5)"
	case QuickLinkGO3_5:
		res = "3.5 mm GO (L=39.0, O=10.0)"
	case QuickLinkGO4_0:
		res = "4.0 mm GO (L=45.0, O=11.5)"
	case QuickLinkGO5_0:
		res = "5.0 mm GO (L=52.0, O=13.0)"
	case QuickLinkGO6_0:
		res = "6.0 mm GO (L=64.0, O=14.5)"
	case QuickLinkGO8_0:
		res = "8.0 mm GO (L=86.0, O=17.5)"
	case QuickLinkGO10_0:
		res = "10.0 mm GO (L=105.0, O=20.5)"
	}
	return
}

func (quicklinkpreset *QuickLinkPreset) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Auto (Nearest GO)":
		*quicklinkpreset = QuickLinkAuto
		return
	case "3.0 mm GO (L=33.5, O=8.5)":
		*quicklinkpreset = QuickLinkGO3_0
		return
	case "3.5 mm GO (L=39.0, O=10.0)":
		*quicklinkpreset = QuickLinkGO3_5
		return
	case "4.0 mm GO (L=45.0, O=11.5)":
		*quicklinkpreset = QuickLinkGO4_0
		return
	case "5.0 mm GO (L=52.0, O=13.0)":
		*quicklinkpreset = QuickLinkGO5_0
		return
	case "6.0 mm GO (L=64.0, O=14.5)":
		*quicklinkpreset = QuickLinkGO6_0
		return
	case "8.0 mm GO (L=86.0, O=17.5)":
		*quicklinkpreset = QuickLinkGO8_0
		return
	case "10.0 mm GO (L=105.0, O=20.5)":
		*quicklinkpreset = QuickLinkGO10_0
		return
	default:
		return errUnkownEnum
	}
}

func (quicklinkpreset *QuickLinkPreset) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "QuickLinkAuto":
		*quicklinkpreset = QuickLinkAuto
	case "QuickLinkGO3_0":
		*quicklinkpreset = QuickLinkGO3_0
	case "QuickLinkGO3_5":
		*quicklinkpreset = QuickLinkGO3_5
	case "QuickLinkGO4_0":
		*quicklinkpreset = QuickLinkGO4_0
	case "QuickLinkGO5_0":
		*quicklinkpreset = QuickLinkGO5_0
	case "QuickLinkGO6_0":
		*quicklinkpreset = QuickLinkGO6_0
	case "QuickLinkGO8_0":
		*quicklinkpreset = QuickLinkGO8_0
	case "QuickLinkGO10_0":
		*quicklinkpreset = QuickLinkGO10_0
	default:
		err = errUnkownEnum
	}
	return
}

func (quicklinkpreset *QuickLinkPreset) ToCodeString() (res string) {

	switch *quicklinkpreset {
	// insertion code per enum code
	case QuickLinkAuto:
		res = "QuickLinkAuto"
	case QuickLinkGO3_0:
		res = "QuickLinkGO3_0"
	case QuickLinkGO3_5:
		res = "QuickLinkGO3_5"
	case QuickLinkGO4_0:
		res = "QuickLinkGO4_0"
	case QuickLinkGO5_0:
		res = "QuickLinkGO5_0"
	case QuickLinkGO6_0:
		res = "QuickLinkGO6_0"
	case QuickLinkGO8_0:
		res = "QuickLinkGO8_0"
	case QuickLinkGO10_0:
		res = "QuickLinkGO10_0"
	}
	return
}

func (quicklinkpreset QuickLinkPreset) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "QuickLinkAuto")
	res = append(res, "QuickLinkGO3_0")
	res = append(res, "QuickLinkGO3_5")
	res = append(res, "QuickLinkGO4_0")
	res = append(res, "QuickLinkGO5_0")
	res = append(res, "QuickLinkGO6_0")
	res = append(res, "QuickLinkGO8_0")
	res = append(res, "QuickLinkGO10_0")

	return
}

func (quicklinkpreset QuickLinkPreset) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Auto (Nearest GO)")
	res = append(res, "3.0 mm GO (L=33.5, O=8.5)")
	res = append(res, "3.5 mm GO (L=39.0, O=10.0)")
	res = append(res, "4.0 mm GO (L=45.0, O=11.5)")
	res = append(res, "5.0 mm GO (L=52.0, O=13.0)")
	res = append(res, "6.0 mm GO (L=64.0, O=14.5)")
	res = append(res, "8.0 mm GO (L=86.0, O=17.5)")
	res = append(res, "10.0 mm GO (L=105.0, O=20.5)")

	return
}

// Utility function for RaytraceSceneKind
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (raytracescenekind RaytraceSceneKind) ToString() (res string) {

	// migration of former implementation of enum
	switch raytracescenekind {
	// insertion code per enum code
	case RaytraceSceneSuspension:
		res = "suspension"
	case RaytraceSceneTelescopicStool:
		res = "telescopic_stool"
	case RaytraceSceneCrystalVase:
		res = "crystal_vase"
	case RaytraceSceneTerracePlanter:
		res = "terrace_planter"
	case RaytraceSceneStoolHaussmann:
		res = "stool_haussmann"
	case RaytraceSceneClockMuseum:
		res = "clock_museum"
	case RaytraceSceneMirrorMuseum:
		res = "mirror_museum"
	case RaytraceSceneTableSalon:
		res = "table_salon"
	case RaytraceSceneTableStoolsDetached:
		res = "table_stools_detached"
	case RaytraceSceneSofaMuseum:
		res = "sofa_museum"
	case RaytraceSceneGalleryMuseum:
		res = "gallery_museum"
	}
	return
}

func (raytracescenekind *RaytraceSceneKind) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "suspension":
		*raytracescenekind = RaytraceSceneSuspension
		return
	case "telescopic_stool":
		*raytracescenekind = RaytraceSceneTelescopicStool
		return
	case "crystal_vase":
		*raytracescenekind = RaytraceSceneCrystalVase
		return
	case "terrace_planter":
		*raytracescenekind = RaytraceSceneTerracePlanter
		return
	case "stool_haussmann":
		*raytracescenekind = RaytraceSceneStoolHaussmann
		return
	case "clock_museum":
		*raytracescenekind = RaytraceSceneClockMuseum
		return
	case "mirror_museum":
		*raytracescenekind = RaytraceSceneMirrorMuseum
		return
	case "table_salon":
		*raytracescenekind = RaytraceSceneTableSalon
		return
	case "table_stools_detached":
		*raytracescenekind = RaytraceSceneTableStoolsDetached
		return
	case "sofa_museum":
		*raytracescenekind = RaytraceSceneSofaMuseum
		return
	case "gallery_museum":
		*raytracescenekind = RaytraceSceneGalleryMuseum
		return
	default:
		return errUnkownEnum
	}
}

func (raytracescenekind *RaytraceSceneKind) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "RaytraceSceneSuspension":
		*raytracescenekind = RaytraceSceneSuspension
	case "RaytraceSceneTelescopicStool":
		*raytracescenekind = RaytraceSceneTelescopicStool
	case "RaytraceSceneCrystalVase":
		*raytracescenekind = RaytraceSceneCrystalVase
	case "RaytraceSceneTerracePlanter":
		*raytracescenekind = RaytraceSceneTerracePlanter
	case "RaytraceSceneStoolHaussmann":
		*raytracescenekind = RaytraceSceneStoolHaussmann
	case "RaytraceSceneClockMuseum":
		*raytracescenekind = RaytraceSceneClockMuseum
	case "RaytraceSceneMirrorMuseum":
		*raytracescenekind = RaytraceSceneMirrorMuseum
	case "RaytraceSceneTableSalon":
		*raytracescenekind = RaytraceSceneTableSalon
	case "RaytraceSceneTableStoolsDetached":
		*raytracescenekind = RaytraceSceneTableStoolsDetached
	case "RaytraceSceneSofaMuseum":
		*raytracescenekind = RaytraceSceneSofaMuseum
	case "RaytraceSceneGalleryMuseum":
		*raytracescenekind = RaytraceSceneGalleryMuseum
	default:
		err = errUnkownEnum
	}
	return
}

func (raytracescenekind *RaytraceSceneKind) ToCodeString() (res string) {

	switch *raytracescenekind {
	// insertion code per enum code
	case RaytraceSceneSuspension:
		res = "RaytraceSceneSuspension"
	case RaytraceSceneTelescopicStool:
		res = "RaytraceSceneTelescopicStool"
	case RaytraceSceneCrystalVase:
		res = "RaytraceSceneCrystalVase"
	case RaytraceSceneTerracePlanter:
		res = "RaytraceSceneTerracePlanter"
	case RaytraceSceneStoolHaussmann:
		res = "RaytraceSceneStoolHaussmann"
	case RaytraceSceneClockMuseum:
		res = "RaytraceSceneClockMuseum"
	case RaytraceSceneMirrorMuseum:
		res = "RaytraceSceneMirrorMuseum"
	case RaytraceSceneTableSalon:
		res = "RaytraceSceneTableSalon"
	case RaytraceSceneTableStoolsDetached:
		res = "RaytraceSceneTableStoolsDetached"
	case RaytraceSceneSofaMuseum:
		res = "RaytraceSceneSofaMuseum"
	case RaytraceSceneGalleryMuseum:
		res = "RaytraceSceneGalleryMuseum"
	}
	return
}

func (raytracescenekind RaytraceSceneKind) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "RaytraceSceneSuspension")
	res = append(res, "RaytraceSceneTelescopicStool")
	res = append(res, "RaytraceSceneCrystalVase")
	res = append(res, "RaytraceSceneTerracePlanter")
	res = append(res, "RaytraceSceneStoolHaussmann")
	res = append(res, "RaytraceSceneClockMuseum")
	res = append(res, "RaytraceSceneMirrorMuseum")
	res = append(res, "RaytraceSceneTableSalon")
	res = append(res, "RaytraceSceneTableStoolsDetached")
	res = append(res, "RaytraceSceneSofaMuseum")
	res = append(res, "RaytraceSceneGalleryMuseum")

	return
}

func (raytracescenekind RaytraceSceneKind) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "suspension")
	res = append(res, "telescopic_stool")
	res = append(res, "crystal_vase")
	res = append(res, "terrace_planter")
	res = append(res, "stool_haussmann")
	res = append(res, "clock_museum")
	res = append(res, "mirror_museum")
	res = append(res, "table_salon")
	res = append(res, "table_stools_detached")
	res = append(res, "sofa_museum")
	res = append(res, "gallery_museum")

	return
}

// Utility function for RenderingPrecision
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (renderingprecision RenderingPrecision) ToString() (res string) {

	// migration of former implementation of enum
	switch renderingprecision {
	// insertion code per enum code
	case RenderingPrecisionDraft:
		res = "Draft"
	case RenderingPrecisionPreview:
		res = "Preview"
	case RenderingPrecisionStandard:
		res = "Standard"
	case RenderingPrecisionHigh:
		res = "High"
	}
	return
}

func (renderingprecision *RenderingPrecision) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Draft":
		*renderingprecision = RenderingPrecisionDraft
		return
	case "Preview":
		*renderingprecision = RenderingPrecisionPreview
		return
	case "Standard":
		*renderingprecision = RenderingPrecisionStandard
		return
	case "High":
		*renderingprecision = RenderingPrecisionHigh
		return
	default:
		return errUnkownEnum
	}
}

func (renderingprecision *RenderingPrecision) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "RenderingPrecisionDraft":
		*renderingprecision = RenderingPrecisionDraft
	case "RenderingPrecisionPreview":
		*renderingprecision = RenderingPrecisionPreview
	case "RenderingPrecisionStandard":
		*renderingprecision = RenderingPrecisionStandard
	case "RenderingPrecisionHigh":
		*renderingprecision = RenderingPrecisionHigh
	default:
		err = errUnkownEnum
	}
	return
}

func (renderingprecision *RenderingPrecision) ToCodeString() (res string) {

	switch *renderingprecision {
	// insertion code per enum code
	case RenderingPrecisionDraft:
		res = "RenderingPrecisionDraft"
	case RenderingPrecisionPreview:
		res = "RenderingPrecisionPreview"
	case RenderingPrecisionStandard:
		res = "RenderingPrecisionStandard"
	case RenderingPrecisionHigh:
		res = "RenderingPrecisionHigh"
	}
	return
}

func (renderingprecision RenderingPrecision) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "RenderingPrecisionDraft")
	res = append(res, "RenderingPrecisionPreview")
	res = append(res, "RenderingPrecisionStandard")
	res = append(res, "RenderingPrecisionHigh")

	return
}

func (renderingprecision RenderingPrecision) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Draft")
	res = append(res, "Preview")
	res = append(res, "Standard")
	res = append(res, "High")

	return
}

// Utility function for STLExportPart
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (stlexportpart STLExportPart) ToInt() (res int) {

	// migration of former implementation of enum
	switch stlexportpart {
	// insertion code per enum code
	case STLExportAll:
		res = 0
	case STLExportTopRing:
		res = 1
	case STLExportOneRing:
		res = 2
	case STLExportBottomRing:
		res = 3
	case STLExportVaseTrapezeBaseAndFirstRing:
		res = 4
	}
	return
}

func (stlexportpart *STLExportPart) FromInt(input int) (err error) {

	switch input {
	// insertion code per enum code
	case 0:
		*stlexportpart = STLExportAll
		return
	case 1:
		*stlexportpart = STLExportTopRing
		return
	case 2:
		*stlexportpart = STLExportOneRing
		return
	case 3:
		*stlexportpart = STLExportBottomRing
		return
	case 4:
		*stlexportpart = STLExportVaseTrapezeBaseAndFirstRing
		return
	default:
		return errUnkownEnum
	}
}

func (stlexportpart *STLExportPart) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "STLExportAll":
		*stlexportpart = STLExportAll
	case "STLExportTopRing":
		*stlexportpart = STLExportTopRing
	case "STLExportOneRing":
		*stlexportpart = STLExportOneRing
	case "STLExportBottomRing":
		*stlexportpart = STLExportBottomRing
	case "STLExportVaseTrapezeBaseAndFirstRing":
		*stlexportpart = STLExportVaseTrapezeBaseAndFirstRing
	default:
		err = errUnkownEnum
	}
	return
}

func (stlexportpart *STLExportPart) ToCodeString() (res string) {

	switch *stlexportpart {
	// insertion code per enum code
	case STLExportAll:
		res = "STLExportAll"
	case STLExportTopRing:
		res = "STLExportTopRing"
	case STLExportOneRing:
		res = "STLExportOneRing"
	case STLExportBottomRing:
		res = "STLExportBottomRing"
	case STLExportVaseTrapezeBaseAndFirstRing:
		res = "STLExportVaseTrapezeBaseAndFirstRing"
	}
	return
}

func (stlexportpart STLExportPart) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "STLExportAll")
	res = append(res, "STLExportTopRing")
	res = append(res, "STLExportOneRing")
	res = append(res, "STLExportBottomRing")
	res = append(res, "STLExportVaseTrapezeBaseAndFirstRing")

	return
}

func (stlexportpart STLExportPart) CodeValues() (res []int) {

	res = make([]int, 0)

	// insertion code per enum code
	res = append(res, 0)
	res = append(res, 1)
	res = append(res, 2)
	res = append(res, 3)
	res = append(res, 4)

	return
}

// Utility function for TelescopicRingFacetKind
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (telescopicringfacetkind TelescopicRingFacetKind) ToInt() (res int) {

	// migration of former implementation of enum
	switch telescopicringfacetkind {
	// insertion code per enum code
	case TelescopicFacetOuter:
		res = 0
	case TelescopicFacetInner:
		res = 1
	case TelescopicFacetTop:
		res = 2
	case TelescopicFacetBottom:
		res = 3
	case TelescopicFacetSocket:
		res = 4
	}
	return
}

func (telescopicringfacetkind *TelescopicRingFacetKind) FromInt(input int) (err error) {

	switch input {
	// insertion code per enum code
	case 0:
		*telescopicringfacetkind = TelescopicFacetOuter
		return
	case 1:
		*telescopicringfacetkind = TelescopicFacetInner
		return
	case 2:
		*telescopicringfacetkind = TelescopicFacetTop
		return
	case 3:
		*telescopicringfacetkind = TelescopicFacetBottom
		return
	case 4:
		*telescopicringfacetkind = TelescopicFacetSocket
		return
	default:
		return errUnkownEnum
	}
}

func (telescopicringfacetkind *TelescopicRingFacetKind) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "TelescopicFacetOuter":
		*telescopicringfacetkind = TelescopicFacetOuter
	case "TelescopicFacetInner":
		*telescopicringfacetkind = TelescopicFacetInner
	case "TelescopicFacetTop":
		*telescopicringfacetkind = TelescopicFacetTop
	case "TelescopicFacetBottom":
		*telescopicringfacetkind = TelescopicFacetBottom
	case "TelescopicFacetSocket":
		*telescopicringfacetkind = TelescopicFacetSocket
	default:
		err = errUnkownEnum
	}
	return
}

func (telescopicringfacetkind *TelescopicRingFacetKind) ToCodeString() (res string) {

	switch *telescopicringfacetkind {
	// insertion code per enum code
	case TelescopicFacetOuter:
		res = "TelescopicFacetOuter"
	case TelescopicFacetInner:
		res = "TelescopicFacetInner"
	case TelescopicFacetTop:
		res = "TelescopicFacetTop"
	case TelescopicFacetBottom:
		res = "TelescopicFacetBottom"
	case TelescopicFacetSocket:
		res = "TelescopicFacetSocket"
	}
	return
}

func (telescopicringfacetkind TelescopicRingFacetKind) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "TelescopicFacetOuter")
	res = append(res, "TelescopicFacetInner")
	res = append(res, "TelescopicFacetTop")
	res = append(res, "TelescopicFacetBottom")
	res = append(res, "TelescopicFacetSocket")

	return
}

func (telescopicringfacetkind TelescopicRingFacetKind) CodeValues() (res []int) {

	res = make([]int, 0)

	// insertion code per enum code
	res = append(res, 0)
	res = append(res, 1)
	res = append(res, 2)
	res = append(res, 3)
	res = append(res, 4)

	return
}

// Utility function for ViewType
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (viewtype ViewType) ToString() (res string) {

	// migration of former implementation of enum
	switch viewtype {
	// insertion code per enum code
	case VIEW_PLANT_2D:
		res = "Plant 2D"
	case VIEW_PLANT_3D:
		res = "Plant 3D"
	case VIEW_VASE_FORM:
		res = "Vase Form"
	case VIEW_VASE_2D:
		res = "Vase 2D"
	case VIEW_SUSPENSION_2D:
		res = "Suspension 2D"
	case VIEW_SUSPENSION_3D:
		res = "Suspension 3D"
	case VIEW_TELESCOPIC_STOOL_2D:
		res = "Telescopic stool 2D"
	case VIEW_TELESCOPIC_STOOL_3D:
		res = "Telescopic stool 3D"
	case VIEW_VASE_TRAPEZE_2D:
		res = "Vase Trapeze 2D"
	case VIEW_VASE_TRAPEZE_3D:
		res = "Vase Trapeze 3D"
	case VIEW_STOOL_3D:
		res = "Stool 3D"
	case VIEW_CLOCK_LEGACY_3D:
		res = "Clock Legacy 3D"
	case VIEW_CLOCK_3D:
		res = "Clock 3D"
	case VIEW_MIRROR_3D:
		res = "Mirror 3D"
	case VIEW_TABLE_3D:
		res = "Table 3D"
	case VIEW_SOFA_3D:
		res = "Sofa 3D"
	case VIEW_ABOUT_SPIRAL_PLANTS:
		res = "About Spiral Plants"
	case VIEW_RAYTRACED_RENDER:
		res = "Raytraced Render"
	case VIEW_MUSIC_SCORE:
		res = "Music Score"
	}
	return
}

func (viewtype *ViewType) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Plant 2D":
		*viewtype = VIEW_PLANT_2D
		return
	case "Plant 3D":
		*viewtype = VIEW_PLANT_3D
		return
	case "Vase Form":
		*viewtype = VIEW_VASE_FORM
		return
	case "Vase 2D":
		*viewtype = VIEW_VASE_2D
		return
	case "Suspension 2D":
		*viewtype = VIEW_SUSPENSION_2D
		return
	case "Suspension 3D":
		*viewtype = VIEW_SUSPENSION_3D
		return
	case "Telescopic stool 2D":
		*viewtype = VIEW_TELESCOPIC_STOOL_2D
		return
	case "Telescopic stool 3D":
		*viewtype = VIEW_TELESCOPIC_STOOL_3D
		return
	case "Vase Trapeze 2D":
		*viewtype = VIEW_VASE_TRAPEZE_2D
		return
	case "Vase Trapeze 3D":
		*viewtype = VIEW_VASE_TRAPEZE_3D
		return
	case "Stool 3D":
		*viewtype = VIEW_STOOL_3D
		return
	case "Clock Legacy 3D":
		*viewtype = VIEW_CLOCK_LEGACY_3D
		return
	case "Clock 3D":
		*viewtype = VIEW_CLOCK_3D
		return
	case "Mirror 3D":
		*viewtype = VIEW_MIRROR_3D
		return
	case "Table 3D":
		*viewtype = VIEW_TABLE_3D
		return
	case "Sofa 3D":
		*viewtype = VIEW_SOFA_3D
		return
	case "About Spiral Plants":
		*viewtype = VIEW_ABOUT_SPIRAL_PLANTS
		return
	case "Raytraced Render":
		*viewtype = VIEW_RAYTRACED_RENDER
		return
	case "Music Score":
		*viewtype = VIEW_MUSIC_SCORE
		return
	default:
		return errUnkownEnum
	}
}

func (viewtype *ViewType) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "VIEW_PLANT_2D":
		*viewtype = VIEW_PLANT_2D
	case "VIEW_PLANT_3D":
		*viewtype = VIEW_PLANT_3D
	case "VIEW_VASE_FORM":
		*viewtype = VIEW_VASE_FORM
	case "VIEW_VASE_2D":
		*viewtype = VIEW_VASE_2D
	case "VIEW_SUSPENSION_2D":
		*viewtype = VIEW_SUSPENSION_2D
	case "VIEW_SUSPENSION_3D":
		*viewtype = VIEW_SUSPENSION_3D
	case "VIEW_TELESCOPIC_STOOL_2D":
		*viewtype = VIEW_TELESCOPIC_STOOL_2D
	case "VIEW_TELESCOPIC_STOOL_3D":
		*viewtype = VIEW_TELESCOPIC_STOOL_3D
	case "VIEW_VASE_TRAPEZE_2D":
		*viewtype = VIEW_VASE_TRAPEZE_2D
	case "VIEW_VASE_TRAPEZE_3D":
		*viewtype = VIEW_VASE_TRAPEZE_3D
	case "VIEW_STOOL_3D":
		*viewtype = VIEW_STOOL_3D
	case "VIEW_CLOCK_LEGACY_3D":
		*viewtype = VIEW_CLOCK_LEGACY_3D
	case "VIEW_CLOCK_3D":
		*viewtype = VIEW_CLOCK_3D
	case "VIEW_MIRROR_3D":
		*viewtype = VIEW_MIRROR_3D
	case "VIEW_TABLE_3D":
		*viewtype = VIEW_TABLE_3D
	case "VIEW_SOFA_3D":
		*viewtype = VIEW_SOFA_3D
	case "VIEW_ABOUT_SPIRAL_PLANTS":
		*viewtype = VIEW_ABOUT_SPIRAL_PLANTS
	case "VIEW_RAYTRACED_RENDER":
		*viewtype = VIEW_RAYTRACED_RENDER
	case "VIEW_MUSIC_SCORE":
		*viewtype = VIEW_MUSIC_SCORE
	default:
		err = errUnkownEnum
	}
	return
}

func (viewtype *ViewType) ToCodeString() (res string) {

	switch *viewtype {
	// insertion code per enum code
	case VIEW_PLANT_2D:
		res = "VIEW_PLANT_2D"
	case VIEW_PLANT_3D:
		res = "VIEW_PLANT_3D"
	case VIEW_VASE_FORM:
		res = "VIEW_VASE_FORM"
	case VIEW_VASE_2D:
		res = "VIEW_VASE_2D"
	case VIEW_SUSPENSION_2D:
		res = "VIEW_SUSPENSION_2D"
	case VIEW_SUSPENSION_3D:
		res = "VIEW_SUSPENSION_3D"
	case VIEW_TELESCOPIC_STOOL_2D:
		res = "VIEW_TELESCOPIC_STOOL_2D"
	case VIEW_TELESCOPIC_STOOL_3D:
		res = "VIEW_TELESCOPIC_STOOL_3D"
	case VIEW_VASE_TRAPEZE_2D:
		res = "VIEW_VASE_TRAPEZE_2D"
	case VIEW_VASE_TRAPEZE_3D:
		res = "VIEW_VASE_TRAPEZE_3D"
	case VIEW_STOOL_3D:
		res = "VIEW_STOOL_3D"
	case VIEW_CLOCK_LEGACY_3D:
		res = "VIEW_CLOCK_LEGACY_3D"
	case VIEW_CLOCK_3D:
		res = "VIEW_CLOCK_3D"
	case VIEW_MIRROR_3D:
		res = "VIEW_MIRROR_3D"
	case VIEW_TABLE_3D:
		res = "VIEW_TABLE_3D"
	case VIEW_SOFA_3D:
		res = "VIEW_SOFA_3D"
	case VIEW_ABOUT_SPIRAL_PLANTS:
		res = "VIEW_ABOUT_SPIRAL_PLANTS"
	case VIEW_RAYTRACED_RENDER:
		res = "VIEW_RAYTRACED_RENDER"
	case VIEW_MUSIC_SCORE:
		res = "VIEW_MUSIC_SCORE"
	}
	return
}

func (viewtype ViewType) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "VIEW_PLANT_2D")
	res = append(res, "VIEW_PLANT_3D")
	res = append(res, "VIEW_VASE_FORM")
	res = append(res, "VIEW_VASE_2D")
	res = append(res, "VIEW_SUSPENSION_2D")
	res = append(res, "VIEW_SUSPENSION_3D")
	res = append(res, "VIEW_TELESCOPIC_STOOL_2D")
	res = append(res, "VIEW_TELESCOPIC_STOOL_3D")
	res = append(res, "VIEW_VASE_TRAPEZE_2D")
	res = append(res, "VIEW_VASE_TRAPEZE_3D")
	res = append(res, "VIEW_STOOL_3D")
	res = append(res, "VIEW_CLOCK_LEGACY_3D")
	res = append(res, "VIEW_CLOCK_3D")
	res = append(res, "VIEW_MIRROR_3D")
	res = append(res, "VIEW_TABLE_3D")
	res = append(res, "VIEW_SOFA_3D")
	res = append(res, "VIEW_ABOUT_SPIRAL_PLANTS")
	res = append(res, "VIEW_RAYTRACED_RENDER")
	res = append(res, "VIEW_MUSIC_SCORE")

	return
}

func (viewtype ViewType) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Plant 2D")
	res = append(res, "Plant 3D")
	res = append(res, "Vase Form")
	res = append(res, "Vase 2D")
	res = append(res, "Suspension 2D")
	res = append(res, "Suspension 3D")
	res = append(res, "Telescopic stool 2D")
	res = append(res, "Telescopic stool 3D")
	res = append(res, "Vase Trapeze 2D")
	res = append(res, "Vase Trapeze 3D")
	res = append(res, "Stool 3D")
	res = append(res, "Clock Legacy 3D")
	res = append(res, "Clock 3D")
	res = append(res, "Mirror 3D")
	res = append(res, "Table 3D")
	res = append(res, "Sofa 3D")
	res = append(res, "About Spiral Plants")
	res = append(res, "Raytraced Render")
	res = append(res, "Music Score")

	return
}

// end of insertion point for enum utility functions

type GongstructEnumStringField interface {
	Codes() []string
	CodeValues() []string
	ToString() string
}

type GongEnumStringPointer interface {
	FromCodeString(input string) (err error)
}

type PointerToGongstructEnumStringField = GongEnumStringPointer

type GongstructEnumIntField interface {
	int | LayoutDirection | STLExportPart | TelescopicRingFacetKind
	Codes() []string
	CodeValues() []int
}

type GongEnumIntPointer interface {
	//insertion point for pointers to enum int types | *LayoutDirection | *STLExportPart | *TelescopicRingFacetKind
	FromCodeString(input string) (err error)
}

type PointerToGongstructEnumIntField = GongEnumIntPointer

// Last line of the template
