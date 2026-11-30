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
// Clean garbage collect unstaged instances that are referenced by AerialRefuellingAnchorPropertyType
func (aerialrefuellinganchorpropertytype *AerialRefuellingAnchorPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&aerialrefuellinganchorpropertytype.AerialRefuellingAnchor) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AerialRefuellingAnchorType
func (aerialrefuellinganchortype *AerialRefuellingAnchorType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&aerialrefuellinganchortype.VerticalExtent) || modified
	modified = stage.CleanSlice(&aerialrefuellinganchortype.Point) || modified
	modified = stage.CleanSlice(&aerialrefuellinganchortype.Annotation) || modified
	modified = stage.CleanSlice(&aerialrefuellinganchortype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&aerialrefuellinganchortype.Extent) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AerialRefuellingPointPropertyType
func (aerialrefuellingpointpropertytype *AerialRefuellingPointPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&aerialrefuellingpointpropertytype.AerialRefuellingPoint) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AerialRefuellingPointType
func (aerialrefuellingpointtype *AerialRefuellingPointType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&aerialrefuellingpointtype.FacilityMakeup) || modified
	modified = stage.CleanSlice(&aerialrefuellingpointtype.Annotation) || modified
	modified = stage.CleanSlice(&aerialrefuellingpointtype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&aerialrefuellingpointtype.PointChoice_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&aerialrefuellingpointtype.PointChoice_navaidSystem) || modified
	modified = stage.CleanPointer(&aerialrefuellingpointtype.PointChoice_position) || modified
	modified = stage.CleanPointer(&aerialrefuellingpointtype.PointChoice_runwayPoint) || modified
	modified = stage.CleanPointer(&aerialrefuellingpointtype.PointChoice_aimingPoint) || modified
	modified = stage.CleanPointer(&aerialrefuellingpointtype.PointChoice_airportReferencePoint) || modified
	modified = stage.CleanPointer(&aerialrefuellingpointtype.ExtendedServiceVolume) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AerialRefuellingTimeSlicePropertyType
