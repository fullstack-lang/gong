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
// Clean garbage collect unstaged instances that are referenced by AngleIndicationTimeSlicePropertyType
func (angleindicationtimeslicepropertytype *AngleIndicationTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&angleindicationtimeslicepropertytype.AngleIndicationTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AngleIndicationTimeSliceType
func (angleindicationtimeslicetype *AngleIndicationTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&angleindicationtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&angleindicationtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&angleindicationtimeslicetype.Fix) || modified
	modified = stage.CleanPointer(&angleindicationtimeslicetype.PointChoice_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&angleindicationtimeslicetype.PointChoice_navaidSystem) || modified
	modified = stage.CleanPointer(&angleindicationtimeslicetype.PointChoice_position) || modified
	modified = stage.CleanPointer(&angleindicationtimeslicetype.PointChoice_runwayPoint) || modified
	modified = stage.CleanPointer(&angleindicationtimeslicetype.PointChoice_aimingPoint) || modified
	modified = stage.CleanPointer(&angleindicationtimeslicetype.PointChoice_airportReferencePoint) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AngleIndicationType
func (angleindicationtype *AngleIndicationType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&angleindicationtype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by AuthorityForNavaidEquipmentPropertyType
func (authorityfornavaidequipmentpropertytype *AuthorityForNavaidEquipmentPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&authorityfornavaidequipmentpropertytype.AuthorityForNavaidEquipment) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AuthorityForNavaidEquipmentType
func (authorityfornavaidequipmenttype *AuthorityForNavaidEquipmentType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&authorityfornavaidequipmenttype.Annotation) || modified
	modified = stage.CleanSlice(&authorityfornavaidequipmenttype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&authorityfornavaidequipmenttype.TheOrganisationAuthority) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AuthorityForSpecialNavigationStationPropertyType
func (authorityforspecialnavigationstationpropertytype *AuthorityForSpecialNavigationStationPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&authorityforspecialnavigationstationpropertytype.AuthorityForSpecialNavigationStation) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AuthorityForSpecialNavigationStationType
func (authorityforspecialnavigationstationtype *AuthorityForSpecialNavigationStationType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&authorityforspecialnavigationstationtype.Annotation) || modified
	modified = stage.CleanSlice(&authorityforspecialnavigationstationtype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&authorityforspecialnavigationstationtype.TheOrganisationAuthority) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AuthorityForSpecialNavigationSystemPropertyType
func (authorityforspecialnavigationsystempropertytype *AuthorityForSpecialNavigationSystemPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&authorityforspecialnavigationsystempropertytype.AuthorityForSpecialNavigationSystem) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AuthorityForSpecialNavigationSystemType
func (authorityforspecialnavigationsystemtype *AuthorityForSpecialNavigationSystemType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&authorityforspecialnavigationsystemtype.Annotation) || modified
	modified = stage.CleanSlice(&authorityforspecialnavigationsystemtype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&authorityforspecialnavigationsystemtype.TheOrganisationAuthority) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AzimuthTimeSlicePropertyType
func (azimuthtimeslicepropertytype *AzimuthTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&azimuthtimeslicepropertytype.AzimuthTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AzimuthTimeSliceType
func (azimuthtimeslicetype *AzimuthTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&azimuthtimeslicetype.Authority) || modified
	modified = stage.CleanSlice(&azimuthtimeslicetype.Monitoring) || modified
	modified = stage.CleanSlice(&azimuthtimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&azimuthtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&azimuthtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&azimuthtimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AzimuthType
func (azimuthtype *AzimuthType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&azimuthtype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by CheckpointINSTimeSlicePropertyType
func (checkpointinstimeslicepropertytype *CheckpointINSTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&checkpointinstimeslicepropertytype.CheckpointINSTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by CheckpointINSTimeSliceType
func (checkpointinstimeslicetype *CheckpointINSTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&checkpointinstimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&checkpointinstimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&checkpointinstimeslicetype.Position) || modified
	modified = stage.CleanPointer(&checkpointinstimeslicetype.AirportHeliport) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by CheckpointINSType
func (checkpointinstype *CheckpointINSType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&checkpointinstype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by CheckpointVORTimeSlicePropertyType
func (checkpointvortimeslicepropertytype *CheckpointVORTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&checkpointvortimeslicepropertytype.CheckpointVORTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by CheckpointVORTimeSliceType
func (checkpointvortimeslicetype *CheckpointVORTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&checkpointvortimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&checkpointvortimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&checkpointvortimeslicetype.Position) || modified
	modified = stage.CleanPointer(&checkpointvortimeslicetype.AirportHeliport) || modified
	modified = stage.CleanPointer(&checkpointvortimeslicetype.CheckPointFacility) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by CheckpointVORType
func (checkpointvortype *CheckpointVORType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&checkpointvortype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by ContactInformationPropertyType
func (contactinformationpropertytype *ContactInformationPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&contactinformationpropertytype.ContactInformation) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ContactInformationType
func (contactinformationtype *ContactInformationType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&contactinformationtype.Address) || modified
	modified = stage.CleanSlice(&contactinformationtype.NetworkNode) || modified
	modified = stage.CleanSlice(&contactinformationtype.PhoneFax) || modified
	modified = stage.CleanSlice(&contactinformationtype.Annotation) || modified
	modified = stage.CleanSlice(&contactinformationtype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by DMETimeSlicePropertyType
func (dmetimeslicepropertytype *DMETimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&dmetimeslicepropertytype.DMETimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DMETimeSliceType
func (dmetimeslicetype *DMETimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&dmetimeslicetype.Authority) || modified
	modified = stage.CleanSlice(&dmetimeslicetype.Monitoring) || modified
	modified = stage.CleanSlice(&dmetimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&dmetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&dmetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&dmetimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DMEType
func (dmetype *DMEType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&dmetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by DesignatedPointTimeSlicePropertyType
func (designatedpointtimeslicepropertytype *DesignatedPointTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&designatedpointtimeslicepropertytype.DesignatedPointTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DesignatedPointTimeSliceType
func (designatedpointtimeslicetype *DesignatedPointTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&designatedpointtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&designatedpointtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&designatedpointtimeslicetype.Location) || modified
	modified = stage.CleanPointer(&designatedpointtimeslicetype.AimingPoint) || modified
	modified = stage.CleanPointer(&designatedpointtimeslicetype.AirportHeliport) || modified
	modified = stage.CleanPointer(&designatedpointtimeslicetype.RunwayPoint) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DesignatedPointType
func (designatedpointtype *DesignatedPointType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&designatedpointtype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by DirectionFinderTimeSlicePropertyType
func (directionfindertimeslicepropertytype *DirectionFinderTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&directionfindertimeslicepropertytype.DirectionFinderTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DirectionFinderTimeSliceType
func (directionfindertimeslicetype *DirectionFinderTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&directionfindertimeslicetype.Authority) || modified
	modified = stage.CleanSlice(&directionfindertimeslicetype.Monitoring) || modified
	modified = stage.CleanSlice(&directionfindertimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&directionfindertimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&directionfindertimeslicetype.InformationProvision) || modified
	modified = stage.CleanSlice(&directionfindertimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&directionfindertimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DirectionFinderType
func (directionfindertype *DirectionFinderType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&directionfindertype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by DistanceIndicationTimeSlicePropertyType
func (distanceindicationtimeslicepropertytype *DistanceIndicationTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&distanceindicationtimeslicepropertytype.DistanceIndicationTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DistanceIndicationTimeSliceType
func (distanceindicationtimeslicetype *DistanceIndicationTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&distanceindicationtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&distanceindicationtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&distanceindicationtimeslicetype.Fix) || modified
	modified = stage.CleanPointer(&distanceindicationtimeslicetype.PointChoice_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&distanceindicationtimeslicetype.PointChoice_navaidSystem) || modified
	modified = stage.CleanPointer(&distanceindicationtimeslicetype.PointChoice_position) || modified
	modified = stage.CleanPointer(&distanceindicationtimeslicetype.PointChoice_runwayPoint) || modified
	modified = stage.CleanPointer(&distanceindicationtimeslicetype.PointChoice_aimingPoint) || modified
	modified = stage.CleanPointer(&distanceindicationtimeslicetype.PointChoice_airportReferencePoint) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DistanceIndicationType
func (distanceindicationtype *DistanceIndicationType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&distanceindicationtype.TimeSlice) || modified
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

// Clean garbage collect unstaged instances that are referenced by ElevationTimeSlicePropertyType
func (elevationtimeslicepropertytype *ElevationTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&elevationtimeslicepropertytype.ElevationTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ElevationTimeSliceType
func (elevationtimeslicetype *ElevationTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&elevationtimeslicetype.Authority) || modified
	modified = stage.CleanSlice(&elevationtimeslicetype.Monitoring) || modified
	modified = stage.CleanSlice(&elevationtimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&elevationtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&elevationtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&elevationtimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ElevationType
func (elevationtype *ElevationType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&elevationtype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by GlidepathTimeSlicePropertyType
func (glidepathtimeslicepropertytype *GlidepathTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&glidepathtimeslicepropertytype.GlidepathTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by GlidepathTimeSliceType
func (glidepathtimeslicetype *GlidepathTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&glidepathtimeslicetype.Authority) || modified
	modified = stage.CleanSlice(&glidepathtimeslicetype.Monitoring) || modified
	modified = stage.CleanSlice(&glidepathtimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&glidepathtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&glidepathtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&glidepathtimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by GlidepathType
func (glidepathtype *GlidepathType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&glidepathtype.TimeSlice) || modified
	// insertion point per field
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

// Clean garbage collect unstaged instances that are referenced by LocalizerTimeSlicePropertyType
func (localizertimeslicepropertytype *LocalizerTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&localizertimeslicepropertytype.LocalizerTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by LocalizerTimeSliceType
func (localizertimeslicetype *LocalizerTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&localizertimeslicetype.Authority) || modified
	modified = stage.CleanSlice(&localizertimeslicetype.Monitoring) || modified
	modified = stage.CleanSlice(&localizertimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&localizertimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&localizertimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&localizertimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by LocalizerType
func (localizertype *LocalizerType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&localizertype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by MarkerBeaconTimeSlicePropertyType
func (markerbeacontimeslicepropertytype *MarkerBeaconTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&markerbeacontimeslicepropertytype.MarkerBeaconTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by MarkerBeaconTimeSliceType
func (markerbeacontimeslicetype *MarkerBeaconTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&markerbeacontimeslicetype.Authority) || modified
	modified = stage.CleanSlice(&markerbeacontimeslicetype.Monitoring) || modified
	modified = stage.CleanSlice(&markerbeacontimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&markerbeacontimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&markerbeacontimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&markerbeacontimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by MarkerBeaconType
func (markerbeacontype *MarkerBeaconType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&markerbeacontype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by NDBTimeSlicePropertyType
func (ndbtimeslicepropertytype *NDBTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&ndbtimeslicepropertytype.NDBTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by NDBTimeSliceType
func (ndbtimeslicetype *NDBTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&ndbtimeslicetype.Authority) || modified
	modified = stage.CleanSlice(&ndbtimeslicetype.Monitoring) || modified
	modified = stage.CleanSlice(&ndbtimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&ndbtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&ndbtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&ndbtimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by NDBType
func (ndbtype *NDBType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&ndbtype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by NavaidComponentPropertyType
func (navaidcomponentpropertytype *NavaidComponentPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&navaidcomponentpropertytype.NavaidComponent) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by NavaidComponentType
func (navaidcomponenttype *NavaidComponentType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&navaidcomponenttype.Annotation) || modified
	modified = stage.CleanSlice(&navaidcomponenttype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&navaidcomponenttype.TheNavaidEquipment) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by NavaidEquipmentMonitoringPropertyType
func (navaidequipmentmonitoringpropertytype *NavaidEquipmentMonitoringPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&navaidequipmentmonitoringpropertytype.NavaidEquipmentMonitoring) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by NavaidEquipmentMonitoringType
func (navaidequipmentmonitoringtype *NavaidEquipmentMonitoringType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&navaidequipmentmonitoringtype.TimeInterval) || modified
	modified = stage.CleanSlice(&navaidequipmentmonitoringtype.Annotation) || modified
	modified = stage.CleanSlice(&navaidequipmentmonitoringtype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&navaidequipmentmonitoringtype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by NavaidOperationalStatusPropertyType
func (navaidoperationalstatuspropertytype *NavaidOperationalStatusPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&navaidoperationalstatuspropertytype.NavaidOperationalStatus) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by NavaidOperationalStatusType
func (navaidoperationalstatustype *NavaidOperationalStatusType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&navaidoperationalstatustype.TimeInterval) || modified
	modified = stage.CleanSlice(&navaidoperationalstatustype.Annotation) || modified
	modified = stage.CleanSlice(&navaidoperationalstatustype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&navaidoperationalstatustype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by NavaidTimeSlicePropertyType
func (navaidtimeslicepropertytype *NavaidTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&navaidtimeslicepropertytype.NavaidTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by NavaidTimeSliceType
func (navaidtimeslicetype *NavaidTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&navaidtimeslicetype.TouchDownLiftOff) || modified
	modified = stage.CleanSlice(&navaidtimeslicetype.NavaidEquipment) || modified
	modified = stage.CleanSlice(&navaidtimeslicetype.RunwayDirection) || modified
	modified = stage.CleanSlice(&navaidtimeslicetype.ServedAirport) || modified
	modified = stage.CleanSlice(&navaidtimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&navaidtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&navaidtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&navaidtimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by NavaidType
func (navaidtype *NavaidType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&navaidtype.TimeSlice) || modified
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

// Clean garbage collect unstaged instances that are referenced by OnlineContactPropertyType
func (onlinecontactpropertytype *OnlineContactPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&onlinecontactpropertytype.OnlineContact) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by OnlineContactType
func (onlinecontacttype *OnlineContactType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&onlinecontacttype.TimeInterval) || modified
	modified = stage.CleanSlice(&onlinecontacttype.Annotation) || modified
	modified = stage.CleanSlice(&onlinecontacttype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&onlinecontacttype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by PointPropertyType
func (pointpropertytype *PointPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&pointpropertytype.Point) || modified
	modified = stage.CleanPointer(&pointpropertytype.ElevatedPoint) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by PointType
func (pointtype *PointType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&pointtype.Annotation) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by PostalAddressPropertyType
func (postaladdresspropertytype *PostalAddressPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&postaladdresspropertytype.PostalAddress) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by PostalAddressType
func (postaladdresstype *PostalAddressType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&postaladdresstype.TimeInterval) || modified
	modified = stage.CleanSlice(&postaladdresstype.Annotation) || modified
	modified = stage.CleanSlice(&postaladdresstype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&postaladdresstype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by PrecisionApproachRadarTimeSlicePropertyType
func (precisionapproachradartimeslicepropertytype *PrecisionApproachRadarTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&precisionapproachradartimeslicepropertytype.PrecisionApproachRadarTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by PrecisionApproachRadarTimeSliceType
func (precisionapproachradartimeslicetype *PrecisionApproachRadarTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&precisionapproachradartimeslicetype.Contact) || modified
	modified = stage.CleanSlice(&precisionapproachradartimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&precisionapproachradartimeslicetype.Reflector) || modified
	modified = stage.CleanSlice(&precisionapproachradartimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&precisionapproachradartimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by PrecisionApproachRadarType
func (precisionapproachradartype *PrecisionApproachRadarType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&precisionapproachradartype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by PrimarySurveillanceRadarTimeSlicePropertyType
func (primarysurveillanceradartimeslicepropertytype *PrimarySurveillanceRadarTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&primarysurveillanceradartimeslicepropertytype.PrimarySurveillanceRadarTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by PrimarySurveillanceRadarTimeSliceType
func (primarysurveillanceradartimeslicetype *PrimarySurveillanceRadarTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&primarysurveillanceradartimeslicetype.Contact) || modified
	modified = stage.CleanSlice(&primarysurveillanceradartimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&primarysurveillanceradartimeslicetype.GroundStation) || modified
	modified = stage.CleanSlice(&primarysurveillanceradartimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&primarysurveillanceradartimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by PrimarySurveillanceRadarType
func (primarysurveillanceradartype *PrimarySurveillanceRadarType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&primarysurveillanceradartype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by RadarComponentPropertyType
func (radarcomponentpropertytype *RadarComponentPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&radarcomponentpropertytype.RadarComponent) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RadarComponentType
func (radarcomponenttype *RadarComponentType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&radarcomponenttype.Annotation) || modified
	modified = stage.CleanSlice(&radarcomponenttype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&radarcomponenttype.TheRadarEquipment) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RadarSystemTimeSlicePropertyType
func (radarsystemtimeslicepropertytype *RadarSystemTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&radarsystemtimeslicepropertytype.RadarSystemTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RadarSystemTimeSliceType
func (radarsystemtimeslicetype *RadarSystemTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&radarsystemtimeslicetype.RadarEquipment) || modified
	modified = stage.CleanSlice(&radarsystemtimeslicetype.Office) || modified
	modified = stage.CleanSlice(&radarsystemtimeslicetype.PARRunway) || modified
	modified = stage.CleanSlice(&radarsystemtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&radarsystemtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&radarsystemtimeslicetype.AirportHeliport) || modified
	modified = stage.CleanPointer(&radarsystemtimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RadarSystemType
func (radarsystemtype *RadarSystemType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&radarsystemtype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by ReflectorPropertyType
func (reflectorpropertytype *ReflectorPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&reflectorpropertytype.Reflector) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ReflectorType
func (reflectortype *ReflectorType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&reflectortype.Annotation) || modified
	modified = stage.CleanSlice(&reflectortype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&reflectortype.TouchdownReflector) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SDFTimeSlicePropertyType
func (sdftimeslicepropertytype *SDFTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&sdftimeslicepropertytype.SDFTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SDFTimeSliceType
func (sdftimeslicetype *SDFTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&sdftimeslicetype.Authority) || modified
	modified = stage.CleanSlice(&sdftimeslicetype.Monitoring) || modified
	modified = stage.CleanSlice(&sdftimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&sdftimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&sdftimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&sdftimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SDFType
func (sdftype *SDFType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&sdftype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by SecondarySurveillanceRadarTimeSlicePropertyType
func (secondarysurveillanceradartimeslicepropertytype *SecondarySurveillanceRadarTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&secondarysurveillanceradartimeslicepropertytype.SecondarySurveillanceRadarTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SecondarySurveillanceRadarTimeSliceType
func (secondarysurveillanceradartimeslicetype *SecondarySurveillanceRadarTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&secondarysurveillanceradartimeslicetype.Contact) || modified
	modified = stage.CleanSlice(&secondarysurveillanceradartimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&secondarysurveillanceradartimeslicetype.GroundStation) || modified
	modified = stage.CleanSlice(&secondarysurveillanceradartimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&secondarysurveillanceradartimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SecondarySurveillanceRadarType
func (secondarysurveillanceradartype *SecondarySurveillanceRadarType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&secondarysurveillanceradartype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by SignificantPointInAirspaceTimeSlicePropertyType
func (significantpointinairspacetimeslicepropertytype *SignificantPointInAirspaceTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&significantpointinairspacetimeslicepropertytype.SignificantPointInAirspaceTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SignificantPointInAirspaceTimeSliceType
func (significantpointinairspacetimeslicetype *SignificantPointInAirspaceTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&significantpointinairspacetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&significantpointinairspacetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&significantpointinairspacetimeslicetype.ContainingAirspace) || modified
	modified = stage.CleanPointer(&significantpointinairspacetimeslicetype.Location_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&significantpointinairspacetimeslicetype.Location_navaidSystem) || modified
	modified = stage.CleanPointer(&significantpointinairspacetimeslicetype.Location_position) || modified
	modified = stage.CleanPointer(&significantpointinairspacetimeslicetype.Location_runwayPoint) || modified
	modified = stage.CleanPointer(&significantpointinairspacetimeslicetype.Location_aimingPoint) || modified
	modified = stage.CleanPointer(&significantpointinairspacetimeslicetype.Location_airportReferencePoint) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SignificantPointInAirspaceType
func (significantpointinairspacetype *SignificantPointInAirspaceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&significantpointinairspacetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecialNavigationStationStatusPropertyType
func (specialnavigationstationstatuspropertytype *SpecialNavigationStationStatusPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&specialnavigationstationstatuspropertytype.SpecialNavigationStationStatus) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecialNavigationStationStatusType
func (specialnavigationstationstatustype *SpecialNavigationStationStatusType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specialnavigationstationstatustype.TimeInterval) || modified
	modified = stage.CleanSlice(&specialnavigationstationstatustype.Annotation) || modified
	modified = stage.CleanSlice(&specialnavigationstationstatustype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&specialnavigationstationstatustype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecialNavigationStationTimeSlicePropertyType
func (specialnavigationstationtimeslicepropertytype *SpecialNavigationStationTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&specialnavigationstationtimeslicepropertytype.SpecialNavigationStationTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecialNavigationStationTimeSliceType
func (specialnavigationstationtimeslicetype *SpecialNavigationStationTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specialnavigationstationtimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&specialnavigationstationtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&specialnavigationstationtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&specialnavigationstationtimeslicetype.SystemChain) || modified
	modified = stage.CleanPointer(&specialnavigationstationtimeslicetype.ResponsibleOrganisation) || modified
	modified = stage.CleanPointer(&specialnavigationstationtimeslicetype.Position) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecialNavigationStationType
func (specialnavigationstationtype *SpecialNavigationStationType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specialnavigationstationtype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecialNavigationSystemTimeSlicePropertyType
func (specialnavigationsystemtimeslicepropertytype *SpecialNavigationSystemTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&specialnavigationsystemtimeslicepropertytype.SpecialNavigationSystemTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecialNavigationSystemTimeSliceType
func (specialnavigationsystemtimeslicetype *SpecialNavigationSystemTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specialnavigationsystemtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&specialnavigationsystemtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&specialnavigationsystemtimeslicetype.ResponsibleOrganisation) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecialNavigationSystemType
func (specialnavigationsystemtype *SpecialNavigationSystemType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specialnavigationsystemtype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by SurveillanceGroundStationPropertyType
func (surveillancegroundstationpropertytype *SurveillanceGroundStationPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&surveillancegroundstationpropertytype.SurveillanceGroundStation) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SurveillanceGroundStationType
func (surveillancegroundstationtype *SurveillanceGroundStationType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&surveillancegroundstationtype.Annotation) || modified
	modified = stage.CleanSlice(&surveillancegroundstationtype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&surveillancegroundstationtype.TheUnit) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by TACANTimeSlicePropertyType
func (tacantimeslicepropertytype *TACANTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&tacantimeslicepropertytype.TACANTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by TACANTimeSliceType
func (tacantimeslicetype *TACANTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&tacantimeslicetype.Authority) || modified
	modified = stage.CleanSlice(&tacantimeslicetype.Monitoring) || modified
	modified = stage.CleanSlice(&tacantimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&tacantimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&tacantimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&tacantimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by TACANType
func (tacantype *TACANType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&tacantype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by TelephoneContactPropertyType
func (telephonecontactpropertytype *TelephoneContactPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&telephonecontactpropertytype.TelephoneContact) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by TelephoneContactType
func (telephonecontacttype *TelephoneContactType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&telephonecontacttype.TimeInterval) || modified
	modified = stage.CleanSlice(&telephonecontacttype.Annotation) || modified
	modified = stage.CleanSlice(&telephonecontacttype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&telephonecontacttype.Extension) || modified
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

// Clean garbage collect unstaged instances that are referenced by VORTimeSlicePropertyType
func (vortimeslicepropertytype *VORTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&vortimeslicepropertytype.VORTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by VORTimeSliceType
func (vortimeslicetype *VORTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&vortimeslicetype.Authority) || modified
	modified = stage.CleanSlice(&vortimeslicetype.Monitoring) || modified
	modified = stage.CleanSlice(&vortimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&vortimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&vortimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&vortimeslicetype.Location) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by VORType
func (vortype *VORType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&vortype.TimeSlice) || modified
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
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractElevatedPointExtension) || modified
		}
	}
	for inst := range stage.A_extension_1s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAuthorityForNavaidEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_10s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractGlidepathExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_11s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractLocalizerExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_12s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractMarkerBeaconExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_13s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidExtension) || modified
		}
	}
	for inst := range stage.A_extension_14s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidComponentExtension) || modified
		}
	}
	for inst := range stage.A_extension_15s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidEquipmentMonitoringExtension) || modified
		}
	}
	for inst := range stage.A_extension_16s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidOperationalStatusExtension) || modified
		}
	}
	for inst := range stage.A_extension_17s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNDBExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_18s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSDFExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_19s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSpecialNavigationStationExtension) || modified
		}
	}
	for inst := range stage.A_extension_2s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAuthorityForSpecialNavigationStationExtension) || modified
		}
	}
	for inst := range stage.A_extension_20s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSpecialNavigationStationStatusExtension) || modified
		}
	}
	for inst := range stage.A_extension_21s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSpecialNavigationSystemExtension) || modified
		}
	}
	for inst := range stage.A_extension_22s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractTACANExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_23s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractVORExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_24s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAngleIndicationExtension) || modified
		}
	}
	for inst := range stage.A_extension_25s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractDistanceIndicationExtension) || modified
		}
	}
	for inst := range stage.A_extension_26s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractDesignatedPointExtension) || modified
		}
	}
	for inst := range stage.A_extension_27s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSignificantPointInAirspaceExtension) || modified
		}
	}
	for inst := range stage.A_extension_28s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractLinguisticNoteExtension) || modified
		}
	}
	for inst := range stage.A_extension_29s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNoteExtension) || modified
		}
	}
	for inst := range stage.A_extension_3s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAuthorityForSpecialNavigationSystemExtension) || modified
		}
	}
	for inst := range stage.A_extension_30s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractContactInformationExtension) || modified
		}
	}
	for inst := range stage.A_extension_31s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractOnlineContactExtension) || modified
		}
	}
	for inst := range stage.A_extension_32s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPostalAddressExtension) || modified
		}
	}
	for inst := range stage.A_extension_33s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractTelephoneContactExtension) || modified
		}
	}
	for inst := range stage.A_extension_34s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractTimesheetExtension) || modified
		}
	}
	for inst := range stage.A_extension_35s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPrecisionApproachRadarExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRadarEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_36s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPrimarySurveillanceRadarExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSurveillanceRadarExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRadarEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_37s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRadarComponentExtension) || modified
		}
	}
	for inst := range stage.A_extension_38s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRadarSystemExtension) || modified
		}
	}
	for inst := range stage.A_extension_39s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractReflectorExtension) || modified
		}
	}
	for inst := range stage.A_extension_4s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAzimuthExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_40s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSecondarySurveillanceRadarExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSurveillanceRadarExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRadarEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_41s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSurveillanceGroundStationExtension) || modified
		}
	}
	for inst := range stage.A_extension_5s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractCheckpointINSExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavigationSystemCheckpointExtension) || modified
		}
	}
	for inst := range stage.A_extension_6s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractCheckpointVORExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavigationSystemCheckpointExtension) || modified
		}
	}
	for inst := range stage.A_extension_7s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractDirectionFinderExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_8s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractDMEExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidEquipmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_9s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractElevationExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNavaidEquipmentExtension) || modified
		}
	}
	for inst := range stage.AbstractNavaidEquipmentTypes {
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
	for inst := range stage.AbstractNavigationSystemCheckpointTypes {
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
	for inst := range stage.AbstractPropertiesWithScheduleTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
	}
	for inst := range stage.AbstractRadarEquipmentTypes {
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
	for inst := range stage.AbstractSurveillanceRadarTypes {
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
	for inst := range stage.AngleIndicationTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Angle) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AngleType) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.IndicationDirection) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TrueAngle) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CardinalDirection) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MinimumReceptionAltitude) || modified
		}
	}
	for inst := range stage.AngleIndicationTypes {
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
	for inst := range stage.AuthorityForNavaidEquipmentTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.AuthorityForSpecialNavigationStationTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.AuthorityForSpecialNavigationSystemTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.AzimuthTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionClass) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mobile) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TrueBearing) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TrueBearingAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticBearing) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AngleProportionalLeft) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AngleProportionalRight) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AngleCoverLeft) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AngleCoverRight) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Channel) || modified
		}
	}
	for inst := range stage.AzimuthTypes {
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
	for inst := range stage.CheckpointINSTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Category) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.UpperLimit) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.UpperLimitReference) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.LowerLimit) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.LowerLimitReference) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AltitudeInterpretation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Distance) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Angle) || modified
		}
	}
	for inst := range stage.CheckpointINSTypes {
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
	for inst := range stage.CheckpointVORTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Category) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.UpperLimit) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.UpperLimitReference) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.LowerLimit) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.LowerLimitReference) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AltitudeInterpretation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Distance) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Angle) || modified
		}
	}
	for inst := range stage.CheckpointVORTypes {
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
	for inst := range stage.ContactInformationTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Title) || modified
		}
	}
	for inst := range stage.DMETimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionClass) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mobile) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Channel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.GhostFrequency) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Displace) || modified
		}
	}
	for inst := range stage.DMETypes {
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
	for inst := range stage.DesignatedPointTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.DesignatedPointTypes {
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
	for inst := range stage.DirectionFinderTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionClass) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mobile) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Doppler) || modified
		}
	}
	for inst := range stage.DirectionFinderTypes {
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
	for inst := range stage.DistanceIndicationTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Distance) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MinimumReceptionAltitude) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.DistanceIndicationTypes {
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
	for inst := range stage.ElevationTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionClass) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mobile) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AngleNominal) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AngleMinimum) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AngleSpan) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AngleAccuracy) || modified
		}
	}
	for inst := range stage.ElevationTypes {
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
	for inst := range stage.GlidepathTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionClass) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mobile) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Frequency) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Slope) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AngleAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rdh) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RdhAccuracy) || modified
		}
	}
	for inst := range stage.GlidepathTypes {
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
	for inst := range stage.LocalizerTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionClass) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mobile) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Frequency) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticBearing) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticBearingAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TrueBearing) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TrueBearingAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Declination) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.WidthCourse) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.WidthCourseAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.BackCourseUsable) || modified
		}
	}
	for inst := range stage.LocalizerTypes {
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
	for inst := range stage.MarkerBeaconTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionClass) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mobile) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Class) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Frequency) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AxisBearing) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AuralMorseCode) || modified
		}
	}
	for inst := range stage.MarkerBeaconTypes {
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
	for inst := range stage.NDBTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionClass) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mobile) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Frequency) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Class) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionBand) || modified
		}
	}
	for inst := range stage.NDBTypes {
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
	for inst := range stage.NavaidComponentTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CollocationGroup) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MarkerPosition) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ProvidesNavigableLocation) || modified
		}
	}
	for inst := range stage.NavaidEquipmentMonitoringTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Monitored) || modified
		}
	}
	for inst := range stage.NavaidOperationalStatusTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.OperationalStatus) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SignalType) || modified
		}
	}
	for inst := range stage.NavaidTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Purpose) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SignalPerformance) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CourseQuality) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.IntegrityLevel) || modified
		}
	}
	for inst := range stage.NavaidTypes {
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
	for inst := range stage.OnlineContactTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Network) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Linkage) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Protocol) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EMail) || modified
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
	for inst := range stage.PostalAddressTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DeliveryPoint) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.City) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AdministrativeArea) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.PostalCode) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Country) || modified
		}
	}
	for inst := range stage.PrecisionApproachRadarTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SerialNumber) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Range_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RangeAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DualChannel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MovingTargetIndicator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.StandbyPower) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Digital) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MilitaryUseOnly) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SpecialUseOnly) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SpecialAircraftOnly) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.PrecisionApproachRadarType) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Slope) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SlopeAccuracy) || modified
		}
	}
	for inst := range stage.PrecisionApproachRadarTypes {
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
	for inst := range stage.PrimarySurveillanceRadarTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SerialNumber) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Range_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RangeAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DualChannel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MovingTargetIndicator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.StandbyPower) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Digital) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MilitaryUseOnly) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SpecialUseOnly) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SpecialAircraftOnly) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalCoverageAltitude) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalCoverageDistance) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalCoverageAzimuth) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AntennaTiltFixed) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TiltAngle) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AutomatedRadarTerminalSystem) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.PrimarySurveillanceRadarTypes {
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
	for inst := range stage.RadarComponentTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CollocationGroup) || modified
		}
	}
	for inst := range stage.RadarSystemTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Model) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.GeneralTerrainMonitor) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.BroadcastIdentifier) || modified
		}
	}
	for inst := range stage.RadarSystemTypes {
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
	for inst := range stage.ReflectorTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.SDFTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionClass) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mobile) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Frequency) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticBearing) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TrueBearing) || modified
		}
	}
	for inst := range stage.SDFTypes {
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
	for inst := range stage.SecondarySurveillanceRadarTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SerialNumber) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Range_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RangeAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DualChannel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MovingTargetIndicator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.StandbyPower) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Digital) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MilitaryUseOnly) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SpecialUseOnly) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SpecialAircraftOnly) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalCoverageAltitude) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalCoverageDistance) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalCoverageAzimuth) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AntennaTiltFixed) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TiltAngle) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AutomatedRadarTerminalSystem) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Transponder) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Autonomous) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Monopulse) || modified
		}
	}
	for inst := range stage.SecondarySurveillanceRadarTypes {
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
	for inst := range stage.SignificantPointInAirspaceTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RelativeLocation) || modified
		}
	}
	for inst := range stage.SignificantPointInAirspaceTypes {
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
	for inst := range stage.SpecialNavigationStationStatusTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.OperationalStatus) || modified
		}
	}
	for inst := range stage.SpecialNavigationStationTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Frequency) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Emission) || modified
		}
	}
	for inst := range stage.SpecialNavigationStationTypes {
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
	for inst := range stage.SpecialNavigationSystemTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
	}
	for inst := range stage.SpecialNavigationSystemTypes {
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
	for inst := range stage.SurveillanceGroundStationTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VideoMap) || modified
		}
	}
	for inst := range stage.TACANTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionClass) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mobile) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Channel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Declination) || modified
		}
	}
	for inst := range stage.TACANTypes {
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
	for inst := range stage.TelephoneContactTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Voice) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Facsimile) || modified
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
	for inst := range stage.VORTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionClass) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mobile) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticVariationAccuracy) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateMagneticVariation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Frequency) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ZeroBearingDirection) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Declination) || modified
		}
	}
	for inst := range stage.VORTypes {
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
