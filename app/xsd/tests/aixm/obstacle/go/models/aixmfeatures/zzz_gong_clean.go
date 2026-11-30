// generated code - do not edit
package aixmfeatures

import "time"

// CleanSlice is the Stage method that removes unstaged elements from a slice of pointers.
func (stage *Stage) CleanSlice[T GongstructPtr](slice *[]T) (modified bool) {
	if *slice == nil {
		return false
	}

	var cleanedSlice []T
	for _, element := range *slice {
		if stage.IsStaged(element) {
			cleanedSlice = append(cleanedSlice, element)
		}
	}
	modified = len(cleanedSlice) != len(*slice)
	if modified {
		*slice = cleanedSlice
	}
	return
}

// CleanPointer is the Stage method that sets the pointer to nil if the referenced element is not staged.
func (stage *Stage) CleanPointer[T GongstructPtr](element *T) (modified bool) {
	var zero T
	if *element == zero {
		return
	}

	if !stage.IsStaged(*element) {
		*element = zero
		modified = true
		return
	}
	return
}

// CleanInterface is the Stage method that sets the interface field to nil if the referenced element is nil, typed-nil, or not staged.
func (stage *Stage) CleanInterface[T any](element *T) (modified bool) {
	if any(*element) == nil {
		return false
	}
	inst, ok := GongUnwrapInterface(*element)
	if !ok || !stage.IsStaged(inst) {
		var zero T
		*element = zero
		return true
	}
	return false
}

// CleanInterfaceSlice is the Stage method that removes nil, typed-nil, and unstaged elements from a slice of interfaces.
func (stage *Stage) CleanInterfaceSlice[T any](slice *[]T) (modified bool) {
	if *slice == nil {
		return false
	}

	var cleanedSlice []T
	for _, element := range *slice {
		if inst, ok := GongUnwrapInterface(element); ok && stage.IsStaged(inst) {
			cleanedSlice = append(cleanedSlice, element)
		}
	}
	modified = len(cleanedSlice) != len(*slice)
	if modified {
		*slice = cleanedSlice
	}
	return
}

type GongCleaner interface {
	GongClean(stage *Stage) (modified bool)
}