func (aerialrefuellingtimeslicepropertytype *AerialRefuellingTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&aerialrefuellingtimeslicepropertytype.AerialRefuellingTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AerialRefuellingTimeSliceType
func (aerialrefuellingtimeslicetype *AerialRefuellingTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&aerialrefuellingtimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&aerialrefuellingtimeslicetype.ProtectingAirspace) || modified
	modified = stage.CleanSlice(&aerialrefuellingtimeslicetype.Track) || modified
	modified = stage.CleanSlice(&aerialrefuellingtimeslicetype.Anchor) || modified
	modified = stage.CleanSlice(&aerialrefuellingtimeslicetype.ManagingOrganisation) || modified
	modified = stage.CleanSlice(&aerialrefuellingtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&aerialrefuellingtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&aerialrefuellingtimeslicetype.OppositeTrack) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AerialRefuellingTrackPropertyType
func (aerialrefuellingtrackpropertytype *AerialRefuellingTrackPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&aerialrefuellingtrackpropertytype.AerialRefuellingTrack) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AerialRefuellingTrackType
func (aerialrefuellingtracktype *AerialRefuellingTrackType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&aerialrefuellingtracktype.Point) || modified
	modified = stage.CleanSlice(&aerialrefuellingtracktype.VerticalExtent) || modified
	modified = stage.CleanSlice(&aerialrefuellingtracktype.Annotation) || modified
	modified = stage.CleanSlice(&aerialrefuellingtracktype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&aerialrefuellingtracktype.Extent) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AerialRefuellingType
func (aerialrefuellingtype *AerialRefuellingType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&aerialrefuellingtype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by AircraftCharacteristicPropertyType
func (aircraftcharacteristicpropertytype *AircraftCharacteristicPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&aircraftcharacteristicpropertytype.AircraftCharacteristic) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AircraftCharacteristicType
func (aircraftcharacteristictype *AircraftCharacteristicType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&aircraftcharacteristictype.Annotation) || modified
	modified = stage.CleanSlice(&aircraftcharacteristictype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by AirspaceBorderCrossingTimeSlicePropertyType
func (airspacebordercrossingtimeslicepropertytype *AirspaceBorderCrossingTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&airspacebordercrossingtimeslicepropertytype.AirspaceBorderCrossingTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AirspaceBorderCrossingTimeSliceType
func (airspacebordercrossingtimeslicetype *AirspaceBorderCrossingTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&airspacebordercrossingtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&airspacebordercrossingtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&airspacebordercrossingtimeslicetype.ExitedAirspace) || modified
	modified = stage.CleanPointer(&airspacebordercrossingtimeslicetype.EnteredAirspace) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AirspaceBorderCrossingType
func (airspacebordercrossingtype *AirspaceBorderCrossingType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&airspacebordercrossingtype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by AirspaceLayerPropertyType
func (airspacelayerpropertytype *AirspaceLayerPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&airspacelayerpropertytype.AirspaceLayer) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AirspaceLayerType
func (airspacelayertype *AirspaceLayerType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&airspacelayertype.Annotation) || modified
	modified = stage.CleanSlice(&airspacelayertype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&airspacelayertype.DiscreteLevelSeries) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AltitudeAdjustmentPropertyType
func (altitudeadjustmentpropertytype *AltitudeAdjustmentPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&altitudeadjustmentpropertytype.AltitudeAdjustment) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AltitudeAdjustmentType
func (altitudeadjustmenttype *AltitudeAdjustmentType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&altitudeadjustmenttype.Annotation) || modified
	modified = stage.CleanSlice(&altitudeadjustmenttype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by AngleUsePropertyType
func (angleusepropertytype *AngleUsePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&angleusepropertytype.AngleUse) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AngleUseType
func (angleusetype *AngleUseType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&angleusetype.Annotation) || modified
	modified = stage.CleanSlice(&angleusetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&angleusetype.TheAngleIndication) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AuthorityForAerialRefuellingPropertyType
func (authorityforaerialrefuellingpropertytype *AuthorityForAerialRefuellingPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&authorityforaerialrefuellingpropertytype.AuthorityForAerialRefuelling) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AuthorityForAerialRefuellingType
func (authorityforaerialrefuellingtype *AuthorityForAerialRefuellingType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&authorityforaerialrefuellingtype.Annotation) || modified
	modified = stage.CleanSlice(&authorityforaerialrefuellingtype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&authorityforaerialrefuellingtype.TheOrganisationAuthority) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ChangeOverPointTimeSlicePropertyType
func (changeoverpointtimeslicepropertytype *ChangeOverPointTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&changeoverpointtimeslicepropertytype.ChangeOverPointTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ChangeOverPointTimeSliceType
func (changeoverpointtimeslicetype *ChangeOverPointTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&changeoverpointtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&changeoverpointtimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&changeoverpointtimeslicetype.Location_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&changeoverpointtimeslicetype.Location_navaidSystem) || modified
	modified = stage.CleanPointer(&changeoverpointtimeslicetype.Location_position) || modified
	modified = stage.CleanPointer(&changeoverpointtimeslicetype.Location_runwayPoint) || modified
	modified = stage.CleanPointer(&changeoverpointtimeslicetype.Location_aimingPoint) || modified
	modified = stage.CleanPointer(&changeoverpointtimeslicetype.Location_airportReferencePoint) || modified
	modified = stage.CleanPointer(&changeoverpointtimeslicetype.ApplicableRoutePortion) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ChangeOverPointType
func (changeoverpointtype *ChangeOverPointType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&changeoverpointtype.TimeSlice) || modified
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

// Clean garbage collect unstaged instances that are referenced by CurvePropertyType
func (curvepropertytype *CurvePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&curvepropertytype.Curve) || modified
	modified = stage.CleanPointer(&curvepropertytype.ElevatedCurve) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by CurveType
func (curvetype *CurveType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&curvetype.Annotation) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by DirectFlightClassType
func (directflightclasstype *DirectFlightClassType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&directflightclasstype.Annotation) || modified
	modified = stage.CleanSlice(&directflightclasstype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by DirectFlightPropertyType
func (directflightpropertytype *DirectFlightPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&directflightpropertytype.DirectFlightClass) || modified
	modified = stage.CleanPointer(&directflightpropertytype.DirectFlightSegment) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DirectFlightSegmentPropertyType
func (directflightsegmentpropertytype *DirectFlightSegmentPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&directflightsegmentpropertytype.DirectFlightSegment) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by DirectFlightSegmentType
func (directflightsegmenttype *DirectFlightSegmentType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&directflightsegmenttype.Annotation) || modified
	modified = stage.CleanSlice(&directflightsegmenttype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&directflightsegmenttype.End_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&directflightsegmenttype.End_navaidSystem) || modified
	modified = stage.CleanPointer(&directflightsegmenttype.End_position) || modified
	modified = stage.CleanPointer(&directflightsegmenttype.End_runwayPoint) || modified
	modified = stage.CleanPointer(&directflightsegmenttype.End_aimingPoint) || modified
	modified = stage.CleanPointer(&directflightsegmenttype.End_airportReferencePoint) || modified
	modified = stage.CleanPointer(&directflightsegmenttype.Start_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&directflightsegmenttype.Start_navaidSystem) || modified
	modified = stage.CleanPointer(&directflightsegmenttype.Start_position) || modified
	modified = stage.CleanPointer(&directflightsegmenttype.Start_runwayPoint) || modified
	modified = stage.CleanPointer(&directflightsegmenttype.Start_aimingPoint) || modified
	modified = stage.CleanPointer(&directflightsegmenttype.Start_airportReferencePoint) || modified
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

// Clean garbage collect unstaged instances that are referenced by ElevatedPointType
func (elevatedpointtype *ElevatedPointType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&elevatedpointtype.Annotation) || modified
	modified = stage.CleanSlice(&elevatedpointtype.Extension) || modified
	// insertion point per field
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

// Clean garbage collect unstaged instances that are referenced by EnRouteSegmentPointPropertyType
func (enroutesegmentpointpropertytype *EnRouteSegmentPointPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&enroutesegmentpointpropertytype.EnRouteSegmentPoint) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by EnRouteSegmentPointType
func (enroutesegmentpointtype *EnRouteSegmentPointType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&enroutesegmentpointtype.FacilityMakeup) || modified
	modified = stage.CleanSlice(&enroutesegmentpointtype.Annotation) || modified
	modified = stage.CleanSlice(&enroutesegmentpointtype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&enroutesegmentpointtype.PointChoice_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&enroutesegmentpointtype.PointChoice_navaidSystem) || modified
	modified = stage.CleanPointer(&enroutesegmentpointtype.PointChoice_position) || modified
	modified = stage.CleanPointer(&enroutesegmentpointtype.PointChoice_runwayPoint) || modified
	modified = stage.CleanPointer(&enroutesegmentpointtype.PointChoice_aimingPoint) || modified
	modified = stage.CleanPointer(&enroutesegmentpointtype.PointChoice_airportReferencePoint) || modified
	modified = stage.CleanPointer(&enroutesegmentpointtype.ExtendedServiceVolume) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightCharacteristicPropertyType
func (flightcharacteristicpropertytype *FlightCharacteristicPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&flightcharacteristicpropertytype.FlightCharacteristic) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightCharacteristicType
func (flightcharacteristictype *FlightCharacteristicType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&flightcharacteristictype.Annotation) || modified
	modified = stage.CleanSlice(&flightcharacteristictype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightConditionCircumstancePropertyType
func (flightconditioncircumstancepropertytype *FlightConditionCircumstancePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&flightconditioncircumstancepropertytype.FlightConditionCircumstance) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightConditionCircumstanceType
func (flightconditioncircumstancetype *FlightConditionCircumstanceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&flightconditioncircumstancetype.Annotation) || modified
	modified = stage.CleanSlice(&flightconditioncircumstancetype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightConditionCombinationPropertyType
func (flightconditioncombinationpropertytype *FlightConditionCombinationPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&flightconditioncombinationpropertytype.FlightConditionCombination) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightConditionCombinationType
func (flightconditioncombinationtype *FlightConditionCombinationType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&flightconditioncombinationtype.TimeInterval) || modified
	modified = stage.CleanSlice(&flightconditioncombinationtype.Annotation) || modified
	modified = stage.CleanSlice(&flightconditioncombinationtype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&flightconditioncombinationtype.Element) || modified
	modified = stage.CleanSlice(&flightconditioncombinationtype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightConditionElementPropertyType
func (flightconditionelementpropertytype *FlightConditionElementPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&flightconditionelementpropertytype.FlightConditionElement) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightConditionElementType
func (flightconditionelementtype *FlightConditionElementType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&flightconditionelementtype.FlightLevel) || modified
	modified = stage.CleanSlice(&flightconditionelementtype.Annotation) || modified
	modified = stage.CleanSlice(&flightconditionelementtype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_weather) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_aircraft) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_flight) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_directFlightCondition) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_borderCrossingCondition) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_operand) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_routePortionCondition) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_standardInstrumentDepartureCondition) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_standardInstrumentArrivalCondition) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_organisationCondition) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.SignificantPointCondition_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.SignificantPointCondition_navaidSystem) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.SignificantPointCondition_position) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.SignificantPointCondition_runwayPoint) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.SignificantPointCondition_aimingPoint) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.SignificantPointCondition_airportReferencePoint) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_airspaceCondition) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_airportHeliportCondition) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.FlightCondition_aerialRefuellingCondition) || modified
	modified = stage.CleanPointer(&flightconditionelementtype.OperationalCondition) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightRestrictionLevelPropertyType
