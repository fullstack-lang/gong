// generated code - do not edit
package probe

import (
	"sort"
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmfeatures"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmdatatypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmabstractgmlobjecttypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/gml"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/xlink"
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
	case *models.AIXMBasicMessage:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("MessageMetadata", inst.MessageMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.MessageMetadataPropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("AggregationType", inst.AggregationType, probe.formStage, formGroup)
		AssociationSliceToForm("HasMember", inst, &inst.HasMember, formGroup, probe)
	case *models.AIXMBasicMessageType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("MessageMetadata", inst.MessageMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.MessageMetadataPropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("AggregationType", inst.AggregationType, probe.formStage, formGroup)
		AssociationSliceToForm("HasMember", inst, &inst.HasMember, formGroup, probe)
	case *models.BasicMessageMemberAIXMPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("OrganisationAuthority", inst.OrganisationAuthority, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OrganisationAuthorityType](), probe.formStage)
		StageSetAssociationFieldToForm("Unit", inst.Unit, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitType](), probe.formStage)
		StageSetAssociationFieldToForm("AirTrafficControlService", inst.AirTrafficControlService, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirTrafficControlServiceType](), probe.formStage)
		StageSetAssociationFieldToForm("AirTrafficManagementService", inst.AirTrafficManagementService, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirTrafficManagementServiceType](), probe.formStage)
		StageSetAssociationFieldToForm("GroundTrafficControlService", inst.GroundTrafficControlService, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.GroundTrafficControlServiceType](), probe.formStage)
		StageSetAssociationFieldToForm("InformationService", inst.InformationService, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.InformationServiceType](), probe.formStage)
		StageSetAssociationFieldToForm("SearchRescueService", inst.SearchRescueService, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SearchRescueServiceType](), probe.formStage)
		StageSetAssociationFieldToForm("AircraftGroundService", inst.AircraftGroundService, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AircraftGroundServiceType](), probe.formStage)
		StageSetAssociationFieldToForm("AirportClearanceService", inst.AirportClearanceService, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportClearanceServiceType](), probe.formStage)
		StageSetAssociationFieldToForm("AirportSuppliesService", inst.AirportSuppliesService, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportSuppliesServiceType](), probe.formStage)
		StageSetAssociationFieldToForm("FireFightingService", inst.FireFightingService, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.FireFightingServiceType](), probe.formStage)
		StageSetAssociationFieldToForm("PassengerService", inst.PassengerService, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PassengerServiceType](), probe.formStage)
		StageSetAssociationFieldToForm("PilotControlledLighting", inst.PilotControlledLighting, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PilotControlledLightingType](), probe.formStage)
		StageSetAssociationFieldToForm("RadioCommunicationChannel", inst.RadioCommunicationChannel, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RadioCommunicationChannelType](), probe.formStage)
		StageSetAssociationFieldToForm("SpecialDate", inst.SpecialDate, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialDateType](), probe.formStage)
		StageSetAssociationFieldToForm("StandardLevelTable", inst.StandardLevelTable, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.StandardLevelTableType](), probe.formStage)
		StageSetAssociationFieldToForm("StandardLevelColumn", inst.StandardLevelColumn, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.StandardLevelColumnType](), probe.formStage)
		StageSetAssociationFieldToForm("StandardLevelSector", inst.StandardLevelSector, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.StandardLevelSectorType](), probe.formStage)
		StageSetAssociationFieldToForm("StandardLevel", inst.StandardLevel, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.StandardLevelType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("models.AIXMBasicMessage", "HasMember", inst, func() []*models.AIXMBasicMessage { return probe.stageOfInterest.GetInstancesByOrder[*models.AIXMBasicMessage]() }, func(owner *models.AIXMBasicMessage) *[]*models.BasicMessageMemberAIXMPropertyType { return &owner.HasMember }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.AIXMBasicMessageType", "HasMember", inst, func() []*models.AIXMBasicMessageType { return probe.stageOfInterest.GetInstancesByOrder[*models.AIXMBasicMessageType]() }, func(owner *models.AIXMBasicMessageType) *[]*models.BasicMessageMemberAIXMPropertyType { return &owner.HasMember }, formGroup, probe)
	case *aixmfeatures.A_extension:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractLightActivationExtension", &inst.AbstractLightActivationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LightActivationType", "Extension", inst, func() []*aixmfeatures.LightActivationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LightActivationType]() }, func(owner *aixmfeatures.LightActivationType) *[]*aixmfeatures.A_extension { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_1:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractElevatedPointExtension", &inst.AbstractElevatedPointExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevatedPointType", "Extension", inst, func() []*aixmfeatures.ElevatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedPointType]() }, func(owner *aixmfeatures.ElevatedPointType) *[]*aixmfeatures.A_extension_1 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_10:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractAircraftGroundServiceExtension", &inst.AbstractAircraftGroundServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractAirportGroundServiceExtension", &inst.AbstractAirportGroundServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractServiceExtension", &inst.AbstractServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "Extension", inst, func() []*aixmfeatures.AircraftGroundServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceTimeSliceType]() }, func(owner *aixmfeatures.AircraftGroundServiceTimeSliceType) *[]*aixmfeatures.A_extension_10 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_11:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractAirportClearanceServiceExtension", &inst.AbstractAirportClearanceServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractAirportGroundServiceExtension", &inst.AbstractAirportGroundServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractServiceExtension", &inst.AbstractServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "Extension", inst, func() []*aixmfeatures.AirportClearanceServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportClearanceServiceTimeSliceType) *[]*aixmfeatures.A_extension_11 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_12:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractAirportSuppliesServiceExtension", &inst.AbstractAirportSuppliesServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractAirportGroundServiceExtension", &inst.AbstractAirportGroundServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractServiceExtension", &inst.AbstractServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "Extension", inst, func() []*aixmfeatures.AirportSuppliesServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceTimeSliceType) *[]*aixmfeatures.A_extension_12 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_13:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractAirTrafficControlServiceExtension", &inst.AbstractAirTrafficControlServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractTrafficSeparationServiceExtension", &inst.AbstractTrafficSeparationServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractServiceExtension", &inst.AbstractServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "Extension", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*aixmfeatures.A_extension_13 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_14:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractAirTrafficManagementServiceExtension", &inst.AbstractAirTrafficManagementServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractServiceExtension", &inst.AbstractServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "Extension", inst, func() []*aixmfeatures.AirTrafficManagementServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficManagementServiceTimeSliceType) *[]*aixmfeatures.A_extension_14 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_15:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractCallsignDetailExtension", &inst.AbstractCallsignDetailExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CallsignDetailType", "Extension", inst, func() []*aixmfeatures.CallsignDetailType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailType]() }, func(owner *aixmfeatures.CallsignDetailType) *[]*aixmfeatures.A_extension_15 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_16:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractFireFightingServiceExtension", &inst.AbstractFireFightingServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractAirportGroundServiceExtension", &inst.AbstractAirportGroundServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractServiceExtension", &inst.AbstractServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FireFightingServiceTimeSliceType", "Extension", inst, func() []*aixmfeatures.FireFightingServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceTimeSliceType]() }, func(owner *aixmfeatures.FireFightingServiceTimeSliceType) *[]*aixmfeatures.A_extension_16 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_17:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractFuelExtension", &inst.AbstractFuelExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FuelType", "Extension", inst, func() []*aixmfeatures.FuelType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FuelType]() }, func(owner *aixmfeatures.FuelType) *[]*aixmfeatures.A_extension_17 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_18:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractGroundTrafficControlServiceExtension", &inst.AbstractGroundTrafficControlServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractTrafficSeparationServiceExtension", &inst.AbstractTrafficSeparationServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractServiceExtension", &inst.AbstractServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "Extension", inst, func() []*aixmfeatures.GroundTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.GroundTrafficControlServiceTimeSliceType) *[]*aixmfeatures.A_extension_18 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_19:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractInformationServiceExtension", &inst.AbstractInformationServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractServiceExtension", &inst.AbstractServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "Extension", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.A_extension_19 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_2:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractLinguisticNoteExtension", &inst.AbstractLinguisticNoteExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LinguisticNoteType", "Extension", inst, func() []*aixmfeatures.LinguisticNoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LinguisticNoteType]() }, func(owner *aixmfeatures.LinguisticNoteType) *[]*aixmfeatures.A_extension_2 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_20:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractNitrogenExtension", &inst.AbstractNitrogenExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NitrogenType", "Extension", inst, func() []*aixmfeatures.NitrogenType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NitrogenType]() }, func(owner *aixmfeatures.NitrogenType) *[]*aixmfeatures.A_extension_20 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_21:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractOilExtension", &inst.AbstractOilExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OilType", "Extension", inst, func() []*aixmfeatures.OilType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OilType]() }, func(owner *aixmfeatures.OilType) *[]*aixmfeatures.A_extension_21 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_22:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractOxygenExtension", &inst.AbstractOxygenExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OxygenType", "Extension", inst, func() []*aixmfeatures.OxygenType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OxygenType]() }, func(owner *aixmfeatures.OxygenType) *[]*aixmfeatures.A_extension_22 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_23:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPassengerServiceExtension", &inst.AbstractPassengerServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractAirportGroundServiceExtension", &inst.AbstractAirportGroundServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractServiceExtension", &inst.AbstractServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PassengerServiceTimeSliceType", "Extension", inst, func() []*aixmfeatures.PassengerServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceTimeSliceType]() }, func(owner *aixmfeatures.PassengerServiceTimeSliceType) *[]*aixmfeatures.A_extension_23 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_24:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPilotControlledLightingExtension", &inst.AbstractPilotControlledLightingExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "Extension", inst, func() []*aixmfeatures.PilotControlledLightingTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PilotControlledLightingTimeSliceType]() }, func(owner *aixmfeatures.PilotControlledLightingTimeSliceType) *[]*aixmfeatures.A_extension_24 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_25:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractRadioCommunicationChannelExtension", &inst.AbstractRadioCommunicationChannelExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "Extension", inst, func() []*aixmfeatures.RadioCommunicationChannelTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelTimeSliceType]() }, func(owner *aixmfeatures.RadioCommunicationChannelTimeSliceType) *[]*aixmfeatures.A_extension_25 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_26:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractRadioCommunicationOperationalStatusExtension", &inst.AbstractRadioCommunicationOperationalStatusExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadioCommunicationOperationalStatusType", "Extension", inst, func() []*aixmfeatures.RadioCommunicationOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationOperationalStatusType]() }, func(owner *aixmfeatures.RadioCommunicationOperationalStatusType) *[]*aixmfeatures.A_extension_26 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_27:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractSearchRescueServiceExtension", &inst.AbstractSearchRescueServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractServiceExtension", &inst.AbstractServiceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "Extension", inst, func() []*aixmfeatures.SearchRescueServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceTimeSliceType]() }, func(owner *aixmfeatures.SearchRescueServiceTimeSliceType) *[]*aixmfeatures.A_extension_27 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_28:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractServiceOperationalStatusExtension", &inst.AbstractServiceOperationalStatusExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ServiceOperationalStatusType", "Extension", inst, func() []*aixmfeatures.ServiceOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusType]() }, func(owner *aixmfeatures.ServiceOperationalStatusType) *[]*aixmfeatures.A_extension_28 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_29:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractContactInformationExtension", &inst.AbstractContactInformationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ContactInformationType", "Extension", inst, func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*aixmfeatures.A_extension_29 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_3:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractNoteExtension", &inst.AbstractNoteExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NoteType", "Extension", inst, func() []*aixmfeatures.NoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NoteType]() }, func(owner *aixmfeatures.NoteType) *[]*aixmfeatures.A_extension_3 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_30:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractOnlineContactExtension", &inst.AbstractOnlineContactExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OnlineContactType", "Extension", inst, func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*aixmfeatures.A_extension_30 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_31:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractPostalAddressExtension", &inst.AbstractPostalAddressExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PostalAddressType", "Extension", inst, func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*aixmfeatures.A_extension_31 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_32:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractTelephoneContactExtension", &inst.AbstractTelephoneContactExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TelephoneContactType", "Extension", inst, func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*aixmfeatures.A_extension_32 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_33:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractSpecialDateExtension", &inst.AbstractSpecialDateExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialDateTimeSliceType", "Extension", inst, func() []*aixmfeatures.SpecialDateTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialDateTimeSliceType]() }, func(owner *aixmfeatures.SpecialDateTimeSliceType) *[]*aixmfeatures.A_extension_33 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_34:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractTimesheetExtension", &inst.AbstractTimesheetExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TimesheetType", "Extension", inst, func() []*aixmfeatures.TimesheetType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetType]() }, func(owner *aixmfeatures.TimesheetType) *[]*aixmfeatures.A_extension_34 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_35:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractStandardLevelExtension", &inst.AbstractStandardLevelExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelType", "Extension", inst, func() []*aixmfeatures.StandardLevelType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelType]() }, func(owner *aixmfeatures.StandardLevelType) *[]*aixmfeatures.A_extension_35 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_36:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractStandardLevelColumnExtension", &inst.AbstractStandardLevelColumnExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelColumnTimeSliceType", "Extension", inst, func() []*aixmfeatures.StandardLevelColumnTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelColumnTimeSliceType]() }, func(owner *aixmfeatures.StandardLevelColumnTimeSliceType) *[]*aixmfeatures.A_extension_36 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_37:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractStandardLevelSectorExtension", &inst.AbstractStandardLevelSectorExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "Extension", inst, func() []*aixmfeatures.StandardLevelSectorTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelSectorTimeSliceType]() }, func(owner *aixmfeatures.StandardLevelSectorTimeSliceType) *[]*aixmfeatures.A_extension_37 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_38:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractStandardLevelTableExtension", &inst.AbstractStandardLevelTableExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelTableTimeSliceType", "Extension", inst, func() []*aixmfeatures.StandardLevelTableTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelTableTimeSliceType]() }, func(owner *aixmfeatures.StandardLevelTableTimeSliceType) *[]*aixmfeatures.A_extension_38 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_4:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractOrganisationAuthorityExtension", &inst.AbstractOrganisationAuthorityExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OrganisationAuthorityTimeSliceType", "Extension", inst, func() []*aixmfeatures.OrganisationAuthorityTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityTimeSliceType]() }, func(owner *aixmfeatures.OrganisationAuthorityTimeSliceType) *[]*aixmfeatures.A_extension_4 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_5:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractOrganisationAuthorityAssociationExtension", &inst.AbstractOrganisationAuthorityAssociationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OrganisationAuthorityAssociationType", "Extension", inst, func() []*aixmfeatures.OrganisationAuthorityAssociationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityAssociationType]() }, func(owner *aixmfeatures.OrganisationAuthorityAssociationType) *[]*aixmfeatures.A_extension_5 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_6:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractUnitExtension", &inst.AbstractUnitExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitTimeSliceType", "Extension", inst, func() []*aixmfeatures.UnitTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitTimeSliceType]() }, func(owner *aixmfeatures.UnitTimeSliceType) *[]*aixmfeatures.A_extension_6 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_7:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractUnitAvailabilityExtension", &inst.AbstractUnitAvailabilityExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitAvailabilityType", "Extension", inst, func() []*aixmfeatures.UnitAvailabilityType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitAvailabilityType]() }, func(owner *aixmfeatures.UnitAvailabilityType) *[]*aixmfeatures.A_extension_7 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_8:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractUnitDependencyExtension", &inst.AbstractUnitDependencyExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitDependencyType", "Extension", inst, func() []*aixmfeatures.UnitDependencyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitDependencyType]() }, func(owner *aixmfeatures.UnitDependencyType) *[]*aixmfeatures.A_extension_8 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_9:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractRoutePortionExtension", &inst.AbstractRoutePortionExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RoutePortionType", "Extension", inst, func() []*aixmfeatures.RoutePortionType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RoutePortionType]() }, func(owner *aixmfeatures.RoutePortionType) *[]*aixmfeatures.A_extension_9 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.AbstractAirportGroundServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
	case *aixmfeatures.AbstractPropertiesWithScheduleType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
	case *aixmfeatures.AbstractServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
	case *aixmfeatures.AbstractTrafficSeparationServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
	case *aixmfeatures.AerialRefuellingPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "ClientAerialRefuelling", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*aixmfeatures.AerialRefuellingPropertyType { return &owner.ClientAerialRefuelling }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "ClientAerialRefuelling", inst, func() []*aixmfeatures.AirTrafficManagementServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficManagementServiceTimeSliceType) *[]*aixmfeatures.AerialRefuellingPropertyType { return &owner.ClientAerialRefuelling }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "ClientAerialRefuelling", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.AerialRefuellingPropertyType { return &owner.ClientAerialRefuelling }, formGroup, probe)
	case *aixmfeatures.AirTrafficControlServiceTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("AirTrafficControlServiceTimeSlice", inst.AirTrafficControlServiceTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirTrafficControlServiceTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceType", "TimeSlice", inst, func() []*aixmfeatures.AirTrafficControlServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceType) *[]*aixmfeatures.AirTrafficControlServiceTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.AirTrafficControlServiceTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightOperations", inst.FlightOperations, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFlightDestinationType](), probe.formStage)
		StageSetAssociationFieldToForm("Rank", inst.Rank, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFacilityRankingType](), probe.formStage)
		StageSetAssociationFieldToForm("CompliantICAO", inst.CompliantICAO, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("ServiceProvider", inst.ServiceProvider, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Call_sign", &inst.Call_sign, func() []*aixmfeatures.CallsignDetailPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailPropertyType]() }, "aixmfeatures.CallsignDetailPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("RadioCommunication", &inst.RadioCommunication, func() []*aixmfeatures.RadioCommunicationChannelPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelPropertyType]() }, "aixmfeatures.RadioCommunicationChannelPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("GroundCommunication", &inst.GroundCommunication, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.ServiceOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusPropertyType]() }, "aixmfeatures.ServiceOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("RadarAssisted", inst.RadarAssisted, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("DataLinkEnabled", inst.DataLinkEnabled, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("DataLinkChannel", inst.DataLinkChannel, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCommunicationChannelType](), probe.formStage)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeServiceATCType](), probe.formStage)
		StageSetAssociationSliceToForm("ClientAirport", &inst.ClientAirport, func() []*aixmfeatures.AirportHeliportPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportHeliportPropertyType]() }, "aixmfeatures.AirportHeliportPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientAirspace", &inst.ClientAirspace, func() []*aixmfeatures.AirspacePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirspacePropertyType]() }, "aixmfeatures.AirspacePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientRoute", &inst.ClientRoute, func() []*aixmfeatures.RoutePortionPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RoutePortionPropertyType]() }, "aixmfeatures.RoutePortionPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientProcedure", &inst.ClientProcedure, func() []*aixmfeatures.ProcedurePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedurePropertyType]() }, "aixmfeatures.ProcedurePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientHolding", &inst.ClientHolding, func() []*aixmfeatures.HoldingPatternPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingPatternPropertyType]() }, "aixmfeatures.HoldingPatternPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientAerialRefuelling", &inst.ClientAerialRefuelling, func() []*aixmfeatures.AerialRefuellingPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AerialRefuellingPropertyType]() }, "aixmfeatures.AerialRefuellingPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("AircraftLocator", inst.AircraftLocator, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DirectionFinderPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_13 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_13]() }, "aixmfeatures.A_extension_13", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSlicePropertyTypes {
				if src.AirTrafficControlServiceTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSlicePropertyType", "AirTrafficControlServiceTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AirTrafficControlServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.AirTrafficControlServiceTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSlicePropertyType]() }, "aixmfeatures.AirTrafficControlServiceTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.AirTrafficControlService == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "AirTrafficControlService", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AirTrafficManagementServiceTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("AirTrafficManagementServiceTimeSlice", inst.AirTrafficManagementServiceTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirTrafficManagementServiceTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficManagementServiceType", "TimeSlice", inst, func() []*aixmfeatures.AirTrafficManagementServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceType]() }, func(owner *aixmfeatures.AirTrafficManagementServiceType) *[]*aixmfeatures.AirTrafficManagementServiceTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.AirTrafficManagementServiceTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightOperations", inst.FlightOperations, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFlightDestinationType](), probe.formStage)
		StageSetAssociationFieldToForm("Rank", inst.Rank, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFacilityRankingType](), probe.formStage)
		StageSetAssociationFieldToForm("CompliantICAO", inst.CompliantICAO, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("ServiceProvider", inst.ServiceProvider, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Call_sign", &inst.Call_sign, func() []*aixmfeatures.CallsignDetailPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailPropertyType]() }, "aixmfeatures.CallsignDetailPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("RadioCommunication", &inst.RadioCommunication, func() []*aixmfeatures.RadioCommunicationChannelPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelPropertyType]() }, "aixmfeatures.RadioCommunicationChannelPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("GroundCommunication", &inst.GroundCommunication, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.ServiceOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusPropertyType]() }, "aixmfeatures.ServiceOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeServiceATFMType](), probe.formStage)
		StageSetAssociationSliceToForm("ClientAirspace", &inst.ClientAirspace, func() []*aixmfeatures.AirspacePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirspacePropertyType]() }, "aixmfeatures.AirspacePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientAerialRefuelling", &inst.ClientAerialRefuelling, func() []*aixmfeatures.AerialRefuellingPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AerialRefuellingPropertyType]() }, "aixmfeatures.AerialRefuellingPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientRoute", &inst.ClientRoute, func() []*aixmfeatures.RoutePortionPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RoutePortionPropertyType]() }, "aixmfeatures.RoutePortionPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_14 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_14]() }, "aixmfeatures.A_extension_14", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTimeSlicePropertyTypes {
				if src.AirTrafficManagementServiceTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceTimeSlicePropertyType", "AirTrafficManagementServiceTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AirTrafficManagementServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.AirTrafficManagementServiceTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSlicePropertyType]() }, "aixmfeatures.AirTrafficManagementServiceTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.AirTrafficManagementService == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "AirTrafficManagementService", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AircraftGroundServiceTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("AircraftGroundServiceTimeSlice", inst.AircraftGroundServiceTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AircraftGroundServiceTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AircraftGroundServiceType", "TimeSlice", inst, func() []*aixmfeatures.AircraftGroundServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceType]() }, func(owner *aixmfeatures.AircraftGroundServiceType) *[]*aixmfeatures.AircraftGroundServiceTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.AircraftGroundServiceTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightOperations", inst.FlightOperations, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFlightDestinationType](), probe.formStage)
		StageSetAssociationFieldToForm("Rank", inst.Rank, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFacilityRankingType](), probe.formStage)
		StageSetAssociationFieldToForm("CompliantICAO", inst.CompliantICAO, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("ServiceProvider", inst.ServiceProvider, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Call_sign", &inst.Call_sign, func() []*aixmfeatures.CallsignDetailPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailPropertyType]() }, "aixmfeatures.CallsignDetailPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("RadioCommunication", &inst.RadioCommunication, func() []*aixmfeatures.RadioCommunicationChannelPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelPropertyType]() }, "aixmfeatures.RadioCommunicationChannelPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("GroundCommunication", &inst.GroundCommunication, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.ServiceOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusPropertyType]() }, "aixmfeatures.ServiceOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("AirportHeliport", &inst.AirportHeliport, func() []*aixmfeatures.AirportHeliportPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportHeliportPropertyType]() }, "aixmfeatures.AirportHeliportPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAircraftGroundServiceType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_10 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_10]() }, "aixmfeatures.A_extension_10", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTimeSlicePropertyTypes {
				if src.AircraftGroundServiceTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceTimeSlicePropertyType", "AircraftGroundServiceTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AircraftGroundServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.AircraftGroundServiceTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceTimeSlicePropertyType]() }, "aixmfeatures.AircraftGroundServiceTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.AircraftGroundService == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "AircraftGroundService", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AirportClearanceServiceTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("AirportClearanceServiceTimeSlice", inst.AirportClearanceServiceTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportClearanceServiceTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportClearanceServiceType", "TimeSlice", inst, func() []*aixmfeatures.AirportClearanceServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceType]() }, func(owner *aixmfeatures.AirportClearanceServiceType) *[]*aixmfeatures.AirportClearanceServiceTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.AirportClearanceServiceTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightOperations", inst.FlightOperations, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFlightDestinationType](), probe.formStage)
		StageSetAssociationFieldToForm("Rank", inst.Rank, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFacilityRankingType](), probe.formStage)
		StageSetAssociationFieldToForm("CompliantICAO", inst.CompliantICAO, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("ServiceProvider", inst.ServiceProvider, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Call_sign", &inst.Call_sign, func() []*aixmfeatures.CallsignDetailPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailPropertyType]() }, "aixmfeatures.CallsignDetailPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("RadioCommunication", &inst.RadioCommunication, func() []*aixmfeatures.RadioCommunicationChannelPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelPropertyType]() }, "aixmfeatures.RadioCommunicationChannelPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("GroundCommunication", &inst.GroundCommunication, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.ServiceOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusPropertyType]() }, "aixmfeatures.ServiceOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("AirportHeliport", &inst.AirportHeliport, func() []*aixmfeatures.AirportHeliportPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportHeliportPropertyType]() }, "aixmfeatures.AirportHeliportPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("SnowPlan", inst.SnowPlan, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextInstructionType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_11 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_11]() }, "aixmfeatures.A_extension_11", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTimeSlicePropertyTypes {
				if src.AirportClearanceServiceTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceTimeSlicePropertyType", "AirportClearanceServiceTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AirportClearanceServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.AirportClearanceServiceTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceTimeSlicePropertyType]() }, "aixmfeatures.AirportClearanceServiceTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.AirportClearanceService == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "AirportClearanceService", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AirportHeliportPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "ClientAirport", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*aixmfeatures.AirportHeliportPropertyType { return &owner.ClientAirport }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "AirportHeliport", inst, func() []*aixmfeatures.AircraftGroundServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceTimeSliceType]() }, func(owner *aixmfeatures.AircraftGroundServiceTimeSliceType) *[]*aixmfeatures.AirportHeliportPropertyType { return &owner.AirportHeliport }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "AirportHeliport", inst, func() []*aixmfeatures.AirportClearanceServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportClearanceServiceTimeSliceType) *[]*aixmfeatures.AirportHeliportPropertyType { return &owner.AirportHeliport }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "AirportHeliport", inst, func() []*aixmfeatures.AirportSuppliesServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceTimeSliceType) *[]*aixmfeatures.AirportHeliportPropertyType { return &owner.AirportHeliport }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FireFightingServiceTimeSliceType", "AirportHeliport", inst, func() []*aixmfeatures.FireFightingServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceTimeSliceType]() }, func(owner *aixmfeatures.FireFightingServiceTimeSliceType) *[]*aixmfeatures.AirportHeliportPropertyType { return &owner.AirportHeliport }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.ClientAirport == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "ClientAirport", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "ClientAirport", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.AirportHeliportPropertyType { return &owner.ClientAirport }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PassengerServiceTimeSliceType", "AirportHeliport", inst, func() []*aixmfeatures.PassengerServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceTimeSliceType]() }, func(owner *aixmfeatures.PassengerServiceTimeSliceType) *[]*aixmfeatures.AirportHeliportPropertyType { return &owner.AirportHeliport }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.Start_airportReferencePoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "Start_airportReferencePoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.IntermediatePoint_airportReferencePoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "IntermediatePoint_airportReferencePoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.End_airportReferencePoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "End_airportReferencePoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTimeSliceTypes {
				if src.AirportLocation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitTimeSliceType", "AirportLocation", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AirportSuppliesServiceTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("AirportSuppliesServiceTimeSlice", inst.AirportSuppliesServiceTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportSuppliesServiceTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceType", "TimeSlice", inst, func() []*aixmfeatures.AirportSuppliesServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceType) *[]*aixmfeatures.AirportSuppliesServiceTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.AirportSuppliesServiceTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightOperations", inst.FlightOperations, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFlightDestinationType](), probe.formStage)
		StageSetAssociationFieldToForm("Rank", inst.Rank, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFacilityRankingType](), probe.formStage)
		StageSetAssociationFieldToForm("CompliantICAO", inst.CompliantICAO, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("ServiceProvider", inst.ServiceProvider, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Call_sign", &inst.Call_sign, func() []*aixmfeatures.CallsignDetailPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailPropertyType]() }, "aixmfeatures.CallsignDetailPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("RadioCommunication", &inst.RadioCommunication, func() []*aixmfeatures.RadioCommunicationChannelPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelPropertyType]() }, "aixmfeatures.RadioCommunicationChannelPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("GroundCommunication", &inst.GroundCommunication, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.ServiceOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusPropertyType]() }, "aixmfeatures.ServiceOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("AirportHeliport", &inst.AirportHeliport, func() []*aixmfeatures.AirportHeliportPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportHeliportPropertyType]() }, "aixmfeatures.AirportHeliportPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("FuelSupply", &inst.FuelSupply, func() []*aixmfeatures.FuelPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FuelPropertyType]() }, "aixmfeatures.FuelPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("OilSupply", &inst.OilSupply, func() []*aixmfeatures.OilPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OilPropertyType]() }, "aixmfeatures.OilPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("NitrogenSupply", &inst.NitrogenSupply, func() []*aixmfeatures.NitrogenPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NitrogenPropertyType]() }, "aixmfeatures.NitrogenPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("OxygenSupply", &inst.OxygenSupply, func() []*aixmfeatures.OxygenPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OxygenPropertyType]() }, "aixmfeatures.OxygenPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_12 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_12]() }, "aixmfeatures.A_extension_12", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTimeSlicePropertyTypes {
				if src.AirportSuppliesServiceTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceTimeSlicePropertyType", "AirportSuppliesServiceTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AirportSuppliesServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.AirportSuppliesServiceTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSlicePropertyType]() }, "aixmfeatures.AirportSuppliesServiceTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.AirportSuppliesService == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "AirportSuppliesService", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AirspacePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "ClientAirspace", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*aixmfeatures.AirspacePropertyType { return &owner.ClientAirspace }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "ClientAirspace", inst, func() []*aixmfeatures.AirTrafficManagementServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficManagementServiceTimeSliceType) *[]*aixmfeatures.AirspacePropertyType { return &owner.ClientAirspace }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "ClientAirspace", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.AirspacePropertyType { return &owner.ClientAirspace }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "ClientAirspace", inst, func() []*aixmfeatures.SearchRescueServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceTimeSliceType]() }, func(owner *aixmfeatures.SearchRescueServiceTimeSliceType) *[]*aixmfeatures.AirspacePropertyType { return &owner.ClientAirspace }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "ApplicableAirspace", inst, func() []*aixmfeatures.StandardLevelSectorTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelSectorTimeSliceType]() }, func(owner *aixmfeatures.StandardLevelSectorTimeSliceType) *[]*aixmfeatures.AirspacePropertyType { return &owner.ApplicableAirspace }, formGroup, probe)
	case *aixmfeatures.CallsignDetailPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("CallsignDetail", inst.CallsignDetail, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.CallsignDetailType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "Call_sign", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*aixmfeatures.CallsignDetailPropertyType { return &owner.Call_sign }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "Call_sign", inst, func() []*aixmfeatures.AirTrafficManagementServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficManagementServiceTimeSliceType) *[]*aixmfeatures.CallsignDetailPropertyType { return &owner.Call_sign }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "Call_sign", inst, func() []*aixmfeatures.AircraftGroundServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceTimeSliceType]() }, func(owner *aixmfeatures.AircraftGroundServiceTimeSliceType) *[]*aixmfeatures.CallsignDetailPropertyType { return &owner.Call_sign }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "Call_sign", inst, func() []*aixmfeatures.AirportClearanceServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportClearanceServiceTimeSliceType) *[]*aixmfeatures.CallsignDetailPropertyType { return &owner.Call_sign }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "Call_sign", inst, func() []*aixmfeatures.AirportSuppliesServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceTimeSliceType) *[]*aixmfeatures.CallsignDetailPropertyType { return &owner.Call_sign }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FireFightingServiceTimeSliceType", "Call_sign", inst, func() []*aixmfeatures.FireFightingServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceTimeSliceType]() }, func(owner *aixmfeatures.FireFightingServiceTimeSliceType) *[]*aixmfeatures.CallsignDetailPropertyType { return &owner.Call_sign }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "Call_sign", inst, func() []*aixmfeatures.GroundTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.GroundTrafficControlServiceTimeSliceType) *[]*aixmfeatures.CallsignDetailPropertyType { return &owner.Call_sign }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "Call_sign", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.CallsignDetailPropertyType { return &owner.Call_sign }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PassengerServiceTimeSliceType", "Call_sign", inst, func() []*aixmfeatures.PassengerServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceTimeSliceType]() }, func(owner *aixmfeatures.PassengerServiceTimeSliceType) *[]*aixmfeatures.CallsignDetailPropertyType { return &owner.Call_sign }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "Call_sign", inst, func() []*aixmfeatures.SearchRescueServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceTimeSliceType]() }, func(owner *aixmfeatures.SearchRescueServiceTimeSliceType) *[]*aixmfeatures.CallsignDetailPropertyType { return &owner.Call_sign }, formGroup, probe)
	case *aixmfeatures.CallsignDetailType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("CallSign", inst.CallSign, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), probe.formStage)
		StageSetAssociationFieldToForm("Language", inst.Language, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeLanguageType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_15 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_15]() }, "aixmfeatures.A_extension_15", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CallsignDetailPropertyTypes {
				if src.CallsignDetail == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CallsignDetailPropertyType", "CallsignDetail", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.ContactInformationPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ContactInformation", inst.ContactInformation, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ContactInformationType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "GroundCommunication", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.GroundCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "GroundCommunication", inst, func() []*aixmfeatures.AirTrafficManagementServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficManagementServiceTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.GroundCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "GroundCommunication", inst, func() []*aixmfeatures.AircraftGroundServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceTimeSliceType]() }, func(owner *aixmfeatures.AircraftGroundServiceTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.GroundCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "GroundCommunication", inst, func() []*aixmfeatures.AirportClearanceServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportClearanceServiceTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.GroundCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "GroundCommunication", inst, func() []*aixmfeatures.AirportSuppliesServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.GroundCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FireFightingServiceTimeSliceType", "GroundCommunication", inst, func() []*aixmfeatures.FireFightingServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceTimeSliceType]() }, func(owner *aixmfeatures.FireFightingServiceTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.GroundCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "GroundCommunication", inst, func() []*aixmfeatures.GroundTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.GroundTrafficControlServiceTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.GroundCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "GroundCommunication", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.GroundCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OrganisationAuthorityTimeSliceType", "Contact", inst, func() []*aixmfeatures.OrganisationAuthorityTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityTimeSliceType]() }, func(owner *aixmfeatures.OrganisationAuthorityTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.Contact }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PassengerServiceTimeSliceType", "GroundCommunication", inst, func() []*aixmfeatures.PassengerServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceTimeSliceType]() }, func(owner *aixmfeatures.PassengerServiceTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.GroundCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "GroundCommunication", inst, func() []*aixmfeatures.SearchRescueServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceTimeSliceType]() }, func(owner *aixmfeatures.SearchRescueServiceTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.GroundCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitTimeSliceType", "Contact", inst, func() []*aixmfeatures.UnitTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitTimeSliceType]() }, func(owner *aixmfeatures.UnitTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.Contact }, formGroup, probe)
	case *aixmfeatures.ContactInformationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Title", inst.Title, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), probe.formStage)
		StageSetAssociationSliceToForm("Address", &inst.Address, func() []*aixmfeatures.PostalAddressPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressPropertyType]() }, "aixmfeatures.PostalAddressPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("NetworkNode", &inst.NetworkNode, func() []*aixmfeatures.OnlineContactPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactPropertyType]() }, "aixmfeatures.OnlineContactPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("PhoneFax", &inst.PhoneFax, func() []*aixmfeatures.TelephoneContactPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactPropertyType]() }, "aixmfeatures.TelephoneContactPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_29 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_29]() }, "aixmfeatures.A_extension_29", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ContactInformationPropertyTypes {
				if src.ContactInformation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ContactInformationPropertyType", "ContactInformation", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.DesignatedPointPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.Start_fixDesignatedPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "Start_fixDesignatedPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.IntermediatePoint_fixDesignatedPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "IntermediatePoint_fixDesignatedPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.End_fixDesignatedPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "End_fixDesignatedPoint", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.DirectionFinderPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.AircraftLocator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "AircraftLocator", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.ElevatedPointPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ElevatedPoint", inst.ElevatedPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointType](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "Location", inst, func() []*aixmfeatures.RadioCommunicationChannelTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelTimeSliceType]() }, func(owner *aixmfeatures.RadioCommunicationChannelTimeSliceType) *[]*aixmfeatures.ElevatedPointPropertyType { return &owner.Location }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTimeSliceTypes {
				if src.Position == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitTimeSliceType", "Position", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.ElevatedPointType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetBasicFieldtoForm("SrsName", inst.SrsName, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Pos", inst.Pos, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.DirectPositionType](), probe.formStage)
		StageSetAssociationFieldToForm("HorizontalAccuracy", inst.HorizontalAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Elevation", inst.Elevation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), probe.formStage)
		StageSetAssociationFieldToForm("GeoidUndulation", inst.GeoidUndulation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceSignedType](), probe.formStage)
		StageSetAssociationFieldToForm("VerticalDatum", inst.VerticalDatum, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeVerticalDatumType](), probe.formStage)
		StageSetAssociationFieldToForm("VerticalAccuracy", inst.VerticalAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_1 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_1]() }, "aixmfeatures.A_extension_1", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevatedPointPropertyTypes {
				if src.ElevatedPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevatedPointPropertyType", "ElevatedPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PointPropertyTypes {
				if src.ElevatedPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PointPropertyType", "ElevatedPoint", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.FireFightingServiceTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("FireFightingServiceTimeSlice", inst.FireFightingServiceTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.FireFightingServiceTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FireFightingServiceType", "TimeSlice", inst, func() []*aixmfeatures.FireFightingServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceType]() }, func(owner *aixmfeatures.FireFightingServiceType) *[]*aixmfeatures.FireFightingServiceTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.FireFightingServiceTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightOperations", inst.FlightOperations, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFlightDestinationType](), probe.formStage)
		StageSetAssociationFieldToForm("Rank", inst.Rank, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFacilityRankingType](), probe.formStage)
		StageSetAssociationFieldToForm("CompliantICAO", inst.CompliantICAO, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("ServiceProvider", inst.ServiceProvider, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Call_sign", &inst.Call_sign, func() []*aixmfeatures.CallsignDetailPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailPropertyType]() }, "aixmfeatures.CallsignDetailPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("RadioCommunication", &inst.RadioCommunication, func() []*aixmfeatures.RadioCommunicationChannelPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelPropertyType]() }, "aixmfeatures.RadioCommunicationChannelPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("GroundCommunication", &inst.GroundCommunication, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.ServiceOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusPropertyType]() }, "aixmfeatures.ServiceOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("AirportHeliport", &inst.AirportHeliport, func() []*aixmfeatures.AirportHeliportPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportHeliportPropertyType]() }, "aixmfeatures.AirportHeliportPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Category", inst.Category, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFireFightingType](), probe.formStage)
		StageSetAssociationFieldToForm("Standard", inst.Standard, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAviationStandardsType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_16 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_16]() }, "aixmfeatures.A_extension_16", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTimeSlicePropertyTypes {
				if src.FireFightingServiceTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceTimeSlicePropertyType", "FireFightingServiceTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.FireFightingServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.FireFightingServiceTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceTimeSlicePropertyType]() }, "aixmfeatures.FireFightingServiceTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.FireFightingService == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "FireFightingService", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.FuelPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Fuel", inst.Fuel, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.FuelType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "FuelSupply", inst, func() []*aixmfeatures.AirportSuppliesServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceTimeSliceType) *[]*aixmfeatures.FuelPropertyType { return &owner.FuelSupply }, formGroup, probe)
	case *aixmfeatures.FuelType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Category", inst.Category, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFuelType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_17 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_17]() }, "aixmfeatures.A_extension_17", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FuelPropertyTypes {
				if src.Fuel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FuelPropertyType", "Fuel", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.GroundLightSystemPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "ActivatedGroundLighting", inst, func() []*aixmfeatures.PilotControlledLightingTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PilotControlledLightingTimeSliceType]() }, func(owner *aixmfeatures.PilotControlledLightingTimeSliceType) *[]*aixmfeatures.GroundLightSystemPropertyType { return &owner.ActivatedGroundLighting }, formGroup, probe)
	case *aixmfeatures.GroundTrafficControlServiceTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("GroundTrafficControlServiceTimeSlice", inst.GroundTrafficControlServiceTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.GroundTrafficControlServiceTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GroundTrafficControlServiceType", "TimeSlice", inst, func() []*aixmfeatures.GroundTrafficControlServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceType]() }, func(owner *aixmfeatures.GroundTrafficControlServiceType) *[]*aixmfeatures.GroundTrafficControlServiceTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.GroundTrafficControlServiceTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightOperations", inst.FlightOperations, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFlightDestinationType](), probe.formStage)
		StageSetAssociationFieldToForm("Rank", inst.Rank, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFacilityRankingType](), probe.formStage)
		StageSetAssociationFieldToForm("CompliantICAO", inst.CompliantICAO, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("ServiceProvider", inst.ServiceProvider, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Call_sign", &inst.Call_sign, func() []*aixmfeatures.CallsignDetailPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailPropertyType]() }, "aixmfeatures.CallsignDetailPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("RadioCommunication", &inst.RadioCommunication, func() []*aixmfeatures.RadioCommunicationChannelPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelPropertyType]() }, "aixmfeatures.RadioCommunicationChannelPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("GroundCommunication", &inst.GroundCommunication, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.ServiceOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusPropertyType]() }, "aixmfeatures.ServiceOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("RadarAssisted", inst.RadarAssisted, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("DataLinkEnabled", inst.DataLinkEnabled, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("DataLinkChannel", inst.DataLinkChannel, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCommunicationChannelType](), probe.formStage)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeServiceGroundControlType](), probe.formStage)
		StageSetAssociationFieldToForm("ClientAirport", inst.ClientAirport, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_18 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_18]() }, "aixmfeatures.A_extension_18", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSlicePropertyTypes {
				if src.GroundTrafficControlServiceTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSlicePropertyType", "GroundTrafficControlServiceTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.GroundTrafficControlServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.GroundTrafficControlServiceTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceTimeSlicePropertyType]() }, "aixmfeatures.GroundTrafficControlServiceTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.GroundTrafficControlService == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "GroundTrafficControlService", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.HoldingPatternPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "ClientHolding", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*aixmfeatures.HoldingPatternPropertyType { return &owner.ClientHolding }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "ClientHolding", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.HoldingPatternPropertyType { return &owner.ClientHolding }, formGroup, probe)
	case *aixmfeatures.InformationServiceTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("InformationServiceTimeSlice", inst.InformationServiceTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.InformationServiceTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceType", "TimeSlice", inst, func() []*aixmfeatures.InformationServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceType]() }, func(owner *aixmfeatures.InformationServiceType) *[]*aixmfeatures.InformationServiceTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.InformationServiceTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightOperations", inst.FlightOperations, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFlightDestinationType](), probe.formStage)
		StageSetAssociationFieldToForm("Rank", inst.Rank, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFacilityRankingType](), probe.formStage)
		StageSetAssociationFieldToForm("CompliantICAO", inst.CompliantICAO, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("ServiceProvider", inst.ServiceProvider, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Call_sign", &inst.Call_sign, func() []*aixmfeatures.CallsignDetailPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailPropertyType]() }, "aixmfeatures.CallsignDetailPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("RadioCommunication", &inst.RadioCommunication, func() []*aixmfeatures.RadioCommunicationChannelPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelPropertyType]() }, "aixmfeatures.RadioCommunicationChannelPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("GroundCommunication", &inst.GroundCommunication, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.ServiceOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusPropertyType]() }, "aixmfeatures.ServiceOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeServiceInformationType](), probe.formStage)
		StageSetAssociationFieldToForm("Voice", inst.Voice, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("DataLink", inst.DataLink, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Recorded", inst.Recorded, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationSliceToForm("NavaidBroadcast", &inst.NavaidBroadcast, func() []*aixmfeatures.VORPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORPropertyType]() }, "aixmfeatures.VORPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientAirspace", &inst.ClientAirspace, func() []*aixmfeatures.AirspacePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirspacePropertyType]() }, "aixmfeatures.AirspacePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientAirport", &inst.ClientAirport, func() []*aixmfeatures.AirportHeliportPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportHeliportPropertyType]() }, "aixmfeatures.AirportHeliportPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientRoute", &inst.ClientRoute, func() []*aixmfeatures.RoutePortionPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RoutePortionPropertyType]() }, "aixmfeatures.RoutePortionPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientProcedure", &inst.ClientProcedure, func() []*aixmfeatures.ProcedurePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedurePropertyType]() }, "aixmfeatures.ProcedurePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientHolding", &inst.ClientHolding, func() []*aixmfeatures.HoldingPatternPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingPatternPropertyType]() }, "aixmfeatures.HoldingPatternPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientAerialRefuelling", &inst.ClientAerialRefuelling, func() []*aixmfeatures.AerialRefuellingPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AerialRefuellingPropertyType]() }, "aixmfeatures.AerialRefuellingPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_19 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_19]() }, "aixmfeatures.A_extension_19", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSlicePropertyTypes {
				if src.InformationServiceTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSlicePropertyType", "InformationServiceTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.InformationServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.InformationServiceTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSlicePropertyType]() }, "aixmfeatures.InformationServiceTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.InformationService == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "InformationService", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.LightActivationPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("LightActivation", inst.LightActivation, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.LightActivationType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "ControlledLightIntensity", inst, func() []*aixmfeatures.PilotControlledLightingTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PilotControlledLightingTimeSliceType]() }, func(owner *aixmfeatures.PilotControlledLightingTimeSliceType) *[]*aixmfeatures.LightActivationPropertyType { return &owner.ControlledLightIntensity }, formGroup, probe)
	case *aixmfeatures.LightActivationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Clicks", inst.Clicks, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.NoNumberType](), probe.formStage)
		StageSetAssociationFieldToForm("IntensityLevel", inst.IntensityLevel, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeLightIntensityType](), probe.formStage)
		StageSetAssociationFieldToForm("Activation", inst.Activation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeSystemActivationType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension]() }, "aixmfeatures.A_extension", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LightActivationPropertyTypes {
				if src.LightActivation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LightActivationPropertyType", "LightActivation", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.LinguisticNotePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("LinguisticNote", inst.LinguisticNote, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.LinguisticNoteType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NoteType", "TranslatedNote", inst, func() []*aixmfeatures.NoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NoteType]() }, func(owner *aixmfeatures.NoteType) *[]*aixmfeatures.LinguisticNotePropertyType { return &owner.TranslatedNote }, formGroup, probe)
	case *aixmfeatures.LinguisticNoteType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNoteType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_2 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_2]() }, "aixmfeatures.A_extension_2", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LinguisticNotePropertyTypes {
				if src.LinguisticNote == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LinguisticNotePropertyType", "LinguisticNote", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.NavaidPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.Start_navaidSystem == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "Start_navaidSystem", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.IntermediatePoint_navaidSystem == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "IntermediatePoint_navaidSystem", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.End_navaidSystem == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "End_navaidSystem", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.NitrogenPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Nitrogen", inst.Nitrogen, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NitrogenType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "NitrogenSupply", inst, func() []*aixmfeatures.AirportSuppliesServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceTimeSliceType) *[]*aixmfeatures.NitrogenPropertyType { return &owner.NitrogenSupply }, formGroup, probe)
	case *aixmfeatures.NitrogenType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNitrogenType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_20 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_20]() }, "aixmfeatures.A_extension_20", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NitrogenPropertyTypes {
				if src.Nitrogen == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NitrogenPropertyType", "Nitrogen", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.NotePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NoteType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "Annotation", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "Annotation", inst, func() []*aixmfeatures.AirTrafficManagementServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficManagementServiceTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "Annotation", inst, func() []*aixmfeatures.AircraftGroundServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceTimeSliceType]() }, func(owner *aixmfeatures.AircraftGroundServiceTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "Annotation", inst, func() []*aixmfeatures.AirportClearanceServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportClearanceServiceTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "Annotation", inst, func() []*aixmfeatures.AirportSuppliesServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CallsignDetailType", "Annotation", inst, func() []*aixmfeatures.CallsignDetailType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailType]() }, func(owner *aixmfeatures.CallsignDetailType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ContactInformationType", "Annotation", inst, func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevatedPointType", "Annotation", inst, func() []*aixmfeatures.ElevatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedPointType]() }, func(owner *aixmfeatures.ElevatedPointType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FireFightingServiceTimeSliceType", "Annotation", inst, func() []*aixmfeatures.FireFightingServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceTimeSliceType]() }, func(owner *aixmfeatures.FireFightingServiceTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FuelType", "Annotation", inst, func() []*aixmfeatures.FuelType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FuelType]() }, func(owner *aixmfeatures.FuelType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "Annotation", inst, func() []*aixmfeatures.GroundTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.GroundTrafficControlServiceTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "Annotation", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LightActivationType", "Annotation", inst, func() []*aixmfeatures.LightActivationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LightActivationType]() }, func(owner *aixmfeatures.LightActivationType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NitrogenType", "Annotation", inst, func() []*aixmfeatures.NitrogenType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NitrogenType]() }, func(owner *aixmfeatures.NitrogenType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OilType", "Annotation", inst, func() []*aixmfeatures.OilType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OilType]() }, func(owner *aixmfeatures.OilType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OnlineContactType", "Annotation", inst, func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OrganisationAuthorityAssociationType", "Annotation", inst, func() []*aixmfeatures.OrganisationAuthorityAssociationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityAssociationType]() }, func(owner *aixmfeatures.OrganisationAuthorityAssociationType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OrganisationAuthorityTimeSliceType", "Annotation", inst, func() []*aixmfeatures.OrganisationAuthorityTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityTimeSliceType]() }, func(owner *aixmfeatures.OrganisationAuthorityTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OxygenType", "Annotation", inst, func() []*aixmfeatures.OxygenType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OxygenType]() }, func(owner *aixmfeatures.OxygenType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PassengerServiceTimeSliceType", "Annotation", inst, func() []*aixmfeatures.PassengerServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceTimeSliceType]() }, func(owner *aixmfeatures.PassengerServiceTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "Annotation", inst, func() []*aixmfeatures.PilotControlledLightingTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PilotControlledLightingTimeSliceType]() }, func(owner *aixmfeatures.PilotControlledLightingTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PointType", "Annotation", inst, func() []*aixmfeatures.PointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PointType]() }, func(owner *aixmfeatures.PointType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PostalAddressType", "Annotation", inst, func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "Annotation", inst, func() []*aixmfeatures.RadioCommunicationChannelTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelTimeSliceType]() }, func(owner *aixmfeatures.RadioCommunicationChannelTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadioCommunicationOperationalStatusType", "Annotation", inst, func() []*aixmfeatures.RadioCommunicationOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationOperationalStatusType]() }, func(owner *aixmfeatures.RadioCommunicationOperationalStatusType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RoutePortionType", "Annotation", inst, func() []*aixmfeatures.RoutePortionType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RoutePortionType]() }, func(owner *aixmfeatures.RoutePortionType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "Annotation", inst, func() []*aixmfeatures.SearchRescueServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceTimeSliceType]() }, func(owner *aixmfeatures.SearchRescueServiceTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ServiceOperationalStatusType", "Annotation", inst, func() []*aixmfeatures.ServiceOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusType]() }, func(owner *aixmfeatures.ServiceOperationalStatusType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialDateTimeSliceType", "Annotation", inst, func() []*aixmfeatures.SpecialDateTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialDateTimeSliceType]() }, func(owner *aixmfeatures.SpecialDateTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelColumnTimeSliceType", "Annotation", inst, func() []*aixmfeatures.StandardLevelColumnTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelColumnTimeSliceType]() }, func(owner *aixmfeatures.StandardLevelColumnTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "Annotation", inst, func() []*aixmfeatures.StandardLevelSectorTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelSectorTimeSliceType]() }, func(owner *aixmfeatures.StandardLevelSectorTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelTableTimeSliceType", "Annotation", inst, func() []*aixmfeatures.StandardLevelTableTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelTableTimeSliceType]() }, func(owner *aixmfeatures.StandardLevelTableTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelType", "Annotation", inst, func() []*aixmfeatures.StandardLevelType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelType]() }, func(owner *aixmfeatures.StandardLevelType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TelephoneContactType", "Annotation", inst, func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TimesheetType", "Annotation", inst, func() []*aixmfeatures.TimesheetType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetType]() }, func(owner *aixmfeatures.TimesheetType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitAvailabilityType", "Annotation", inst, func() []*aixmfeatures.UnitAvailabilityType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitAvailabilityType]() }, func(owner *aixmfeatures.UnitAvailabilityType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitDependencyType", "Annotation", inst, func() []*aixmfeatures.UnitDependencyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitDependencyType]() }, func(owner *aixmfeatures.UnitDependencyType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitTimeSliceType", "Annotation", inst, func() []*aixmfeatures.UnitTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitTimeSliceType]() }, func(owner *aixmfeatures.UnitTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)
	case *aixmfeatures.NoteType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("PropertyName", inst.PropertyName, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextPropertyNameType](), probe.formStage)
		StageSetAssociationFieldToForm("Purpose", inst.Purpose, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNotePurposeType](), probe.formStage)
		StageSetAssociationSliceToForm("TranslatedNote", &inst.TranslatedNote, func() []*aixmfeatures.LinguisticNotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LinguisticNotePropertyType]() }, "aixmfeatures.LinguisticNotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_3 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_3]() }, "aixmfeatures.A_extension_3", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NotePropertyTypes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NotePropertyType", "Note", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.OilPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Oil", inst.Oil, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OilType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "OilSupply", inst, func() []*aixmfeatures.AirportSuppliesServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceTimeSliceType) *[]*aixmfeatures.OilPropertyType { return &owner.OilSupply }, formGroup, probe)
	case *aixmfeatures.OilType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Category", inst.Category, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeOilType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_21 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_21]() }, "aixmfeatures.A_extension_21", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OilPropertyTypes {
				if src.Oil == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OilPropertyType", "Oil", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.OnlineContactPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("OnlineContact", inst.OnlineContact, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OnlineContactType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ContactInformationType", "NetworkNode", inst, func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*aixmfeatures.OnlineContactPropertyType { return &owner.NetworkNode }, formGroup, probe)
	case *aixmfeatures.OnlineContactType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationSliceToForm("TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, "aixmfeatures.TimesheetPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, "aixmfeatures.OrganisationAuthorityPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Network", inst.Network, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTelecomNetworkType](), probe.formStage)
		StageSetAssociationFieldToForm("Linkage", inst.Linkage, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextAddressType](), probe.formStage)
		StageSetAssociationFieldToForm("Protocol", inst.Protocol, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), probe.formStage)
		StageSetAssociationFieldToForm("EMail", inst.EMail, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextAddressType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_30 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_30]() }, "aixmfeatures.A_extension_30", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OnlineContactPropertyTypes {
				if src.OnlineContact == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OnlineContactPropertyType", "OnlineContact", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.OrganisationAuthorityAssociationPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("OrganisationAuthorityAssociation", inst.OrganisationAuthorityAssociation, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OrganisationAuthorityAssociationType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OrganisationAuthorityTimeSliceType", "RelatedOrganisationAuthority", inst, func() []*aixmfeatures.OrganisationAuthorityTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityTimeSliceType]() }, func(owner *aixmfeatures.OrganisationAuthorityTimeSliceType) *[]*aixmfeatures.OrganisationAuthorityAssociationPropertyType { return &owner.RelatedOrganisationAuthority }, formGroup, probe)
	case *aixmfeatures.OrganisationAuthorityAssociationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeOrganisationHierarchyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("TheOrganisationAuthority", inst.TheOrganisationAuthority, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OrganisationAuthorityPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_5 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_5]() }, "aixmfeatures.A_extension_5", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityAssociationPropertyTypes {
				if src.OrganisationAuthorityAssociation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityAssociationPropertyType", "OrganisationAuthorityAssociation", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.OrganisationAuthorityPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OnlineContactType", "SpecialDateAuthority", inst, func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityAssociationTypes {
				if src.TheOrganisationAuthority == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityAssociationType", "TheOrganisationAuthority", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("aixmfeatures.PostalAddressType", "SpecialDateAuthority", inst, func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadioCommunicationOperationalStatusType", "SpecialDateAuthority", inst, func() []*aixmfeatures.RadioCommunicationOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationOperationalStatusType]() }, func(owner *aixmfeatures.RadioCommunicationOperationalStatusType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ServiceOperationalStatusType", "SpecialDateAuthority", inst, func() []*aixmfeatures.ServiceOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusType]() }, func(owner *aixmfeatures.ServiceOperationalStatusType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialDateTimeSliceTypes {
				if src.Authority == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialDateTimeSliceType", "Authority", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("aixmfeatures.TelephoneContactType", "SpecialDateAuthority", inst, func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitAvailabilityType", "SpecialDateAuthority", inst, func() []*aixmfeatures.UnitAvailabilityType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitAvailabilityType]() }, func(owner *aixmfeatures.UnitAvailabilityType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTimeSliceTypes {
				if src.OwnerOrganisation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitTimeSliceType", "OwnerOrganisation", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.OrganisationAuthorityTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("OrganisationAuthorityTimeSlice", inst.OrganisationAuthorityTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OrganisationAuthorityTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OrganisationAuthorityType", "TimeSlice", inst, func() []*aixmfeatures.OrganisationAuthorityType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityType]() }, func(owner *aixmfeatures.OrganisationAuthorityType) *[]*aixmfeatures.OrganisationAuthorityTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.OrganisationAuthorityTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeOrganisationDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeOrganisationType](), probe.formStage)
		StageSetAssociationFieldToForm("Military", inst.Military, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeMilitaryOperationsType](), probe.formStage)
		StageSetAssociationSliceToForm("Contact", &inst.Contact, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("RelatedOrganisationAuthority", &inst.RelatedOrganisationAuthority, func() []*aixmfeatures.OrganisationAuthorityAssociationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityAssociationPropertyType]() }, "aixmfeatures.OrganisationAuthorityAssociationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_4 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_4]() }, "aixmfeatures.A_extension_4", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityTimeSlicePropertyTypes {
				if src.OrganisationAuthorityTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityTimeSlicePropertyType", "OrganisationAuthorityTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.OrganisationAuthorityType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.OrganisationAuthorityTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityTimeSlicePropertyType]() }, "aixmfeatures.OrganisationAuthorityTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.OrganisationAuthority == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "OrganisationAuthority", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.OxygenPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Oxygen", inst.Oxygen, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OxygenType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "OxygenSupply", inst, func() []*aixmfeatures.AirportSuppliesServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceTimeSliceType) *[]*aixmfeatures.OxygenPropertyType { return &owner.OxygenSupply }, formGroup, probe)
	case *aixmfeatures.OxygenType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeOxygenType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_22 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_22]() }, "aixmfeatures.A_extension_22", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OxygenPropertyTypes {
				if src.Oxygen == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OxygenPropertyType", "Oxygen", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.PassengerServiceTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("PassengerServiceTimeSlice", inst.PassengerServiceTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PassengerServiceTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PassengerServiceType", "TimeSlice", inst, func() []*aixmfeatures.PassengerServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceType]() }, func(owner *aixmfeatures.PassengerServiceType) *[]*aixmfeatures.PassengerServiceTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.PassengerServiceTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightOperations", inst.FlightOperations, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFlightDestinationType](), probe.formStage)
		StageSetAssociationFieldToForm("Rank", inst.Rank, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFacilityRankingType](), probe.formStage)
		StageSetAssociationFieldToForm("CompliantICAO", inst.CompliantICAO, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("ServiceProvider", inst.ServiceProvider, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Call_sign", &inst.Call_sign, func() []*aixmfeatures.CallsignDetailPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailPropertyType]() }, "aixmfeatures.CallsignDetailPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("RadioCommunication", &inst.RadioCommunication, func() []*aixmfeatures.RadioCommunicationChannelPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelPropertyType]() }, "aixmfeatures.RadioCommunicationChannelPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("GroundCommunication", &inst.GroundCommunication, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.ServiceOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusPropertyType]() }, "aixmfeatures.ServiceOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("AirportHeliport", &inst.AirportHeliport, func() []*aixmfeatures.AirportHeliportPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportHeliportPropertyType]() }, "aixmfeatures.AirportHeliportPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodePassengerServiceType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_23 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_23]() }, "aixmfeatures.A_extension_23", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTimeSlicePropertyTypes {
				if src.PassengerServiceTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceTimeSlicePropertyType", "PassengerServiceTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.PassengerServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.PassengerServiceTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceTimeSlicePropertyType]() }, "aixmfeatures.PassengerServiceTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.PassengerService == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "PassengerService", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.PilotControlledLightingTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("PilotControlledLightingTimeSlice", inst.PilotControlledLightingTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PilotControlledLightingTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PilotControlledLightingType", "TimeSlice", inst, func() []*aixmfeatures.PilotControlledLightingType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PilotControlledLightingType]() }, func(owner *aixmfeatures.PilotControlledLightingType) *[]*aixmfeatures.PilotControlledLightingTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.PilotControlledLightingTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodePilotControlledLightingType](), probe.formStage)
		StageSetAssociationFieldToForm("Duration", inst.Duration, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDurationType](), probe.formStage)
		StageSetAssociationFieldToForm("IntensitySteps", inst.IntensitySteps, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.NoNumberType](), probe.formStage)
		StageSetAssociationFieldToForm("StandByIntensity", inst.StandByIntensity, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeIntensityStandByType](), probe.formStage)
		StageSetAssociationFieldToForm("RadioFrequency", inst.RadioFrequency, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), probe.formStage)
		StageSetAssociationFieldToForm("ActivationInstruction", inst.ActivationInstruction, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextInstructionType](), probe.formStage)
		StageSetAssociationSliceToForm("ControlledLightIntensity", &inst.ControlledLightIntensity, func() []*aixmfeatures.LightActivationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LightActivationPropertyType]() }, "aixmfeatures.LightActivationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ActivatedGroundLighting", &inst.ActivatedGroundLighting, func() []*aixmfeatures.GroundLightSystemPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundLightSystemPropertyType]() }, "aixmfeatures.GroundLightSystemPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_24 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_24]() }, "aixmfeatures.A_extension_24", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTimeSlicePropertyTypes {
				if src.PilotControlledLightingTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingTimeSlicePropertyType", "PilotControlledLightingTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.PilotControlledLightingType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.PilotControlledLightingTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PilotControlledLightingTimeSlicePropertyType]() }, "aixmfeatures.PilotControlledLightingTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.PilotControlledLighting == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "PilotControlledLighting", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.PointPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Point", inst.Point, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointType](), probe.formStage)
		StageSetAssociationFieldToForm("ElevatedPoint", inst.ElevatedPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointType](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.Start_position == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "Start_position", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.IntermediatePoint_position == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "IntermediatePoint_position", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.End_position == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "End_position", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.PointType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetBasicFieldtoForm("SrsName", inst.SrsName, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Pos", inst.Pos, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.DirectPositionType](), probe.formStage)
		StageSetAssociationFieldToForm("HorizontalAccuracy", inst.HorizontalAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PointPropertyTypes {
				if src.Point == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PointPropertyType", "Point", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.PostalAddressPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("PostalAddress", inst.PostalAddress, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PostalAddressType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ContactInformationType", "Address", inst, func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*aixmfeatures.PostalAddressPropertyType { return &owner.Address }, formGroup, probe)
	case *aixmfeatures.PostalAddressType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationSliceToForm("TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, "aixmfeatures.TimesheetPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, "aixmfeatures.OrganisationAuthorityPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("DeliveryPoint", inst.DeliveryPoint, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextAddressType](), probe.formStage)
		StageSetAssociationFieldToForm("City", inst.City, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), probe.formStage)
		StageSetAssociationFieldToForm("AdministrativeArea", inst.AdministrativeArea, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), probe.formStage)
		StageSetAssociationFieldToForm("PostalCode", inst.PostalCode, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), probe.formStage)
		StageSetAssociationFieldToForm("Country", inst.Country, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_31 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_31]() }, "aixmfeatures.A_extension_31", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PostalAddressPropertyTypes {
				if src.PostalAddress == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PostalAddressPropertyType", "PostalAddress", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.ProcedurePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "ClientProcedure", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*aixmfeatures.ProcedurePropertyType { return &owner.ClientProcedure }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "ClientProcedure", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.ProcedurePropertyType { return &owner.ClientProcedure }, formGroup, probe)
	case *aixmfeatures.RadioCommunicationChannelPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "RadioCommunication", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*aixmfeatures.RadioCommunicationChannelPropertyType { return &owner.RadioCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "RadioCommunication", inst, func() []*aixmfeatures.AirTrafficManagementServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficManagementServiceTimeSliceType) *[]*aixmfeatures.RadioCommunicationChannelPropertyType { return &owner.RadioCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "RadioCommunication", inst, func() []*aixmfeatures.AircraftGroundServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceTimeSliceType]() }, func(owner *aixmfeatures.AircraftGroundServiceTimeSliceType) *[]*aixmfeatures.RadioCommunicationChannelPropertyType { return &owner.RadioCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "RadioCommunication", inst, func() []*aixmfeatures.AirportClearanceServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportClearanceServiceTimeSliceType) *[]*aixmfeatures.RadioCommunicationChannelPropertyType { return &owner.RadioCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "RadioCommunication", inst, func() []*aixmfeatures.AirportSuppliesServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceTimeSliceType) *[]*aixmfeatures.RadioCommunicationChannelPropertyType { return &owner.RadioCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FireFightingServiceTimeSliceType", "RadioCommunication", inst, func() []*aixmfeatures.FireFightingServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceTimeSliceType]() }, func(owner *aixmfeatures.FireFightingServiceTimeSliceType) *[]*aixmfeatures.RadioCommunicationChannelPropertyType { return &owner.RadioCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "RadioCommunication", inst, func() []*aixmfeatures.GroundTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.GroundTrafficControlServiceTimeSliceType) *[]*aixmfeatures.RadioCommunicationChannelPropertyType { return &owner.RadioCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "RadioCommunication", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.RadioCommunicationChannelPropertyType { return &owner.RadioCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PassengerServiceTimeSliceType", "RadioCommunication", inst, func() []*aixmfeatures.PassengerServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceTimeSliceType]() }, func(owner *aixmfeatures.PassengerServiceTimeSliceType) *[]*aixmfeatures.RadioCommunicationChannelPropertyType { return &owner.RadioCommunication }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "RadioCommunication", inst, func() []*aixmfeatures.SearchRescueServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceTimeSliceType]() }, func(owner *aixmfeatures.SearchRescueServiceTimeSliceType) *[]*aixmfeatures.RadioCommunicationChannelPropertyType { return &owner.RadioCommunication }, formGroup, probe)
	case *aixmfeatures.RadioCommunicationChannelTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("RadioCommunicationChannelTimeSlice", inst.RadioCommunicationChannelTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RadioCommunicationChannelTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadioCommunicationChannelType", "TimeSlice", inst, func() []*aixmfeatures.RadioCommunicationChannelType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelType]() }, func(owner *aixmfeatures.RadioCommunicationChannelType) *[]*aixmfeatures.RadioCommunicationChannelTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.RadioCommunicationChannelTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Mode", inst.Mode, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCommunicationModeType](), probe.formStage)
		StageSetAssociationFieldToForm("Rank", inst.Rank, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFacilityRankingType](), probe.formStage)
		StageSetAssociationFieldToForm("FrequencyTransmission", inst.FrequencyTransmission, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), probe.formStage)
		StageSetAssociationFieldToForm("FrequencyReception", inst.FrequencyReception, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), probe.formStage)
		StageSetAssociationFieldToForm("Channel", inst.Channel, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCommunicationChannelType](), probe.formStage)
		StageSetAssociationFieldToForm("Logon", inst.Logon, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionType", inst.EmissionType, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("SelectiveCall", inst.SelectiveCall, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("TrafficDirection", inst.TrafficDirection, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCommunicationDirectionType](), probe.formStage)
		StageSetAssociationSliceToForm("Location", &inst.Location, func() []*aixmfeatures.ElevatedPointPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedPointPropertyType]() }, "aixmfeatures.ElevatedPointPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.RadioCommunicationOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationOperationalStatusPropertyType]() }, "aixmfeatures.RadioCommunicationOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_25 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_25]() }, "aixmfeatures.A_extension_25", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSlicePropertyTypes {
				if src.RadioCommunicationChannelTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSlicePropertyType", "RadioCommunicationChannelTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.RadioCommunicationChannelType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.RadioCommunicationChannelTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelTimeSlicePropertyType]() }, "aixmfeatures.RadioCommunicationChannelTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.RadioCommunicationChannel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "RadioCommunicationChannel", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.RadioCommunicationOperationalStatusPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("RadioCommunicationOperationalStatus", inst.RadioCommunicationOperationalStatus, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RadioCommunicationOperationalStatusType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "Availability", inst, func() []*aixmfeatures.RadioCommunicationChannelTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelTimeSliceType]() }, func(owner *aixmfeatures.RadioCommunicationChannelTimeSliceType) *[]*aixmfeatures.RadioCommunicationOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)
	case *aixmfeatures.RadioCommunicationOperationalStatusType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationSliceToForm("TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, "aixmfeatures.TimesheetPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, "aixmfeatures.OrganisationAuthorityPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("OperationalStatus", inst.OperationalStatus, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStatusServiceType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_26 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_26]() }, "aixmfeatures.A_extension_26", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationOperationalStatusPropertyTypes {
				if src.RadioCommunicationOperationalStatus == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationOperationalStatusPropertyType", "RadioCommunicationOperationalStatus", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.RoutePortionPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("RoutePortion", inst.RoutePortion, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RoutePortionType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "ClientRoute", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*aixmfeatures.RoutePortionPropertyType { return &owner.ClientRoute }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "ClientRoute", inst, func() []*aixmfeatures.AirTrafficManagementServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficManagementServiceTimeSliceType) *[]*aixmfeatures.RoutePortionPropertyType { return &owner.ClientRoute }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "ClientRoute", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.RoutePortionPropertyType { return &owner.ClientRoute }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "ClientRoute", inst, func() []*aixmfeatures.SearchRescueServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceTimeSliceType]() }, func(owner *aixmfeatures.SearchRescueServiceTimeSliceType) *[]*aixmfeatures.RoutePortionPropertyType { return &owner.ClientRoute }, formGroup, probe)
	case *aixmfeatures.RoutePortionType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Start_fixDesignatedPoint", inst.Start_fixDesignatedPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Start_navaidSystem", inst.Start_navaidSystem, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Start_position", inst.Start_position, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Start_runwayPoint", inst.Start_runwayPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RunwayCentrelinePointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Start_aimingPoint", inst.Start_aimingPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TouchDownLiftOffPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Start_airportReferencePoint", inst.Start_airportReferencePoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("IntermediatePoint_fixDesignatedPoint", inst.IntermediatePoint_fixDesignatedPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("IntermediatePoint_navaidSystem", inst.IntermediatePoint_navaidSystem, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("IntermediatePoint_position", inst.IntermediatePoint_position, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("IntermediatePoint_runwayPoint", inst.IntermediatePoint_runwayPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RunwayCentrelinePointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("IntermediatePoint_aimingPoint", inst.IntermediatePoint_aimingPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TouchDownLiftOffPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("IntermediatePoint_airportReferencePoint", inst.IntermediatePoint_airportReferencePoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("ReferencedRoute", inst.ReferencedRoute, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RoutePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("End_fixDesignatedPoint", inst.End_fixDesignatedPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("End_navaidSystem", inst.End_navaidSystem, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("End_position", inst.End_position, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("End_runwayPoint", inst.End_runwayPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RunwayCentrelinePointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("End_aimingPoint", inst.End_aimingPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TouchDownLiftOffPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("End_airportReferencePoint", inst.End_airportReferencePoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_9 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_9]() }, "aixmfeatures.A_extension_9", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionPropertyTypes {
				if src.RoutePortion == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionPropertyType", "RoutePortion", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.RoutePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.ReferencedRoute == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "ReferencedRoute", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.RunwayCentrelinePointPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.Start_runwayPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "Start_runwayPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.IntermediatePoint_runwayPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "IntermediatePoint_runwayPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.End_runwayPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "End_runwayPoint", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SearchRescueServiceTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("SearchRescueServiceTimeSlice", inst.SearchRescueServiceTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SearchRescueServiceTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SearchRescueServiceType", "TimeSlice", inst, func() []*aixmfeatures.SearchRescueServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceType]() }, func(owner *aixmfeatures.SearchRescueServiceType) *[]*aixmfeatures.SearchRescueServiceTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.SearchRescueServiceTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightOperations", inst.FlightOperations, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFlightDestinationType](), probe.formStage)
		StageSetAssociationFieldToForm("Rank", inst.Rank, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFacilityRankingType](), probe.formStage)
		StageSetAssociationFieldToForm("CompliantICAO", inst.CompliantICAO, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("ServiceProvider", inst.ServiceProvider, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Call_sign", &inst.Call_sign, func() []*aixmfeatures.CallsignDetailPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailPropertyType]() }, "aixmfeatures.CallsignDetailPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("RadioCommunication", &inst.RadioCommunication, func() []*aixmfeatures.RadioCommunicationChannelPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelPropertyType]() }, "aixmfeatures.RadioCommunicationChannelPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("GroundCommunication", &inst.GroundCommunication, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.ServiceOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusPropertyType]() }, "aixmfeatures.ServiceOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeServiceSARType](), probe.formStage)
		StageSetAssociationSliceToForm("ClientAirspace", &inst.ClientAirspace, func() []*aixmfeatures.AirspacePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirspacePropertyType]() }, "aixmfeatures.AirspacePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ClientRoute", &inst.ClientRoute, func() []*aixmfeatures.RoutePortionPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RoutePortionPropertyType]() }, "aixmfeatures.RoutePortionPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_27 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_27]() }, "aixmfeatures.A_extension_27", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTimeSlicePropertyTypes {
				if src.SearchRescueServiceTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceTimeSlicePropertyType", "SearchRescueServiceTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SearchRescueServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.SearchRescueServiceTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceTimeSlicePropertyType]() }, "aixmfeatures.SearchRescueServiceTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.SearchRescueService == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "SearchRescueService", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.ServiceOperationalStatusPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ServiceOperationalStatus", inst.ServiceOperationalStatus, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ServiceOperationalStatusType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "Availability", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*aixmfeatures.ServiceOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "Availability", inst, func() []*aixmfeatures.AirTrafficManagementServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficManagementServiceTimeSliceType) *[]*aixmfeatures.ServiceOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "Availability", inst, func() []*aixmfeatures.AircraftGroundServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceTimeSliceType]() }, func(owner *aixmfeatures.AircraftGroundServiceTimeSliceType) *[]*aixmfeatures.ServiceOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "Availability", inst, func() []*aixmfeatures.AirportClearanceServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportClearanceServiceTimeSliceType) *[]*aixmfeatures.ServiceOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "Availability", inst, func() []*aixmfeatures.AirportSuppliesServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceTimeSliceType) *[]*aixmfeatures.ServiceOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FireFightingServiceTimeSliceType", "Availability", inst, func() []*aixmfeatures.FireFightingServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceTimeSliceType]() }, func(owner *aixmfeatures.FireFightingServiceTimeSliceType) *[]*aixmfeatures.ServiceOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "Availability", inst, func() []*aixmfeatures.GroundTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.GroundTrafficControlServiceTimeSliceType) *[]*aixmfeatures.ServiceOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "Availability", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.ServiceOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PassengerServiceTimeSliceType", "Availability", inst, func() []*aixmfeatures.PassengerServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceTimeSliceType]() }, func(owner *aixmfeatures.PassengerServiceTimeSliceType) *[]*aixmfeatures.ServiceOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "Availability", inst, func() []*aixmfeatures.SearchRescueServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceTimeSliceType]() }, func(owner *aixmfeatures.SearchRescueServiceTimeSliceType) *[]*aixmfeatures.ServiceOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)
	case *aixmfeatures.ServiceOperationalStatusType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationSliceToForm("TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, "aixmfeatures.TimesheetPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, "aixmfeatures.OrganisationAuthorityPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("OperationalStatus", inst.OperationalStatus, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStatusServiceType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_28 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_28]() }, "aixmfeatures.A_extension_28", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ServiceOperationalStatusPropertyTypes {
				if src.ServiceOperationalStatus == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ServiceOperationalStatusPropertyType", "ServiceOperationalStatus", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SpecialDateTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("SpecialDateTimeSlice", inst.SpecialDateTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialDateTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialDateType", "TimeSlice", inst, func() []*aixmfeatures.SpecialDateType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialDateType]() }, func(owner *aixmfeatures.SpecialDateType) *[]*aixmfeatures.SpecialDateTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.SpecialDateTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeSpecialDateType](), probe.formStage)
		StageSetAssociationFieldToForm("DateDay", inst.DateDay, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateMonthDayType](), probe.formStage)
		StageSetAssociationFieldToForm("DateYear", inst.DateYear, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Authority", inst.Authority, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OrganisationAuthorityPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_33 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_33]() }, "aixmfeatures.A_extension_33", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialDateTimeSlicePropertyTypes {
				if src.SpecialDateTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialDateTimeSlicePropertyType", "SpecialDateTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SpecialDateType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.SpecialDateTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialDateTimeSlicePropertyType]() }, "aixmfeatures.SpecialDateTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.SpecialDate == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "SpecialDate", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.StandardLevelColumnPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTimeSliceTypes {
				if src.ApplicableLevelColumn == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "ApplicableLevelColumn", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.StandardLevelColumnTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("StandardLevelColumnTimeSlice", inst.StandardLevelColumnTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.StandardLevelColumnTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelColumnType", "TimeSlice", inst, func() []*aixmfeatures.StandardLevelColumnType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelColumnType]() }, func(owner *aixmfeatures.StandardLevelColumnType) *[]*aixmfeatures.StandardLevelColumnTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.StandardLevelColumnTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Series", inst.Series, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeLevelSeriesType](), probe.formStage)
		StageSetBasicFieldtoForm("UnitOfMeasurement", inst.UnitOfMeasurement, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Separation", inst.Separation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRVSMType](), probe.formStage)
		StageSetAssociationSliceToForm("Level", &inst.Level, func() []*aixmfeatures.StandardLevelPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelPropertyType]() }, "aixmfeatures.StandardLevelPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("LevelTable", inst.LevelTable, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.StandardLevelTablePropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_36 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_36]() }, "aixmfeatures.A_extension_36", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelColumnTimeSlicePropertyTypes {
				if src.StandardLevelColumnTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelColumnTimeSlicePropertyType", "StandardLevelColumnTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.StandardLevelColumnType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.StandardLevelColumnTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelColumnTimeSlicePropertyType]() }, "aixmfeatures.StandardLevelColumnTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.StandardLevelColumn == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "StandardLevelColumn", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.StandardLevelPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("StandardLevel", inst.StandardLevel, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.StandardLevelType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelColumnTimeSliceType", "Level", inst, func() []*aixmfeatures.StandardLevelColumnTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelColumnTimeSliceType]() }, func(owner *aixmfeatures.StandardLevelColumnTimeSliceType) *[]*aixmfeatures.StandardLevelPropertyType { return &owner.Level }, formGroup, probe)
	case *aixmfeatures.StandardLevelSectorTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("StandardLevelSectorTimeSlice", inst.StandardLevelSectorTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.StandardLevelSectorTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelSectorType", "TimeSlice", inst, func() []*aixmfeatures.StandardLevelSectorType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelSectorType]() }, func(owner *aixmfeatures.StandardLevelSectorType) *[]*aixmfeatures.StandardLevelSectorTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.StandardLevelSectorTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightRule", inst.FlightRule, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeFlightRuleType](), probe.formStage)
		StageSetAssociationFieldToForm("FromTrack", inst.FromTrack, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("ToTrack", inst.ToTrack, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("AngleType", inst.AngleType, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNorthReferenceType](), probe.formStage)
		StageSetAssociationSliceToForm("ApplicableAirspace", &inst.ApplicableAirspace, func() []*aixmfeatures.AirspacePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirspacePropertyType]() }, "aixmfeatures.AirspacePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("ApplicableLevelColumn", inst.ApplicableLevelColumn, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.StandardLevelColumnPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_37 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_37]() }, "aixmfeatures.A_extension_37", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTimeSlicePropertyTypes {
				if src.StandardLevelSectorTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorTimeSlicePropertyType", "StandardLevelSectorTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.StandardLevelSectorType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.StandardLevelSectorTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelSectorTimeSlicePropertyType]() }, "aixmfeatures.StandardLevelSectorTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.StandardLevelSector == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "StandardLevelSector", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.StandardLevelTablePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelColumnTimeSliceTypes {
				if src.LevelTable == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelColumnTimeSliceType", "LevelTable", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.StandardLevelTableTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("StandardLevelTableTimeSlice", inst.StandardLevelTableTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.StandardLevelTableTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelTableType", "TimeSlice", inst, func() []*aixmfeatures.StandardLevelTableType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelTableType]() }, func(owner *aixmfeatures.StandardLevelTableType) *[]*aixmfeatures.StandardLevelTableTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.StandardLevelTableTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("StandardICAO", inst.StandardICAO, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_38 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_38]() }, "aixmfeatures.A_extension_38", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelTableTimeSlicePropertyTypes {
				if src.StandardLevelTableTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelTableTimeSlicePropertyType", "StandardLevelTableTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.StandardLevelTableType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.StandardLevelTableTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelTableTimeSlicePropertyType]() }, "aixmfeatures.StandardLevelTableTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.StandardLevelTable == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "StandardLevelTable", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.StandardLevelType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("VerticalDistance", inst.VerticalDistance, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_35 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_35]() }, "aixmfeatures.A_extension_35", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.StandardLevel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "StandardLevel", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelPropertyTypes {
				if src.StandardLevel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelPropertyType", "StandardLevel", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.TelephoneContactPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TelephoneContact", inst.TelephoneContact, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TelephoneContactType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ContactInformationType", "PhoneFax", inst, func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*aixmfeatures.TelephoneContactPropertyType { return &owner.PhoneFax }, formGroup, probe)
	case *aixmfeatures.TelephoneContactType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationSliceToForm("TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, "aixmfeatures.TimesheetPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, "aixmfeatures.OrganisationAuthorityPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Voice", inst.Voice, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextPhoneType](), probe.formStage)
		StageSetAssociationFieldToForm("Facsimile", inst.Facsimile, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextPhoneType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_32 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_32]() }, "aixmfeatures.A_extension_32", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TelephoneContactPropertyTypes {
				if src.TelephoneContact == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TelephoneContactPropertyType", "TelephoneContact", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.TimesheetPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Timesheet", inst.Timesheet, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TimesheetType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OnlineContactType", "TimeInterval", inst, func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PostalAddressType", "TimeInterval", inst, func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadioCommunicationOperationalStatusType", "TimeInterval", inst, func() []*aixmfeatures.RadioCommunicationOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationOperationalStatusType]() }, func(owner *aixmfeatures.RadioCommunicationOperationalStatusType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ServiceOperationalStatusType", "TimeInterval", inst, func() []*aixmfeatures.ServiceOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusType]() }, func(owner *aixmfeatures.ServiceOperationalStatusType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TelephoneContactType", "TimeInterval", inst, func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitAvailabilityType", "TimeInterval", inst, func() []*aixmfeatures.UnitAvailabilityType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitAvailabilityType]() }, func(owner *aixmfeatures.UnitAvailabilityType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formGroup, probe)
	case *aixmfeatures.TimesheetType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("TimeReference", inst.TimeReference, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTimeReferenceType](), probe.formStage)
		StageSetAssociationFieldToForm("StartDate", inst.StartDate, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateMonthDayType](), probe.formStage)
		StageSetAssociationFieldToForm("EndDate", inst.EndDate, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateMonthDayType](), probe.formStage)
		StageSetAssociationFieldToForm("Day", inst.Day, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDayType](), probe.formStage)
		StageSetAssociationFieldToForm("DayTil", inst.DayTil, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDayType](), probe.formStage)
		StageSetAssociationFieldToForm("StartTime", inst.StartTime, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TimeType](), probe.formStage)
		StageSetAssociationFieldToForm("StartEvent", inst.StartEvent, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTimeEventType](), probe.formStage)
		StageSetAssociationFieldToForm("StartTimeRelativeEvent", inst.StartTimeRelativeEvent, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDurationType](), probe.formStage)
		StageSetAssociationFieldToForm("StartEventInterpretation", inst.StartEventInterpretation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTimeEventCombinationType](), probe.formStage)
		StageSetAssociationFieldToForm("EndTime", inst.EndTime, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TimeType](), probe.formStage)
		StageSetAssociationFieldToForm("EndEvent", inst.EndEvent, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTimeEventType](), probe.formStage)
		StageSetAssociationFieldToForm("EndTimeRelativeEvent", inst.EndTimeRelativeEvent, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDurationType](), probe.formStage)
		StageSetAssociationFieldToForm("EndEventInterpretation", inst.EndEventInterpretation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTimeEventCombinationType](), probe.formStage)
		StageSetAssociationFieldToForm("DaylightSavingAdjust", inst.DaylightSavingAdjust, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Excluded", inst.Excluded, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_34 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_34]() }, "aixmfeatures.A_extension_34", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetPropertyTypes {
				if src.Timesheet == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetPropertyType", "Timesheet", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.TouchDownLiftOffPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.Start_aimingPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "Start_aimingPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.IntermediatePoint_aimingPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "IntermediatePoint_aimingPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.End_aimingPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "End_aimingPoint", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.UnitAvailabilityPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("UnitAvailability", inst.UnitAvailability, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitAvailabilityType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitTimeSliceType", "Availability", inst, func() []*aixmfeatures.UnitTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitTimeSliceType]() }, func(owner *aixmfeatures.UnitTimeSliceType) *[]*aixmfeatures.UnitAvailabilityPropertyType { return &owner.Availability }, formGroup, probe)
	case *aixmfeatures.UnitAvailabilityType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationSliceToForm("TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, "aixmfeatures.TimesheetPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, "aixmfeatures.OrganisationAuthorityPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("OperationalStatus", inst.OperationalStatus, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStatusOperationsType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_7 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_7]() }, "aixmfeatures.A_extension_7", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitAvailabilityPropertyTypes {
				if src.UnitAvailability == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitAvailabilityPropertyType", "UnitAvailability", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.UnitDependencyPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("UnitDependency", inst.UnitDependency, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitDependencyType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitTimeSliceType", "RelatedUnit", inst, func() []*aixmfeatures.UnitTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitTimeSliceType]() }, func(owner *aixmfeatures.UnitTimeSliceType) *[]*aixmfeatures.UnitDependencyPropertyType { return &owner.RelatedUnit }, formGroup, probe)
	case *aixmfeatures.UnitDependencyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeUnitDependencyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("TheUnit", inst.TheUnit, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_8 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_8]() }, "aixmfeatures.A_extension_8", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitDependencyPropertyTypes {
				if src.UnitDependency == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitDependencyPropertyType", "UnitDependency", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.UnitPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.ServiceProvider == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "ServiceProvider", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTimeSliceTypes {
				if src.ServiceProvider == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "ServiceProvider", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTimeSliceTypes {
				if src.ServiceProvider == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "ServiceProvider", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTimeSliceTypes {
				if src.ServiceProvider == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "ServiceProvider", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTimeSliceTypes {
				if src.ServiceProvider == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "ServiceProvider", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTimeSliceTypes {
				if src.ServiceProvider == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceTimeSliceType", "ServiceProvider", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.ServiceProvider == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "ServiceProvider", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.ServiceProvider == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "ServiceProvider", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTimeSliceTypes {
				if src.ServiceProvider == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceTimeSliceType", "ServiceProvider", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTimeSliceTypes {
				if src.ServiceProvider == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "ServiceProvider", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitDependencyTypes {
				if src.TheUnit == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitDependencyType", "TheUnit", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.UnitTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("UnitTimeSlice", inst.UnitTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitType", "TimeSlice", inst, func() []*aixmfeatures.UnitType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitType]() }, func(owner *aixmfeatures.UnitType) *[]*aixmfeatures.UnitTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.UnitTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("Interpretation", inst.Interpretation, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeUnitType](), probe.formStage)
		StageSetAssociationFieldToForm("CompliantICAO", inst.CompliantICAO, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeOrganisationDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("Military", inst.Military, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeMilitaryOperationsType](), probe.formStage)
		StageSetAssociationFieldToForm("Position", inst.Position, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("AirportLocation", inst.AirportLocation, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("OwnerOrganisation", inst.OwnerOrganisation, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OrganisationAuthorityPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Contact", &inst.Contact, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("RelatedUnit", &inst.RelatedUnit, func() []*aixmfeatures.UnitDependencyPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitDependencyPropertyType]() }, "aixmfeatures.UnitDependencyPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.UnitAvailabilityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitAvailabilityPropertyType]() }, "aixmfeatures.UnitAvailabilityPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_6 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_6]() }, "aixmfeatures.A_extension_6", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTimeSlicePropertyTypes {
				if src.UnitTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitTimeSlicePropertyType", "UnitTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.UnitType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.UnitTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitTimeSlicePropertyType]() }, "aixmfeatures.UnitTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.Unit == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "Unit", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.VORPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "NavaidBroadcast", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*aixmfeatures.VORPropertyType { return &owner.NavaidBroadcast }, formGroup, probe)
	case *aixmdatatypes.CodeAircraftGroundServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeAviationStandardsType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTimeSliceTypes {
				if src.Standard == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceTimeSliceType", "Standard", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeCommunicationChannelType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.DataLinkChannel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "DataLinkChannel", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.DataLinkChannel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "DataLinkChannel", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.Channel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "Channel", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeCommunicationDirectionType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.TrafficDirection == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "TrafficDirection", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeCommunicationModeType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.Mode == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "Mode", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeDayType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.Day == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "Day", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.DayTil == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "DayTil", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeFacilityRankingType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.Rank == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "Rank", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTimeSliceTypes {
				if src.Rank == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "Rank", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTimeSliceTypes {
				if src.Rank == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "Rank", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTimeSliceTypes {
				if src.Rank == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "Rank", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTimeSliceTypes {
				if src.Rank == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "Rank", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTimeSliceTypes {
				if src.Rank == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceTimeSliceType", "Rank", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.Rank == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "Rank", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.Rank == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "Rank", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTimeSliceTypes {
				if src.Rank == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceTimeSliceType", "Rank", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.Rank == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "Rank", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTimeSliceTypes {
				if src.Rank == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "Rank", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeFireFightingType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTimeSliceTypes {
				if src.Category == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceTimeSliceType", "Category", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeFlightDestinationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.FlightOperations == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "FlightOperations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTimeSliceTypes {
				if src.FlightOperations == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "FlightOperations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTimeSliceTypes {
				if src.FlightOperations == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "FlightOperations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTimeSliceTypes {
				if src.FlightOperations == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "FlightOperations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTimeSliceTypes {
				if src.FlightOperations == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "FlightOperations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTimeSliceTypes {
				if src.FlightOperations == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceTimeSliceType", "FlightOperations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.FlightOperations == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "FlightOperations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.FlightOperations == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "FlightOperations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTimeSliceTypes {
				if src.FlightOperations == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceTimeSliceType", "FlightOperations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTimeSliceTypes {
				if src.FlightOperations == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "FlightOperations", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeFlightRuleType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTimeSliceTypes {
				if src.FlightRule == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "FlightRule", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeFuelType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FuelTypes {
				if src.Category == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FuelType", "Category", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeIntensityStandByType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTimeSliceTypes {
				if src.StandByIntensity == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "StandByIntensity", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeLanguageType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CallsignDetailTypes {
				if src.Language == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CallsignDetailType", "Language", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeLevelSeriesType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelColumnTimeSliceTypes {
				if src.Series == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelColumnTimeSliceType", "Series", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeLevelTableDesignatorType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)
	case *aixmdatatypes.CodeLightIntensityType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LightActivationTypes {
				if src.IntensityLevel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LightActivationType", "IntensityLevel", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeMilitaryOperationsType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityTimeSliceTypes {
				if src.Military == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityTimeSliceType", "Military", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTimeSliceTypes {
				if src.Military == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitTimeSliceType", "Military", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeNitrogenType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NitrogenTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NitrogenType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeNorthReferenceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTimeSliceTypes {
				if src.AngleType == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "AngleType", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeNotePurposeType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NoteTypes {
				if src.Purpose == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NoteType", "Purpose", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeOilType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OilTypes {
				if src.Category == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OilType", "Category", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeOrganisationDesignatorType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeOrganisationHierarchyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityAssociationTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityAssociationType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeOrganisationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeOxygenType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OxygenTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OxygenType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodePassengerServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodePilotControlledLightingType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeRVSMType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelColumnTimeSliceTypes {
				if src.Separation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelColumnTimeSliceType", "Separation", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeRadioEmissionType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.EmissionType == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "EmissionType", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeServiceATCType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeServiceATFMType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeServiceGroundControlType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeServiceInformationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeServiceSARType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeSpecialDateType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialDateTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialDateTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeStatusOperationsType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitAvailabilityTypes {
				if src.OperationalStatus == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitAvailabilityType", "OperationalStatus", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeStatusServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationOperationalStatusTypes {
				if src.OperationalStatus == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationOperationalStatusType", "OperationalStatus", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ServiceOperationalStatusTypes {
				if src.OperationalStatus == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ServiceOperationalStatusType", "OperationalStatus", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeSystemActivationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LightActivationTypes {
				if src.Activation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LightActivationType", "Activation", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeTelecomNetworkType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OnlineContactTypes {
				if src.Network == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OnlineContactType", "Network", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeTimeEventCombinationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.StartEventInterpretation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "StartEventInterpretation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.EndEventInterpretation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "EndEventInterpretation", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeTimeEventType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.StartEvent == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "StartEvent", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.EndEvent == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "EndEvent", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeTimeReferenceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.TimeReference == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "TimeReference", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeUnitDependencyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitDependencyTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitDependencyType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeUnitType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeVerticalDatumType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevatedPointTypes {
				if src.VerticalDatum == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevatedPointType", "VerticalDatum", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeYesNoType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.CompliantICAO == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "CompliantICAO", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.RadarAssisted == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "RadarAssisted", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.DataLinkEnabled == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "DataLinkEnabled", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTimeSliceTypes {
				if src.CompliantICAO == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "CompliantICAO", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTimeSliceTypes {
				if src.CompliantICAO == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "CompliantICAO", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTimeSliceTypes {
				if src.CompliantICAO == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "CompliantICAO", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTimeSliceTypes {
				if src.CompliantICAO == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "CompliantICAO", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTimeSliceTypes {
				if src.CompliantICAO == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceTimeSliceType", "CompliantICAO", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.CompliantICAO == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "CompliantICAO", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.RadarAssisted == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "RadarAssisted", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.DataLinkEnabled == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "DataLinkEnabled", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.CompliantICAO == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "CompliantICAO", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.Voice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "Voice", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.DataLink == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "DataLink", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.Recorded == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "Recorded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTimeSliceTypes {
				if src.CompliantICAO == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceTimeSliceType", "CompliantICAO", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.SelectiveCall == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "SelectiveCall", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTimeSliceTypes {
				if src.CompliantICAO == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "CompliantICAO", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelTableTimeSliceTypes {
				if src.StandardICAO == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelTableTimeSliceType", "StandardICAO", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.DaylightSavingAdjust == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "DaylightSavingAdjust", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.Excluded == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "Excluded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTimeSliceTypes {
				if src.CompliantICAO == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitTimeSliceType", "CompliantICAO", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.DateMonthDayType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialDateTimeSliceTypes {
				if src.DateDay == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialDateTimeSliceType", "DateDay", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.StartDate == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "StartDate", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.EndDate == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "EndDate", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.DateYearType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialDateTimeSliceTypes {
				if src.DateYear == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialDateTimeSliceType", "DateYear", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.NoNumberType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LightActivationTypes {
				if src.Clicks == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LightActivationType", "Clicks", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTimeSliceTypes {
				if src.IntensitySteps == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "IntensitySteps", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.TextAddressType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OnlineContactTypes {
				if src.Linkage == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OnlineContactType", "Linkage", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OnlineContactTypes {
				if src.EMail == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OnlineContactType", "EMail", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PostalAddressTypes {
				if src.DeliveryPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PostalAddressType", "DeliveryPoint", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.TextDesignatorType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.Logon == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "Logon", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.TextInstructionType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTimeSliceTypes {
				if src.SnowPlan == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "SnowPlan", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTimeSliceTypes {
				if src.ActivationInstruction == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "ActivationInstruction", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.TextNameType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CallsignDetailTypes {
				if src.CallSign == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CallsignDetailType", "CallSign", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ContactInformationTypes {
				if src.Title == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ContactInformationType", "Title", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OnlineContactTypes {
				if src.Protocol == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OnlineContactType", "Protocol", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PostalAddressTypes {
				if src.City == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PostalAddressType", "City", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PostalAddressTypes {
				if src.AdministrativeArea == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PostalAddressType", "AdministrativeArea", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PostalAddressTypes {
				if src.PostalCode == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PostalAddressType", "PostalCode", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PostalAddressTypes {
				if src.Country == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PostalAddressType", "Country", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.TextNoteType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Lang", inst.Lang, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LinguisticNoteTypes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LinguisticNoteType", "Note", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.TextPhoneType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TelephoneContactTypes {
				if src.Voice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TelephoneContactType", "Voice", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TelephoneContactTypes {
				if src.Facsimile == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TelephoneContactType", "Facsimile", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.TextPropertyNameType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NoteTypes {
				if src.PropertyName == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NoteType", "PropertyName", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.TimeType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.StartTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "StartTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.EndTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "EndTime", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.ValBearingType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTimeSliceTypes {
				if src.FromTrack == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "FromTrack", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTimeSliceTypes {
				if src.ToTrack == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "ToTrack", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.ValDistanceSignedType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Uom", inst.Uom, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevatedPointTypes {
				if src.GeoidUndulation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevatedPointType", "GeoidUndulation", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.ValDistanceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Uom", inst.Uom, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevatedPointTypes {
				if src.HorizontalAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevatedPointType", "HorizontalAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevatedPointTypes {
				if src.VerticalAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevatedPointType", "VerticalAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PointTypes {
				if src.HorizontalAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PointType", "HorizontalAccuracy", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.ValDistanceVerticalType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Uom", inst.Uom, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevatedPointTypes {
				if src.Elevation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevatedPointType", "Elevation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelTypes {
				if src.VerticalDistance == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelType", "VerticalDistance", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.ValDurationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Uom", inst.Uom, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTimeSliceTypes {
				if src.Duration == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "Duration", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.StartTimeRelativeEvent == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "StartTimeRelativeEvent", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.EndTimeRelativeEvent == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "EndTimeRelativeEvent", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.ValFrequencyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Uom", inst.Uom, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTimeSliceTypes {
				if src.RadioFrequency == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "RadioFrequency", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.FrequencyTransmission == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "FrequencyTransmission", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.FrequencyReception == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "FrequencyReception", refNames, formGroup, probe.formStage)
		}
	case *aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
	case *aixmabstractgmlobjecttypes.AbstractAIXMFeatureType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
	case *aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("MessageMetadata", inst.MessageMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.MessageMetadataPropertyType](), probe.formStage)
	case *aixmabstractgmlobjecttypes.AbstractAIXMMessageType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("MessageMetadata", inst.MessageMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.MessageMetadataPropertyType](), probe.formStage)
		StageSetBasicFieldtoForm("AggregationType", inst.AggregationType, probe.formStage, formGroup)
	case *aixmabstractgmlobjecttypes.AbstractAIXMObjectType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
	case *aixmabstractgmlobjecttypes.AbstractAIXMPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
	case *aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceBaseType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
	case *aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
		StageSetEnumStringFieldToForm("Interpretation", inst.Interpretation, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("SequenceNumber", inst.SequenceNumber, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CorrectionNumber", inst.CorrectionNumber, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeSliceMetadata", inst.TimeSliceMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureLifetime", inst.FeatureLifetime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
	case *aixmabstractgmlobjecttypes.AbstractExtensionType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension", "AbstractLightActivationExtension", inst, func() []*aixmfeatures.A_extension { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension]() }, func(owner *aixmfeatures.A_extension) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractLightActivationExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_1", "AbstractElevatedPointExtension", inst, func() []*aixmfeatures.A_extension_1 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_1]() }, func(owner *aixmfeatures.A_extension_1) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractElevatedPointExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_10", "AbstractAircraftGroundServiceExtension", inst, func() []*aixmfeatures.A_extension_10 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_10]() }, func(owner *aixmfeatures.A_extension_10) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAircraftGroundServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_10", "AbstractAirportGroundServiceExtension", inst, func() []*aixmfeatures.A_extension_10 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_10]() }, func(owner *aixmfeatures.A_extension_10) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAirportGroundServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_10", "AbstractServiceExtension", inst, func() []*aixmfeatures.A_extension_10 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_10]() }, func(owner *aixmfeatures.A_extension_10) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_11", "AbstractAirportClearanceServiceExtension", inst, func() []*aixmfeatures.A_extension_11 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_11]() }, func(owner *aixmfeatures.A_extension_11) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAirportClearanceServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_11", "AbstractAirportGroundServiceExtension", inst, func() []*aixmfeatures.A_extension_11 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_11]() }, func(owner *aixmfeatures.A_extension_11) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAirportGroundServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_11", "AbstractServiceExtension", inst, func() []*aixmfeatures.A_extension_11 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_11]() }, func(owner *aixmfeatures.A_extension_11) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_12", "AbstractAirportSuppliesServiceExtension", inst, func() []*aixmfeatures.A_extension_12 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_12]() }, func(owner *aixmfeatures.A_extension_12) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAirportSuppliesServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_12", "AbstractAirportGroundServiceExtension", inst, func() []*aixmfeatures.A_extension_12 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_12]() }, func(owner *aixmfeatures.A_extension_12) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAirportGroundServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_12", "AbstractServiceExtension", inst, func() []*aixmfeatures.A_extension_12 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_12]() }, func(owner *aixmfeatures.A_extension_12) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_13", "AbstractAirTrafficControlServiceExtension", inst, func() []*aixmfeatures.A_extension_13 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_13]() }, func(owner *aixmfeatures.A_extension_13) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAirTrafficControlServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_13", "AbstractTrafficSeparationServiceExtension", inst, func() []*aixmfeatures.A_extension_13 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_13]() }, func(owner *aixmfeatures.A_extension_13) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractTrafficSeparationServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_13", "AbstractServiceExtension", inst, func() []*aixmfeatures.A_extension_13 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_13]() }, func(owner *aixmfeatures.A_extension_13) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_14", "AbstractAirTrafficManagementServiceExtension", inst, func() []*aixmfeatures.A_extension_14 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_14]() }, func(owner *aixmfeatures.A_extension_14) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAirTrafficManagementServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_14", "AbstractServiceExtension", inst, func() []*aixmfeatures.A_extension_14 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_14]() }, func(owner *aixmfeatures.A_extension_14) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_15", "AbstractCallsignDetailExtension", inst, func() []*aixmfeatures.A_extension_15 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_15]() }, func(owner *aixmfeatures.A_extension_15) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractCallsignDetailExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_16", "AbstractFireFightingServiceExtension", inst, func() []*aixmfeatures.A_extension_16 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_16]() }, func(owner *aixmfeatures.A_extension_16) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractFireFightingServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_16", "AbstractAirportGroundServiceExtension", inst, func() []*aixmfeatures.A_extension_16 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_16]() }, func(owner *aixmfeatures.A_extension_16) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAirportGroundServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_16", "AbstractServiceExtension", inst, func() []*aixmfeatures.A_extension_16 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_16]() }, func(owner *aixmfeatures.A_extension_16) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_17", "AbstractFuelExtension", inst, func() []*aixmfeatures.A_extension_17 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_17]() }, func(owner *aixmfeatures.A_extension_17) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractFuelExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_18", "AbstractGroundTrafficControlServiceExtension", inst, func() []*aixmfeatures.A_extension_18 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_18]() }, func(owner *aixmfeatures.A_extension_18) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractGroundTrafficControlServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_18", "AbstractTrafficSeparationServiceExtension", inst, func() []*aixmfeatures.A_extension_18 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_18]() }, func(owner *aixmfeatures.A_extension_18) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractTrafficSeparationServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_18", "AbstractServiceExtension", inst, func() []*aixmfeatures.A_extension_18 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_18]() }, func(owner *aixmfeatures.A_extension_18) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_19", "AbstractInformationServiceExtension", inst, func() []*aixmfeatures.A_extension_19 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_19]() }, func(owner *aixmfeatures.A_extension_19) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractInformationServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_19", "AbstractServiceExtension", inst, func() []*aixmfeatures.A_extension_19 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_19]() }, func(owner *aixmfeatures.A_extension_19) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_2", "AbstractLinguisticNoteExtension", inst, func() []*aixmfeatures.A_extension_2 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_2]() }, func(owner *aixmfeatures.A_extension_2) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractLinguisticNoteExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_20", "AbstractNitrogenExtension", inst, func() []*aixmfeatures.A_extension_20 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_20]() }, func(owner *aixmfeatures.A_extension_20) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNitrogenExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_21", "AbstractOilExtension", inst, func() []*aixmfeatures.A_extension_21 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_21]() }, func(owner *aixmfeatures.A_extension_21) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractOilExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_22", "AbstractOxygenExtension", inst, func() []*aixmfeatures.A_extension_22 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_22]() }, func(owner *aixmfeatures.A_extension_22) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractOxygenExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_23", "AbstractPassengerServiceExtension", inst, func() []*aixmfeatures.A_extension_23 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_23]() }, func(owner *aixmfeatures.A_extension_23) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPassengerServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_23", "AbstractAirportGroundServiceExtension", inst, func() []*aixmfeatures.A_extension_23 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_23]() }, func(owner *aixmfeatures.A_extension_23) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAirportGroundServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_23", "AbstractServiceExtension", inst, func() []*aixmfeatures.A_extension_23 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_23]() }, func(owner *aixmfeatures.A_extension_23) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_24", "AbstractPilotControlledLightingExtension", inst, func() []*aixmfeatures.A_extension_24 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_24]() }, func(owner *aixmfeatures.A_extension_24) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPilotControlledLightingExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_25", "AbstractRadioCommunicationChannelExtension", inst, func() []*aixmfeatures.A_extension_25 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_25]() }, func(owner *aixmfeatures.A_extension_25) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRadioCommunicationChannelExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_26", "AbstractPropertiesWithScheduleExtension", inst, func() []*aixmfeatures.A_extension_26 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_26]() }, func(owner *aixmfeatures.A_extension_26) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_26", "AbstractRadioCommunicationOperationalStatusExtension", inst, func() []*aixmfeatures.A_extension_26 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_26]() }, func(owner *aixmfeatures.A_extension_26) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRadioCommunicationOperationalStatusExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_27", "AbstractSearchRescueServiceExtension", inst, func() []*aixmfeatures.A_extension_27 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_27]() }, func(owner *aixmfeatures.A_extension_27) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSearchRescueServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_27", "AbstractServiceExtension", inst, func() []*aixmfeatures.A_extension_27 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_27]() }, func(owner *aixmfeatures.A_extension_27) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractServiceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_28", "AbstractPropertiesWithScheduleExtension", inst, func() []*aixmfeatures.A_extension_28 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_28]() }, func(owner *aixmfeatures.A_extension_28) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_28", "AbstractServiceOperationalStatusExtension", inst, func() []*aixmfeatures.A_extension_28 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_28]() }, func(owner *aixmfeatures.A_extension_28) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractServiceOperationalStatusExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_29", "AbstractContactInformationExtension", inst, func() []*aixmfeatures.A_extension_29 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_29]() }, func(owner *aixmfeatures.A_extension_29) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractContactInformationExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_3", "AbstractNoteExtension", inst, func() []*aixmfeatures.A_extension_3 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_3]() }, func(owner *aixmfeatures.A_extension_3) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNoteExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_30", "AbstractPropertiesWithScheduleExtension", inst, func() []*aixmfeatures.A_extension_30 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_30]() }, func(owner *aixmfeatures.A_extension_30) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_30", "AbstractOnlineContactExtension", inst, func() []*aixmfeatures.A_extension_30 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_30]() }, func(owner *aixmfeatures.A_extension_30) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractOnlineContactExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_31", "AbstractPropertiesWithScheduleExtension", inst, func() []*aixmfeatures.A_extension_31 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_31]() }, func(owner *aixmfeatures.A_extension_31) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_31", "AbstractPostalAddressExtension", inst, func() []*aixmfeatures.A_extension_31 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_31]() }, func(owner *aixmfeatures.A_extension_31) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPostalAddressExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_32", "AbstractPropertiesWithScheduleExtension", inst, func() []*aixmfeatures.A_extension_32 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_32]() }, func(owner *aixmfeatures.A_extension_32) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_32", "AbstractTelephoneContactExtension", inst, func() []*aixmfeatures.A_extension_32 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_32]() }, func(owner *aixmfeatures.A_extension_32) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractTelephoneContactExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_33", "AbstractSpecialDateExtension", inst, func() []*aixmfeatures.A_extension_33 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_33]() }, func(owner *aixmfeatures.A_extension_33) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSpecialDateExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_34", "AbstractTimesheetExtension", inst, func() []*aixmfeatures.A_extension_34 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_34]() }, func(owner *aixmfeatures.A_extension_34) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractTimesheetExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_35", "AbstractStandardLevelExtension", inst, func() []*aixmfeatures.A_extension_35 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_35]() }, func(owner *aixmfeatures.A_extension_35) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractStandardLevelExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_36", "AbstractStandardLevelColumnExtension", inst, func() []*aixmfeatures.A_extension_36 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_36]() }, func(owner *aixmfeatures.A_extension_36) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractStandardLevelColumnExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_37", "AbstractStandardLevelSectorExtension", inst, func() []*aixmfeatures.A_extension_37 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_37]() }, func(owner *aixmfeatures.A_extension_37) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractStandardLevelSectorExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_38", "AbstractStandardLevelTableExtension", inst, func() []*aixmfeatures.A_extension_38 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_38]() }, func(owner *aixmfeatures.A_extension_38) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractStandardLevelTableExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_4", "AbstractOrganisationAuthorityExtension", inst, func() []*aixmfeatures.A_extension_4 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_4]() }, func(owner *aixmfeatures.A_extension_4) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractOrganisationAuthorityExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_5", "AbstractOrganisationAuthorityAssociationExtension", inst, func() []*aixmfeatures.A_extension_5 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_5]() }, func(owner *aixmfeatures.A_extension_5) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractOrganisationAuthorityAssociationExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_6", "AbstractUnitExtension", inst, func() []*aixmfeatures.A_extension_6 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_6]() }, func(owner *aixmfeatures.A_extension_6) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractUnitExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_7", "AbstractPropertiesWithScheduleExtension", inst, func() []*aixmfeatures.A_extension_7 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_7]() }, func(owner *aixmfeatures.A_extension_7) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_7", "AbstractUnitAvailabilityExtension", inst, func() []*aixmfeatures.A_extension_7 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_7]() }, func(owner *aixmfeatures.A_extension_7) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractUnitAvailabilityExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_8", "AbstractUnitDependencyExtension", inst, func() []*aixmfeatures.A_extension_8 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_8]() }, func(owner *aixmfeatures.A_extension_8) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractUnitDependencyExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_9", "AbstractRoutePortionExtension", inst, func() []*aixmfeatures.A_extension_9 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_9]() }, func(owner *aixmfeatures.A_extension_9) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRoutePortionExtension }, formGroup, probe)
	case *aixmabstractgmlobjecttypes.FeatureMetadataPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractAirportGroundServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractAirportGroundServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractTrafficSeparationServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractTrafficSeparationServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialDateTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialDateType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelColumnTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelColumnType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelTableTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelTableType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMFeatureType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}
	case *aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialDateTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialDateTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelColumnTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelColumnTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelTableTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelTableTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}
	case *aixmabstractgmlobjecttypes.MessageMetadataPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AIXMBasicMessages {
				if src.MessageMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.AIXMBasicMessage", "MessageMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AIXMBasicMessageTypes {
				if src.MessageMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.AIXMBasicMessageType", "MessageMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseTypes {
				if src.MessageMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType", "MessageMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageTypes {
				if src.MessageMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMMessageType", "MessageMetadata", refNames, formGroup, probe.formStage)
		}
	case *gml.AbstractFeatureMemberType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
	case *gml.AbstractFeatureType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
	case *gml.AbstractGMLType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
	case *gml.AbstractGeometricPrimitiveType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetBasicFieldtoForm("SrsName", inst.SrsName, probe.formStage, formGroup)
	case *gml.AbstractGeometryType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetBasicFieldtoForm("SrsName", inst.SrsName, probe.formStage, formGroup)
	case *gml.AbstractMetadataPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
	case *gml.AbstractTimeGeometricPrimitiveType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetBasicFieldtoForm("Frame", inst.Frame, probe.formStage, formGroup)
	case *gml.AbstractTimeObjectType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
	case *gml.AbstractTimePrimitiveType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
	case *gml.AbstractTimeSliceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("ValidTime", inst.ValidTime, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), probe.formStage)
	case *gml.BoundingShapeType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Envelope", inst.Envelope, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.EnvelopeType](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AIXMBasicMessages {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.AIXMBasicMessage", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AIXMBasicMessageTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.AIXMBasicMessageType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractAirportGroundServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractAirportGroundServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractTrafficSeparationServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractTrafficSeparationServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialDateTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialDateType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelColumnTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelColumnType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelTableTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelTableType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureBaseTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMFeatureType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMMessageType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.AbstractFeatureTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.AbstractFeatureType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.DynamicFeatureTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.DynamicFeatureType", "BoundedBy", refNames, formGroup, probe.formStage)
		}
	case *gml.CodeType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CodeSpace", inst.CodeSpace, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.AIXMBasicMessage", "NameXSD", inst, func() []*models.AIXMBasicMessage { return probe.stageOfInterest.GetInstancesByOrder[*models.AIXMBasicMessage]() }, func(owner *models.AIXMBasicMessage) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.AIXMBasicMessageType", "NameXSD", inst, func() []*models.AIXMBasicMessageType { return probe.stageOfInterest.GetInstancesByOrder[*models.AIXMBasicMessageType]() }, func(owner *models.AIXMBasicMessageType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AbstractAirportGroundServiceType", "NameXSD", inst, func() []*aixmfeatures.AbstractAirportGroundServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractAirportGroundServiceType]() }, func(owner *aixmfeatures.AbstractAirportGroundServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AbstractPropertiesWithScheduleType", "NameXSD", inst, func() []*aixmfeatures.AbstractPropertiesWithScheduleType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractPropertiesWithScheduleType]() }, func(owner *aixmfeatures.AbstractPropertiesWithScheduleType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AbstractServiceType", "NameXSD", inst, func() []*aixmfeatures.AbstractServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractServiceType]() }, func(owner *aixmfeatures.AbstractServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AbstractTrafficSeparationServiceType", "NameXSD", inst, func() []*aixmfeatures.AbstractTrafficSeparationServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractTrafficSeparationServiceType]() }, func(owner *aixmfeatures.AbstractTrafficSeparationServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.AirTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficControlServiceType", "NameXSD", inst, func() []*aixmfeatures.AirTrafficControlServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceType]() }, func(owner *aixmfeatures.AirTrafficControlServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.AirTrafficManagementServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSliceType]() }, func(owner *aixmfeatures.AirTrafficManagementServiceTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirTrafficManagementServiceType", "NameXSD", inst, func() []*aixmfeatures.AirTrafficManagementServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceType]() }, func(owner *aixmfeatures.AirTrafficManagementServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.AircraftGroundServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceTimeSliceType]() }, func(owner *aixmfeatures.AircraftGroundServiceTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AircraftGroundServiceType", "NameXSD", inst, func() []*aixmfeatures.AircraftGroundServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceType]() }, func(owner *aixmfeatures.AircraftGroundServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.AirportClearanceServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportClearanceServiceTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportClearanceServiceType", "NameXSD", inst, func() []*aixmfeatures.AirportClearanceServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceType]() }, func(owner *aixmfeatures.AirportClearanceServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.AirportSuppliesServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AirportSuppliesServiceType", "NameXSD", inst, func() []*aixmfeatures.AirportSuppliesServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceType]() }, func(owner *aixmfeatures.AirportSuppliesServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CallsignDetailType", "NameXSD", inst, func() []*aixmfeatures.CallsignDetailType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailType]() }, func(owner *aixmfeatures.CallsignDetailType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ContactInformationType", "NameXSD", inst, func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevatedPointType", "NameXSD", inst, func() []*aixmfeatures.ElevatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedPointType]() }, func(owner *aixmfeatures.ElevatedPointType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FireFightingServiceTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.FireFightingServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceTimeSliceType]() }, func(owner *aixmfeatures.FireFightingServiceTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FireFightingServiceType", "NameXSD", inst, func() []*aixmfeatures.FireFightingServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceType]() }, func(owner *aixmfeatures.FireFightingServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.FuelType", "NameXSD", inst, func() []*aixmfeatures.FuelType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FuelType]() }, func(owner *aixmfeatures.FuelType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.GroundTrafficControlServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceTimeSliceType]() }, func(owner *aixmfeatures.GroundTrafficControlServiceTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GroundTrafficControlServiceType", "NameXSD", inst, func() []*aixmfeatures.GroundTrafficControlServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceType]() }, func(owner *aixmfeatures.GroundTrafficControlServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.InformationServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() }, func(owner *aixmfeatures.InformationServiceTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.InformationServiceType", "NameXSD", inst, func() []*aixmfeatures.InformationServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceType]() }, func(owner *aixmfeatures.InformationServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LightActivationType", "NameXSD", inst, func() []*aixmfeatures.LightActivationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LightActivationType]() }, func(owner *aixmfeatures.LightActivationType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LinguisticNoteType", "NameXSD", inst, func() []*aixmfeatures.LinguisticNoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LinguisticNoteType]() }, func(owner *aixmfeatures.LinguisticNoteType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NitrogenType", "NameXSD", inst, func() []*aixmfeatures.NitrogenType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NitrogenType]() }, func(owner *aixmfeatures.NitrogenType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NoteType", "NameXSD", inst, func() []*aixmfeatures.NoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NoteType]() }, func(owner *aixmfeatures.NoteType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OilType", "NameXSD", inst, func() []*aixmfeatures.OilType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OilType]() }, func(owner *aixmfeatures.OilType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OnlineContactType", "NameXSD", inst, func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OrganisationAuthorityAssociationType", "NameXSD", inst, func() []*aixmfeatures.OrganisationAuthorityAssociationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityAssociationType]() }, func(owner *aixmfeatures.OrganisationAuthorityAssociationType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OrganisationAuthorityTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.OrganisationAuthorityTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityTimeSliceType]() }, func(owner *aixmfeatures.OrganisationAuthorityTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OrganisationAuthorityType", "NameXSD", inst, func() []*aixmfeatures.OrganisationAuthorityType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityType]() }, func(owner *aixmfeatures.OrganisationAuthorityType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OxygenType", "NameXSD", inst, func() []*aixmfeatures.OxygenType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OxygenType]() }, func(owner *aixmfeatures.OxygenType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PassengerServiceTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.PassengerServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceTimeSliceType]() }, func(owner *aixmfeatures.PassengerServiceTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PassengerServiceType", "NameXSD", inst, func() []*aixmfeatures.PassengerServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceType]() }, func(owner *aixmfeatures.PassengerServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.PilotControlledLightingTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PilotControlledLightingTimeSliceType]() }, func(owner *aixmfeatures.PilotControlledLightingTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PilotControlledLightingType", "NameXSD", inst, func() []*aixmfeatures.PilotControlledLightingType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PilotControlledLightingType]() }, func(owner *aixmfeatures.PilotControlledLightingType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PointType", "NameXSD", inst, func() []*aixmfeatures.PointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PointType]() }, func(owner *aixmfeatures.PointType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PostalAddressType", "NameXSD", inst, func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.RadioCommunicationChannelTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelTimeSliceType]() }, func(owner *aixmfeatures.RadioCommunicationChannelTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadioCommunicationChannelType", "NameXSD", inst, func() []*aixmfeatures.RadioCommunicationChannelType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelType]() }, func(owner *aixmfeatures.RadioCommunicationChannelType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadioCommunicationOperationalStatusType", "NameXSD", inst, func() []*aixmfeatures.RadioCommunicationOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationOperationalStatusType]() }, func(owner *aixmfeatures.RadioCommunicationOperationalStatusType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RoutePortionType", "NameXSD", inst, func() []*aixmfeatures.RoutePortionType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RoutePortionType]() }, func(owner *aixmfeatures.RoutePortionType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.SearchRescueServiceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceTimeSliceType]() }, func(owner *aixmfeatures.SearchRescueServiceTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SearchRescueServiceType", "NameXSD", inst, func() []*aixmfeatures.SearchRescueServiceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceType]() }, func(owner *aixmfeatures.SearchRescueServiceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ServiceOperationalStatusType", "NameXSD", inst, func() []*aixmfeatures.ServiceOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusType]() }, func(owner *aixmfeatures.ServiceOperationalStatusType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialDateTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.SpecialDateTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialDateTimeSliceType]() }, func(owner *aixmfeatures.SpecialDateTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialDateType", "NameXSD", inst, func() []*aixmfeatures.SpecialDateType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialDateType]() }, func(owner *aixmfeatures.SpecialDateType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelColumnTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.StandardLevelColumnTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelColumnTimeSliceType]() }, func(owner *aixmfeatures.StandardLevelColumnTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelColumnType", "NameXSD", inst, func() []*aixmfeatures.StandardLevelColumnType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelColumnType]() }, func(owner *aixmfeatures.StandardLevelColumnType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.StandardLevelSectorTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelSectorTimeSliceType]() }, func(owner *aixmfeatures.StandardLevelSectorTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelSectorType", "NameXSD", inst, func() []*aixmfeatures.StandardLevelSectorType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelSectorType]() }, func(owner *aixmfeatures.StandardLevelSectorType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelTableTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.StandardLevelTableTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelTableTimeSliceType]() }, func(owner *aixmfeatures.StandardLevelTableTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelTableType", "NameXSD", inst, func() []*aixmfeatures.StandardLevelTableType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelTableType]() }, func(owner *aixmfeatures.StandardLevelTableType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.StandardLevelType", "NameXSD", inst, func() []*aixmfeatures.StandardLevelType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelType]() }, func(owner *aixmfeatures.StandardLevelType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TelephoneContactType", "NameXSD", inst, func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TimesheetType", "NameXSD", inst, func() []*aixmfeatures.TimesheetType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetType]() }, func(owner *aixmfeatures.TimesheetType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitAvailabilityType", "NameXSD", inst, func() []*aixmfeatures.UnitAvailabilityType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitAvailabilityType]() }, func(owner *aixmfeatures.UnitAvailabilityType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitDependencyType", "NameXSD", inst, func() []*aixmfeatures.UnitDependencyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitDependencyType]() }, func(owner *aixmfeatures.UnitDependencyType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.UnitTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitTimeSliceType]() }, func(owner *aixmfeatures.UnitTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.UnitType", "NameXSD", inst, func() []*aixmfeatures.UnitType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitType]() }, func(owner *aixmfeatures.UnitType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType", "NameXSD", inst, func() []*aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType]() }, func(owner *aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmabstractgmlobjecttypes.AbstractAIXMFeatureType", "NameXSD", inst, func() []*aixmabstractgmlobjecttypes.AbstractAIXMFeatureType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMFeatureType]() }, func(owner *aixmabstractgmlobjecttypes.AbstractAIXMFeatureType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType", "NameXSD", inst, func() []*aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType]() }, func(owner *aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmabstractgmlobjecttypes.AbstractAIXMMessageType", "NameXSD", inst, func() []*aixmabstractgmlobjecttypes.AbstractAIXMMessageType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMMessageType]() }, func(owner *aixmabstractgmlobjecttypes.AbstractAIXMMessageType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType", "NameXSD", inst, func() []*aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType]() }, func(owner *aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmabstractgmlobjecttypes.AbstractExtensionType", "NameXSD", inst, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, func(owner *aixmabstractgmlobjecttypes.AbstractExtensionType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("gml.AbstractFeatureType", "NameXSD", inst, func() []*gml.AbstractFeatureType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractFeatureType]() }, func(owner *gml.AbstractFeatureType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("gml.AbstractGMLType", "NameXSD", inst, func() []*gml.AbstractGMLType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractGMLType]() }, func(owner *gml.AbstractGMLType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("gml.AbstractGeometricPrimitiveType", "NameXSD", inst, func() []*gml.AbstractGeometricPrimitiveType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractGeometricPrimitiveType]() }, func(owner *gml.AbstractGeometricPrimitiveType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("gml.AbstractGeometryType", "NameXSD", inst, func() []*gml.AbstractGeometryType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractGeometryType]() }, func(owner *gml.AbstractGeometryType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("gml.AbstractTimeGeometricPrimitiveType", "NameXSD", inst, func() []*gml.AbstractTimeGeometricPrimitiveType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractTimeGeometricPrimitiveType]() }, func(owner *gml.AbstractTimeGeometricPrimitiveType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("gml.AbstractTimeObjectType", "NameXSD", inst, func() []*gml.AbstractTimeObjectType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractTimeObjectType]() }, func(owner *gml.AbstractTimeObjectType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("gml.AbstractTimePrimitiveType", "NameXSD", inst, func() []*gml.AbstractTimePrimitiveType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractTimePrimitiveType]() }, func(owner *gml.AbstractTimePrimitiveType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("gml.AbstractTimeSliceType", "NameXSD", inst, func() []*gml.AbstractTimeSliceType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractTimeSliceType]() }, func(owner *gml.AbstractTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("gml.DynamicFeatureType", "NameXSD", inst, func() []*gml.DynamicFeatureType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.DynamicFeatureType]() }, func(owner *gml.DynamicFeatureType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("gml.PointType", "NameXSD", inst, func() []*gml.PointType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.PointType]() }, func(owner *gml.PointType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("gml.TimeInstantType", "NameXSD", inst, func() []*gml.TimeInstantType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.TimeInstantType]() }, func(owner *gml.TimeInstantType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("gml.TimePeriodType", "NameXSD", inst, func() []*gml.TimePeriodType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.TimePeriodType]() }, func(owner *gml.TimePeriodType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)
	case *gml.CodeWithAuthorityType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("CodeSpace", inst.CodeSpace, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AIXMBasicMessages {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.AIXMBasicMessage", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AIXMBasicMessageTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.AIXMBasicMessageType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractAirportGroundServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractAirportGroundServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractPropertiesWithScheduleTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractPropertiesWithScheduleType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractTrafficSeparationServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractTrafficSeparationServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CallsignDetailTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CallsignDetailType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ContactInformationTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ContactInformationType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevatedPointTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevatedPointType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FuelTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FuelType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LightActivationTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LightActivationType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LinguisticNoteTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LinguisticNoteType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NitrogenTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NitrogenType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NoteTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NoteType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OilTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OilType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OnlineContactTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OnlineContactType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityAssociationTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityAssociationType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OxygenTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OxygenType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PointTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PointType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PostalAddressTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PostalAddressType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationOperationalStatusTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationOperationalStatusType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RoutePortionTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RoutePortionType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ServiceOperationalStatusTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ServiceOperationalStatusType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialDateTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialDateTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialDateTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialDateType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelColumnTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelColumnTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelColumnTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelColumnType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelTableTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelTableTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelTableTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelTableType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TelephoneContactTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TelephoneContactType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TimesheetTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TimesheetType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitAvailabilityTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitAvailabilityType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitDependencyTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitDependencyType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureBaseTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMFeatureType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMMessageType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractExtensionTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractExtensionType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.AbstractFeatureTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.AbstractFeatureType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.AbstractGMLTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.AbstractGMLType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.AbstractGeometricPrimitiveTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.AbstractGeometricPrimitiveType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.AbstractGeometryTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.AbstractGeometryType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.AbstractTimeGeometricPrimitiveTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.AbstractTimeGeometricPrimitiveType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.AbstractTimeObjectTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.AbstractTimeObjectType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.AbstractTimePrimitiveTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.AbstractTimePrimitiveType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.AbstractTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.AbstractTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.DynamicFeatureTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.DynamicFeatureType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.PointTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.PointType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.TimeInstantTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.TimeInstantType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.TimePeriodTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.TimePeriodType", "Identifier", refNames, formGroup, probe.formStage)
		}
	case *gml.DirectPositionType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SrsName", inst.SrsName, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevatedPointTypes {
				if src.Pos == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevatedPointType", "Pos", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PointTypes {
				if src.Pos == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PointType", "Pos", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.EnvelopeTypes {
				if src.LowerCorner == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.EnvelopeType", "LowerCorner", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.EnvelopeTypes {
				if src.UpperCorner == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.EnvelopeType", "UpperCorner", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.PointTypes {
				if src.Pos == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.PointType", "Pos", refNames, formGroup, probe.formStage)
		}
	case *gml.DynamicFeatureType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
	case *gml.EnvelopeType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("SrsName", inst.SrsName, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("LowerCorner", inst.LowerCorner, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.DirectPositionType](), probe.formStage)
		StageSetAssociationFieldToForm("UpperCorner", inst.UpperCorner, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.DirectPositionType](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.BoundingShapeTypes {
				if src.Envelope == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.BoundingShapeType", "Envelope", refNames, formGroup, probe.formStage)
		}
	case *gml.PointType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetBasicFieldtoForm("SrsName", inst.SrsName, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Pos", inst.Pos, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.DirectPositionType](), probe.formStage)
	case *gml.TimeInstantType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetBasicFieldtoForm("Frame", inst.Frame, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimePosition", inst.TimePosition, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePositionType](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.TimePrimitivePropertyTypes {
				if src.TimeInstant == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.TimePrimitivePropertyType", "TimeInstant", refNames, formGroup, probe.formStage)
		}
	case *gml.TimePeriodType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetBasicFieldtoForm("Frame", inst.Frame, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("BeginPosition", inst.BeginPosition, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePositionType](), probe.formStage)
		StageSetAssociationFieldToForm("EndPosition", inst.EndPosition, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePositionType](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.TimePrimitivePropertyTypes {
				if src.TimePeriod == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.TimePrimitivePropertyType", "TimePeriod", refNames, formGroup, probe.formStage)
		}
	case *gml.TimePositionType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Frame", inst.Frame, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("IndeterminatePosition", inst.IndeterminatePosition, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.TimeInstantTypes {
				if src.TimePosition == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.TimeInstantType", "TimePosition", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.TimePeriodTypes {
				if src.BeginPosition == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.TimePeriodType", "BeginPosition", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.TimePeriodTypes {
				if src.EndPosition == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.TimePeriodType", "EndPosition", refNames, formGroup, probe.formStage)
		}
	case *gml.TimePrimitivePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Type_XSD", inst.Type_XSD, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Href", inst.Href, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Role", inst.Role, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Arcrole", inst.Arcrole, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Title", inst.Title, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Show", inst.Show, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Actuate", inst.Actuate, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TimeInstant", inst.TimeInstant, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimeInstantType](), probe.formStage)
		StageSetAssociationFieldToForm("TimePeriod", inst.TimePeriod, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePeriodType](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficControlServiceTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirTrafficManagementServiceTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirTrafficManagementServiceTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AircraftGroundServiceTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AircraftGroundServiceTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportClearanceServiceTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportClearanceServiceTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AirportSuppliesServiceTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AirportSuppliesServiceTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.FireFightingServiceTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.FireFightingServiceTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GroundTrafficControlServiceTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.InformationServiceTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.InformationServiceTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.OrganisationAuthorityTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.OrganisationAuthorityTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PassengerServiceTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PassengerServiceTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PilotControlledLightingTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PilotControlledLightingTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadioCommunicationChannelTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SearchRescueServiceTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SearchRescueServiceTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialDateTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialDateTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialDateTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialDateTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelColumnTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelColumnTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelColumnTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelColumnTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelSectorTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelSectorTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelTableTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelTableTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.StandardLevelTableTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.StandardLevelTableTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.UnitTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.UnitTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceBaseTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceBaseType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.GmlStage.AbstractTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("gml.AbstractTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}
	case *xlink.Xlink_SchemaElement:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
	default:
		_ = inst
	}
}
