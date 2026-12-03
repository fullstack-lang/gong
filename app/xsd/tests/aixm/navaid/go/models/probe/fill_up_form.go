// generated code - do not edit
package probe

import (
	"sort"
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmfeatures"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmdatatypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmabstractgmlobjecttypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/gml"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/xlink"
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
		StageSetAssociationFieldToForm("Navaid", inst.Navaid, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidType](), probe.formStage)
		StageSetAssociationFieldToForm("VOR", inst.VOR, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.VORType](), probe.formStage)
		StageSetAssociationFieldToForm("DME", inst.DME, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DMEType](), probe.formStage)
		StageSetAssociationFieldToForm("TACAN", inst.TACAN, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TACANType](), probe.formStage)
		StageSetAssociationFieldToForm("NDB", inst.NDB, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NDBType](), probe.formStage)
		StageSetAssociationFieldToForm("Localizer", inst.Localizer, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.LocalizerType](), probe.formStage)
		StageSetAssociationFieldToForm("Glidepath", inst.Glidepath, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.GlidepathType](), probe.formStage)
		StageSetAssociationFieldToForm("MarkerBeacon", inst.MarkerBeacon, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.MarkerBeaconType](), probe.formStage)
		StageSetAssociationFieldToForm("SDF", inst.SDF, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SDFType](), probe.formStage)
		StageSetAssociationFieldToForm("DirectionFinder", inst.DirectionFinder, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DirectionFinderType](), probe.formStage)
		StageSetAssociationFieldToForm("Azimuth", inst.Azimuth, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AzimuthType](), probe.formStage)
		StageSetAssociationFieldToForm("Elevation", inst.Elevation, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevationType](), probe.formStage)
		StageSetAssociationFieldToForm("CheckpointVOR", inst.CheckpointVOR, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.CheckpointVORType](), probe.formStage)
		StageSetAssociationFieldToForm("CheckpointINS", inst.CheckpointINS, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.CheckpointINSType](), probe.formStage)
		StageSetAssociationFieldToForm("SpecialNavigationSystem", inst.SpecialNavigationSystem, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialNavigationSystemType](), probe.formStage)
		StageSetAssociationFieldToForm("SpecialNavigationStation", inst.SpecialNavigationStation, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialNavigationStationType](), probe.formStage)
		StageSetAssociationFieldToForm("DesignatedPoint", inst.DesignatedPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointType](), probe.formStage)
		StageSetAssociationFieldToForm("SignificantPointInAirspace", inst.SignificantPointInAirspace, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SignificantPointInAirspaceType](), probe.formStage)
		StageSetAssociationFieldToForm("AngleIndication", inst.AngleIndication, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AngleIndicationType](), probe.formStage)
		StageSetAssociationFieldToForm("DistanceIndication", inst.DistanceIndication, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DistanceIndicationType](), probe.formStage)
		StageSetAssociationFieldToForm("RadarSystem", inst.RadarSystem, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RadarSystemType](), probe.formStage)
		StageSetAssociationFieldToForm("PrimarySurveillanceRadar", inst.PrimarySurveillanceRadar, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PrimarySurveillanceRadarType](), probe.formStage)
		StageSetAssociationFieldToForm("SecondarySurveillanceRadar", inst.SecondarySurveillanceRadar, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SecondarySurveillanceRadarType](), probe.formStage)
		StageSetAssociationFieldToForm("PrecisionApproachRadar", inst.PrecisionApproachRadar, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PrecisionApproachRadarType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("models.AIXMBasicMessage", "HasMember", inst, func() []*models.AIXMBasicMessage { return probe.stageOfInterest.GetInstancesByOrder[*models.AIXMBasicMessage]() }, func(owner *models.AIXMBasicMessage) *[]*models.BasicMessageMemberAIXMPropertyType { return &owner.HasMember }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.AIXMBasicMessageType", "HasMember", inst, func() []*models.AIXMBasicMessageType { return probe.stageOfInterest.GetInstancesByOrder[*models.AIXMBasicMessageType]() }, func(owner *models.AIXMBasicMessageType) *[]*models.BasicMessageMemberAIXMPropertyType { return &owner.HasMember }, formGroup, probe)
	case *aixmfeatures.A_extension:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractElevatedPointExtension", &inst.AbstractElevatedPointExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevatedPointType", "Extension", inst, func() []*aixmfeatures.ElevatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedPointType]() }, func(owner *aixmfeatures.ElevatedPointType) *[]*aixmfeatures.A_extension { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_1:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractAuthorityForNavaidEquipmentExtension", &inst.AbstractAuthorityForNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AuthorityForNavaidEquipmentType", "Extension", inst, func() []*aixmfeatures.AuthorityForNavaidEquipmentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentType]() }, func(owner *aixmfeatures.AuthorityForNavaidEquipmentType) *[]*aixmfeatures.A_extension_1 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_10:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractGlidepathExtension", &inst.AbstractGlidepathExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GlidepathTimeSliceType", "Extension", inst, func() []*aixmfeatures.GlidepathTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() }, func(owner *aixmfeatures.GlidepathTimeSliceType) *[]*aixmfeatures.A_extension_10 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_11:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractLocalizerExtension", &inst.AbstractLocalizerExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LocalizerTimeSliceType", "Extension", inst, func() []*aixmfeatures.LocalizerTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() }, func(owner *aixmfeatures.LocalizerTimeSliceType) *[]*aixmfeatures.A_extension_11 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_12:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractMarkerBeaconExtension", &inst.AbstractMarkerBeaconExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.MarkerBeaconTimeSliceType", "Extension", inst, func() []*aixmfeatures.MarkerBeaconTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() }, func(owner *aixmfeatures.MarkerBeaconTimeSliceType) *[]*aixmfeatures.A_extension_12 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_13:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractNavaidExtension", &inst.AbstractNavaidExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidTimeSliceType", "Extension", inst, func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.A_extension_13 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_14:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractNavaidComponentExtension", &inst.AbstractNavaidComponentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidComponentType", "Extension", inst, func() []*aixmfeatures.NavaidComponentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidComponentType]() }, func(owner *aixmfeatures.NavaidComponentType) *[]*aixmfeatures.A_extension_14 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_15:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidEquipmentMonitoringExtension", &inst.AbstractNavaidEquipmentMonitoringExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidEquipmentMonitoringType", "Extension", inst, func() []*aixmfeatures.NavaidEquipmentMonitoringType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringType]() }, func(owner *aixmfeatures.NavaidEquipmentMonitoringType) *[]*aixmfeatures.A_extension_15 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_16:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidOperationalStatusExtension", &inst.AbstractNavaidOperationalStatusExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidOperationalStatusType", "Extension", inst, func() []*aixmfeatures.NavaidOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusType]() }, func(owner *aixmfeatures.NavaidOperationalStatusType) *[]*aixmfeatures.A_extension_16 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_17:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractNDBExtension", &inst.AbstractNDBExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NDBTimeSliceType", "Extension", inst, func() []*aixmfeatures.NDBTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() }, func(owner *aixmfeatures.NDBTimeSliceType) *[]*aixmfeatures.A_extension_17 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_18:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractSDFExtension", &inst.AbstractSDFExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SDFTimeSliceType", "Extension", inst, func() []*aixmfeatures.SDFTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() }, func(owner *aixmfeatures.SDFTimeSliceType) *[]*aixmfeatures.A_extension_18 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_19:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractSpecialNavigationStationExtension", &inst.AbstractSpecialNavigationStationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "Extension", inst, func() []*aixmfeatures.SpecialNavigationStationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationStationTimeSliceType) *[]*aixmfeatures.A_extension_19 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_2:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractAuthorityForSpecialNavigationStationExtension", &inst.AbstractAuthorityForSpecialNavigationStationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AuthorityForSpecialNavigationStationType", "Extension", inst, func() []*aixmfeatures.AuthorityForSpecialNavigationStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationStationType]() }, func(owner *aixmfeatures.AuthorityForSpecialNavigationStationType) *[]*aixmfeatures.A_extension_2 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_20:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractSpecialNavigationStationStatusExtension", &inst.AbstractSpecialNavigationStationStatusExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationStationStatusType", "Extension", inst, func() []*aixmfeatures.SpecialNavigationStationStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusType]() }, func(owner *aixmfeatures.SpecialNavigationStationStatusType) *[]*aixmfeatures.A_extension_20 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_21:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractSpecialNavigationSystemExtension", &inst.AbstractSpecialNavigationSystemExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationSystemTimeSliceType", "Extension", inst, func() []*aixmfeatures.SpecialNavigationSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationSystemTimeSliceType) *[]*aixmfeatures.A_extension_21 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_22:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractTACANExtension", &inst.AbstractTACANExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TACANTimeSliceType", "Extension", inst, func() []*aixmfeatures.TACANTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() }, func(owner *aixmfeatures.TACANTimeSliceType) *[]*aixmfeatures.A_extension_22 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_23:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractVORExtension", &inst.AbstractVORExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.VORTimeSliceType", "Extension", inst, func() []*aixmfeatures.VORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() }, func(owner *aixmfeatures.VORTimeSliceType) *[]*aixmfeatures.A_extension_23 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_24:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractAngleIndicationExtension", &inst.AbstractAngleIndicationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AngleIndicationTimeSliceType", "Extension", inst, func() []*aixmfeatures.AngleIndicationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationTimeSliceType]() }, func(owner *aixmfeatures.AngleIndicationTimeSliceType) *[]*aixmfeatures.A_extension_24 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_25:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractDistanceIndicationExtension", &inst.AbstractDistanceIndicationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DistanceIndicationTimeSliceType", "Extension", inst, func() []*aixmfeatures.DistanceIndicationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationTimeSliceType]() }, func(owner *aixmfeatures.DistanceIndicationTimeSliceType) *[]*aixmfeatures.A_extension_25 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_26:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractDesignatedPointExtension", &inst.AbstractDesignatedPointExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DesignatedPointTimeSliceType", "Extension", inst, func() []*aixmfeatures.DesignatedPointTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointTimeSliceType]() }, func(owner *aixmfeatures.DesignatedPointTimeSliceType) *[]*aixmfeatures.A_extension_26 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_27:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractSignificantPointInAirspaceExtension", &inst.AbstractSignificantPointInAirspaceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "Extension", inst, func() []*aixmfeatures.SignificantPointInAirspaceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceTimeSliceType]() }, func(owner *aixmfeatures.SignificantPointInAirspaceTimeSliceType) *[]*aixmfeatures.A_extension_27 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_28:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractLinguisticNoteExtension", &inst.AbstractLinguisticNoteExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LinguisticNoteType", "Extension", inst, func() []*aixmfeatures.LinguisticNoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LinguisticNoteType]() }, func(owner *aixmfeatures.LinguisticNoteType) *[]*aixmfeatures.A_extension_28 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_29:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractNoteExtension", &inst.AbstractNoteExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NoteType", "Extension", inst, func() []*aixmfeatures.NoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NoteType]() }, func(owner *aixmfeatures.NoteType) *[]*aixmfeatures.A_extension_29 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_3:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractAuthorityForSpecialNavigationSystemExtension", &inst.AbstractAuthorityForSpecialNavigationSystemExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AuthorityForSpecialNavigationSystemType", "Extension", inst, func() []*aixmfeatures.AuthorityForSpecialNavigationSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationSystemType]() }, func(owner *aixmfeatures.AuthorityForSpecialNavigationSystemType) *[]*aixmfeatures.A_extension_3 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_30:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractContactInformationExtension", &inst.AbstractContactInformationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ContactInformationType", "Extension", inst, func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*aixmfeatures.A_extension_30 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_31:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractOnlineContactExtension", &inst.AbstractOnlineContactExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OnlineContactType", "Extension", inst, func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*aixmfeatures.A_extension_31 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_32:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractPostalAddressExtension", &inst.AbstractPostalAddressExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PostalAddressType", "Extension", inst, func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*aixmfeatures.A_extension_32 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_33:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractTelephoneContactExtension", &inst.AbstractTelephoneContactExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TelephoneContactType", "Extension", inst, func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*aixmfeatures.A_extension_33 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_34:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractTimesheetExtension", &inst.AbstractTimesheetExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TimesheetType", "Extension", inst, func() []*aixmfeatures.TimesheetType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetType]() }, func(owner *aixmfeatures.TimesheetType) *[]*aixmfeatures.A_extension_34 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_35:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPrecisionApproachRadarExtension", &inst.AbstractPrecisionApproachRadarExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractRadarEquipmentExtension", &inst.AbstractRadarEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "Extension", inst, func() []*aixmfeatures.PrecisionApproachRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSliceType]() }, func(owner *aixmfeatures.PrecisionApproachRadarTimeSliceType) *[]*aixmfeatures.A_extension_35 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_36:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractPrimarySurveillanceRadarExtension", &inst.AbstractPrimarySurveillanceRadarExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractSurveillanceRadarExtension", &inst.AbstractSurveillanceRadarExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractRadarEquipmentExtension", &inst.AbstractRadarEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "Extension", inst, func() []*aixmfeatures.PrimarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.A_extension_36 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_37:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractRadarComponentExtension", &inst.AbstractRadarComponentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadarComponentType", "Extension", inst, func() []*aixmfeatures.RadarComponentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarComponentType]() }, func(owner *aixmfeatures.RadarComponentType) *[]*aixmfeatures.A_extension_37 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_38:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractRadarSystemExtension", &inst.AbstractRadarSystemExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadarSystemTimeSliceType", "Extension", inst, func() []*aixmfeatures.RadarSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() }, func(owner *aixmfeatures.RadarSystemTimeSliceType) *[]*aixmfeatures.A_extension_38 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_39:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractReflectorExtension", &inst.AbstractReflectorExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ReflectorType", "Extension", inst, func() []*aixmfeatures.ReflectorType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ReflectorType]() }, func(owner *aixmfeatures.ReflectorType) *[]*aixmfeatures.A_extension_39 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_4:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractAzimuthExtension", &inst.AbstractAzimuthExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AzimuthTimeSliceType", "Extension", inst, func() []*aixmfeatures.AzimuthTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() }, func(owner *aixmfeatures.AzimuthTimeSliceType) *[]*aixmfeatures.A_extension_4 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_40:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractSecondarySurveillanceRadarExtension", &inst.AbstractSecondarySurveillanceRadarExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractSurveillanceRadarExtension", &inst.AbstractSurveillanceRadarExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractRadarEquipmentExtension", &inst.AbstractRadarEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "Extension", inst, func() []*aixmfeatures.SecondarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.A_extension_40 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_41:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractSurveillanceGroundStationExtension", &inst.AbstractSurveillanceGroundStationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SurveillanceGroundStationType", "Extension", inst, func() []*aixmfeatures.SurveillanceGroundStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurveillanceGroundStationType]() }, func(owner *aixmfeatures.SurveillanceGroundStationType) *[]*aixmfeatures.A_extension_41 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_5:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractCheckpointINSExtension", &inst.AbstractCheckpointINSExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavigationSystemCheckpointExtension", &inst.AbstractNavigationSystemCheckpointExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CheckpointINSTimeSliceType", "Extension", inst, func() []*aixmfeatures.CheckpointINSTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSTimeSliceType]() }, func(owner *aixmfeatures.CheckpointINSTimeSliceType) *[]*aixmfeatures.A_extension_5 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_6:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractCheckpointVORExtension", &inst.AbstractCheckpointVORExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavigationSystemCheckpointExtension", &inst.AbstractNavigationSystemCheckpointExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CheckpointVORTimeSliceType", "Extension", inst, func() []*aixmfeatures.CheckpointVORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORTimeSliceType]() }, func(owner *aixmfeatures.CheckpointVORTimeSliceType) *[]*aixmfeatures.A_extension_6 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_7:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractDirectionFinderExtension", &inst.AbstractDirectionFinderExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DirectionFinderTimeSliceType", "Extension", inst, func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*aixmfeatures.A_extension_7 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_8:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractDMEExtension", &inst.AbstractDMEExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DMETimeSliceType", "Extension", inst, func() []*aixmfeatures.DMETimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() }, func(owner *aixmfeatures.DMETimeSliceType) *[]*aixmfeatures.A_extension_8 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.A_extension_9:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("AbstractElevationExtension", &inst.AbstractElevationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)
		StageSetAssociationSliceToForm("AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, "aixmabstractgmlobjecttypes.AbstractExtensionType", formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevationTimeSliceType", "Extension", inst, func() []*aixmfeatures.ElevationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() }, func(owner *aixmfeatures.ElevationTimeSliceType) *[]*aixmfeatures.A_extension_9 { return &owner.Extension }, formGroup, probe)
	case *aixmfeatures.AbstractNavaidEquipmentType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
	case *aixmfeatures.AbstractNavigationSystemCheckpointType:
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
	case *aixmfeatures.AbstractRadarEquipmentType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
	case *aixmfeatures.AbstractSurveillanceRadarType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.PointChoice_airportReferencePoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "PointChoice_airportReferencePoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.AirportHeliport == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "AirportHeliport", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.AirportHeliport == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "AirportHeliport", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTimeSliceTypes {
				if src.AirportHeliport == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointTimeSliceType", "AirportHeliport", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.PointChoice_airportReferencePoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "PointChoice_airportReferencePoint", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidTimeSliceType", "ServedAirport", inst, func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.AirportHeliportPropertyType { return &owner.ServedAirport }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTimeSliceTypes {
				if src.AirportHeliport == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemTimeSliceType", "AirportHeliport", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.Location_airportReferencePoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "Location_airportReferencePoint", refNames, formGroup, probe.formStage)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.ContainingAirspace == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "ContainingAirspace", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AngleIndicationTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("AngleIndicationTimeSlice", inst.AngleIndicationTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AngleIndicationTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AngleIndicationType", "TimeSlice", inst, func() []*aixmfeatures.AngleIndicationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationType]() }, func(owner *aixmfeatures.AngleIndicationType) *[]*aixmfeatures.AngleIndicationTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.AngleIndicationTimeSliceType:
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
		StageSetAssociationFieldToForm("Angle", inst.Angle, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("AngleType", inst.AngleType, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("IndicationDirection", inst.IndicationDirection, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDirectionReferenceType](), probe.formStage)
		StageSetAssociationFieldToForm("TrueAngle", inst.TrueAngle, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("CardinalDirection", inst.CardinalDirection, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCardinalDirectionType](), probe.formStage)
		StageSetAssociationFieldToForm("MinimumReceptionAltitude", inst.MinimumReceptionAltitude, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), probe.formStage)
		StageSetAssociationFieldToForm("Fix", inst.Fix, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("PointChoice_fixDesignatedPoint", inst.PointChoice_fixDesignatedPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("PointChoice_navaidSystem", inst.PointChoice_navaidSystem, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("PointChoice_position", inst.PointChoice_position, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("PointChoice_runwayPoint", inst.PointChoice_runwayPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RunwayCentrelinePointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("PointChoice_aimingPoint", inst.PointChoice_aimingPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TouchDownLiftOffPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("PointChoice_airportReferencePoint", inst.PointChoice_airportReferencePoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_24 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_24]() }, "aixmfeatures.A_extension_24", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSlicePropertyTypes {
				if src.AngleIndicationTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSlicePropertyType", "AngleIndicationTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AngleIndicationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.AngleIndicationTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationTimeSlicePropertyType]() }, "aixmfeatures.AngleIndicationTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.AngleIndication == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "AngleIndication", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AuthorityForNavaidEquipmentPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("AuthorityForNavaidEquipment", inst.AuthorityForNavaidEquipment, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AuthorityForNavaidEquipmentType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AzimuthTimeSliceType", "Authority", inst, func() []*aixmfeatures.AzimuthTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() }, func(owner *aixmfeatures.AzimuthTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DMETimeSliceType", "Authority", inst, func() []*aixmfeatures.DMETimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() }, func(owner *aixmfeatures.DMETimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DirectionFinderTimeSliceType", "Authority", inst, func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevationTimeSliceType", "Authority", inst, func() []*aixmfeatures.ElevationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() }, func(owner *aixmfeatures.ElevationTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GlidepathTimeSliceType", "Authority", inst, func() []*aixmfeatures.GlidepathTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() }, func(owner *aixmfeatures.GlidepathTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LocalizerTimeSliceType", "Authority", inst, func() []*aixmfeatures.LocalizerTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() }, func(owner *aixmfeatures.LocalizerTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.MarkerBeaconTimeSliceType", "Authority", inst, func() []*aixmfeatures.MarkerBeaconTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() }, func(owner *aixmfeatures.MarkerBeaconTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NDBTimeSliceType", "Authority", inst, func() []*aixmfeatures.NDBTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() }, func(owner *aixmfeatures.NDBTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SDFTimeSliceType", "Authority", inst, func() []*aixmfeatures.SDFTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() }, func(owner *aixmfeatures.SDFTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TACANTimeSliceType", "Authority", inst, func() []*aixmfeatures.TACANTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() }, func(owner *aixmfeatures.TACANTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.VORTimeSliceType", "Authority", inst, func() []*aixmfeatures.VORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() }, func(owner *aixmfeatures.VORTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formGroup, probe)
	case *aixmfeatures.AuthorityForNavaidEquipmentType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAuthorityRoleType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("TheOrganisationAuthority", inst.TheOrganisationAuthority, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OrganisationAuthorityPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_1 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_1]() }, "aixmfeatures.A_extension_1", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AuthorityForNavaidEquipmentPropertyTypes {
				if src.AuthorityForNavaidEquipment == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AuthorityForNavaidEquipmentPropertyType", "AuthorityForNavaidEquipment", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AuthorityForSpecialNavigationStationPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("AuthorityForSpecialNavigationStation", inst.AuthorityForSpecialNavigationStation, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AuthorityForSpecialNavigationStationType](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTimeSliceTypes {
				if src.ResponsibleOrganisation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "ResponsibleOrganisation", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AuthorityForSpecialNavigationStationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAuthorityRoleType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("TheOrganisationAuthority", inst.TheOrganisationAuthority, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OrganisationAuthorityPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_2 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_2]() }, "aixmfeatures.A_extension_2", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AuthorityForSpecialNavigationStationPropertyTypes {
				if src.AuthorityForSpecialNavigationStation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AuthorityForSpecialNavigationStationPropertyType", "AuthorityForSpecialNavigationStation", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AuthorityForSpecialNavigationSystemPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("AuthorityForSpecialNavigationSystem", inst.AuthorityForSpecialNavigationSystem, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AuthorityForSpecialNavigationSystemType](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationSystemTimeSliceTypes {
				if src.ResponsibleOrganisation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationSystemTimeSliceType", "ResponsibleOrganisation", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AuthorityForSpecialNavigationSystemType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAuthorityRoleType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("TheOrganisationAuthority", inst.TheOrganisationAuthority, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OrganisationAuthorityPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_3 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_3]() }, "aixmfeatures.A_extension_3", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AuthorityForSpecialNavigationSystemPropertyTypes {
				if src.AuthorityForSpecialNavigationSystem == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AuthorityForSpecialNavigationSystemPropertyType", "AuthorityForSpecialNavigationSystem", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AzimuthTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("AzimuthTimeSlice", inst.AzimuthTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AzimuthTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AzimuthType", "TimeSlice", inst, func() []*aixmfeatures.AzimuthType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthType]() }, func(owner *aixmfeatures.AzimuthType) *[]*aixmfeatures.AzimuthTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.AzimuthTimeSliceType:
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
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionClass", inst.EmissionClass, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("Mobile", inst.Mobile, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, "aixmfeatures.AuthorityForNavaidEquipmentPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, "aixmfeatures.NavaidEquipmentMonitoringPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, "aixmfeatures.NavaidOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeMLSAzimuthType](), probe.formStage)
		StageSetAssociationFieldToForm("TrueBearing", inst.TrueBearing, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("TrueBearingAccuracy", inst.TrueBearingAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticBearing", inst.MagneticBearing, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("AngleProportionalLeft", inst.AngleProportionalLeft, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("AngleProportionalRight", inst.AngleProportionalRight, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("AngleCoverLeft", inst.AngleCoverLeft, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("AngleCoverRight", inst.AngleCoverRight, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("Channel", inst.Channel, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeMLSChannelType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_4 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_4]() }, "aixmfeatures.A_extension_4", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSlicePropertyTypes {
				if src.AzimuthTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSlicePropertyType", "AzimuthTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.AzimuthType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.AzimuthTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSlicePropertyType]() }, "aixmfeatures.AzimuthTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.Azimuth == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "Azimuth", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.CheckpointINSTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("CheckpointINSTimeSlice", inst.CheckpointINSTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.CheckpointINSTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CheckpointINSType", "TimeSlice", inst, func() []*aixmfeatures.CheckpointINSType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSType]() }, func(owner *aixmfeatures.CheckpointINSType) *[]*aixmfeatures.CheckpointINSTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.CheckpointINSTimeSliceType:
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
		StageSetAssociationFieldToForm("Category", inst.Category, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCheckpointCategoryType](), probe.formStage)
		StageSetAssociationFieldToForm("UpperLimit", inst.UpperLimit, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), probe.formStage)
		StageSetAssociationFieldToForm("UpperLimitReference", inst.UpperLimitReference, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeVerticalReferenceType](), probe.formStage)
		StageSetAssociationFieldToForm("LowerLimit", inst.LowerLimit, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), probe.formStage)
		StageSetAssociationFieldToForm("LowerLimitReference", inst.LowerLimitReference, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeVerticalReferenceType](), probe.formStage)
		StageSetAssociationFieldToForm("AltitudeInterpretation", inst.AltitudeInterpretation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAltitudeUseType](), probe.formStage)
		StageSetAssociationFieldToForm("Distance", inst.Distance, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationFieldToForm("Angle", inst.Angle, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("Position", inst.Position, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("AirportHeliport", inst.AirportHeliport, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_5 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_5]() }, "aixmfeatures.A_extension_5", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSlicePropertyTypes {
				if src.CheckpointINSTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSlicePropertyType", "CheckpointINSTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.CheckpointINSType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.CheckpointINSTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSTimeSlicePropertyType]() }, "aixmfeatures.CheckpointINSTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.CheckpointINS == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "CheckpointINS", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.CheckpointVORTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("CheckpointVORTimeSlice", inst.CheckpointVORTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.CheckpointVORTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CheckpointVORType", "TimeSlice", inst, func() []*aixmfeatures.CheckpointVORType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORType]() }, func(owner *aixmfeatures.CheckpointVORType) *[]*aixmfeatures.CheckpointVORTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.CheckpointVORTimeSliceType:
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
		StageSetAssociationFieldToForm("Category", inst.Category, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCheckpointCategoryType](), probe.formStage)
		StageSetAssociationFieldToForm("UpperLimit", inst.UpperLimit, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), probe.formStage)
		StageSetAssociationFieldToForm("UpperLimitReference", inst.UpperLimitReference, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeVerticalReferenceType](), probe.formStage)
		StageSetAssociationFieldToForm("LowerLimit", inst.LowerLimit, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), probe.formStage)
		StageSetAssociationFieldToForm("LowerLimitReference", inst.LowerLimitReference, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeVerticalReferenceType](), probe.formStage)
		StageSetAssociationFieldToForm("AltitudeInterpretation", inst.AltitudeInterpretation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAltitudeUseType](), probe.formStage)
		StageSetAssociationFieldToForm("Distance", inst.Distance, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationFieldToForm("Angle", inst.Angle, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("Position", inst.Position, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("AirportHeliport", inst.AirportHeliport, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("CheckPointFacility", inst.CheckPointFacility, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.VORPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_6 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_6]() }, "aixmfeatures.A_extension_6", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSlicePropertyTypes {
				if src.CheckpointVORTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSlicePropertyType", "CheckpointVORTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.CheckpointVORType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.CheckpointVORTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORTimeSlicePropertyType]() }, "aixmfeatures.CheckpointVORTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.CheckpointVOR == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "CheckpointVOR", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.ContactInformationPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ContactInformation", inst.ContactInformation, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ContactInformationType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "Contact", inst, func() []*aixmfeatures.PrecisionApproachRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSliceType]() }, func(owner *aixmfeatures.PrecisionApproachRadarTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.Contact }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "Contact", inst, func() []*aixmfeatures.PrimarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.Contact }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "Contact", inst, func() []*aixmfeatures.SecondarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.Contact }, formGroup, probe)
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
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_30 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_30]() }, "aixmfeatures.A_extension_30", formGroup, probe)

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
	case *aixmfeatures.DMETimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("DMETimeSlice", inst.DMETimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DMETimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DMEType", "TimeSlice", inst, func() []*aixmfeatures.DMEType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMEType]() }, func(owner *aixmfeatures.DMEType) *[]*aixmfeatures.DMETimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.DMETimeSliceType:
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
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionClass", inst.EmissionClass, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("Mobile", inst.Mobile, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, "aixmfeatures.AuthorityForNavaidEquipmentPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, "aixmfeatures.NavaidEquipmentMonitoringPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, "aixmfeatures.NavaidOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDMEType](), probe.formStage)
		StageSetAssociationFieldToForm("Channel", inst.Channel, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDMEChannelType](), probe.formStage)
		StageSetAssociationFieldToForm("GhostFrequency", inst.GhostFrequency, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), probe.formStage)
		StageSetAssociationFieldToForm("Displace", inst.Displace, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_8 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_8]() }, "aixmfeatures.A_extension_8", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSlicePropertyTypes {
				if src.DMETimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSlicePropertyType", "DMETimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.DMEType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.DMETimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSlicePropertyType]() }, "aixmfeatures.DMETimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.DME == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "DME", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.Fix == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "Fix", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.PointChoice_fixDesignatedPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "PointChoice_fixDesignatedPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.Fix == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "Fix", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.PointChoice_fixDesignatedPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "PointChoice_fixDesignatedPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.Location_fixDesignatedPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "Location_fixDesignatedPoint", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.DesignatedPointTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("DesignatedPointTimeSlice", inst.DesignatedPointTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DesignatedPointType", "TimeSlice", inst, func() []*aixmfeatures.DesignatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointType]() }, func(owner *aixmfeatures.DesignatedPointType) *[]*aixmfeatures.DesignatedPointTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.DesignatedPointTimeSliceType:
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
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDesignatedPointDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDesignatedPointType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("AimingPoint", inst.AimingPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TouchDownLiftOffPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("AirportHeliport", inst.AirportHeliport, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("RunwayPoint", inst.RunwayPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RunwayCentrelinePointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_26 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_26]() }, "aixmfeatures.A_extension_26", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTimeSlicePropertyTypes {
				if src.DesignatedPointTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointTimeSlicePropertyType", "DesignatedPointTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.DesignatedPointType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.DesignatedPointTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointTimeSlicePropertyType]() }, "aixmfeatures.DesignatedPointTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.DesignatedPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "DesignatedPoint", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.DirectionFinderTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("DirectionFinderTimeSlice", inst.DirectionFinderTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DirectionFinderTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DirectionFinderType", "TimeSlice", inst, func() []*aixmfeatures.DirectionFinderType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderType]() }, func(owner *aixmfeatures.DirectionFinderType) *[]*aixmfeatures.DirectionFinderTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.DirectionFinderTimeSliceType:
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
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionClass", inst.EmissionClass, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("Mobile", inst.Mobile, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, "aixmfeatures.AuthorityForNavaidEquipmentPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, "aixmfeatures.NavaidEquipmentMonitoringPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, "aixmfeatures.NavaidOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Doppler", inst.Doppler, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationSliceToForm("InformationProvision", &inst.InformationProvision, func() []*aixmfeatures.InformationServicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServicePropertyType]() }, "aixmfeatures.InformationServicePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_7 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_7]() }, "aixmfeatures.A_extension_7", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSlicePropertyTypes {
				if src.DirectionFinderTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSlicePropertyType", "DirectionFinderTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.DirectionFinderType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.DirectionFinderTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSlicePropertyType]() }, "aixmfeatures.DirectionFinderTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.DirectionFinder == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "DirectionFinder", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.DistanceIndicationTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("DistanceIndicationTimeSlice", inst.DistanceIndicationTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DistanceIndicationTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DistanceIndicationType", "TimeSlice", inst, func() []*aixmfeatures.DistanceIndicationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationType]() }, func(owner *aixmfeatures.DistanceIndicationType) *[]*aixmfeatures.DistanceIndicationTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.DistanceIndicationTimeSliceType:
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
		StageSetAssociationFieldToForm("Distance", inst.Distance, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationFieldToForm("MinimumReceptionAltitude", inst.MinimumReceptionAltitude, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), probe.formStage)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDistanceIndicationType](), probe.formStage)
		StageSetAssociationFieldToForm("Fix", inst.Fix, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("PointChoice_fixDesignatedPoint", inst.PointChoice_fixDesignatedPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("PointChoice_navaidSystem", inst.PointChoice_navaidSystem, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("PointChoice_position", inst.PointChoice_position, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("PointChoice_runwayPoint", inst.PointChoice_runwayPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RunwayCentrelinePointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("PointChoice_aimingPoint", inst.PointChoice_aimingPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TouchDownLiftOffPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("PointChoice_airportReferencePoint", inst.PointChoice_airportReferencePoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_25 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_25]() }, "aixmfeatures.A_extension_25", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSlicePropertyTypes {
				if src.DistanceIndicationTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSlicePropertyType", "DistanceIndicationTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.DistanceIndicationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.DistanceIndicationTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationTimeSlicePropertyType]() }, "aixmfeatures.DistanceIndicationTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.DistanceIndication == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "DistanceIndication", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.ElevatedPointPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ElevatedPoint", inst.ElevatedPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointType](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.Position == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "Position", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.Position == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "Position", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ReflectorTypes {
				if src.TouchdownReflector == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ReflectorType", "TouchdownReflector", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTimeSliceTypes {
				if src.Position == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "Position", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "Location", refNames, formGroup, probe.formStage)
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
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension]() }, "aixmfeatures.A_extension", formGroup, probe)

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
	case *aixmfeatures.ElevationTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ElevationTimeSlice", inst.ElevationTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevationTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevationType", "TimeSlice", inst, func() []*aixmfeatures.ElevationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationType]() }, func(owner *aixmfeatures.ElevationType) *[]*aixmfeatures.ElevationTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.ElevationTimeSliceType:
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
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionClass", inst.EmissionClass, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("Mobile", inst.Mobile, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, "aixmfeatures.AuthorityForNavaidEquipmentPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, "aixmfeatures.NavaidEquipmentMonitoringPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, "aixmfeatures.NavaidOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("AngleNominal", inst.AngleNominal, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("AngleMinimum", inst.AngleMinimum, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("AngleSpan", inst.AngleSpan, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("AngleAccuracy", inst.AngleAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_9 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_9]() }, "aixmfeatures.A_extension_9", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSlicePropertyTypes {
				if src.ElevationTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSlicePropertyType", "ElevationTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.ElevationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.ElevationTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSlicePropertyType]() }, "aixmfeatures.ElevationTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.Elevation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "Elevation", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.GlidepathTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("GlidepathTimeSlice", inst.GlidepathTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.GlidepathTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GlidepathType", "TimeSlice", inst, func() []*aixmfeatures.GlidepathType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathType]() }, func(owner *aixmfeatures.GlidepathType) *[]*aixmfeatures.GlidepathTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.GlidepathTimeSliceType:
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
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionClass", inst.EmissionClass, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("Mobile", inst.Mobile, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, "aixmfeatures.AuthorityForNavaidEquipmentPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, "aixmfeatures.NavaidEquipmentMonitoringPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, "aixmfeatures.NavaidOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Frequency", inst.Frequency, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), probe.formStage)
		StageSetAssociationFieldToForm("Slope", inst.Slope, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("AngleAccuracy", inst.AngleAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("Rdh", inst.Rdh, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), probe.formStage)
		StageSetAssociationFieldToForm("RdhAccuracy", inst.RdhAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_10 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_10]() }, "aixmfeatures.A_extension_10", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSlicePropertyTypes {
				if src.GlidepathTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSlicePropertyType", "GlidepathTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.GlidepathType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.GlidepathTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSlicePropertyType]() }, "aixmfeatures.GlidepathTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.Glidepath == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "Glidepath", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.InformationServicePropertyType:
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

		StageSetAssociationReverseSliceToForm("aixmfeatures.DirectionFinderTimeSliceType", "InformationProvision", inst, func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*aixmfeatures.InformationServicePropertyType { return &owner.InformationProvision }, formGroup, probe)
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
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_28 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_28]() }, "aixmfeatures.A_extension_28", formGroup, probe)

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
	case *aixmfeatures.LocalizerTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("LocalizerTimeSlice", inst.LocalizerTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.LocalizerTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LocalizerType", "TimeSlice", inst, func() []*aixmfeatures.LocalizerType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerType]() }, func(owner *aixmfeatures.LocalizerType) *[]*aixmfeatures.LocalizerTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.LocalizerTimeSliceType:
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
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionClass", inst.EmissionClass, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("Mobile", inst.Mobile, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, "aixmfeatures.AuthorityForNavaidEquipmentPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, "aixmfeatures.NavaidEquipmentMonitoringPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, "aixmfeatures.NavaidOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Frequency", inst.Frequency, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticBearing", inst.MagneticBearing, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticBearingAccuracy", inst.MagneticBearingAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("TrueBearing", inst.TrueBearing, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("TrueBearingAccuracy", inst.TrueBearingAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("Declination", inst.Declination, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("WidthCourse", inst.WidthCourse, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("WidthCourseAccuracy", inst.WidthCourseAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("BackCourseUsable", inst.BackCourseUsable, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeILSBackCourseType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_11 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_11]() }, "aixmfeatures.A_extension_11", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSlicePropertyTypes {
				if src.LocalizerTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSlicePropertyType", "LocalizerTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.LocalizerType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.LocalizerTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSlicePropertyType]() }, "aixmfeatures.LocalizerTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.Localizer == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "Localizer", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.MarkerBeaconTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("MarkerBeaconTimeSlice", inst.MarkerBeaconTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.MarkerBeaconTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.MarkerBeaconType", "TimeSlice", inst, func() []*aixmfeatures.MarkerBeaconType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconType]() }, func(owner *aixmfeatures.MarkerBeaconType) *[]*aixmfeatures.MarkerBeaconTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.MarkerBeaconTimeSliceType:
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
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionClass", inst.EmissionClass, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("Mobile", inst.Mobile, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, "aixmfeatures.AuthorityForNavaidEquipmentPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, "aixmfeatures.NavaidEquipmentMonitoringPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, "aixmfeatures.NavaidOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Class", inst.Class, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeMarkerBeaconSignalType](), probe.formStage)
		StageSetAssociationFieldToForm("Frequency", inst.Frequency, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), probe.formStage)
		StageSetAssociationFieldToForm("AxisBearing", inst.AxisBearing, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("AuralMorseCode", inst.AuralMorseCode, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAuralMorseType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_12 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_12]() }, "aixmfeatures.A_extension_12", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSlicePropertyTypes {
				if src.MarkerBeaconTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSlicePropertyType", "MarkerBeaconTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.MarkerBeaconType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.MarkerBeaconTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSlicePropertyType]() }, "aixmfeatures.MarkerBeaconTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.MarkerBeacon == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "MarkerBeacon", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.NDBTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("NDBTimeSlice", inst.NDBTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NDBTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NDBType", "TimeSlice", inst, func() []*aixmfeatures.NDBType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBType]() }, func(owner *aixmfeatures.NDBType) *[]*aixmfeatures.NDBTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.NDBTimeSliceType:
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
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionClass", inst.EmissionClass, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("Mobile", inst.Mobile, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, "aixmfeatures.AuthorityForNavaidEquipmentPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, "aixmfeatures.NavaidEquipmentMonitoringPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, "aixmfeatures.NavaidOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Frequency", inst.Frequency, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), probe.formStage)
		StageSetAssociationFieldToForm("Class", inst.Class, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNDBUsageType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionBand", inst.EmissionBand, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeEmissionBandType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_17 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_17]() }, "aixmfeatures.A_extension_17", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSlicePropertyTypes {
				if src.NDBTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSlicePropertyType", "NDBTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.NDBType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.NDBTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSlicePropertyType]() }, "aixmfeatures.NDBTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.NDB == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "NDB", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.NavaidComponentPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("NavaidComponent", inst.NavaidComponent, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidComponentType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidTimeSliceType", "NavaidEquipment", inst, func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.NavaidComponentPropertyType { return &owner.NavaidEquipment }, formGroup, probe)
	case *aixmfeatures.NavaidComponentType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("CollocationGroup", inst.CollocationGroup, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.NoSequenceType](), probe.formStage)
		StageSetAssociationFieldToForm("MarkerPosition", inst.MarkerPosition, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodePositionInILSType](), probe.formStage)
		StageSetAssociationFieldToForm("ProvidesNavigableLocation", inst.ProvidesNavigableLocation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("TheNavaidEquipment", inst.TheNavaidEquipment, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidEquipmentPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_14 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_14]() }, "aixmfeatures.A_extension_14", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidComponentPropertyTypes {
				if src.NavaidComponent == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidComponentPropertyType", "NavaidComponent", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.NavaidEquipmentMonitoringPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("NavaidEquipmentMonitoring", inst.NavaidEquipmentMonitoring, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidEquipmentMonitoringType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AzimuthTimeSliceType", "Monitoring", inst, func() []*aixmfeatures.AzimuthTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() }, func(owner *aixmfeatures.AzimuthTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DMETimeSliceType", "Monitoring", inst, func() []*aixmfeatures.DMETimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() }, func(owner *aixmfeatures.DMETimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DirectionFinderTimeSliceType", "Monitoring", inst, func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevationTimeSliceType", "Monitoring", inst, func() []*aixmfeatures.ElevationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() }, func(owner *aixmfeatures.ElevationTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GlidepathTimeSliceType", "Monitoring", inst, func() []*aixmfeatures.GlidepathTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() }, func(owner *aixmfeatures.GlidepathTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LocalizerTimeSliceType", "Monitoring", inst, func() []*aixmfeatures.LocalizerTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() }, func(owner *aixmfeatures.LocalizerTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.MarkerBeaconTimeSliceType", "Monitoring", inst, func() []*aixmfeatures.MarkerBeaconTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() }, func(owner *aixmfeatures.MarkerBeaconTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NDBTimeSliceType", "Monitoring", inst, func() []*aixmfeatures.NDBTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() }, func(owner *aixmfeatures.NDBTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SDFTimeSliceType", "Monitoring", inst, func() []*aixmfeatures.SDFTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() }, func(owner *aixmfeatures.SDFTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TACANTimeSliceType", "Monitoring", inst, func() []*aixmfeatures.TACANTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() }, func(owner *aixmfeatures.TACANTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.VORTimeSliceType", "Monitoring", inst, func() []*aixmfeatures.VORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() }, func(owner *aixmfeatures.VORTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formGroup, probe)
	case *aixmfeatures.NavaidEquipmentMonitoringType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationSliceToForm("TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, "aixmfeatures.TimesheetPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, "aixmfeatures.OrganisationAuthorityPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Monitored", inst.Monitored, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_15 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_15]() }, "aixmfeatures.A_extension_15", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidEquipmentMonitoringPropertyTypes {
				if src.NavaidEquipmentMonitoring == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidEquipmentMonitoringPropertyType", "NavaidEquipmentMonitoring", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.NavaidEquipmentPropertyType:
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidComponentTypes {
				if src.TheNavaidEquipment == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidComponentType", "TheNavaidEquipment", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.NavaidOperationalStatusPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("NavaidOperationalStatus", inst.NavaidOperationalStatus, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidOperationalStatusType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AzimuthTimeSliceType", "Availability", inst, func() []*aixmfeatures.AzimuthTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() }, func(owner *aixmfeatures.AzimuthTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DMETimeSliceType", "Availability", inst, func() []*aixmfeatures.DMETimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() }, func(owner *aixmfeatures.DMETimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DirectionFinderTimeSliceType", "Availability", inst, func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevationTimeSliceType", "Availability", inst, func() []*aixmfeatures.ElevationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() }, func(owner *aixmfeatures.ElevationTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GlidepathTimeSliceType", "Availability", inst, func() []*aixmfeatures.GlidepathTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() }, func(owner *aixmfeatures.GlidepathTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LocalizerTimeSliceType", "Availability", inst, func() []*aixmfeatures.LocalizerTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() }, func(owner *aixmfeatures.LocalizerTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.MarkerBeaconTimeSliceType", "Availability", inst, func() []*aixmfeatures.MarkerBeaconTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() }, func(owner *aixmfeatures.MarkerBeaconTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NDBTimeSliceType", "Availability", inst, func() []*aixmfeatures.NDBTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() }, func(owner *aixmfeatures.NDBTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidTimeSliceType", "Availability", inst, func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SDFTimeSliceType", "Availability", inst, func() []*aixmfeatures.SDFTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() }, func(owner *aixmfeatures.SDFTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TACANTimeSliceType", "Availability", inst, func() []*aixmfeatures.TACANTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() }, func(owner *aixmfeatures.TACANTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.VORTimeSliceType", "Availability", inst, func() []*aixmfeatures.VORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() }, func(owner *aixmfeatures.VORTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formGroup, probe)
	case *aixmfeatures.NavaidOperationalStatusType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationSliceToForm("TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, "aixmfeatures.TimesheetPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, "aixmfeatures.OrganisationAuthorityPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("OperationalStatus", inst.OperationalStatus, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStatusNavaidType](), probe.formStage)
		StageSetAssociationFieldToForm("SignalType", inst.SignalType, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioSignalType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_16 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_16]() }, "aixmfeatures.A_extension_16", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidOperationalStatusPropertyTypes {
				if src.NavaidOperationalStatus == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidOperationalStatusPropertyType", "NavaidOperationalStatus", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.PointChoice_navaidSystem == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "PointChoice_navaidSystem", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.PointChoice_navaidSystem == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "PointChoice_navaidSystem", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.Location_navaidSystem == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "Location_navaidSystem", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.NavaidTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("NavaidTimeSlice", inst.NavaidTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidType", "TimeSlice", inst, func() []*aixmfeatures.NavaidType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidType]() }, func(owner *aixmfeatures.NavaidType) *[]*aixmfeatures.NavaidTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.NavaidTimeSliceType:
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
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidServiceType](), probe.formStage)
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Purpose", inst.Purpose, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidPurposeType](), probe.formStage)
		StageSetAssociationFieldToForm("SignalPerformance", inst.SignalPerformance, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeSignalPerformanceILSType](), probe.formStage)
		StageSetAssociationFieldToForm("CourseQuality", inst.CourseQuality, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCourseQualityILSType](), probe.formStage)
		StageSetAssociationFieldToForm("IntegrityLevel", inst.IntegrityLevel, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeIntegrityLevelILSType](), probe.formStage)
		StageSetAssociationSliceToForm("TouchDownLiftOff", &inst.TouchDownLiftOff, func() []*aixmfeatures.TouchDownLiftOffPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TouchDownLiftOffPropertyType]() }, "aixmfeatures.TouchDownLiftOffPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("NavaidEquipment", &inst.NavaidEquipment, func() []*aixmfeatures.NavaidComponentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidComponentPropertyType]() }, "aixmfeatures.NavaidComponentPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("RunwayDirection", &inst.RunwayDirection, func() []*aixmfeatures.RunwayDirectionPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RunwayDirectionPropertyType]() }, "aixmfeatures.RunwayDirectionPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("ServedAirport", &inst.ServedAirport, func() []*aixmfeatures.AirportHeliportPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportHeliportPropertyType]() }, "aixmfeatures.AirportHeliportPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, "aixmfeatures.NavaidOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_13 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_13]() }, "aixmfeatures.A_extension_13", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSlicePropertyTypes {
				if src.NavaidTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSlicePropertyType", "NavaidTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.NavaidType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.NavaidTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSlicePropertyType]() }, "aixmfeatures.NavaidTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.Navaid == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "Navaid", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.NotePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NoteType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AngleIndicationTimeSliceType", "Annotation", inst, func() []*aixmfeatures.AngleIndicationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationTimeSliceType]() }, func(owner *aixmfeatures.AngleIndicationTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AuthorityForNavaidEquipmentType", "Annotation", inst, func() []*aixmfeatures.AuthorityForNavaidEquipmentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentType]() }, func(owner *aixmfeatures.AuthorityForNavaidEquipmentType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AuthorityForSpecialNavigationStationType", "Annotation", inst, func() []*aixmfeatures.AuthorityForSpecialNavigationStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationStationType]() }, func(owner *aixmfeatures.AuthorityForSpecialNavigationStationType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AuthorityForSpecialNavigationSystemType", "Annotation", inst, func() []*aixmfeatures.AuthorityForSpecialNavigationSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationSystemType]() }, func(owner *aixmfeatures.AuthorityForSpecialNavigationSystemType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AzimuthTimeSliceType", "Annotation", inst, func() []*aixmfeatures.AzimuthTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() }, func(owner *aixmfeatures.AzimuthTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CheckpointINSTimeSliceType", "Annotation", inst, func() []*aixmfeatures.CheckpointINSTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSTimeSliceType]() }, func(owner *aixmfeatures.CheckpointINSTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CheckpointVORTimeSliceType", "Annotation", inst, func() []*aixmfeatures.CheckpointVORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORTimeSliceType]() }, func(owner *aixmfeatures.CheckpointVORTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ContactInformationType", "Annotation", inst, func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DMETimeSliceType", "Annotation", inst, func() []*aixmfeatures.DMETimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() }, func(owner *aixmfeatures.DMETimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DesignatedPointTimeSliceType", "Annotation", inst, func() []*aixmfeatures.DesignatedPointTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointTimeSliceType]() }, func(owner *aixmfeatures.DesignatedPointTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DirectionFinderTimeSliceType", "Annotation", inst, func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DistanceIndicationTimeSliceType", "Annotation", inst, func() []*aixmfeatures.DistanceIndicationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationTimeSliceType]() }, func(owner *aixmfeatures.DistanceIndicationTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevatedPointType", "Annotation", inst, func() []*aixmfeatures.ElevatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedPointType]() }, func(owner *aixmfeatures.ElevatedPointType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevationTimeSliceType", "Annotation", inst, func() []*aixmfeatures.ElevationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() }, func(owner *aixmfeatures.ElevationTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GlidepathTimeSliceType", "Annotation", inst, func() []*aixmfeatures.GlidepathTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() }, func(owner *aixmfeatures.GlidepathTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LocalizerTimeSliceType", "Annotation", inst, func() []*aixmfeatures.LocalizerTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() }, func(owner *aixmfeatures.LocalizerTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.MarkerBeaconTimeSliceType", "Annotation", inst, func() []*aixmfeatures.MarkerBeaconTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() }, func(owner *aixmfeatures.MarkerBeaconTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NDBTimeSliceType", "Annotation", inst, func() []*aixmfeatures.NDBTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() }, func(owner *aixmfeatures.NDBTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidComponentType", "Annotation", inst, func() []*aixmfeatures.NavaidComponentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidComponentType]() }, func(owner *aixmfeatures.NavaidComponentType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidEquipmentMonitoringType", "Annotation", inst, func() []*aixmfeatures.NavaidEquipmentMonitoringType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringType]() }, func(owner *aixmfeatures.NavaidEquipmentMonitoringType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidOperationalStatusType", "Annotation", inst, func() []*aixmfeatures.NavaidOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusType]() }, func(owner *aixmfeatures.NavaidOperationalStatusType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidTimeSliceType", "Annotation", inst, func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OnlineContactType", "Annotation", inst, func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PointType", "Annotation", inst, func() []*aixmfeatures.PointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PointType]() }, func(owner *aixmfeatures.PointType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PostalAddressType", "Annotation", inst, func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "Annotation", inst, func() []*aixmfeatures.PrecisionApproachRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSliceType]() }, func(owner *aixmfeatures.PrecisionApproachRadarTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "Annotation", inst, func() []*aixmfeatures.PrimarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadarComponentType", "Annotation", inst, func() []*aixmfeatures.RadarComponentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarComponentType]() }, func(owner *aixmfeatures.RadarComponentType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadarSystemTimeSliceType", "Annotation", inst, func() []*aixmfeatures.RadarSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() }, func(owner *aixmfeatures.RadarSystemTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ReflectorType", "Annotation", inst, func() []*aixmfeatures.ReflectorType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ReflectorType]() }, func(owner *aixmfeatures.ReflectorType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SDFTimeSliceType", "Annotation", inst, func() []*aixmfeatures.SDFTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() }, func(owner *aixmfeatures.SDFTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "Annotation", inst, func() []*aixmfeatures.SecondarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "Annotation", inst, func() []*aixmfeatures.SignificantPointInAirspaceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceTimeSliceType]() }, func(owner *aixmfeatures.SignificantPointInAirspaceTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationStationStatusType", "Annotation", inst, func() []*aixmfeatures.SpecialNavigationStationStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusType]() }, func(owner *aixmfeatures.SpecialNavigationStationStatusType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "Annotation", inst, func() []*aixmfeatures.SpecialNavigationStationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationStationTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationSystemTimeSliceType", "Annotation", inst, func() []*aixmfeatures.SpecialNavigationSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationSystemTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SurveillanceGroundStationType", "Annotation", inst, func() []*aixmfeatures.SurveillanceGroundStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurveillanceGroundStationType]() }, func(owner *aixmfeatures.SurveillanceGroundStationType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TACANTimeSliceType", "Annotation", inst, func() []*aixmfeatures.TACANTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() }, func(owner *aixmfeatures.TACANTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TelephoneContactType", "Annotation", inst, func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TimesheetType", "Annotation", inst, func() []*aixmfeatures.TimesheetType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetType]() }, func(owner *aixmfeatures.TimesheetType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.VORTimeSliceType", "Annotation", inst, func() []*aixmfeatures.VORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() }, func(owner *aixmfeatures.VORTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formGroup, probe)
	case *aixmfeatures.NoteType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("PropertyName", inst.PropertyName, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextPropertyNameType](), probe.formStage)
		StageSetAssociationFieldToForm("Purpose", inst.Purpose, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNotePurposeType](), probe.formStage)
		StageSetAssociationSliceToForm("TranslatedNote", &inst.TranslatedNote, func() []*aixmfeatures.LinguisticNotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LinguisticNotePropertyType]() }, "aixmfeatures.LinguisticNotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_29 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_29]() }, "aixmfeatures.A_extension_29", formGroup, probe)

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
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_31 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_31]() }, "aixmfeatures.A_extension_31", formGroup, probe)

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AuthorityForNavaidEquipmentTypes {
				if src.TheOrganisationAuthority == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AuthorityForNavaidEquipmentType", "TheOrganisationAuthority", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AuthorityForSpecialNavigationStationTypes {
				if src.TheOrganisationAuthority == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AuthorityForSpecialNavigationStationType", "TheOrganisationAuthority", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AuthorityForSpecialNavigationSystemTypes {
				if src.TheOrganisationAuthority == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AuthorityForSpecialNavigationSystemType", "TheOrganisationAuthority", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidEquipmentMonitoringType", "SpecialDateAuthority", inst, func() []*aixmfeatures.NavaidEquipmentMonitoringType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringType]() }, func(owner *aixmfeatures.NavaidEquipmentMonitoringType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidOperationalStatusType", "SpecialDateAuthority", inst, func() []*aixmfeatures.NavaidOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusType]() }, func(owner *aixmfeatures.NavaidOperationalStatusType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OnlineContactType", "SpecialDateAuthority", inst, func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PostalAddressType", "SpecialDateAuthority", inst, func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadarSystemTimeSliceType", "Office", inst, func() []*aixmfeatures.RadarSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() }, func(owner *aixmfeatures.RadarSystemTimeSliceType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.Office }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationStationStatusType", "SpecialDateAuthority", inst, func() []*aixmfeatures.SpecialNavigationStationStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusType]() }, func(owner *aixmfeatures.SpecialNavigationStationStatusType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TelephoneContactType", "SpecialDateAuthority", inst, func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formGroup, probe)
	case *aixmfeatures.PointPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Point", inst.Point, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointType](), probe.formStage)
		StageSetAssociationFieldToForm("ElevatedPoint", inst.ElevatedPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointType](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.PointChoice_position == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "PointChoice_position", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTimeSliceTypes {
				if src.Location == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointTimeSliceType", "Location", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.PointChoice_position == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "PointChoice_position", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.Location_position == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "Location_position", refNames, formGroup, probe.formStage)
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
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_32 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_32]() }, "aixmfeatures.A_extension_32", formGroup, probe)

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
	case *aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("PrecisionApproachRadarTimeSlice", inst.PrecisionApproachRadarTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PrecisionApproachRadarTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrecisionApproachRadarType", "TimeSlice", inst, func() []*aixmfeatures.PrecisionApproachRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarType]() }, func(owner *aixmfeatures.PrecisionApproachRadarType) *[]*aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.PrecisionApproachRadarTimeSliceType:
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
		StageSetAssociationFieldToForm("SerialNumber", inst.SerialNumber, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("Range_XSD", inst.Range_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationFieldToForm("RangeAccuracy", inst.RangeAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationFieldToForm("DualChannel", inst.DualChannel, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MovingTargetIndicator", inst.MovingTargetIndicator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("StandbyPower", inst.StandbyPower, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStandbyPowerType](), probe.formStage)
		StageSetAssociationFieldToForm("Digital", inst.Digital, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MilitaryUseOnly", inst.MilitaryUseOnly, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("SpecialUseOnly", inst.SpecialUseOnly, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("SpecialAircraftOnly", inst.SpecialAircraftOnly, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationSliceToForm("Contact", &inst.Contact, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("PrecisionApproachRadarType", inst.PrecisionApproachRadarType, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodePARType](), probe.formStage)
		StageSetAssociationFieldToForm("Slope", inst.Slope, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("SlopeAccuracy", inst.SlopeAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationSliceToForm("Reflector", &inst.Reflector, func() []*aixmfeatures.ReflectorPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ReflectorPropertyType]() }, "aixmfeatures.ReflectorPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_35 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_35]() }, "aixmfeatures.A_extension_35", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSlicePropertyTypes {
				if src.PrecisionApproachRadarTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType", "PrecisionApproachRadarTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.PrecisionApproachRadarType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType]() }, "aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.PrecisionApproachRadar == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "PrecisionApproachRadar", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("PrimarySurveillanceRadarTimeSlice", inst.PrimarySurveillanceRadarTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrimarySurveillanceRadarType", "TimeSlice", inst, func() []*aixmfeatures.PrimarySurveillanceRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarType) *[]*aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.PrimarySurveillanceRadarTimeSliceType:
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
		StageSetAssociationFieldToForm("SerialNumber", inst.SerialNumber, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("Range_XSD", inst.Range_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationFieldToForm("RangeAccuracy", inst.RangeAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationFieldToForm("DualChannel", inst.DualChannel, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MovingTargetIndicator", inst.MovingTargetIndicator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("StandbyPower", inst.StandbyPower, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStandbyPowerType](), probe.formStage)
		StageSetAssociationFieldToForm("Digital", inst.Digital, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MilitaryUseOnly", inst.MilitaryUseOnly, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("SpecialUseOnly", inst.SpecialUseOnly, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("SpecialAircraftOnly", inst.SpecialAircraftOnly, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationSliceToForm("Contact", &inst.Contact, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("VerticalCoverageAltitude", inst.VerticalCoverageAltitude, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), probe.formStage)
		StageSetAssociationFieldToForm("VerticalCoverageDistance", inst.VerticalCoverageDistance, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationFieldToForm("VerticalCoverageAzimuth", inst.VerticalCoverageAzimuth, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("AntennaTiltFixed", inst.AntennaTiltFixed, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("TiltAngle", inst.TiltAngle, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("AutomatedRadarTerminalSystem", inst.AutomatedRadarTerminalSystem, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), probe.formStage)
		StageSetAssociationSliceToForm("GroundStation", &inst.GroundStation, func() []*aixmfeatures.SurveillanceGroundStationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurveillanceGroundStationPropertyType]() }, "aixmfeatures.SurveillanceGroundStationPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodePrimaryRadarType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_36 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_36]() }, "aixmfeatures.A_extension_36", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSlicePropertyTypes {
				if src.PrimarySurveillanceRadarTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType", "PrimarySurveillanceRadarTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.PrimarySurveillanceRadarType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType]() }, "aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.PrimarySurveillanceRadar == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "PrimarySurveillanceRadar", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.RadarComponentPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("RadarComponent", inst.RadarComponent, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RadarComponentType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadarSystemTimeSliceType", "RadarEquipment", inst, func() []*aixmfeatures.RadarSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() }, func(owner *aixmfeatures.RadarSystemTimeSliceType) *[]*aixmfeatures.RadarComponentPropertyType { return &owner.RadarEquipment }, formGroup, probe)
	case *aixmfeatures.RadarComponentType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("CollocationGroup", inst.CollocationGroup, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.NoSequenceType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("TheRadarEquipment", inst.TheRadarEquipment, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RadarEquipmentPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_37 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_37]() }, "aixmfeatures.A_extension_37", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarComponentPropertyTypes {
				if src.RadarComponent == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarComponentPropertyType", "RadarComponent", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.RadarEquipmentPropertyType:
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarComponentTypes {
				if src.TheRadarEquipment == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarComponentType", "TheRadarEquipment", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.RadarSystemTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("RadarSystemTimeSlice", inst.RadarSystemTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RadarSystemTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadarSystemType", "TimeSlice", inst, func() []*aixmfeatures.RadarSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemType]() }, func(owner *aixmfeatures.RadarSystemType) *[]*aixmfeatures.RadarSystemTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.RadarSystemTimeSliceType:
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
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadarServiceType](), probe.formStage)
		StageSetAssociationFieldToForm("Model", inst.Model, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), probe.formStage)
		StageSetAssociationFieldToForm("GeneralTerrainMonitor", inst.GeneralTerrainMonitor, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("BroadcastIdentifier", inst.BroadcastIdentifier, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), probe.formStage)
		StageSetAssociationSliceToForm("RadarEquipment", &inst.RadarEquipment, func() []*aixmfeatures.RadarComponentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarComponentPropertyType]() }, "aixmfeatures.RadarComponentPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Office", &inst.Office, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, "aixmfeatures.OrganisationAuthorityPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("AirportHeliport", inst.AirportHeliport, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("PARRunway", &inst.PARRunway, func() []*aixmfeatures.RunwayPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RunwayPropertyType]() }, "aixmfeatures.RunwayPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_38 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_38]() }, "aixmfeatures.A_extension_38", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTimeSlicePropertyTypes {
				if src.RadarSystemTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemTimeSlicePropertyType", "RadarSystemTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.RadarSystemType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.RadarSystemTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSlicePropertyType]() }, "aixmfeatures.RadarSystemTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.RadarSystem == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "RadarSystem", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.ReflectorPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Reflector", inst.Reflector, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ReflectorType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "Reflector", inst, func() []*aixmfeatures.PrecisionApproachRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSliceType]() }, func(owner *aixmfeatures.PrecisionApproachRadarTimeSliceType) *[]*aixmfeatures.ReflectorPropertyType { return &owner.Reflector }, formGroup, probe)
	case *aixmfeatures.ReflectorType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeReflectorType](), probe.formStage)
		StageSetAssociationFieldToForm("TouchdownReflector", inst.TouchdownReflector, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_39 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_39]() }, "aixmfeatures.A_extension_39", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ReflectorPropertyTypes {
				if src.Reflector == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ReflectorPropertyType", "Reflector", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.PointChoice_runwayPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "PointChoice_runwayPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTimeSliceTypes {
				if src.RunwayPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointTimeSliceType", "RunwayPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.PointChoice_runwayPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "PointChoice_runwayPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.Location_runwayPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "Location_runwayPoint", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.RunwayDirectionPropertyType:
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

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidTimeSliceType", "RunwayDirection", inst, func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.RunwayDirectionPropertyType { return &owner.RunwayDirection }, formGroup, probe)
	case *aixmfeatures.RunwayPropertyType:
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

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadarSystemTimeSliceType", "PARRunway", inst, func() []*aixmfeatures.RadarSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() }, func(owner *aixmfeatures.RadarSystemTimeSliceType) *[]*aixmfeatures.RunwayPropertyType { return &owner.PARRunway }, formGroup, probe)
	case *aixmfeatures.SDFTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("SDFTimeSlice", inst.SDFTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SDFTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SDFType", "TimeSlice", inst, func() []*aixmfeatures.SDFType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFType]() }, func(owner *aixmfeatures.SDFType) *[]*aixmfeatures.SDFTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.SDFTimeSliceType:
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
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionClass", inst.EmissionClass, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("Mobile", inst.Mobile, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, "aixmfeatures.AuthorityForNavaidEquipmentPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, "aixmfeatures.NavaidEquipmentMonitoringPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, "aixmfeatures.NavaidOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Frequency", inst.Frequency, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticBearing", inst.MagneticBearing, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("TrueBearing", inst.TrueBearing, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_18 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_18]() }, "aixmfeatures.A_extension_18", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSlicePropertyTypes {
				if src.SDFTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSlicePropertyType", "SDFTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SDFType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.SDFTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSlicePropertyType]() }, "aixmfeatures.SDFTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.SDF == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "SDF", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("SecondarySurveillanceRadarTimeSlice", inst.SecondarySurveillanceRadarTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SecondarySurveillanceRadarType", "TimeSlice", inst, func() []*aixmfeatures.SecondarySurveillanceRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarType) *[]*aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.SecondarySurveillanceRadarTimeSliceType:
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
		StageSetAssociationFieldToForm("SerialNumber", inst.SerialNumber, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("Range_XSD", inst.Range_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationFieldToForm("RangeAccuracy", inst.RangeAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationFieldToForm("DualChannel", inst.DualChannel, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MovingTargetIndicator", inst.MovingTargetIndicator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("StandbyPower", inst.StandbyPower, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStandbyPowerType](), probe.formStage)
		StageSetAssociationFieldToForm("Digital", inst.Digital, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MilitaryUseOnly", inst.MilitaryUseOnly, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("SpecialUseOnly", inst.SpecialUseOnly, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("SpecialAircraftOnly", inst.SpecialAircraftOnly, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationSliceToForm("Contact", &inst.Contact, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, "aixmfeatures.ContactInformationPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("VerticalCoverageAltitude", inst.VerticalCoverageAltitude, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), probe.formStage)
		StageSetAssociationFieldToForm("VerticalCoverageDistance", inst.VerticalCoverageDistance, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), probe.formStage)
		StageSetAssociationFieldToForm("VerticalCoverageAzimuth", inst.VerticalCoverageAzimuth, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), probe.formStage)
		StageSetAssociationFieldToForm("AntennaTiltFixed", inst.AntennaTiltFixed, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("TiltAngle", inst.TiltAngle, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("AutomatedRadarTerminalSystem", inst.AutomatedRadarTerminalSystem, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), probe.formStage)
		StageSetAssociationSliceToForm("GroundStation", &inst.GroundStation, func() []*aixmfeatures.SurveillanceGroundStationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurveillanceGroundStationPropertyType]() }, "aixmfeatures.SurveillanceGroundStationPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Transponder", inst.Transponder, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTransponderType](), probe.formStage)
		StageSetAssociationFieldToForm("Autonomous", inst.Autonomous, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Monopulse", inst.Monopulse, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_40 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_40]() }, "aixmfeatures.A_extension_40", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSlicePropertyTypes {
				if src.SecondarySurveillanceRadarTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType", "SecondarySurveillanceRadarTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SecondarySurveillanceRadarType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType]() }, "aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.SecondarySurveillanceRadar == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "SecondarySurveillanceRadar", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("SignificantPointInAirspaceTimeSlice", inst.SignificantPointInAirspaceTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SignificantPointInAirspaceTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SignificantPointInAirspaceType", "TimeSlice", inst, func() []*aixmfeatures.SignificantPointInAirspaceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceType]() }, func(owner *aixmfeatures.SignificantPointInAirspaceType) *[]*aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.SignificantPointInAirspaceTimeSliceType:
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
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAirspacePointRoleType](), probe.formStage)
		StageSetAssociationFieldToForm("RelativeLocation", inst.RelativeLocation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAirspacePointPositionType](), probe.formStage)
		StageSetAssociationFieldToForm("ContainingAirspace", inst.ContainingAirspace, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirspacePropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Location_fixDesignatedPoint", inst.Location_fixDesignatedPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Location_navaidSystem", inst.Location_navaidSystem, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Location_position", inst.Location_position, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Location_runwayPoint", inst.Location_runwayPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RunwayCentrelinePointPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Location_aimingPoint", inst.Location_aimingPoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TouchDownLiftOffPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Location_airportReferencePoint", inst.Location_airportReferencePoint, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_27 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_27]() }, "aixmfeatures.A_extension_27", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSlicePropertyTypes {
				if src.SignificantPointInAirspaceTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType", "SignificantPointInAirspaceTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SignificantPointInAirspaceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType]() }, "aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.SignificantPointInAirspace == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "SignificantPointInAirspace", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SpecialNavigationStationStatusPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("SpecialNavigationStationStatus", inst.SpecialNavigationStationStatus, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialNavigationStationStatusType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "Availability", inst, func() []*aixmfeatures.SpecialNavigationStationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationStationTimeSliceType) *[]*aixmfeatures.SpecialNavigationStationStatusPropertyType { return &owner.Availability }, formGroup, probe)
	case *aixmfeatures.SpecialNavigationStationStatusType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationSliceToForm("TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, "aixmfeatures.TimesheetPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, "aixmfeatures.OrganisationAuthorityPropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("OperationalStatus", inst.OperationalStatus, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStatusNavaidType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_20 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_20]() }, "aixmfeatures.A_extension_20", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationStatusPropertyTypes {
				if src.SpecialNavigationStationStatus == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationStatusPropertyType", "SpecialNavigationStationStatus", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SpecialNavigationStationTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("SpecialNavigationStationTimeSlice", inst.SpecialNavigationStationTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialNavigationStationTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationStationType", "TimeSlice", inst, func() []*aixmfeatures.SpecialNavigationStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationType]() }, func(owner *aixmfeatures.SpecialNavigationStationType) *[]*aixmfeatures.SpecialNavigationStationTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.SpecialNavigationStationTimeSliceType:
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
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeSpecialNavigationStationType](), probe.formStage)
		StageSetAssociationFieldToForm("Frequency", inst.Frequency, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), probe.formStage)
		StageSetAssociationFieldToForm("Emission", inst.Emission, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("SystemChain", inst.SystemChain, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialNavigationSystemPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("ResponsibleOrganisation", inst.ResponsibleOrganisation, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AuthorityForSpecialNavigationStationPropertyType](), probe.formStage)
		StageSetAssociationFieldToForm("Position", inst.Position, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.SpecialNavigationStationStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusPropertyType]() }, "aixmfeatures.SpecialNavigationStationStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_19 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_19]() }, "aixmfeatures.A_extension_19", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTimeSlicePropertyTypes {
				if src.SpecialNavigationStationTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationTimeSlicePropertyType", "SpecialNavigationStationTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SpecialNavigationStationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.SpecialNavigationStationTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationTimeSlicePropertyType]() }, "aixmfeatures.SpecialNavigationStationTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.SpecialNavigationStation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "SpecialNavigationStation", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SpecialNavigationSystemPropertyType:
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTimeSliceTypes {
				if src.SystemChain == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "SystemChain", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("SpecialNavigationSystemTimeSlice", inst.SpecialNavigationSystemTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialNavigationSystemTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationSystemType", "TimeSlice", inst, func() []*aixmfeatures.SpecialNavigationSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemType]() }, func(owner *aixmfeatures.SpecialNavigationSystemType) *[]*aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.SpecialNavigationSystemTimeSliceType:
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
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeSpecialNavigationSystemType](), probe.formStage)
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeSpecialNavigationChainDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("ResponsibleOrganisation", inst.ResponsibleOrganisation, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AuthorityForSpecialNavigationSystemPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_21 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_21]() }, "aixmfeatures.A_extension_21", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationSystemTimeSlicePropertyTypes {
				if src.SpecialNavigationSystemTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType", "SpecialNavigationSystemTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SpecialNavigationSystemType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType]() }, "aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.SpecialNavigationSystem == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "SpecialNavigationSystem", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.SurveillanceGroundStationPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("SurveillanceGroundStation", inst.SurveillanceGroundStation, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SurveillanceGroundStationType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "GroundStation", inst, func() []*aixmfeatures.PrimarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.SurveillanceGroundStationPropertyType { return &owner.GroundStation }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "GroundStation", inst, func() []*aixmfeatures.SecondarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.SurveillanceGroundStationPropertyType { return &owner.GroundStation }, formGroup, probe)
	case *aixmfeatures.SurveillanceGroundStationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("VideoMap", inst.VideoMap, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("TheUnit", inst.TheUnit, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_41 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_41]() }, "aixmfeatures.A_extension_41", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SurveillanceGroundStationPropertyTypes {
				if src.SurveillanceGroundStation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SurveillanceGroundStationPropertyType", "SurveillanceGroundStation", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.TACANTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("TACANTimeSlice", inst.TACANTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TACANTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TACANType", "TimeSlice", inst, func() []*aixmfeatures.TACANType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANType]() }, func(owner *aixmfeatures.TACANType) *[]*aixmfeatures.TACANTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.TACANTimeSliceType:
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
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionClass", inst.EmissionClass, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("Mobile", inst.Mobile, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, "aixmfeatures.AuthorityForNavaidEquipmentPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, "aixmfeatures.NavaidEquipmentMonitoringPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, "aixmfeatures.NavaidOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Channel", inst.Channel, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTACANChannelType](), probe.formStage)
		StageSetAssociationFieldToForm("Declination", inst.Declination, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_22 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_22]() }, "aixmfeatures.A_extension_22", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSlicePropertyTypes {
				if src.TACANTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSlicePropertyType", "TACANTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.TACANType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.TACANTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSlicePropertyType]() }, "aixmfeatures.TACANTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.TACAN == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "TACAN", refNames, formGroup, probe.formStage)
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
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_33 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_33]() }, "aixmfeatures.A_extension_33", formGroup, probe)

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

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidEquipmentMonitoringType", "TimeInterval", inst, func() []*aixmfeatures.NavaidEquipmentMonitoringType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringType]() }, func(owner *aixmfeatures.NavaidEquipmentMonitoringType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidOperationalStatusType", "TimeInterval", inst, func() []*aixmfeatures.NavaidOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusType]() }, func(owner *aixmfeatures.NavaidOperationalStatusType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OnlineContactType", "TimeInterval", inst, func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PostalAddressType", "TimeInterval", inst, func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationStationStatusType", "TimeInterval", inst, func() []*aixmfeatures.SpecialNavigationStationStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusType]() }, func(owner *aixmfeatures.SpecialNavigationStationStatusType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TelephoneContactType", "TimeInterval", inst, func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formGroup, probe)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.PointChoice_aimingPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "PointChoice_aimingPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTimeSliceTypes {
				if src.AimingPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointTimeSliceType", "AimingPoint", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.PointChoice_aimingPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "PointChoice_aimingPoint", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidTimeSliceType", "TouchDownLiftOff", inst, func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.TouchDownLiftOffPropertyType { return &owner.TouchDownLiftOff }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.Location_aimingPoint == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "Location_aimingPoint", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.SurveillanceGroundStationTypes {
				if src.TheUnit == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SurveillanceGroundStationType", "TheUnit", refNames, formGroup, probe.formStage)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.CheckPointFacility == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "CheckPointFacility", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.VORTimeSlicePropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("VORTimeSlice", inst.VORTimeSlice, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.VORTimeSliceType](), probe.formStage)

		StageSetAssociationReverseSliceToForm("aixmfeatures.VORType", "TimeSlice", inst, func() []*aixmfeatures.VORType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORType]() }, func(owner *aixmfeatures.VORType) *[]*aixmfeatures.VORTimeSlicePropertyType { return &owner.TimeSlice }, formGroup, probe)
	case *aixmfeatures.VORTimeSliceType:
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
		StageSetAssociationFieldToForm("Designator", inst.Designator, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), probe.formStage)
		StageSetAssociationFieldToForm("EmissionClass", inst.EmissionClass, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), probe.formStage)
		StageSetAssociationFieldToForm("Mobile", inst.Mobile, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariation", inst.MagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationFieldToForm("MagneticVariationAccuracy", inst.MagneticVariationAccuracy, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), probe.formStage)
		StageSetAssociationFieldToForm("DateMagneticVariation", inst.DateMagneticVariation, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), probe.formStage)
		StageSetAssociationFieldToForm("FlightChecked", inst.FlightChecked, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), probe.formStage)
		StageSetAssociationFieldToForm("Location", inst.Location, formGroup, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, "aixmfeatures.AuthorityForNavaidEquipmentPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, "aixmfeatures.NavaidEquipmentMonitoringPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, "aixmfeatures.NavaidOperationalStatusPropertyType", formGroup, probe)
		StageSetAssociationSliceToForm("Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, "aixmfeatures.NotePropertyType", formGroup, probe)
		StageSetAssociationFieldToForm("Type_XSD", inst.Type_XSD, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeVORType](), probe.formStage)
		StageSetAssociationFieldToForm("Frequency", inst.Frequency, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), probe.formStage)
		StageSetAssociationFieldToForm("ZeroBearingDirection", inst.ZeroBearingDirection, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNorthReferenceType](), probe.formStage)
		StageSetAssociationFieldToForm("Declination", inst.Declination, formGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), probe.formStage)
		StageSetAssociationSliceToForm("Extension", &inst.Extension, func() []*aixmfeatures.A_extension_23 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_23]() }, "aixmfeatures.A_extension_23", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSlicePropertyTypes {
				if src.VORTimeSlice == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSlicePropertyType", "VORTimeSlice", refNames, formGroup, probe.formStage)
		}
	case *aixmfeatures.VORType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Id", inst.Id, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Description", inst.Description, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Identifier", inst.Identifier, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), probe.formStage)
		StageSetAssociationSliceToForm("NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, "gml.CodeType", formGroup, probe)
		StageSetAssociationFieldToForm("BoundedBy", inst.BoundedBy, formGroup, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), probe.formStage)
		StageSetAssociationFieldToForm("FeatureMetadata", inst.FeatureMetadata, formGroup, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), probe.formStage)
		StageSetAssociationSliceToForm("TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.VORTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSlicePropertyType]() }, "aixmfeatures.VORTimeSlicePropertyType", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BasicMessageMemberAIXMPropertyTypes {
				if src.VOR == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BasicMessageMemberAIXMPropertyType", "VOR", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeAirspacePointPositionType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.RelativeLocation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "RelativeLocation", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeAirspacePointRoleType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeAltitudeUseType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.AltitudeInterpretation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "AltitudeInterpretation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.AltitudeInterpretation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "AltitudeInterpretation", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeAuralMorseType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.AuralMorseCode == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "AuralMorseCode", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeAuthorityRoleType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AuthorityForNavaidEquipmentTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AuthorityForNavaidEquipmentType", "Type_XSD", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AuthorityForSpecialNavigationStationTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AuthorityForSpecialNavigationStationType", "Type_XSD", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AuthorityForSpecialNavigationSystemTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AuthorityForSpecialNavigationSystemType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeBearingType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.AngleType == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "AngleType", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeCardinalDirectionType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.CardinalDirection == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "CardinalDirection", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeCheckpointCategoryType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.Category == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "Category", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.Category == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "Category", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeCourseQualityILSType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSliceTypes {
				if src.CourseQuality == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSliceType", "CourseQuality", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeDMEChannelType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.Channel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "Channel", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeDMEType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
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
	case *aixmdatatypes.CodeDesignatedPointDesignatorType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeDesignatedPointType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeDirectionReferenceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.IndicationDirection == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "IndicationDirection", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeDistanceIndicationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeEmissionBandType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.EmissionBand == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "EmissionBand", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeILSBackCourseType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.BackCourseUsable == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "BackCourseUsable", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeIntegrityLevelILSType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSliceTypes {
				if src.IntegrityLevel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSliceType", "IntegrityLevel", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeMLSAzimuthType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeMLSChannelType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.Channel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "Channel", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeMarkerBeaconSignalType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.Class == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "Class", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeNDBUsageType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.Class == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "Class", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeNavaidDesignatorType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeNavaidPurposeType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSliceTypes {
				if src.Purpose == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSliceType", "Purpose", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeNavaidServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeNorthReferenceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.ZeroBearingDirection == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "ZeroBearingDirection", refNames, formGroup, probe.formStage)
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
	case *aixmdatatypes.CodePARType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.PrecisionApproachRadarType == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "PrecisionApproachRadarType", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodePositionInILSType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidComponentTypes {
				if src.MarkerPosition == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidComponentType", "MarkerPosition", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodePrimaryRadarType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeRadarServiceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeRadioEmissionType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.EmissionClass == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "EmissionClass", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.EmissionClass == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "EmissionClass", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.EmissionClass == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "EmissionClass", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.EmissionClass == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "EmissionClass", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.EmissionClass == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "EmissionClass", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.EmissionClass == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "EmissionClass", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.EmissionClass == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "EmissionClass", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.EmissionClass == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "EmissionClass", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.EmissionClass == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "EmissionClass", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTimeSliceTypes {
				if src.Emission == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "Emission", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.EmissionClass == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "EmissionClass", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.EmissionClass == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "EmissionClass", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeRadioSignalType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidOperationalStatusTypes {
				if src.SignalType == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidOperationalStatusType", "SignalType", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeReflectorType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ReflectorTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ReflectorType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeSignalPerformanceILSType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSliceTypes {
				if src.SignalPerformance == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSliceType", "SignalPerformance", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeSpecialNavigationChainDesignatorType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationSystemTimeSliceTypes {
				if src.Designator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationSystemTimeSliceType", "Designator", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeSpecialNavigationStationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeSpecialNavigationSystemType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationSystemTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationSystemTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeStandbyPowerType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.StandbyPower == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "StandbyPower", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.StandbyPower == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "StandbyPower", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.StandbyPower == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "StandbyPower", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeStatusNavaidType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidOperationalStatusTypes {
				if src.OperationalStatus == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidOperationalStatusType", "OperationalStatus", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationStatusTypes {
				if src.OperationalStatus == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationStatusType", "OperationalStatus", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeTACANChannelType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.Channel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "Channel", refNames, formGroup, probe.formStage)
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
	case *aixmdatatypes.CodeTransponderType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.Transponder == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "Transponder", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeVORType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.Type_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "Type_XSD", refNames, formGroup, probe.formStage)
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
	case *aixmdatatypes.CodeVerticalReferenceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.UpperLimitReference == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "UpperLimitReference", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.LowerLimitReference == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "LowerLimitReference", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.UpperLimitReference == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "UpperLimitReference", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.LowerLimitReference == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "LowerLimitReference", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.CodeYesNoType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.Mobile == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "Mobile", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.Mobile == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "Mobile", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.Mobile == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "Mobile", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.Doppler == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "Doppler", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.Mobile == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "Mobile", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.Mobile == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "Mobile", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.Mobile == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "Mobile", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.Mobile == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "Mobile", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.Mobile == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "Mobile", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidComponentTypes {
				if src.ProvidesNavigableLocation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidComponentType", "ProvidesNavigableLocation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidEquipmentMonitoringTypes {
				if src.Monitored == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidEquipmentMonitoringType", "Monitored", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.DualChannel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "DualChannel", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.MovingTargetIndicator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "MovingTargetIndicator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.Digital == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "Digital", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.MilitaryUseOnly == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "MilitaryUseOnly", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.SpecialUseOnly == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "SpecialUseOnly", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.SpecialAircraftOnly == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "SpecialAircraftOnly", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.DualChannel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "DualChannel", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.MovingTargetIndicator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "MovingTargetIndicator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.Digital == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "Digital", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.MilitaryUseOnly == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "MilitaryUseOnly", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.SpecialUseOnly == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "SpecialUseOnly", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.SpecialAircraftOnly == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "SpecialAircraftOnly", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.AntennaTiltFixed == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "AntennaTiltFixed", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTimeSliceTypes {
				if src.GeneralTerrainMonitor == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemTimeSliceType", "GeneralTerrainMonitor", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.Mobile == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "Mobile", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.DualChannel == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "DualChannel", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.MovingTargetIndicator == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "MovingTargetIndicator", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.Digital == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "Digital", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.MilitaryUseOnly == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "MilitaryUseOnly", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.SpecialUseOnly == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "SpecialUseOnly", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.SpecialAircraftOnly == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "SpecialAircraftOnly", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.AntennaTiltFixed == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "AntennaTiltFixed", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.Autonomous == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "Autonomous", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.Monopulse == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "Monopulse", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SurveillanceGroundStationTypes {
				if src.VideoMap == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SurveillanceGroundStationType", "VideoMap", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.Mobile == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "Mobile", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.Mobile == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "Mobile", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.FlightChecked == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "FlightChecked", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.DateMonthDayType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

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
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.DateMagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "DateMagneticVariation", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.NoSequenceType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidComponentTypes {
				if src.CollocationGroup == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidComponentType", "CollocationGroup", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarComponentTypes {
				if src.CollocationGroup == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarComponentType", "CollocationGroup", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.SerialNumber == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "SerialNumber", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.SerialNumber == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "SerialNumber", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.AutomatedRadarTerminalSystem == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "AutomatedRadarTerminalSystem", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTimeSliceTypes {
				if src.BroadcastIdentifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemTimeSliceType", "BroadcastIdentifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.SerialNumber == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "SerialNumber", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.AutomatedRadarTerminalSystem == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "AutomatedRadarTerminalSystem", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.TextNameType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTimeSliceTypes {
				if src.Model == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemTimeSliceType", "Model", refNames, formGroup, probe.formStage)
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
	case *aixmdatatypes.ValAngleType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.TrueBearingAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "TrueBearingAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.AngleProportionalLeft == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "AngleProportionalLeft", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.AngleProportionalRight == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "AngleProportionalRight", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.AngleCoverLeft == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "AngleCoverLeft", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.AngleCoverRight == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "AngleCoverRight", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.AngleNominal == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "AngleNominal", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.AngleMinimum == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "AngleMinimum", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.AngleSpan == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "AngleSpan", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.AngleAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "AngleAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.Slope == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "Slope", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.AngleAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "AngleAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.MagneticBearingAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "MagneticBearingAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.TrueBearingAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "TrueBearingAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.WidthCourse == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "WidthCourse", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.WidthCourseAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "WidthCourseAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.Slope == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "Slope", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.SlopeAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "SlopeAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.TiltAngle == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "TiltAngle", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.TiltAngle == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "TiltAngle", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.MagneticVariationAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "MagneticVariationAccuracy", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.ValBearingType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.Angle == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "Angle", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.TrueAngle == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "TrueAngle", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.TrueBearing == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "TrueBearing", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.MagneticBearing == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "MagneticBearing", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.Angle == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "Angle", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.Angle == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "Angle", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.MagneticBearing == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "MagneticBearing", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.TrueBearing == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "TrueBearing", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.AxisBearing == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "AxisBearing", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.VerticalCoverageAzimuth == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "VerticalCoverageAzimuth", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.MagneticBearing == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "MagneticBearing", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.TrueBearing == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "TrueBearing", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.VerticalCoverageAzimuth == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "VerticalCoverageAzimuth", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.Distance == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "Distance", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.Distance == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "Distance", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.Displace == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "Displace", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.Distance == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "Distance", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.Range_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "Range_XSD", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.RangeAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "RangeAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.Range_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "Range_XSD", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.RangeAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "RangeAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.VerticalCoverageDistance == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "VerticalCoverageDistance", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.Range_XSD == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "Range_XSD", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.RangeAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "RangeAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.VerticalCoverageDistance == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "VerticalCoverageDistance", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.ValDistanceVerticalType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Uom", inst.Uom, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.MinimumReceptionAltitude == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "MinimumReceptionAltitude", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.UpperLimit == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "UpperLimit", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.LowerLimit == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "LowerLimit", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.UpperLimit == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "UpperLimit", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.LowerLimit == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "LowerLimit", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.MinimumReceptionAltitude == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "MinimumReceptionAltitude", refNames, formGroup, probe.formStage)
		}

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
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.Rdh == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "Rdh", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.RdhAccuracy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "RdhAccuracy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.VerticalCoverageAltitude == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "VerticalCoverageAltitude", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.VerticalCoverageAltitude == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "VerticalCoverageAltitude", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.ValDurationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Uom", inst.Uom, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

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
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.GhostFrequency == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "GhostFrequency", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.Frequency == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "Frequency", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.Frequency == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "Frequency", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.Frequency == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "Frequency", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.Frequency == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "Frequency", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.Frequency == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "Frequency", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTimeSliceTypes {
				if src.Frequency == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "Frequency", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.Frequency == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "Frequency", refNames, formGroup, probe.formStage)
		}
	case *aixmdatatypes.ValMagneticVariationType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NilReason", inst.NilReason, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EnclosedText", inst.EnclosedText, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.Declination == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "Declination", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.Declination == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "Declination", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.MagneticVariation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "MagneticVariation", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.Declination == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "Declination", refNames, formGroup, probe.formStage)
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

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension", "AbstractElevatedPointExtension", inst, func() []*aixmfeatures.A_extension { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension]() }, func(owner *aixmfeatures.A_extension) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractElevatedPointExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_1", "AbstractAuthorityForNavaidEquipmentExtension", inst, func() []*aixmfeatures.A_extension_1 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_1]() }, func(owner *aixmfeatures.A_extension_1) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAuthorityForNavaidEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_10", "AbstractGlidepathExtension", inst, func() []*aixmfeatures.A_extension_10 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_10]() }, func(owner *aixmfeatures.A_extension_10) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractGlidepathExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_10", "AbstractNavaidEquipmentExtension", inst, func() []*aixmfeatures.A_extension_10 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_10]() }, func(owner *aixmfeatures.A_extension_10) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_11", "AbstractLocalizerExtension", inst, func() []*aixmfeatures.A_extension_11 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_11]() }, func(owner *aixmfeatures.A_extension_11) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractLocalizerExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_11", "AbstractNavaidEquipmentExtension", inst, func() []*aixmfeatures.A_extension_11 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_11]() }, func(owner *aixmfeatures.A_extension_11) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_12", "AbstractMarkerBeaconExtension", inst, func() []*aixmfeatures.A_extension_12 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_12]() }, func(owner *aixmfeatures.A_extension_12) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractMarkerBeaconExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_12", "AbstractNavaidEquipmentExtension", inst, func() []*aixmfeatures.A_extension_12 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_12]() }, func(owner *aixmfeatures.A_extension_12) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_13", "AbstractNavaidExtension", inst, func() []*aixmfeatures.A_extension_13 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_13]() }, func(owner *aixmfeatures.A_extension_13) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_14", "AbstractNavaidComponentExtension", inst, func() []*aixmfeatures.A_extension_14 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_14]() }, func(owner *aixmfeatures.A_extension_14) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidComponentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_15", "AbstractPropertiesWithScheduleExtension", inst, func() []*aixmfeatures.A_extension_15 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_15]() }, func(owner *aixmfeatures.A_extension_15) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_15", "AbstractNavaidEquipmentMonitoringExtension", inst, func() []*aixmfeatures.A_extension_15 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_15]() }, func(owner *aixmfeatures.A_extension_15) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentMonitoringExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_16", "AbstractPropertiesWithScheduleExtension", inst, func() []*aixmfeatures.A_extension_16 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_16]() }, func(owner *aixmfeatures.A_extension_16) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_16", "AbstractNavaidOperationalStatusExtension", inst, func() []*aixmfeatures.A_extension_16 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_16]() }, func(owner *aixmfeatures.A_extension_16) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidOperationalStatusExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_17", "AbstractNDBExtension", inst, func() []*aixmfeatures.A_extension_17 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_17]() }, func(owner *aixmfeatures.A_extension_17) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNDBExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_17", "AbstractNavaidEquipmentExtension", inst, func() []*aixmfeatures.A_extension_17 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_17]() }, func(owner *aixmfeatures.A_extension_17) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_18", "AbstractSDFExtension", inst, func() []*aixmfeatures.A_extension_18 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_18]() }, func(owner *aixmfeatures.A_extension_18) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSDFExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_18", "AbstractNavaidEquipmentExtension", inst, func() []*aixmfeatures.A_extension_18 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_18]() }, func(owner *aixmfeatures.A_extension_18) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_19", "AbstractSpecialNavigationStationExtension", inst, func() []*aixmfeatures.A_extension_19 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_19]() }, func(owner *aixmfeatures.A_extension_19) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSpecialNavigationStationExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_2", "AbstractAuthorityForSpecialNavigationStationExtension", inst, func() []*aixmfeatures.A_extension_2 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_2]() }, func(owner *aixmfeatures.A_extension_2) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAuthorityForSpecialNavigationStationExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_20", "AbstractPropertiesWithScheduleExtension", inst, func() []*aixmfeatures.A_extension_20 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_20]() }, func(owner *aixmfeatures.A_extension_20) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_20", "AbstractSpecialNavigationStationStatusExtension", inst, func() []*aixmfeatures.A_extension_20 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_20]() }, func(owner *aixmfeatures.A_extension_20) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSpecialNavigationStationStatusExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_21", "AbstractSpecialNavigationSystemExtension", inst, func() []*aixmfeatures.A_extension_21 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_21]() }, func(owner *aixmfeatures.A_extension_21) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSpecialNavigationSystemExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_22", "AbstractTACANExtension", inst, func() []*aixmfeatures.A_extension_22 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_22]() }, func(owner *aixmfeatures.A_extension_22) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractTACANExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_22", "AbstractNavaidEquipmentExtension", inst, func() []*aixmfeatures.A_extension_22 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_22]() }, func(owner *aixmfeatures.A_extension_22) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_23", "AbstractVORExtension", inst, func() []*aixmfeatures.A_extension_23 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_23]() }, func(owner *aixmfeatures.A_extension_23) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractVORExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_23", "AbstractNavaidEquipmentExtension", inst, func() []*aixmfeatures.A_extension_23 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_23]() }, func(owner *aixmfeatures.A_extension_23) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_24", "AbstractAngleIndicationExtension", inst, func() []*aixmfeatures.A_extension_24 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_24]() }, func(owner *aixmfeatures.A_extension_24) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAngleIndicationExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_25", "AbstractDistanceIndicationExtension", inst, func() []*aixmfeatures.A_extension_25 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_25]() }, func(owner *aixmfeatures.A_extension_25) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractDistanceIndicationExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_26", "AbstractDesignatedPointExtension", inst, func() []*aixmfeatures.A_extension_26 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_26]() }, func(owner *aixmfeatures.A_extension_26) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractDesignatedPointExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_27", "AbstractSignificantPointInAirspaceExtension", inst, func() []*aixmfeatures.A_extension_27 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_27]() }, func(owner *aixmfeatures.A_extension_27) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSignificantPointInAirspaceExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_28", "AbstractLinguisticNoteExtension", inst, func() []*aixmfeatures.A_extension_28 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_28]() }, func(owner *aixmfeatures.A_extension_28) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractLinguisticNoteExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_29", "AbstractNoteExtension", inst, func() []*aixmfeatures.A_extension_29 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_29]() }, func(owner *aixmfeatures.A_extension_29) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNoteExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_3", "AbstractAuthorityForSpecialNavigationSystemExtension", inst, func() []*aixmfeatures.A_extension_3 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_3]() }, func(owner *aixmfeatures.A_extension_3) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAuthorityForSpecialNavigationSystemExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_30", "AbstractContactInformationExtension", inst, func() []*aixmfeatures.A_extension_30 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_30]() }, func(owner *aixmfeatures.A_extension_30) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractContactInformationExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_31", "AbstractPropertiesWithScheduleExtension", inst, func() []*aixmfeatures.A_extension_31 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_31]() }, func(owner *aixmfeatures.A_extension_31) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_31", "AbstractOnlineContactExtension", inst, func() []*aixmfeatures.A_extension_31 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_31]() }, func(owner *aixmfeatures.A_extension_31) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractOnlineContactExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_32", "AbstractPropertiesWithScheduleExtension", inst, func() []*aixmfeatures.A_extension_32 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_32]() }, func(owner *aixmfeatures.A_extension_32) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_32", "AbstractPostalAddressExtension", inst, func() []*aixmfeatures.A_extension_32 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_32]() }, func(owner *aixmfeatures.A_extension_32) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPostalAddressExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_33", "AbstractPropertiesWithScheduleExtension", inst, func() []*aixmfeatures.A_extension_33 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_33]() }, func(owner *aixmfeatures.A_extension_33) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_33", "AbstractTelephoneContactExtension", inst, func() []*aixmfeatures.A_extension_33 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_33]() }, func(owner *aixmfeatures.A_extension_33) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractTelephoneContactExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_34", "AbstractTimesheetExtension", inst, func() []*aixmfeatures.A_extension_34 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_34]() }, func(owner *aixmfeatures.A_extension_34) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractTimesheetExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_35", "AbstractPrecisionApproachRadarExtension", inst, func() []*aixmfeatures.A_extension_35 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_35]() }, func(owner *aixmfeatures.A_extension_35) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPrecisionApproachRadarExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_35", "AbstractRadarEquipmentExtension", inst, func() []*aixmfeatures.A_extension_35 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_35]() }, func(owner *aixmfeatures.A_extension_35) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRadarEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_36", "AbstractPrimarySurveillanceRadarExtension", inst, func() []*aixmfeatures.A_extension_36 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_36]() }, func(owner *aixmfeatures.A_extension_36) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPrimarySurveillanceRadarExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_36", "AbstractSurveillanceRadarExtension", inst, func() []*aixmfeatures.A_extension_36 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_36]() }, func(owner *aixmfeatures.A_extension_36) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSurveillanceRadarExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_36", "AbstractRadarEquipmentExtension", inst, func() []*aixmfeatures.A_extension_36 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_36]() }, func(owner *aixmfeatures.A_extension_36) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRadarEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_37", "AbstractRadarComponentExtension", inst, func() []*aixmfeatures.A_extension_37 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_37]() }, func(owner *aixmfeatures.A_extension_37) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRadarComponentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_38", "AbstractRadarSystemExtension", inst, func() []*aixmfeatures.A_extension_38 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_38]() }, func(owner *aixmfeatures.A_extension_38) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRadarSystemExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_39", "AbstractReflectorExtension", inst, func() []*aixmfeatures.A_extension_39 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_39]() }, func(owner *aixmfeatures.A_extension_39) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractReflectorExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_4", "AbstractAzimuthExtension", inst, func() []*aixmfeatures.A_extension_4 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_4]() }, func(owner *aixmfeatures.A_extension_4) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAzimuthExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_4", "AbstractNavaidEquipmentExtension", inst, func() []*aixmfeatures.A_extension_4 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_4]() }, func(owner *aixmfeatures.A_extension_4) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_40", "AbstractSecondarySurveillanceRadarExtension", inst, func() []*aixmfeatures.A_extension_40 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_40]() }, func(owner *aixmfeatures.A_extension_40) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSecondarySurveillanceRadarExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_40", "AbstractSurveillanceRadarExtension", inst, func() []*aixmfeatures.A_extension_40 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_40]() }, func(owner *aixmfeatures.A_extension_40) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSurveillanceRadarExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_40", "AbstractRadarEquipmentExtension", inst, func() []*aixmfeatures.A_extension_40 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_40]() }, func(owner *aixmfeatures.A_extension_40) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRadarEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_41", "AbstractSurveillanceGroundStationExtension", inst, func() []*aixmfeatures.A_extension_41 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_41]() }, func(owner *aixmfeatures.A_extension_41) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSurveillanceGroundStationExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_5", "AbstractCheckpointINSExtension", inst, func() []*aixmfeatures.A_extension_5 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_5]() }, func(owner *aixmfeatures.A_extension_5) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractCheckpointINSExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_5", "AbstractNavigationSystemCheckpointExtension", inst, func() []*aixmfeatures.A_extension_5 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_5]() }, func(owner *aixmfeatures.A_extension_5) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavigationSystemCheckpointExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_6", "AbstractCheckpointVORExtension", inst, func() []*aixmfeatures.A_extension_6 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_6]() }, func(owner *aixmfeatures.A_extension_6) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractCheckpointVORExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_6", "AbstractNavigationSystemCheckpointExtension", inst, func() []*aixmfeatures.A_extension_6 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_6]() }, func(owner *aixmfeatures.A_extension_6) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavigationSystemCheckpointExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_7", "AbstractDirectionFinderExtension", inst, func() []*aixmfeatures.A_extension_7 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_7]() }, func(owner *aixmfeatures.A_extension_7) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractDirectionFinderExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_7", "AbstractNavaidEquipmentExtension", inst, func() []*aixmfeatures.A_extension_7 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_7]() }, func(owner *aixmfeatures.A_extension_7) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_8", "AbstractDMEExtension", inst, func() []*aixmfeatures.A_extension_8 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_8]() }, func(owner *aixmfeatures.A_extension_8) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractDMEExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_8", "AbstractNavaidEquipmentExtension", inst, func() []*aixmfeatures.A_extension_8 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_8]() }, func(owner *aixmfeatures.A_extension_8) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_9", "AbstractElevationExtension", inst, func() []*aixmfeatures.A_extension_9 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_9]() }, func(owner *aixmfeatures.A_extension_9) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractElevationExtension }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.A_extension_9", "AbstractNavaidEquipmentExtension", inst, func() []*aixmfeatures.A_extension_9 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_9]() }, func(owner *aixmfeatures.A_extension_9) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formGroup, probe)
	case *aixmabstractgmlobjecttypes.FeatureMetadataPropertyType:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Owns", inst.Owns, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractNavaidEquipmentTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractNavaidEquipmentType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractNavigationSystemCheckpointTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractNavigationSystemCheckpointType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractRadarEquipmentTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractRadarEquipmentType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractSurveillanceRadarTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractSurveillanceRadarType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMEType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationSystemTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationSystemType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANType", "FeatureMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTypes {
				if src.FeatureMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORType", "FeatureMetadata", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationSystemTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationSystemTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.TimeSliceMetadata == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "TimeSliceMetadata", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractNavaidEquipmentTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractNavaidEquipmentType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractNavigationSystemCheckpointTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractNavigationSystemCheckpointType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractRadarEquipmentTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractRadarEquipmentType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractSurveillanceRadarTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractSurveillanceRadarType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMEType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationSystemTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationSystemType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANType", "BoundedBy", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTypes {
				if src.BoundedBy == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORType", "BoundedBy", refNames, formGroup, probe.formStage)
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

		StageSetAssociationReverseSliceToForm("aixmfeatures.AbstractNavaidEquipmentType", "NameXSD", inst, func() []*aixmfeatures.AbstractNavaidEquipmentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractNavaidEquipmentType]() }, func(owner *aixmfeatures.AbstractNavaidEquipmentType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AbstractNavigationSystemCheckpointType", "NameXSD", inst, func() []*aixmfeatures.AbstractNavigationSystemCheckpointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractNavigationSystemCheckpointType]() }, func(owner *aixmfeatures.AbstractNavigationSystemCheckpointType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AbstractPropertiesWithScheduleType", "NameXSD", inst, func() []*aixmfeatures.AbstractPropertiesWithScheduleType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractPropertiesWithScheduleType]() }, func(owner *aixmfeatures.AbstractPropertiesWithScheduleType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AbstractRadarEquipmentType", "NameXSD", inst, func() []*aixmfeatures.AbstractRadarEquipmentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractRadarEquipmentType]() }, func(owner *aixmfeatures.AbstractRadarEquipmentType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AbstractSurveillanceRadarType", "NameXSD", inst, func() []*aixmfeatures.AbstractSurveillanceRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractSurveillanceRadarType]() }, func(owner *aixmfeatures.AbstractSurveillanceRadarType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AngleIndicationTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.AngleIndicationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationTimeSliceType]() }, func(owner *aixmfeatures.AngleIndicationTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AngleIndicationType", "NameXSD", inst, func() []*aixmfeatures.AngleIndicationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationType]() }, func(owner *aixmfeatures.AngleIndicationType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AuthorityForNavaidEquipmentType", "NameXSD", inst, func() []*aixmfeatures.AuthorityForNavaidEquipmentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentType]() }, func(owner *aixmfeatures.AuthorityForNavaidEquipmentType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AuthorityForSpecialNavigationStationType", "NameXSD", inst, func() []*aixmfeatures.AuthorityForSpecialNavigationStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationStationType]() }, func(owner *aixmfeatures.AuthorityForSpecialNavigationStationType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AuthorityForSpecialNavigationSystemType", "NameXSD", inst, func() []*aixmfeatures.AuthorityForSpecialNavigationSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationSystemType]() }, func(owner *aixmfeatures.AuthorityForSpecialNavigationSystemType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AzimuthTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.AzimuthTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() }, func(owner *aixmfeatures.AzimuthTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.AzimuthType", "NameXSD", inst, func() []*aixmfeatures.AzimuthType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthType]() }, func(owner *aixmfeatures.AzimuthType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CheckpointINSTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.CheckpointINSTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSTimeSliceType]() }, func(owner *aixmfeatures.CheckpointINSTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CheckpointINSType", "NameXSD", inst, func() []*aixmfeatures.CheckpointINSType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSType]() }, func(owner *aixmfeatures.CheckpointINSType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CheckpointVORTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.CheckpointVORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORTimeSliceType]() }, func(owner *aixmfeatures.CheckpointVORTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.CheckpointVORType", "NameXSD", inst, func() []*aixmfeatures.CheckpointVORType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORType]() }, func(owner *aixmfeatures.CheckpointVORType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ContactInformationType", "NameXSD", inst, func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DMETimeSliceType", "NameXSD", inst, func() []*aixmfeatures.DMETimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() }, func(owner *aixmfeatures.DMETimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DMEType", "NameXSD", inst, func() []*aixmfeatures.DMEType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMEType]() }, func(owner *aixmfeatures.DMEType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DesignatedPointTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.DesignatedPointTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointTimeSliceType]() }, func(owner *aixmfeatures.DesignatedPointTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DesignatedPointType", "NameXSD", inst, func() []*aixmfeatures.DesignatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointType]() }, func(owner *aixmfeatures.DesignatedPointType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DirectionFinderTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DirectionFinderType", "NameXSD", inst, func() []*aixmfeatures.DirectionFinderType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderType]() }, func(owner *aixmfeatures.DirectionFinderType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DistanceIndicationTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.DistanceIndicationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationTimeSliceType]() }, func(owner *aixmfeatures.DistanceIndicationTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.DistanceIndicationType", "NameXSD", inst, func() []*aixmfeatures.DistanceIndicationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationType]() }, func(owner *aixmfeatures.DistanceIndicationType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevatedPointType", "NameXSD", inst, func() []*aixmfeatures.ElevatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedPointType]() }, func(owner *aixmfeatures.ElevatedPointType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevationTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.ElevationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() }, func(owner *aixmfeatures.ElevationTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ElevationType", "NameXSD", inst, func() []*aixmfeatures.ElevationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationType]() }, func(owner *aixmfeatures.ElevationType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GlidepathTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.GlidepathTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() }, func(owner *aixmfeatures.GlidepathTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.GlidepathType", "NameXSD", inst, func() []*aixmfeatures.GlidepathType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathType]() }, func(owner *aixmfeatures.GlidepathType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LinguisticNoteType", "NameXSD", inst, func() []*aixmfeatures.LinguisticNoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LinguisticNoteType]() }, func(owner *aixmfeatures.LinguisticNoteType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LocalizerTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.LocalizerTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() }, func(owner *aixmfeatures.LocalizerTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.LocalizerType", "NameXSD", inst, func() []*aixmfeatures.LocalizerType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerType]() }, func(owner *aixmfeatures.LocalizerType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.MarkerBeaconTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.MarkerBeaconTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() }, func(owner *aixmfeatures.MarkerBeaconTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.MarkerBeaconType", "NameXSD", inst, func() []*aixmfeatures.MarkerBeaconType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconType]() }, func(owner *aixmfeatures.MarkerBeaconType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NDBTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.NDBTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() }, func(owner *aixmfeatures.NDBTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NDBType", "NameXSD", inst, func() []*aixmfeatures.NDBType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBType]() }, func(owner *aixmfeatures.NDBType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidComponentType", "NameXSD", inst, func() []*aixmfeatures.NavaidComponentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidComponentType]() }, func(owner *aixmfeatures.NavaidComponentType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidEquipmentMonitoringType", "NameXSD", inst, func() []*aixmfeatures.NavaidEquipmentMonitoringType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringType]() }, func(owner *aixmfeatures.NavaidEquipmentMonitoringType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidOperationalStatusType", "NameXSD", inst, func() []*aixmfeatures.NavaidOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusType]() }, func(owner *aixmfeatures.NavaidOperationalStatusType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NavaidType", "NameXSD", inst, func() []*aixmfeatures.NavaidType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidType]() }, func(owner *aixmfeatures.NavaidType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.NoteType", "NameXSD", inst, func() []*aixmfeatures.NoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NoteType]() }, func(owner *aixmfeatures.NoteType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.OnlineContactType", "NameXSD", inst, func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PointType", "NameXSD", inst, func() []*aixmfeatures.PointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PointType]() }, func(owner *aixmfeatures.PointType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PostalAddressType", "NameXSD", inst, func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.PrecisionApproachRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSliceType]() }, func(owner *aixmfeatures.PrecisionApproachRadarTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrecisionApproachRadarType", "NameXSD", inst, func() []*aixmfeatures.PrecisionApproachRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarType]() }, func(owner *aixmfeatures.PrecisionApproachRadarType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.PrimarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.PrimarySurveillanceRadarType", "NameXSD", inst, func() []*aixmfeatures.PrimarySurveillanceRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadarComponentType", "NameXSD", inst, func() []*aixmfeatures.RadarComponentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarComponentType]() }, func(owner *aixmfeatures.RadarComponentType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadarSystemTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.RadarSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() }, func(owner *aixmfeatures.RadarSystemTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.RadarSystemType", "NameXSD", inst, func() []*aixmfeatures.RadarSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemType]() }, func(owner *aixmfeatures.RadarSystemType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.ReflectorType", "NameXSD", inst, func() []*aixmfeatures.ReflectorType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ReflectorType]() }, func(owner *aixmfeatures.ReflectorType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SDFTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.SDFTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() }, func(owner *aixmfeatures.SDFTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SDFType", "NameXSD", inst, func() []*aixmfeatures.SDFType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFType]() }, func(owner *aixmfeatures.SDFType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.SecondarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SecondarySurveillanceRadarType", "NameXSD", inst, func() []*aixmfeatures.SecondarySurveillanceRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.SignificantPointInAirspaceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceTimeSliceType]() }, func(owner *aixmfeatures.SignificantPointInAirspaceTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SignificantPointInAirspaceType", "NameXSD", inst, func() []*aixmfeatures.SignificantPointInAirspaceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceType]() }, func(owner *aixmfeatures.SignificantPointInAirspaceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationStationStatusType", "NameXSD", inst, func() []*aixmfeatures.SpecialNavigationStationStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusType]() }, func(owner *aixmfeatures.SpecialNavigationStationStatusType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.SpecialNavigationStationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationStationTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationStationType", "NameXSD", inst, func() []*aixmfeatures.SpecialNavigationStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationType]() }, func(owner *aixmfeatures.SpecialNavigationStationType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationSystemTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.SpecialNavigationSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationSystemTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SpecialNavigationSystemType", "NameXSD", inst, func() []*aixmfeatures.SpecialNavigationSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemType]() }, func(owner *aixmfeatures.SpecialNavigationSystemType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.SurveillanceGroundStationType", "NameXSD", inst, func() []*aixmfeatures.SurveillanceGroundStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurveillanceGroundStationType]() }, func(owner *aixmfeatures.SurveillanceGroundStationType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TACANTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.TACANTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() }, func(owner *aixmfeatures.TACANTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TACANType", "NameXSD", inst, func() []*aixmfeatures.TACANType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANType]() }, func(owner *aixmfeatures.TACANType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TelephoneContactType", "NameXSD", inst, func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.TimesheetType", "NameXSD", inst, func() []*aixmfeatures.TimesheetType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetType]() }, func(owner *aixmfeatures.TimesheetType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.VORTimeSliceType", "NameXSD", inst, func() []*aixmfeatures.VORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() }, func(owner *aixmfeatures.VORTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("aixmfeatures.VORType", "NameXSD", inst, func() []*aixmfeatures.VORType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORType]() }, func(owner *aixmfeatures.VORType) *[]*gml.CodeType { return &owner.NameXSD }, formGroup, probe)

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
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractNavaidEquipmentTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractNavaidEquipmentType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractNavigationSystemCheckpointTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractNavigationSystemCheckpointType", "Identifier", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractRadarEquipmentTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractRadarEquipmentType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AbstractSurveillanceRadarTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AbstractSurveillanceRadarType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AuthorityForNavaidEquipmentTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AuthorityForNavaidEquipmentType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AuthorityForSpecialNavigationStationTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AuthorityForSpecialNavigationStationType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AuthorityForSpecialNavigationSystemTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AuthorityForSpecialNavigationSystemType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORType", "Identifier", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMEType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationType", "Identifier", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathType", "Identifier", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidComponentTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidComponentType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidEquipmentMonitoringTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidEquipmentMonitoringType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidOperationalStatusTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidOperationalStatusType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidType", "Identifier", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarComponentTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarComponentType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ReflectorTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ReflectorType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationStatusTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationStatusType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationSystemTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationSystemTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationSystemTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationSystemType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SurveillanceGroundStationTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SurveillanceGroundStationType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANType", "Identifier", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "Identifier", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTypes {
				if src.Identifier == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORType", "Identifier", refNames, formGroup, probe.formStage)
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
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AngleIndicationTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AngleIndicationTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.AzimuthTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.AzimuthTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointINSTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointINSTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.CheckpointVORTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.CheckpointVORTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DMETimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DMETimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DesignatedPointTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DesignatedPointTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DirectionFinderTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DirectionFinderTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.DistanceIndicationTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.DistanceIndicationTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.ElevationTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.ElevationTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.GlidepathTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.GlidepathTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.LocalizerTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.LocalizerTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.MarkerBeaconTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.MarkerBeaconTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NDBTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NDBTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.NavaidTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.NavaidTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrecisionApproachRadarTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.PrimarySurveillanceRadarTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.RadarSystemTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.RadarSystemTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SDFTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SDFTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SecondarySurveillanceRadarTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SignificantPointInAirspaceTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationStationTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationStationTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationSystemTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationSystemTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.SpecialNavigationSystemTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.SpecialNavigationSystemTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.TACANTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.TACANTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.ValidTime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "ValidTime", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.AixmfeaturesStage.VORTimeSliceTypes {
				if src.FeatureLifetime == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("aixmfeatures.VORTimeSliceType", "FeatureLifetime", refNames, formGroup, probe.formStage)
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