// insertion point per named struct
// Clean garbage collect unstaged instances that are referenced by AeronauticalGroundLightTimeSlicePropertyType
func (aeronauticalgroundlighttimeslicepropertytype *AeronauticalGroundLightTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&aeronauticalgroundlighttimeslicepropertytype.AeronauticalGroundLightTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AeronauticalGroundLightTimeSliceType
func (aeronauticalgroundlighttimeslicetype *AeronauticalGroundLightTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&aeronauticalgroundlighttimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&aeronauticalgroundlighttimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&aeronauticalgroundlighttimeslicetype.StructureBeacon) || modified
	modified = stage.CleanPointer(&aeronauticalgroundlighttimeslicetype.AerodromeBeacon) || modified
	modified = stage.CleanPointer(&aeronauticalgroundlighttimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AeronauticalGroundLightType
func (aeronauticalgroundlighttype *AeronauticalGroundLightType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&aeronauticalgroundlighttype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by CurveType
func (curvetype *CurveType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&curvetype.Annotation) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by ElevatedCurvePropertyType
func (elevatedcurvepropertytype *ElevatedCurvePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&elevatedcurvepropertytype.ElevatedCurve) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ElevatedCurveType
func (elevatedcurvetype *ElevatedCurveType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&elevatedcurvetype.Annotation) || modified
	modified = stage.CleanSlice(&elevatedcurvetype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by ElevatedPointPropertyType
func (elevatedpointpropertytype *ElevatedPointPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&elevatedpointpropertytype.ElevatedPoint) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ElevatedPointType
func (elevatedpointtype *ElevatedPointType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&elevatedpointtype.Annotation) || modified
	modified = stage.CleanSlice(&elevatedpointtype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by ElevatedSurfacePropertyType
func (elevatedsurfacepropertytype *ElevatedSurfacePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&elevatedsurfacepropertytype.ElevatedSurface) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ElevatedSurfaceType
func (elevatedsurfacetype *ElevatedSurfaceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&elevatedsurfacetype.Annotation) || modified
	modified = stage.CleanSlice(&elevatedsurfacetype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by LightElementPropertyType
func (lightelementpropertytype *LightElementPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&lightelementpropertytype.LightElement) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by LightElementStatusPropertyType
func (lightelementstatuspropertytype *LightElementStatusPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&lightelementstatuspropertytype.LightElementStatus) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by LightElementStatusType
func (lightelementstatustype *LightElementStatusType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&lightelementstatustype.TimeInterval) || modified
	modified = stage.CleanSlice(&lightelementstatustype.Annotation) || modified
	modified = stage.CleanSlice(&lightelementstatustype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&lightelementstatustype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by LightElementType
func (lightelementtype *LightElementType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&lightelementtype.Annotation) || modified
	modified = stage.CleanSlice(&lightelementtype.Availability) || modified
	modified = stage.CleanSlice(&lightelementtype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&lightelementtype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by LinguisticNotePropertyType
func (linguisticnotepropertytype *LinguisticNotePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&linguisticnotepropertytype.LinguisticNote) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by LinguisticNoteType
func (linguisticnotetype *LinguisticNoteType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&linguisticnotetype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by NotePropertyType
func (notepropertytype *NotePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&notepropertytype.Note) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by NoteType
func (notetype *NoteType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&notetype.TranslatedNote) || modified
	modified = stage.CleanSlice(&notetype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by ObstacleAreaTimeSlicePropertyType
func (obstacleareatimeslicepropertytype *ObstacleAreaTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&obstacleareatimeslicepropertytype.ObstacleAreaTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ObstacleAreaTimeSliceType
func (obstacleareatimeslicetype *ObstacleAreaTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&obstacleareatimeslicetype.Obstacle) || modified
	modified = stage.CleanSlice(&obstacleareatimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&obstacleareatimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&obstacleareatimeslicetype.Reference_ownerOrganisation) || modified
	modified = stage.CleanPointer(&obstacleareatimeslicetype.Reference_ownerRunway) || modified
	modified = stage.CleanPointer(&obstacleareatimeslicetype.Reference_ownerAirport) || modified
	modified = stage.CleanPointer(&obstacleareatimeslicetype.SurfaceExtent) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ObstacleAreaType
func (obstacleareatype *ObstacleAreaType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&obstacleareatype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by PointType
func (pointtype *PointType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&pointtype.Annotation) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by SurfacePropertyType
func (surfacepropertytype *SurfacePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&surfacepropertytype.Surface) || modified
	modified = stage.CleanPointer(&surfacepropertytype.ElevatedSurface) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SurfaceType
func (surfacetype *SurfaceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&surfacetype.Annotation) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by TimesheetPropertyType
func (timesheetpropertytype *TimesheetPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&timesheetpropertytype.Timesheet) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by TimesheetType
func (timesheettype *TimesheetType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&timesheettype.Annotation) || modified
	modified = stage.CleanSlice(&timesheettype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by VerticalStructureLightingStatusPropertyType
func (verticalstructurelightingstatuspropertytype *VerticalStructureLightingStatusPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&verticalstructurelightingstatuspropertytype.VerticalStructureLightingStatus) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by VerticalStructureLightingStatusType
func (verticalstructurelightingstatustype *VerticalStructureLightingStatusType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&verticalstructurelightingstatustype.TimeInterval) || modified
	modified = stage.CleanSlice(&verticalstructurelightingstatustype.Annotation) || modified
	modified = stage.CleanSlice(&verticalstructurelightingstatustype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&verticalstructurelightingstatustype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by VerticalStructurePartPropertyType
func (verticalstructurepartpropertytype *VerticalStructurePartPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&verticalstructurepartpropertytype.VerticalStructurePart) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by VerticalStructurePartType
func (verticalstructureparttype *VerticalStructurePartType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&verticalstructureparttype.TimeInterval) || modified
	modified = stage.CleanSlice(&verticalstructureparttype.Annotation) || modified
	modified = stage.CleanSlice(&verticalstructureparttype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&verticalstructureparttype.Lighting) || modified
	modified = stage.CleanSlice(&verticalstructureparttype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&verticalstructureparttype.HorizontalProjection_surfaceExtent) || modified
	modified = stage.CleanPointer(&verticalstructureparttype.HorizontalProjection_linearExtent) || modified
	modified = stage.CleanPointer(&verticalstructureparttype.HorizontalProjection_location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by VerticalStructureTimeSlicePropertyType
func (verticalstructuretimeslicepropertytype *VerticalStructureTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&verticalstructuretimeslicepropertytype.VerticalStructureTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by VerticalStructureTimeSliceType
func (verticalstructuretimeslicetype *VerticalStructureTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&verticalstructuretimeslicetype.Part) || modified
	modified = stage.CleanSlice(&verticalstructuretimeslicetype.HostedPassengerService) || modified
	modified = stage.CleanSlice(&verticalstructuretimeslicetype.SupportedGroundLight) || modified
	modified = stage.CleanSlice(&verticalstructuretimeslicetype.HostedNavaidEquipment) || modified
	modified = stage.CleanSlice(&verticalstructuretimeslicetype.HostedSpecialNavStation) || modified
	modified = stage.CleanSlice(&verticalstructuretimeslicetype.HostedUnit) || modified
	modified = stage.CleanSlice(&verticalstructuretimeslicetype.HostedOrganisation) || modified
	modified = stage.CleanSlice(&verticalstructuretimeslicetype.SupportedService) || modified
	modified = stage.CleanSlice(&verticalstructuretimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&verticalstructuretimeslicetype.LightingAvailability) || modified
	modified = stage.CleanSlice(&verticalstructuretimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&verticalstructuretimeslicetype.Marker) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by VerticalStructureType
func (verticalstructuretype *VerticalStructureType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&verticalstructuretype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by staged elements
func (stage *Stage) Clean() (modified bool) {
	return stage.GongCleanOnce(make(map[any]bool))
}

func (stage *Stage) GongCleanOnce(visited map[any]bool) (modified bool) {
	if visited[stage] {
		return false
	}
	visited[stage] = true
	if stage.XlinkStage != nil {
		if cs, ok := any(stage.XlinkStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.XlinkStage.Clean() || modified
		}
	}
	if stage.GmlStage != nil {
		if cs, ok := any(stage.GmlStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.GmlStage.Clean() || modified
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		if cs, ok := any(stage.AixmabstractgmlobjecttypesStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.AixmabstractgmlobjecttypesStage.Clean() || modified
		}
	}
	if stage.AixmdatatypesStage != nil {
		if cs, ok := any(stage.AixmdatatypesStage).(interface{ GongCleanOnce(map[any]bool) bool }); ok {
			modified = cs.GongCleanOnce(visited) || modified
		} else {
			modified = stage.AixmdatatypesStage.Clean() || modified
		}
	}
	for inst := range stage.A_extensions {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractElevatedCurveExtension) || modified
		}
	}
	for inst := range stage.A_extension_1s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractElevatedPointExtension) || modified
		}
	}
	for inst := range stage.A_extension_10s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractLightElementExtension) || modified
		}
	}
	for inst := range stage.A_extension_11s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractLightElementStatusExtension) || modified
		}
	}
	for inst := range stage.A_extension_12s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractTimesheetExtension) || modified
		}
	}
	for inst := range stage.A_extension_2s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractElevatedSurfaceExtension) || modified
		}
	}
	for inst := range stage.A_extension_3s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAeronauticalGroundLightExtension) || modified
		}
	}
	for inst := range stage.A_extension_4s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractLinguisticNoteExtension) || modified
		}
	}
	for inst := range stage.A_extension_5s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNoteExtension) || modified
		}
	}
	for inst := range stage.A_extension_6s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractObstacleAreaExtension) || modified
		}
	}
	for inst := range stage.A_extension_7s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractVerticalStructureExtension) || modified
		}
	}
	for inst := range stage.A_extension_8s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractVerticalStructureLightingStatusExtension) || modified
		}
	}
	for inst := range stage.A_extension_9s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractVerticalStructurePartExtension) || modified
		}
	}
	for inst := range stage.AbstractPropertiesWithScheduleTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
	}
	for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.ValidTime) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanPointer(&inst.TimeSliceMetadata) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.FeatureLifetime) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Colour) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Flashing) || modified
		}
	}
	for inst := range stage.AeronauticalGroundLightTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.BoundedBy) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanPointer(&inst.FeatureMetadata) || modified
		}
	}
	for inst := range stage.CurveTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Segments) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.HorizontalAccuracy) || modified
		}
	}
	for inst := range stage.ElevatedCurveTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Segments) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.HorizontalAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Elevation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.GeoidUndulation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalDatum) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalAccuracy) || modified
		}
	}
	for inst := range stage.ElevatedPointTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Pos) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.HorizontalAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Elevation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.GeoidUndulation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalDatum) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalAccuracy) || modified
		}
	}
	for inst := range stage.ElevatedSurfaceTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Patches) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.HorizontalAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Elevation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.GeoidUndulation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalDatum) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalAccuracy) || modified
		}
	}
	for inst := range stage.LightElementStatusTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Status) || modified
		}
	}
	for inst := range stage.LightElementTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Colour) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.IntensityLevel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Intensity) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.LinguisticNoteTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Note) || modified
		}
	}
	for inst := range stage.NoteTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.PropertyName) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Purpose) || modified
		}
	}
	for inst := range stage.ObstacleAreaTimeSliceTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.ValidTime) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanPointer(&inst.TimeSliceMetadata) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.FeatureLifetime) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ObstructionIdSurfaceCondition) || modified
		}
	}
	for inst := range stage.ObstacleAreaTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.BoundedBy) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanPointer(&inst.FeatureMetadata) || modified
		}
	}
	for inst := range stage.PointTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Pos) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.HorizontalAccuracy) || modified
		}
	}
	for inst := range stage.SurfaceTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Patches) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.HorizontalAccuracy) || modified
		}
	}
	for inst := range stage.TimesheetTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TimeReference) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.StartDate) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EndDate) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Day) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DayTil) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.StartTime) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.StartEvent) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.StartTimeRelativeEvent) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.StartEventInterpretation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EndTime) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EndEvent) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EndTimeRelativeEvent) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EndEventInterpretation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DaylightSavingAdjust) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Excluded) || modified
		}
	}
	for inst := range stage.VerticalStructureLightingStatusTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Status) || modified
		}
	}
	for inst := range stage.VerticalStructurePartTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalExtent) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalExtentAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ConstructionStatus) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MarkingPattern) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MarkingFirstColour) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MarkingSecondColour) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mobile) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Frangible) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VisibleMaterial) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
	}
	for inst := range stage.VerticalStructureTimeSliceTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.ValidTime) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanPointer(&inst.TimeSliceMetadata) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.FeatureLifetime) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Lighted) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MarkingICAOStandard) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Group) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Length) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Width) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Radius) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.LightingICAOStandard) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SynchronisedLighting) || modified
		}
	}
	for inst := range stage.VerticalStructureTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.BoundedBy) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanPointer(&inst.FeatureMetadata) || modified
		}
	}
	for _, instance := range stage.GetInstances() {
		if cleaner, ok := any(instance).(GongCleaner); ok {
			modified = cleaner.GongClean(stage) || modified
		}
	}
	stage.SyncReverseInterfaces()
	if modified {
		if stage.probeIF != nil {
			stage.probeIF.AddNotification(time.Now(), "Stage clean generated a modification")
		}
	}
	return
}
