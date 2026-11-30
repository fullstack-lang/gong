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
// Clean garbage collect unstaged instances that are referenced by AirTrafficControlServiceTimeSlicePropertyType
func (airtrafficcontrolservicetimeslicepropertytype *AirTrafficControlServiceTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&airtrafficcontrolservicetimeslicepropertytype.AirTrafficControlServiceTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AirTrafficControlServiceTimeSliceType
func (airtrafficcontrolservicetimeslicetype *AirTrafficControlServiceTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&airtrafficcontrolservicetimeslicetype.Call_sign) || modified
	modified = stage.CleanSlice(&airtrafficcontrolservicetimeslicetype.RadioCommunication) || modified
	modified = stage.CleanSlice(&airtrafficcontrolservicetimeslicetype.GroundCommunication) || modified
	modified = stage.CleanSlice(&airtrafficcontrolservicetimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&airtrafficcontrolservicetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&airtrafficcontrolservicetimeslicetype.ClientAirport) || modified
	modified = stage.CleanSlice(&airtrafficcontrolservicetimeslicetype.ClientAirspace) || modified
	modified = stage.CleanSlice(&airtrafficcontrolservicetimeslicetype.ClientRoute) || modified
	modified = stage.CleanSlice(&airtrafficcontrolservicetimeslicetype.ClientProcedure) || modified
	modified = stage.CleanSlice(&airtrafficcontrolservicetimeslicetype.ClientHolding) || modified
	modified = stage.CleanSlice(&airtrafficcontrolservicetimeslicetype.ClientAerialRefuelling) || modified
	modified = stage.CleanSlice(&airtrafficcontrolservicetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&airtrafficcontrolservicetimeslicetype.Location) || modified
	modified = stage.CleanPointer(&airtrafficcontrolservicetimeslicetype.ServiceProvider) || modified
	modified = stage.CleanPointer(&airtrafficcontrolservicetimeslicetype.AircraftLocator) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AirTrafficControlServiceType
func (airtrafficcontrolservicetype *AirTrafficControlServiceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&airtrafficcontrolservicetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by AirTrafficManagementServiceTimeSlicePropertyType
func (airtrafficmanagementservicetimeslicepropertytype *AirTrafficManagementServiceTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&airtrafficmanagementservicetimeslicepropertytype.AirTrafficManagementServiceTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AirTrafficManagementServiceTimeSliceType
func (airtrafficmanagementservicetimeslicetype *AirTrafficManagementServiceTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&airtrafficmanagementservicetimeslicetype.Call_sign) || modified
	modified = stage.CleanSlice(&airtrafficmanagementservicetimeslicetype.RadioCommunication) || modified
	modified = stage.CleanSlice(&airtrafficmanagementservicetimeslicetype.GroundCommunication) || modified
	modified = stage.CleanSlice(&airtrafficmanagementservicetimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&airtrafficmanagementservicetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&airtrafficmanagementservicetimeslicetype.ClientAirspace) || modified
	modified = stage.CleanSlice(&airtrafficmanagementservicetimeslicetype.ClientAerialRefuelling) || modified
	modified = stage.CleanSlice(&airtrafficmanagementservicetimeslicetype.ClientRoute) || modified
	modified = stage.CleanSlice(&airtrafficmanagementservicetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&airtrafficmanagementservicetimeslicetype.Location) || modified
	modified = stage.CleanPointer(&airtrafficmanagementservicetimeslicetype.ServiceProvider) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AirTrafficManagementServiceType
func (airtrafficmanagementservicetype *AirTrafficManagementServiceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&airtrafficmanagementservicetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by AircraftGroundServiceTimeSlicePropertyType
func (aircraftgroundservicetimeslicepropertytype *AircraftGroundServiceTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&aircraftgroundservicetimeslicepropertytype.AircraftGroundServiceTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AircraftGroundServiceTimeSliceType
func (aircraftgroundservicetimeslicetype *AircraftGroundServiceTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&aircraftgroundservicetimeslicetype.Call_sign) || modified
	modified = stage.CleanSlice(&aircraftgroundservicetimeslicetype.RadioCommunication) || modified
	modified = stage.CleanSlice(&aircraftgroundservicetimeslicetype.GroundCommunication) || modified
	modified = stage.CleanSlice(&aircraftgroundservicetimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&aircraftgroundservicetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&aircraftgroundservicetimeslicetype.AirportHeliport) || modified
	modified = stage.CleanSlice(&aircraftgroundservicetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&aircraftgroundservicetimeslicetype.Location) || modified
	modified = stage.CleanPointer(&aircraftgroundservicetimeslicetype.ServiceProvider) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AircraftGroundServiceType
func (aircraftgroundservicetype *AircraftGroundServiceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&aircraftgroundservicetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by AirportClearanceServiceTimeSlicePropertyType
func (airportclearanceservicetimeslicepropertytype *AirportClearanceServiceTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&airportclearanceservicetimeslicepropertytype.AirportClearanceServiceTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AirportClearanceServiceTimeSliceType
func (airportclearanceservicetimeslicetype *AirportClearanceServiceTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&airportclearanceservicetimeslicetype.Call_sign) || modified
	modified = stage.CleanSlice(&airportclearanceservicetimeslicetype.RadioCommunication) || modified
	modified = stage.CleanSlice(&airportclearanceservicetimeslicetype.GroundCommunication) || modified
	modified = stage.CleanSlice(&airportclearanceservicetimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&airportclearanceservicetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&airportclearanceservicetimeslicetype.AirportHeliport) || modified
	modified = stage.CleanSlice(&airportclearanceservicetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&airportclearanceservicetimeslicetype.Location) || modified
	modified = stage.CleanPointer(&airportclearanceservicetimeslicetype.ServiceProvider) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AirportClearanceServiceType
func (airportclearanceservicetype *AirportClearanceServiceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&airportclearanceservicetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by AirportSuppliesServiceTimeSlicePropertyType
func (airportsuppliesservicetimeslicepropertytype *AirportSuppliesServiceTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&airportsuppliesservicetimeslicepropertytype.AirportSuppliesServiceTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AirportSuppliesServiceTimeSliceType
func (airportsuppliesservicetimeslicetype *AirportSuppliesServiceTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&airportsuppliesservicetimeslicetype.Call_sign) || modified
	modified = stage.CleanSlice(&airportsuppliesservicetimeslicetype.RadioCommunication) || modified
	modified = stage.CleanSlice(&airportsuppliesservicetimeslicetype.GroundCommunication) || modified
	modified = stage.CleanSlice(&airportsuppliesservicetimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&airportsuppliesservicetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&airportsuppliesservicetimeslicetype.AirportHeliport) || modified
	modified = stage.CleanSlice(&airportsuppliesservicetimeslicetype.FuelSupply) || modified
	modified = stage.CleanSlice(&airportsuppliesservicetimeslicetype.OilSupply) || modified
	modified = stage.CleanSlice(&airportsuppliesservicetimeslicetype.NitrogenSupply) || modified
	modified = stage.CleanSlice(&airportsuppliesservicetimeslicetype.OxygenSupply) || modified
	modified = stage.CleanSlice(&airportsuppliesservicetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&airportsuppliesservicetimeslicetype.Location) || modified
	modified = stage.CleanPointer(&airportsuppliesservicetimeslicetype.ServiceProvider) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AirportSuppliesServiceType
func (airportsuppliesservicetype *AirportSuppliesServiceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&airportsuppliesservicetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by CallsignDetailPropertyType
func (callsigndetailpropertytype *CallsignDetailPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&callsigndetailpropertytype.CallsignDetail) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by CallsignDetailType
func (callsigndetailtype *CallsignDetailType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&callsigndetailtype.Annotation) || modified
	modified = stage.CleanSlice(&callsigndetailtype.Extension) || modified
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

// Clean garbage collect unstaged instances that are referenced by FireFightingServiceTimeSlicePropertyType
func (firefightingservicetimeslicepropertytype *FireFightingServiceTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&firefightingservicetimeslicepropertytype.FireFightingServiceTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FireFightingServiceTimeSliceType
func (firefightingservicetimeslicetype *FireFightingServiceTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&firefightingservicetimeslicetype.Call_sign) || modified
	modified = stage.CleanSlice(&firefightingservicetimeslicetype.RadioCommunication) || modified
	modified = stage.CleanSlice(&firefightingservicetimeslicetype.GroundCommunication) || modified
	modified = stage.CleanSlice(&firefightingservicetimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&firefightingservicetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&firefightingservicetimeslicetype.AirportHeliport) || modified
	modified = stage.CleanSlice(&firefightingservicetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&firefightingservicetimeslicetype.Location) || modified
	modified = stage.CleanPointer(&firefightingservicetimeslicetype.ServiceProvider) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FireFightingServiceType
func (firefightingservicetype *FireFightingServiceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&firefightingservicetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by FuelPropertyType
func (fuelpropertytype *FuelPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&fuelpropertytype.Fuel) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by FuelType
func (fueltype *FuelType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&fueltype.Annotation) || modified
	modified = stage.CleanSlice(&fueltype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by GroundTrafficControlServiceTimeSlicePropertyType
func (groundtrafficcontrolservicetimeslicepropertytype *GroundTrafficControlServiceTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&groundtrafficcontrolservicetimeslicepropertytype.GroundTrafficControlServiceTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by GroundTrafficControlServiceTimeSliceType
func (groundtrafficcontrolservicetimeslicetype *GroundTrafficControlServiceTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&groundtrafficcontrolservicetimeslicetype.Call_sign) || modified
	modified = stage.CleanSlice(&groundtrafficcontrolservicetimeslicetype.RadioCommunication) || modified
	modified = stage.CleanSlice(&groundtrafficcontrolservicetimeslicetype.GroundCommunication) || modified
	modified = stage.CleanSlice(&groundtrafficcontrolservicetimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&groundtrafficcontrolservicetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&groundtrafficcontrolservicetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&groundtrafficcontrolservicetimeslicetype.Location) || modified
	modified = stage.CleanPointer(&groundtrafficcontrolservicetimeslicetype.ServiceProvider) || modified
	modified = stage.CleanPointer(&groundtrafficcontrolservicetimeslicetype.ClientAirport) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by GroundTrafficControlServiceType
func (groundtrafficcontrolservicetype *GroundTrafficControlServiceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&groundtrafficcontrolservicetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by InformationServiceTimeSlicePropertyType
func (informationservicetimeslicepropertytype *InformationServiceTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&informationservicetimeslicepropertytype.InformationServiceTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by InformationServiceTimeSliceType
func (informationservicetimeslicetype *InformationServiceTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&informationservicetimeslicetype.Call_sign) || modified
	modified = stage.CleanSlice(&informationservicetimeslicetype.RadioCommunication) || modified
	modified = stage.CleanSlice(&informationservicetimeslicetype.GroundCommunication) || modified
	modified = stage.CleanSlice(&informationservicetimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&informationservicetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&informationservicetimeslicetype.NavaidBroadcast) || modified
	modified = stage.CleanSlice(&informationservicetimeslicetype.ClientAirspace) || modified
	modified = stage.CleanSlice(&informationservicetimeslicetype.ClientAirport) || modified
	modified = stage.CleanSlice(&informationservicetimeslicetype.ClientRoute) || modified
	modified = stage.CleanSlice(&informationservicetimeslicetype.ClientProcedure) || modified
	modified = stage.CleanSlice(&informationservicetimeslicetype.ClientHolding) || modified
	modified = stage.CleanSlice(&informationservicetimeslicetype.ClientAerialRefuelling) || modified
	modified = stage.CleanSlice(&informationservicetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&informationservicetimeslicetype.Location) || modified
	modified = stage.CleanPointer(&informationservicetimeslicetype.ServiceProvider) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by InformationServiceType
func (informationservicetype *InformationServiceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&informationservicetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by LightActivationPropertyType
func (lightactivationpropertytype *LightActivationPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&lightactivationpropertytype.LightActivation) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by LightActivationType
func (lightactivationtype *LightActivationType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&lightactivationtype.Annotation) || modified
	modified = stage.CleanSlice(&lightactivationtype.Extension) || modified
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

// Clean garbage collect unstaged instances that are referenced by NitrogenPropertyType
func (nitrogenpropertytype *NitrogenPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&nitrogenpropertytype.Nitrogen) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by NitrogenType
func (nitrogentype *NitrogenType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&nitrogentype.Annotation) || modified
	modified = stage.CleanSlice(&nitrogentype.Extension) || modified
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

// Clean garbage collect unstaged instances that are referenced by OilPropertyType
func (oilpropertytype *OilPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&oilpropertytype.Oil) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by OilType
func (oiltype *OilType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&oiltype.Annotation) || modified
	modified = stage.CleanSlice(&oiltype.Extension) || modified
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

// Clean garbage collect unstaged instances that are referenced by OrganisationAuthorityAssociationPropertyType
func (organisationauthorityassociationpropertytype *OrganisationAuthorityAssociationPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&organisationauthorityassociationpropertytype.OrganisationAuthorityAssociation) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by OrganisationAuthorityAssociationType
func (organisationauthorityassociationtype *OrganisationAuthorityAssociationType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&organisationauthorityassociationtype.Annotation) || modified
	modified = stage.CleanSlice(&organisationauthorityassociationtype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&organisationauthorityassociationtype.TheOrganisationAuthority) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by OrganisationAuthorityTimeSlicePropertyType
func (organisationauthoritytimeslicepropertytype *OrganisationAuthorityTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&organisationauthoritytimeslicepropertytype.OrganisationAuthorityTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by OrganisationAuthorityTimeSliceType
func (organisationauthoritytimeslicetype *OrganisationAuthorityTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&organisationauthoritytimeslicetype.Contact) || modified
	modified = stage.CleanSlice(&organisationauthoritytimeslicetype.RelatedOrganisationAuthority) || modified
	modified = stage.CleanSlice(&organisationauthoritytimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&organisationauthoritytimeslicetype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by OrganisationAuthorityType
func (organisationauthoritytype *OrganisationAuthorityType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&organisationauthoritytype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by OxygenPropertyType
func (oxygenpropertytype *OxygenPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&oxygenpropertytype.Oxygen) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by OxygenType
func (oxygentype *OxygenType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&oxygentype.Annotation) || modified
	modified = stage.CleanSlice(&oxygentype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by PassengerServiceTimeSlicePropertyType
func (passengerservicetimeslicepropertytype *PassengerServiceTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&passengerservicetimeslicepropertytype.PassengerServiceTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by PassengerServiceTimeSliceType
func (passengerservicetimeslicetype *PassengerServiceTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&passengerservicetimeslicetype.Call_sign) || modified
	modified = stage.CleanSlice(&passengerservicetimeslicetype.RadioCommunication) || modified
	modified = stage.CleanSlice(&passengerservicetimeslicetype.GroundCommunication) || modified
	modified = stage.CleanSlice(&passengerservicetimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&passengerservicetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&passengerservicetimeslicetype.AirportHeliport) || modified
	modified = stage.CleanSlice(&passengerservicetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&passengerservicetimeslicetype.Location) || modified
	modified = stage.CleanPointer(&passengerservicetimeslicetype.ServiceProvider) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by PassengerServiceType
func (passengerservicetype *PassengerServiceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&passengerservicetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by PilotControlledLightingTimeSlicePropertyType
func (pilotcontrolledlightingtimeslicepropertytype *PilotControlledLightingTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&pilotcontrolledlightingtimeslicepropertytype.PilotControlledLightingTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by PilotControlledLightingTimeSliceType
func (pilotcontrolledlightingtimeslicetype *PilotControlledLightingTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&pilotcontrolledlightingtimeslicetype.ControlledLightIntensity) || modified
	modified = stage.CleanSlice(&pilotcontrolledlightingtimeslicetype.ActivatedGroundLighting) || modified
	modified = stage.CleanSlice(&pilotcontrolledlightingtimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&pilotcontrolledlightingtimeslicetype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by PilotControlledLightingType
func (pilotcontrolledlightingtype *PilotControlledLightingType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&pilotcontrolledlightingtype.TimeSlice) || modified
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

// Clean garbage collect unstaged instances that are referenced by RadioCommunicationChannelTimeSlicePropertyType
func (radiocommunicationchanneltimeslicepropertytype *RadioCommunicationChannelTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&radiocommunicationchanneltimeslicepropertytype.RadioCommunicationChannelTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RadioCommunicationChannelTimeSliceType
func (radiocommunicationchanneltimeslicetype *RadioCommunicationChannelTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&radiocommunicationchanneltimeslicetype.Location) || modified
	modified = stage.CleanSlice(&radiocommunicationchanneltimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&radiocommunicationchanneltimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&radiocommunicationchanneltimeslicetype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by RadioCommunicationChannelType
func (radiocommunicationchanneltype *RadioCommunicationChannelType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&radiocommunicationchanneltype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by RadioCommunicationOperationalStatusPropertyType
func (radiocommunicationoperationalstatuspropertytype *RadioCommunicationOperationalStatusPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&radiocommunicationoperationalstatuspropertytype.RadioCommunicationOperationalStatus) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by RadioCommunicationOperationalStatusType
func (radiocommunicationoperationalstatustype *RadioCommunicationOperationalStatusType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&radiocommunicationoperationalstatustype.TimeInterval) || modified
	modified = stage.CleanSlice(&radiocommunicationoperationalstatustype.Annotation) || modified
	modified = stage.CleanSlice(&radiocommunicationoperationalstatustype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&radiocommunicationoperationalstatustype.Extension) || modified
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

// Clean garbage collect unstaged instances that are referenced by SearchRescueServiceTimeSlicePropertyType
func (searchrescueservicetimeslicepropertytype *SearchRescueServiceTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&searchrescueservicetimeslicepropertytype.SearchRescueServiceTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SearchRescueServiceTimeSliceType
func (searchrescueservicetimeslicetype *SearchRescueServiceTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&searchrescueservicetimeslicetype.Call_sign) || modified
	modified = stage.CleanSlice(&searchrescueservicetimeslicetype.RadioCommunication) || modified
	modified = stage.CleanSlice(&searchrescueservicetimeslicetype.GroundCommunication) || modified
	modified = stage.CleanSlice(&searchrescueservicetimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&searchrescueservicetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&searchrescueservicetimeslicetype.ClientAirspace) || modified
	modified = stage.CleanSlice(&searchrescueservicetimeslicetype.ClientRoute) || modified
	modified = stage.CleanSlice(&searchrescueservicetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&searchrescueservicetimeslicetype.Location) || modified
	modified = stage.CleanPointer(&searchrescueservicetimeslicetype.ServiceProvider) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SearchRescueServiceType
func (searchrescueservicetype *SearchRescueServiceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&searchrescueservicetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by ServiceOperationalStatusPropertyType
func (serviceoperationalstatuspropertytype *ServiceOperationalStatusPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&serviceoperationalstatuspropertytype.ServiceOperationalStatus) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by ServiceOperationalStatusType
func (serviceoperationalstatustype *ServiceOperationalStatusType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&serviceoperationalstatustype.TimeInterval) || modified
	modified = stage.CleanSlice(&serviceoperationalstatustype.Annotation) || modified
	modified = stage.CleanSlice(&serviceoperationalstatustype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&serviceoperationalstatustype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecialDateTimeSlicePropertyType
func (specialdatetimeslicepropertytype *SpecialDateTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&specialdatetimeslicepropertytype.SpecialDateTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecialDateTimeSliceType
func (specialdatetimeslicetype *SpecialDateTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specialdatetimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&specialdatetimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&specialdatetimeslicetype.Authority) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by SpecialDateType
func (specialdatetype *SpecialDateType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&specialdatetype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by StandardLevelColumnTimeSlicePropertyType
func (standardlevelcolumntimeslicepropertytype *StandardLevelColumnTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&standardlevelcolumntimeslicepropertytype.StandardLevelColumnTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by StandardLevelColumnTimeSliceType
func (standardlevelcolumntimeslicetype *StandardLevelColumnTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&standardlevelcolumntimeslicetype.Level) || modified
	modified = stage.CleanSlice(&standardlevelcolumntimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&standardlevelcolumntimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&standardlevelcolumntimeslicetype.LevelTable) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by StandardLevelColumnType
func (standardlevelcolumntype *StandardLevelColumnType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&standardlevelcolumntype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by StandardLevelPropertyType
func (standardlevelpropertytype *StandardLevelPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&standardlevelpropertytype.StandardLevel) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by StandardLevelSectorTimeSlicePropertyType
func (standardlevelsectortimeslicepropertytype *StandardLevelSectorTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&standardlevelsectortimeslicepropertytype.StandardLevelSectorTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by StandardLevelSectorTimeSliceType
func (standardlevelsectortimeslicetype *StandardLevelSectorTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&standardlevelsectortimeslicetype.ApplicableAirspace) || modified
	modified = stage.CleanSlice(&standardlevelsectortimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&standardlevelsectortimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&standardlevelsectortimeslicetype.ApplicableLevelColumn) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by StandardLevelSectorType
func (standardlevelsectortype *StandardLevelSectorType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&standardlevelsectortype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by StandardLevelTableTimeSlicePropertyType
func (standardleveltabletimeslicepropertytype *StandardLevelTableTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&standardleveltabletimeslicepropertytype.StandardLevelTableTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by StandardLevelTableTimeSliceType
func (standardleveltabletimeslicetype *StandardLevelTableTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&standardleveltabletimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&standardleveltabletimeslicetype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by StandardLevelTableType
func (standardleveltabletype *StandardLevelTableType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&standardleveltabletype.TimeSlice) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by StandardLevelType
func (standardleveltype *StandardLevelType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&standardleveltype.Annotation) || modified
	modified = stage.CleanSlice(&standardleveltype.Extension) || modified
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

// Clean garbage collect unstaged instances that are referenced by UnitAvailabilityPropertyType
func (unitavailabilitypropertytype *UnitAvailabilityPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&unitavailabilitypropertytype.UnitAvailability) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by UnitAvailabilityType
func (unitavailabilitytype *UnitAvailabilityType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&unitavailabilitytype.TimeInterval) || modified
	modified = stage.CleanSlice(&unitavailabilitytype.Annotation) || modified
	modified = stage.CleanSlice(&unitavailabilitytype.SpecialDateAuthority) || modified
	modified = stage.CleanSlice(&unitavailabilitytype.Extension) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by UnitDependencyPropertyType
func (unitdependencypropertytype *UnitDependencyPropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&unitdependencypropertytype.UnitDependency) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by UnitDependencyType
func (unitdependencytype *UnitDependencyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&unitdependencytype.Annotation) || modified
	modified = stage.CleanSlice(&unitdependencytype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&unitdependencytype.TheUnit) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by UnitTimeSlicePropertyType
func (unittimeslicepropertytype *UnitTimeSlicePropertyType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&unittimeslicepropertytype.UnitTimeSlice) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by UnitTimeSliceType
func (unittimeslicetype *UnitTimeSliceType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&unittimeslicetype.Contact) || modified
	modified = stage.CleanSlice(&unittimeslicetype.RelatedUnit) || modified
	modified = stage.CleanSlice(&unittimeslicetype.Availability) || modified
	modified = stage.CleanSlice(&unittimeslicetype.Annotation) || modified
	modified = stage.CleanSlice(&unittimeslicetype.Extension) || modified
	// insertion point per field
	modified = stage.CleanPointer(&unittimeslicetype.Position) || modified
	modified = stage.CleanPointer(&unittimeslicetype.AirportLocation) || modified
	modified = stage.CleanPointer(&unittimeslicetype.OwnerOrganisation) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by UnitType
func (unittype *UnitType) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&unittype.TimeSlice) || modified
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
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractLightActivationExtension) || modified
		}
	}
	for inst := range stage.A_extension_1s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractElevatedPointExtension) || modified
		}
	}
	for inst := range stage.A_extension_10s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAircraftGroundServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAirportGroundServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractServiceExtension) || modified
		}
	}
	for inst := range stage.A_extension_11s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAirportClearanceServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAirportGroundServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractServiceExtension) || modified
		}
	}
	for inst := range stage.A_extension_12s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAirportSuppliesServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAirportGroundServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractServiceExtension) || modified
		}
	}
	for inst := range stage.A_extension_13s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAirTrafficControlServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractTrafficSeparationServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractServiceExtension) || modified
		}
	}
	for inst := range stage.A_extension_14s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAirTrafficManagementServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractServiceExtension) || modified
		}
	}
	for inst := range stage.A_extension_15s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractCallsignDetailExtension) || modified
		}
	}
	for inst := range stage.A_extension_16s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractFireFightingServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAirportGroundServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractServiceExtension) || modified
		}
	}
	for inst := range stage.A_extension_17s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractFuelExtension) || modified
		}
	}
	for inst := range stage.A_extension_18s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractGroundTrafficControlServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractTrafficSeparationServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractServiceExtension) || modified
		}
	}
	for inst := range stage.A_extension_19s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractInformationServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractServiceExtension) || modified
		}
	}
	for inst := range stage.A_extension_2s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractLinguisticNoteExtension) || modified
		}
	}
	for inst := range stage.A_extension_20s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNitrogenExtension) || modified
		}
	}
	for inst := range stage.A_extension_21s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractOilExtension) || modified
		}
	}
	for inst := range stage.A_extension_22s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractOxygenExtension) || modified
		}
	}
	for inst := range stage.A_extension_23s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPassengerServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractAirportGroundServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractServiceExtension) || modified
		}
	}
	for inst := range stage.A_extension_24s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPilotControlledLightingExtension) || modified
		}
	}
	for inst := range stage.A_extension_25s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRadioCommunicationChannelExtension) || modified
		}
	}
	for inst := range stage.A_extension_26s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRadioCommunicationOperationalStatusExtension) || modified
		}
	}
	for inst := range stage.A_extension_27s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSearchRescueServiceExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractServiceExtension) || modified
		}
	}
	for inst := range stage.A_extension_28s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractServiceOperationalStatusExtension) || modified
		}
	}
	for inst := range stage.A_extension_29s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractContactInformationExtension) || modified
		}
	}
	for inst := range stage.A_extension_3s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractNoteExtension) || modified
		}
	}
	for inst := range stage.A_extension_30s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractOnlineContactExtension) || modified
		}
	}
	for inst := range stage.A_extension_31s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPostalAddressExtension) || modified
		}
	}
	for inst := range stage.A_extension_32s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractTelephoneContactExtension) || modified
		}
	}
	for inst := range stage.A_extension_33s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractSpecialDateExtension) || modified
		}
	}
	for inst := range stage.A_extension_34s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractTimesheetExtension) || modified
		}
	}
	for inst := range stage.A_extension_35s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractStandardLevelExtension) || modified
		}
	}
	for inst := range stage.A_extension_36s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractStandardLevelColumnExtension) || modified
		}
	}
	for inst := range stage.A_extension_37s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractStandardLevelSectorExtension) || modified
		}
	}
	for inst := range stage.A_extension_38s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractStandardLevelTableExtension) || modified
		}
	}
	for inst := range stage.A_extension_4s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractOrganisationAuthorityExtension) || modified
		}
	}
	for inst := range stage.A_extension_5s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractOrganisationAuthorityAssociationExtension) || modified
		}
	}
	for inst := range stage.A_extension_6s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractUnitExtension) || modified
		}
	}
	for inst := range stage.A_extension_7s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractPropertiesWithScheduleExtension) || modified
		}
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractUnitAvailabilityExtension) || modified
		}
	}
	for inst := range stage.A_extension_8s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractUnitDependencyExtension) || modified
		}
	}
	for inst := range stage.A_extension_9s {
		if stage.AixmabstractgmlobjecttypesStage != nil {
			modified = stage.AixmabstractgmlobjecttypesStage.CleanSlice(&inst.AbstractRoutePortionExtension) || modified
		}
	}
	for inst := range stage.AbstractAirportGroundServiceTypes {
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
	for inst := range stage.AbstractServiceTypes {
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
	for inst := range stage.AbstractTrafficSeparationServiceTypes {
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
	for inst := range stage.AirTrafficControlServiceTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightOperations) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rank) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CompliantICAO) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RadarAssisted) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DataLinkEnabled) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DataLinkChannel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.AirTrafficControlServiceTypes {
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
	for inst := range stage.AirTrafficManagementServiceTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightOperations) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rank) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CompliantICAO) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.AirTrafficManagementServiceTypes {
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
	for inst := range stage.AircraftGroundServiceTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightOperations) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rank) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CompliantICAO) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.AircraftGroundServiceTypes {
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
	for inst := range stage.AirportClearanceServiceTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightOperations) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rank) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CompliantICAO) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SnowPlan) || modified
		}
	}
	for inst := range stage.AirportClearanceServiceTypes {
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
	for inst := range stage.AirportSuppliesServiceTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightOperations) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rank) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CompliantICAO) || modified
		}
	}
	for inst := range stage.AirportSuppliesServiceTypes {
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
	for inst := range stage.CallsignDetailTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CallSign) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Language) || modified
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
	for inst := range stage.FireFightingServiceTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightOperations) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rank) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CompliantICAO) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Category) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Standard) || modified
		}
	}
	for inst := range stage.FireFightingServiceTypes {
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
	for inst := range stage.FuelTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Category) || modified
		}
	}
	for inst := range stage.GroundTrafficControlServiceTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightOperations) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rank) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CompliantICAO) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RadarAssisted) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DataLinkEnabled) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DataLinkChannel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.GroundTrafficControlServiceTypes {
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
	for inst := range stage.InformationServiceTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightOperations) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rank) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CompliantICAO) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Voice) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DataLink) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Recorded) || modified
		}
	}
	for inst := range stage.InformationServiceTypes {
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
	for inst := range stage.LightActivationTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Clicks) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.IntensityLevel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Activation) || modified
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
	for inst := range stage.NitrogenTypes {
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
	for inst := range stage.OilTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Category) || modified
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
	for inst := range stage.OrganisationAuthorityAssociationTypes {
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
	for inst := range stage.OrganisationAuthorityTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Military) || modified
		}
	}
	for inst := range stage.OrganisationAuthorityTypes {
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
	for inst := range stage.OxygenTypes {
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
	for inst := range stage.PassengerServiceTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightOperations) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rank) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CompliantICAO) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.PassengerServiceTypes {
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
	for inst := range stage.PilotControlledLightingTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Duration) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.IntensitySteps) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.StandByIntensity) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.RadioFrequency) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ActivationInstruction) || modified
		}
	}
	for inst := range stage.PilotControlledLightingTypes {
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
	for inst := range stage.RadioCommunicationChannelTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Mode) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rank) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FrequencyTransmission) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FrequencyReception) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Channel) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Logon) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.EmissionType) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.SelectiveCall) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightChecked) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.TrafficDirection) || modified
		}
	}
	for inst := range stage.RadioCommunicationChannelTypes {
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
	for inst := range stage.RadioCommunicationOperationalStatusTypes {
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
	for inst := range stage.RoutePortionTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
	}
	for inst := range stage.SearchRescueServiceTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightOperations) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Rank) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CompliantICAO) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Type_XSD) || modified
		}
	}
	for inst := range stage.SearchRescueServiceTypes {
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
	for inst := range stage.ServiceOperationalStatusTypes {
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
	for inst := range stage.SpecialDateTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateDay) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.DateYear) || modified
		}
	}
	for inst := range stage.SpecialDateTypes {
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
	for inst := range stage.StandardLevelColumnTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Series) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Separation) || modified
		}
	}
	for inst := range stage.StandardLevelColumnTypes {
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
	for inst := range stage.StandardLevelSectorTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FlightRule) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.FromTrack) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.ToTrack) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.AngleType) || modified
		}
	}
	for inst := range stage.StandardLevelSectorTypes {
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
	for inst := range stage.StandardLevelTableTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.StandardICAO) || modified
		}
	}
	for inst := range stage.StandardLevelTableTypes {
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
	for inst := range stage.StandardLevelTypes {
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanPointer(&inst.Identifier) || modified
		}
		if stage.GmlStage != nil {
			modified = stage.GmlStage.CleanSlice(&inst.NameXSD) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.VerticalDistance) || modified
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
	for inst := range stage.UnitAvailabilityTypes {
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
	for inst := range stage.UnitDependencyTypes {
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
	for inst := range stage.UnitTimeSliceTypes {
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
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.CompliantICAO) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Designator) || modified
		}
		if stage.AixmdatatypesStage != nil {
			modified = stage.AixmdatatypesStage.CleanPointer(&inst.Military) || modified
		}
	}
	for inst := range stage.UnitTypes {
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