func (flightrestrictionlevelpropertytype *FlightRestrictionLevelPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&flightrestrictionlevelpropertytype.FlightRestrictionLevel) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightRestrictionLevelType
func (flightrestrictionleveltype *FlightRestrictionLevelType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&flightrestrictionleveltype.Annotation) || modified
	modified = stage.CleanSlice(&flightrestrictionleveltype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightRestrictionRoutePropertyType
func (flightrestrictionroutepropertytype *FlightRestrictionRoutePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&flightrestrictionroutepropertytype.FlightRestrictionRoute) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightRestrictionRouteType
func (flightrestrictionroutetype *FlightRestrictionRouteType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&flightrestrictionroutetype.RouteElement) || modified
	modified = stage.CleanSlice(&flightrestrictionroutetype.Contact) || modified
	modified = stage.CleanSlice(&flightrestrictionroutetype.Annotation) || modified
	modified = stage.CleanSlice(&flightrestrictionroutetype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightRestrictionTimeSlicePropertyType
func (flightrestrictiontimeslicepropertytype *FlightRestrictionTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&flightrestrictiontimeslicepropertytype.FlightRestrictionTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightRestrictionTimeSliceType
func (flightrestrictiontimeslicetype *FlightRestrictionTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&flightrestrictiontimeslicetype.RegulatedRoute) || modified
	modified = stage.CleanSlice(&flightrestrictiontimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&flightrestrictiontimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&flightrestrictiontimeslicetype.Flight) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightRestrictionType
func (flightrestrictiontype *FlightRestrictionType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&flightrestrictiontype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightRoutingElementPropertyType
func (flightroutingelementpropertytype *FlightRoutingElementPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&flightroutingelementpropertytype.FlightRoutingElement) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FlightRoutingElementType
func (flightroutingelementtype *FlightRoutingElementType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&flightroutingelementtype.FlightLevel) || modified
	modified = stage.CleanSlice(&flightroutingelementtype.Annotation) || modified
	modified = stage.CleanSlice(&flightroutingelementtype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&flightroutingelementtype.Element_directFlightElement) || modified
	modified = stage.CleanPointer(&flightroutingelementtype.Element_routePortionElement) || modified
	modified = stage.CleanPointer(&flightroutingelementtype.Element_standardInstrumentDepartureElement) || modified
	modified = stage.CleanPointer(&flightroutingelementtype.Element_standardInstrumentArrivalElement) || modified
	modified = stage.CleanPointer(&flightroutingelementtype.PointElement_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&flightroutingelementtype.PointElement_navaidSystem) || modified
	modified = stage.CleanPointer(&flightroutingelementtype.PointElement_position) || modified
	modified = stage.CleanPointer(&flightroutingelementtype.PointElement_runwayPoint) || modified
	modified = stage.CleanPointer(&flightroutingelementtype.PointElement_aimingPoint) || modified
	modified = stage.CleanPointer(&flightroutingelementtype.PointElement_airportReferencePoint) || modified
	modified = stage.CleanPointer(&flightroutingelementtype.Element_airspaceElement) || modified
	modified = stage.CleanPointer(&flightroutingelementtype.Element_airportHeliportElement) || modified
	modified = stage.CleanPointer(&flightroutingelementtype.Element_aerialRefuellingElement) || modified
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

// Clean garbage collect unstaged instances that are referenced by MeteorologyPropertyType
func (meteorologypropertytype *MeteorologyPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&meteorologypropertytype.Meteorology) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by MeteorologyType
func (meteorologytype *MeteorologyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&meteorologytype.Annotation) || modified
	modified = stage.CleanSlice(&meteorologytype.Extension) || modified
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

// Clean garbage collect unstaged instances that are referenced by ObstacleAssessmentAreaPropertyType
func (obstacleassessmentareapropertytype *ObstacleAssessmentAreaPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&obstacleassessmentareapropertytype.ObstacleAssessmentArea) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ObstacleAssessmentAreaType
func (obstacleassessmentareatype *ObstacleAssessmentAreaType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&obstacleassessmentareatype.AircraftCategory) || modified
	modified = stage.CleanSlice(&obstacleassessmentareatype.SignificantObstacle) || modified
	modified = stage.CleanSlice(&obstacleassessmentareatype.Annotation) || modified
	modified = stage.CleanSlice(&obstacleassessmentareatype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&obstacleassessmentareatype.Surface) || modified
	modified = stage.CleanPointer(&obstacleassessmentareatype.StartingCurve) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ObstaclePlacementPropertyType
func (obstacleplacementpropertytype *ObstaclePlacementPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&obstacleplacementpropertytype.ObstaclePlacement) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ObstaclePlacementType
func (obstacleplacementtype *ObstaclePlacementType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&obstacleplacementtype.Annotation) || modified
	modified = stage.CleanSlice(&obstacleplacementtype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by ObstructionPropertyType
func (obstructionpropertytype *ObstructionPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&obstructionpropertytype.Obstruction) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ObstructionType
func (obstructiontype *ObstructionType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&obstructiontype.Adjustment) || modified
	modified = stage.CleanSlice(&obstructiontype.ObstaclePlacement) || modified
	modified = stage.CleanSlice(&obstructiontype.Annotation) || modified
	modified = stage.CleanSlice(&obstructiontype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&obstructiontype.TheVerticalStructure) || modified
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

// Clean garbage collect unstaged instances that are referenced by PointReferencePropertyType
func (pointreferencepropertytype *PointReferencePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&pointreferencepropertytype.PointReference) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by PointReferenceType
func (pointreferencetype *PointReferenceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&pointreferencetype.FacilityAngle) || modified
	modified = stage.CleanSlice(&pointreferencetype.FacilityDistance) || modified
	modified = stage.CleanSlice(&pointreferencetype.Annotation) || modified
	modified = stage.CleanSlice(&pointreferencetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&pointreferencetype.Point) || modified
	modified = stage.CleanPointer(&pointreferencetype.FixToleranceArea) || modified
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

// Clean garbage collect unstaged instances that are referenced by RouteAvailabilityPropertyType
func (routeavailabilitypropertytype *RouteAvailabilityPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&routeavailabilitypropertytype.RouteAvailability) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RouteAvailabilityType
func (routeavailabilitytype *RouteAvailabilityType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&routeavailabilitytype.TimeInterval) || modified
	modified = stage.CleanSlice(&routeavailabilitytype.Annotation) || modified
	modified = stage.CleanSlice(&routeavailabilitytype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&routeavailabilitytype.Levels) || modified
	modified = stage.CleanSlice(&routeavailabilitytype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by RouteDMETimeSlicePropertyType
func (routedmetimeslicepropertytype *RouteDMETimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&routedmetimeslicepropertytype.RouteDMETimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RouteDMETimeSliceType
func (routedmetimeslicetype *RouteDMETimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&routedmetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&routedmetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&routedmetimeslicetype.ReferencedDME) || modified
	modified = stage.CleanPointer(&routedmetimeslicetype.ApplicableRoutePortion) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RouteDMEType
func (routedmetype *RouteDMEType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&routedmetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by RoutePortionPropertyType
func (routeportionpropertytype *RoutePortionPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&routeportionpropertytype.RoutePortion) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RoutePortionType
func (routeportiontype *RoutePortionType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&routeportiontype.Annotation) || modified
	modified = stage.CleanSlice(&routeportiontype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&routeportiontype.Start_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&routeportiontype.Start_navaidSystem) || modified
	modified = stage.CleanPointer(&routeportiontype.Start_position) || modified
	modified = stage.CleanPointer(&routeportiontype.Start_runwayPoint) || modified
	modified = stage.CleanPointer(&routeportiontype.Start_aimingPoint) || modified
	modified = stage.CleanPointer(&routeportiontype.Start_airportReferencePoint) || modified
	modified = stage.CleanPointer(&routeportiontype.IntermediatePoint_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&routeportiontype.IntermediatePoint_navaidSystem) || modified
	modified = stage.CleanPointer(&routeportiontype.IntermediatePoint_position) || modified
	modified = stage.CleanPointer(&routeportiontype.IntermediatePoint_runwayPoint) || modified
	modified = stage.CleanPointer(&routeportiontype.IntermediatePoint_aimingPoint) || modified
	modified = stage.CleanPointer(&routeportiontype.IntermediatePoint_airportReferencePoint) || modified
	modified = stage.CleanPointer(&routeportiontype.ReferencedRoute) || modified
	modified = stage.CleanPointer(&routeportiontype.End_fixDesignatedPoint) || modified
	modified = stage.CleanPointer(&routeportiontype.End_navaidSystem) || modified
	modified = stage.CleanPointer(&routeportiontype.End_position) || modified
	modified = stage.CleanPointer(&routeportiontype.End_runwayPoint) || modified
	modified = stage.CleanPointer(&routeportiontype.End_aimingPoint) || modified
	modified = stage.CleanPointer(&routeportiontype.End_airportReferencePoint) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RouteSegmentTimeSlicePropertyType
func (routesegmenttimeslicepropertytype *RouteSegmentTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&routesegmenttimeslicepropertytype.RouteSegmentTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RouteSegmentTimeSliceType
func (routesegmenttimeslicetype *RouteSegmentTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&routesegmenttimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&routesegmenttimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&routesegmenttimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&routesegmenttimeslicetype.Start) || modified
	modified = stage.CleanPointer(&routesegmenttimeslicetype.RouteFormed) || modified
	modified = stage.CleanPointer(&routesegmenttimeslicetype.EvaluationArea) || modified
	modified = stage.CleanPointer(&routesegmenttimeslicetype.CurveExtent) || modified
	modified = stage.CleanPointer(&routesegmenttimeslicetype.End) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RouteSegmentType
func (routesegmenttype *RouteSegmentType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&routesegmenttype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by RouteTimeSlicePropertyType
func (routetimeslicepropertytype *RouteTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&routetimeslicepropertytype.RouteTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RouteTimeSliceType
func (routetimeslicetype *RouteTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&routetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&routetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&routetimeslicetype.UserOrganisation) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RouteType
func (routetype *RouteType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&routetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by RulesProceduresTimeSlicePropertyType
func (rulesprocedurestimeslicepropertytype *RulesProceduresTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&rulesprocedurestimeslicepropertytype.RulesProceduresTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RulesProceduresTimeSliceType
func (rulesprocedurestimeslicetype *RulesProceduresTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&rulesprocedurestimeslicetype.AffectedLocation) || modified
	modified = stage.CleanSlice(&rulesprocedurestimeslicetype.AffectedArea) || modified
	modified = stage.CleanSlice(&rulesprocedurestimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&rulesprocedurestimeslicetype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by RulesProceduresType
func (rulesprocedurestype *RulesProceduresType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&rulesprocedurestype.TimeSlice) || modified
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
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAerialRefuellingExtension) || modified
		}
	}
	for inst := range stage.A_extension_1s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAerialRefuellingAnchorExtension) || modified
		}
	}
	for inst := range stage.A_extension_10s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPointReferenceExtension) || modified
		}
	}
	for inst := range stage.A_extension_11s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractLinguisticNoteExtension) || modified
		}
	}
	for inst := range stage.A_extension_12s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNoteExtension) || modified
		}
	}
	for inst := range stage.A_extension_13s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractChangeOverPointExtension) || modified
		}
	}
	for inst := range stage.A_extension_14s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRouteExtension) || modified
		}
	}
	for inst := range stage.A_extension_15s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRouteAvailabilityExtension) || modified
		}
	}
	for inst := range stage.A_extension_16s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRouteDMEExtension) || modified
		}
	}
	for inst := range stage.A_extension_17s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRoutePortionExtension) || modified
		}
	}
	for inst := range stage.A_extension_18s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRouteSegmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_19s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAirspaceBorderCrossingExtension) || modified
		}
	}
	for inst := range stage.A_extension_2s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSegmentPointExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAerialRefuellingPointExtension) || modified
		}
	}
	for inst := range stage.A_extension_20s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractDirectFlightExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractDirectFlightClassExtension) || modified
		}
	}
	for inst := range stage.A_extension_21s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractDirectFlightExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractDirectFlightSegmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_22s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractFlightConditionCircumstanceExtension) || modified
		}
	}
	for inst := range stage.A_extension_23s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractFlightConditionCombinationExtension) || modified
		}
	}
	for inst := range stage.A_extension_24s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractFlightConditionElementExtension) || modified
		}
	}
	for inst := range stage.A_extension_25s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractFlightRestrictionExtension) || modified
		}
	}
	for inst := range stage.A_extension_26s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractFlightRestrictionLevelExtension) || modified
		}
	}
	for inst := range stage.A_extension_27s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractFlightRestrictionRouteExtension) || modified
		}
	}
	for inst := range stage.A_extension_28s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractFlightRoutingElementExtension) || modified
		}
	}
	for inst := range stage.A_extension_29s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRulesProceduresExtension) || modified
		}
	}
	for inst := range stage.A_extension_3s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAerialRefuellingTrackExtension) || modified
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
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAircraftCharacteristicExtension) || modified
		}
	}
	for inst := range stage.A_extension_35s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractFlightCharacteristicExtension) || modified
		}
	}
	for inst := range stage.A_extension_36s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAirspaceLayerExtension) || modified
		}
	}
	for inst := range stage.A_extension_37s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractMeteorologyExtension) || modified
		}
	}
	for inst := range stage.A_extension_38s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractTimesheetExtension) || modified
		}
	}
	for inst := range stage.A_extension_39s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAltitudeAdjustmentExtension) || modified
		}
	}
	for inst := range stage.A_extension_4s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAuthorityForAerialRefuellingExtension) || modified
		}
	}
	for inst := range stage.A_extension_40s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractObstacleAssessmentAreaExtension) || modified
		}
	}
	for inst := range stage.A_extension_41s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractObstaclePlacementExtension) || modified
		}
	}
	for inst := range stage.A_extension_42s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractObstructionExtension) || modified
		}
	}
	for inst := range stage.A_extension_5s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractElevatedCurveExtension) || modified
		}
	}
	for inst := range stage.A_extension_6s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractElevatedPointExtension) || modified
		}
	}
	for inst := range stage.A_extension_7s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractElevatedSurfaceExtension) || modified
		}
	}
	for inst := range stage.A_extension_8s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAngleUseExtension) || modified
		}
	}
	for inst := range stage.A_extension_9s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSegmentPointExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractEnRouteSegmentPointExtension) || modified
		}
	}
	for inst := range stage.AbstractDirectFlightTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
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
	for inst := range stage.AbstractSegmentPointTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
	}
	for inst := range stage.AerialRefuellingAnchorTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.OutboundCourse) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.OutboundCourseType) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.InboundCourse) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TurnDirection) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SpeedLimit) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.LegSeparation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.LegLength) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RefuellingBaseLevel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RefuellingBaseLevelReference) || modified
		}
	}
	for inst := range stage.AerialRefuellingPointTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ReportingATC) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlyOver) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Waypoint) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RadarGuidance) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Sequence) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.UsageType) || modified
		}
	}
	for inst := range stage.AerialRefuellingTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DesignatorPrefix) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DesignatorNumber) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DesignatorSuffix) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DesignatorDirection) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RadarBeaconSetting) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.XbandRadarSetting) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TankerChannel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ReceiverChannel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.HelicopterRoute) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SpecialRefuelling) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.BidirectionalUse) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ReverseDirectionTurn) || modified
		}
	}
	for inst := range stage.AerialRefuellingTrackTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
	}
	for inst := range stage.AerialRefuellingTypes {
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
	for inst := range stage.AircraftCharacteristicTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Engine) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.NumberEngine) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TypeAircraftICAO) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AircraftLandingCategory) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.WingSpan) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.WingSpanInterpretation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ClassWingSpan) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Weight) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.WeightInterpretation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Passengers) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.PassengersInterpretation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Speed) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SpeedInterpretation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.WakeTurbulence) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.NavigationEquipment) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.NavigationSpecification) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalSeparationCapability) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AntiCollisionAndSeparationEquipment) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CommunicationEquipment) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SurveillanceEquipment) || modified
		}
	}
	for inst := range stage.AirspaceBorderCrossingTimeSliceTypes {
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
	}
	for inst := range stage.AirspaceBorderCrossingTypes {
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
	for inst := range stage.AirspaceLayerTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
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
	}
	for inst := range stage.AltitudeAdjustmentTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AltitudeAdjustmentType) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.PrimaryAlternateMinimum) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AltitudeAdjustment) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.LocalRemoteCode) || modified
		}
	}
	for inst := range stage.AngleUseTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AlongCourseGuidance) || modified
		}
	}
	for inst := range stage.AuthorityForAerialRefuellingTypes {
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
	for inst := range stage.ChangeOverPointTimeSliceTypes {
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
	}
	for inst := range stage.ChangeOverPointTypes {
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
	for inst := range stage.DirectFlightClassTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ExceedLength) || modified
		}
	}
	for inst := range stage.DirectFlightSegmentTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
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
	for inst := range stage.EnRouteSegmentPointTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ReportingATC) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlyOver) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Waypoint) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RadarGuidance) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RoleFreeFlight) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RoleRVSM) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TurnRadius) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RoleMilitaryTraining) || modified
		}
	}
	for inst := range stage.FlightCharacteristicTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rule) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Status) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Military) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Origin) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Purpose) || modified
		}
	}
	for inst := range stage.FlightConditionCircumstanceTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ReferenceLocation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RelationWithLocation) || modified
		}
	}
	for inst := range stage.FlightConditionCombinationTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.LogicalOperator) || modified
		}
	}
	for inst := range stage.FlightConditionElementTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Index) || modified
		}
	}
	for inst := range stage.FlightRestrictionLevelTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.UpperLevel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.UpperLevelReference) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.LowerLevel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.LowerLevelReference) || modified
		}
	}
	for inst := range stage.FlightRestrictionRouteTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.PriorPermission) || modified
		}
	}
	for inst := range stage.FlightRestrictionTimeSliceTypes {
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
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Instruction) || modified
		}
	}
	for inst := range stage.FlightRestrictionTypes {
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
	for inst := range stage.FlightRoutingElementTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.OrderNumber) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Speed) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SpeedReference) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SpeedCriteria) || modified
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
	for inst := range stage.MeteorologyTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightConditions) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Visibility) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VisibilityInterpretation) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RunwayVisualRange) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RunwayVisualRangeInterpretation) || modified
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
	for inst := range stage.ObstacleAssessmentAreaTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SectionNumber) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Slope) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AssessedAltitude) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SlopeLowerAltitude) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.GradientLowHigh) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SurfaceZone) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SafetyRegulation) || modified
		}
	}
	for inst := range stage.ObstaclePlacementTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ObstacleBearing) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ObstacleDistance) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.PointType) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ObstaclePlacement) || modified
		}
	}
	for inst := range stage.ObstructionTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RequiredClearance) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MinimumAltitude) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SurfacePenetration) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SlopePenetration) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Controlling) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CloseIn) || modified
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
	for inst := range stage.PointReferenceTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Role) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.PriorFixTolerance) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.PostFixTolerance) || modified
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
	for inst := range stage.RouteAvailabilityTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Direction) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CardinalDirection) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Status) || modified
		}
	}
	for inst := range stage.RouteDMETimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CriticalDME) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Satisfactory) || modified
		}
	}
	for inst := range stage.RouteDMETypes {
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
	for inst := range stage.RoutePortionTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
	}
	for inst := range stage.RouteSegmentTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Level) || modified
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MinimumObstacleClearanceAltitude) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.PathType) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TrueTrack) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MagneticTrack) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ReverseTrueTrack) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ReverseMagneticTrack) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Length) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.WidthLeft) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.WidthRight) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TurnDirection) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SignalGap) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MinimumEnrouteAltitude) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MinimumCrossingAtEnd) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MinimumCrossingAtEndReference) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MaximumCrossingAtEnd) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MaximumCrossingAtEndReference) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.NavigationType) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RequiredNavigationPerformance) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DesignatorSuffix) || modified
		}
	}
	for inst := range stage.RouteSegmentTypes {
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
	for inst := range stage.RouteTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DesignatorPrefix) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DesignatorSecondLetter) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DesignatorNumber) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MultipleIdentifier) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.LocationDesignator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightRule) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.InternationalUse) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MilitaryUse) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.MilitaryTrainingType) || modified
		}
	}
	for inst := range stage.RouteTypes {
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
	for inst := range stage.RulesProceduresTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Title) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Content) || modified
		}
	}
	for inst := range stage.RulesProceduresTypes {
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
