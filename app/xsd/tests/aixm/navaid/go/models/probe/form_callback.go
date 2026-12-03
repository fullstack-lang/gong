// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"

	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmfeatures"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmdatatypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmabstractgmlobjecttypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/gml"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/xlink"
)

type FormCallbackIF = gongprobe.FormCallbackIF

type functionalStageSetFormCallback struct {
	onSave func()
}

func (cb *functionalStageSetFormCallback) OnSave() {
	if cb.onSave != nil {
		cb.onSave()
	}
}

func saveStageSet_AIXMBasicMessage_Stage(
	inst *models.AIXMBasicMessage,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "MessageMetadata":
			StageSetFormDivSelectFieldToField(&inst.MessageMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.MessageMetadataPropertyType](), formDiv)
		case "AggregationType":
			FormDivBasicFieldToField(&inst.AggregationType, formDiv)
		case "HasMember":
			FormDivSliceOfPointersToField(inst, "HasMember", &inst.HasMember, formDiv, probe)
		}
	}
}

func saveStageSet_AIXMBasicMessageType_Stage(
	inst *models.AIXMBasicMessageType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "MessageMetadata":
			StageSetFormDivSelectFieldToField(&inst.MessageMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.MessageMetadataPropertyType](), formDiv)
		case "AggregationType":
			FormDivBasicFieldToField(&inst.AggregationType, formDiv)
		case "HasMember":
			FormDivSliceOfPointersToField(inst, "HasMember", &inst.HasMember, formDiv, probe)
		}
	}
}

func saveStageSet_BasicMessageMemberAIXMPropertyType_Stage(
	inst *models.BasicMessageMemberAIXMPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		case "Navaid":
			StageSetFormDivSelectFieldToField(&inst.Navaid, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidType](), formDiv)
		case "VOR":
			StageSetFormDivSelectFieldToField(&inst.VOR, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.VORType](), formDiv)
		case "DME":
			StageSetFormDivSelectFieldToField(&inst.DME, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DMEType](), formDiv)
		case "TACAN":
			StageSetFormDivSelectFieldToField(&inst.TACAN, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TACANType](), formDiv)
		case "NDB":
			StageSetFormDivSelectFieldToField(&inst.NDB, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NDBType](), formDiv)
		case "Localizer":
			StageSetFormDivSelectFieldToField(&inst.Localizer, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.LocalizerType](), formDiv)
		case "Glidepath":
			StageSetFormDivSelectFieldToField(&inst.Glidepath, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.GlidepathType](), formDiv)
		case "MarkerBeacon":
			StageSetFormDivSelectFieldToField(&inst.MarkerBeacon, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.MarkerBeaconType](), formDiv)
		case "SDF":
			StageSetFormDivSelectFieldToField(&inst.SDF, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SDFType](), formDiv)
		case "DirectionFinder":
			StageSetFormDivSelectFieldToField(&inst.DirectionFinder, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DirectionFinderType](), formDiv)
		case "Azimuth":
			StageSetFormDivSelectFieldToField(&inst.Azimuth, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AzimuthType](), formDiv)
		case "Elevation":
			StageSetFormDivSelectFieldToField(&inst.Elevation, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevationType](), formDiv)
		case "CheckpointVOR":
			StageSetFormDivSelectFieldToField(&inst.CheckpointVOR, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.CheckpointVORType](), formDiv)
		case "CheckpointINS":
			StageSetFormDivSelectFieldToField(&inst.CheckpointINS, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.CheckpointINSType](), formDiv)
		case "SpecialNavigationSystem":
			StageSetFormDivSelectFieldToField(&inst.SpecialNavigationSystem, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialNavigationSystemType](), formDiv)
		case "SpecialNavigationStation":
			StageSetFormDivSelectFieldToField(&inst.SpecialNavigationStation, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialNavigationStationType](), formDiv)
		case "DesignatedPoint":
			StageSetFormDivSelectFieldToField(&inst.DesignatedPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointType](), formDiv)
		case "SignificantPointInAirspace":
			StageSetFormDivSelectFieldToField(&inst.SignificantPointInAirspace, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SignificantPointInAirspaceType](), formDiv)
		case "AngleIndication":
			StageSetFormDivSelectFieldToField(&inst.AngleIndication, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AngleIndicationType](), formDiv)
		case "DistanceIndication":
			StageSetFormDivSelectFieldToField(&inst.DistanceIndication, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DistanceIndicationType](), formDiv)
		case "RadarSystem":
			StageSetFormDivSelectFieldToField(&inst.RadarSystem, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RadarSystemType](), formDiv)
		case "PrimarySurveillanceRadar":
			StageSetFormDivSelectFieldToField(&inst.PrimarySurveillanceRadar, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PrimarySurveillanceRadarType](), formDiv)
		case "SecondarySurveillanceRadar":
			StageSetFormDivSelectFieldToField(&inst.SecondarySurveillanceRadar, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SecondarySurveillanceRadarType](), formDiv)
		case "PrecisionApproachRadar":
			StageSetFormDivSelectFieldToField(&inst.PrecisionApproachRadar, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PrecisionApproachRadarType](), formDiv)
		case "models.AIXMBasicMessage:HasMember":
			StageSetFormDivReverseSliceOfPointersToField(inst, "HasMember", func() []*models.AIXMBasicMessage { return probe.stageOfInterest.GetInstancesByOrder[*models.AIXMBasicMessage]() }, func(owner *models.AIXMBasicMessage) *[]*models.BasicMessageMemberAIXMPropertyType { return &owner.HasMember }, formDiv, probe)
		case "models.AIXMBasicMessageType:HasMember":
			StageSetFormDivReverseSliceOfPointersToField(inst, "HasMember", func() []*models.AIXMBasicMessageType { return probe.stageOfInterest.GetInstancesByOrder[*models.AIXMBasicMessageType]() }, func(owner *models.AIXMBasicMessageType) *[]*models.BasicMessageMemberAIXMPropertyType { return &owner.HasMember }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_AixmfeaturesStage(
	inst *aixmfeatures.A_extension,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractElevatedPointExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractElevatedPointExtension", &inst.AbstractElevatedPointExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.ElevatedPointType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.ElevatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedPointType]() }, func(owner *aixmfeatures.ElevatedPointType) *[]*aixmfeatures.A_extension { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_1_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_1,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractAuthorityForNavaidEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractAuthorityForNavaidEquipmentExtension", &inst.AbstractAuthorityForNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.AuthorityForNavaidEquipmentType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.AuthorityForNavaidEquipmentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentType]() }, func(owner *aixmfeatures.AuthorityForNavaidEquipmentType) *[]*aixmfeatures.A_extension_1 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_10_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_10,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractGlidepathExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractGlidepathExtension", &inst.AbstractGlidepathExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.GlidepathTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.GlidepathTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() }, func(owner *aixmfeatures.GlidepathTimeSliceType) *[]*aixmfeatures.A_extension_10 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_11_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_11,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractLocalizerExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractLocalizerExtension", &inst.AbstractLocalizerExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.LocalizerTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.LocalizerTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() }, func(owner *aixmfeatures.LocalizerTimeSliceType) *[]*aixmfeatures.A_extension_11 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_12_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_12,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractMarkerBeaconExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractMarkerBeaconExtension", &inst.AbstractMarkerBeaconExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.MarkerBeaconTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.MarkerBeaconTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() }, func(owner *aixmfeatures.MarkerBeaconTimeSliceType) *[]*aixmfeatures.A_extension_12 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_13_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_13,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractNavaidExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidExtension", &inst.AbstractNavaidExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.NavaidTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.A_extension_13 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_14_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_14,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractNavaidComponentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidComponentExtension", &inst.AbstractNavaidComponentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.NavaidComponentType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.NavaidComponentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidComponentType]() }, func(owner *aixmfeatures.NavaidComponentType) *[]*aixmfeatures.A_extension_14 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_15_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_15,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractPropertiesWithScheduleExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidEquipmentMonitoringExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidEquipmentMonitoringExtension", &inst.AbstractNavaidEquipmentMonitoringExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.NavaidEquipmentMonitoringType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.NavaidEquipmentMonitoringType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringType]() }, func(owner *aixmfeatures.NavaidEquipmentMonitoringType) *[]*aixmfeatures.A_extension_15 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_16_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_16,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractPropertiesWithScheduleExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidOperationalStatusExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidOperationalStatusExtension", &inst.AbstractNavaidOperationalStatusExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.NavaidOperationalStatusType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.NavaidOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusType]() }, func(owner *aixmfeatures.NavaidOperationalStatusType) *[]*aixmfeatures.A_extension_16 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_17_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_17,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractNDBExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNDBExtension", &inst.AbstractNDBExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.NDBTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.NDBTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() }, func(owner *aixmfeatures.NDBTimeSliceType) *[]*aixmfeatures.A_extension_17 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_18_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_18,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractSDFExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractSDFExtension", &inst.AbstractSDFExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.SDFTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.SDFTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() }, func(owner *aixmfeatures.SDFTimeSliceType) *[]*aixmfeatures.A_extension_18 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_19_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_19,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractSpecialNavigationStationExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractSpecialNavigationStationExtension", &inst.AbstractSpecialNavigationStationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationStationTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.SpecialNavigationStationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationStationTimeSliceType) *[]*aixmfeatures.A_extension_19 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_2_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_2,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractAuthorityForSpecialNavigationStationExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractAuthorityForSpecialNavigationStationExtension", &inst.AbstractAuthorityForSpecialNavigationStationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.AuthorityForSpecialNavigationStationType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.AuthorityForSpecialNavigationStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationStationType]() }, func(owner *aixmfeatures.AuthorityForSpecialNavigationStationType) *[]*aixmfeatures.A_extension_2 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_20_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_20,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractPropertiesWithScheduleExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractSpecialNavigationStationStatusExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractSpecialNavigationStationStatusExtension", &inst.AbstractSpecialNavigationStationStatusExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationStationStatusType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.SpecialNavigationStationStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusType]() }, func(owner *aixmfeatures.SpecialNavigationStationStatusType) *[]*aixmfeatures.A_extension_20 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_21_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_21,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractSpecialNavigationSystemExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractSpecialNavigationSystemExtension", &inst.AbstractSpecialNavigationSystemExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationSystemTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.SpecialNavigationSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationSystemTimeSliceType) *[]*aixmfeatures.A_extension_21 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_22_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_22,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractTACANExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractTACANExtension", &inst.AbstractTACANExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.TACANTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.TACANTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() }, func(owner *aixmfeatures.TACANTimeSliceType) *[]*aixmfeatures.A_extension_22 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_23_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_23,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractVORExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractVORExtension", &inst.AbstractVORExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.VORTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.VORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() }, func(owner *aixmfeatures.VORTimeSliceType) *[]*aixmfeatures.A_extension_23 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_24_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_24,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractAngleIndicationExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractAngleIndicationExtension", &inst.AbstractAngleIndicationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.AngleIndicationTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.AngleIndicationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationTimeSliceType]() }, func(owner *aixmfeatures.AngleIndicationTimeSliceType) *[]*aixmfeatures.A_extension_24 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_25_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_25,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractDistanceIndicationExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractDistanceIndicationExtension", &inst.AbstractDistanceIndicationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.DistanceIndicationTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.DistanceIndicationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationTimeSliceType]() }, func(owner *aixmfeatures.DistanceIndicationTimeSliceType) *[]*aixmfeatures.A_extension_25 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_26_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_26,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractDesignatedPointExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractDesignatedPointExtension", &inst.AbstractDesignatedPointExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.DesignatedPointTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.DesignatedPointTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointTimeSliceType]() }, func(owner *aixmfeatures.DesignatedPointTimeSliceType) *[]*aixmfeatures.A_extension_26 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_27_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_27,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractSignificantPointInAirspaceExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractSignificantPointInAirspaceExtension", &inst.AbstractSignificantPointInAirspaceExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.SignificantPointInAirspaceTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.SignificantPointInAirspaceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceTimeSliceType]() }, func(owner *aixmfeatures.SignificantPointInAirspaceTimeSliceType) *[]*aixmfeatures.A_extension_27 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_28_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_28,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractLinguisticNoteExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractLinguisticNoteExtension", &inst.AbstractLinguisticNoteExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.LinguisticNoteType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.LinguisticNoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LinguisticNoteType]() }, func(owner *aixmfeatures.LinguisticNoteType) *[]*aixmfeatures.A_extension_28 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_29_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_29,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractNoteExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNoteExtension", &inst.AbstractNoteExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.NoteType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.NoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NoteType]() }, func(owner *aixmfeatures.NoteType) *[]*aixmfeatures.A_extension_29 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_3_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_3,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractAuthorityForSpecialNavigationSystemExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractAuthorityForSpecialNavigationSystemExtension", &inst.AbstractAuthorityForSpecialNavigationSystemExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.AuthorityForSpecialNavigationSystemType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.AuthorityForSpecialNavigationSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationSystemType]() }, func(owner *aixmfeatures.AuthorityForSpecialNavigationSystemType) *[]*aixmfeatures.A_extension_3 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_30_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_30,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractContactInformationExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractContactInformationExtension", &inst.AbstractContactInformationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.ContactInformationType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*aixmfeatures.A_extension_30 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_31_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_31,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractPropertiesWithScheduleExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractOnlineContactExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractOnlineContactExtension", &inst.AbstractOnlineContactExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.OnlineContactType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*aixmfeatures.A_extension_31 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_32_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_32,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractPropertiesWithScheduleExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractPostalAddressExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractPostalAddressExtension", &inst.AbstractPostalAddressExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.PostalAddressType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*aixmfeatures.A_extension_32 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_33_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_33,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractPropertiesWithScheduleExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractPropertiesWithScheduleExtension", &inst.AbstractPropertiesWithScheduleExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractTelephoneContactExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractTelephoneContactExtension", &inst.AbstractTelephoneContactExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.TelephoneContactType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*aixmfeatures.A_extension_33 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_34_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_34,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractTimesheetExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractTimesheetExtension", &inst.AbstractTimesheetExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.TimesheetType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.TimesheetType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetType]() }, func(owner *aixmfeatures.TimesheetType) *[]*aixmfeatures.A_extension_34 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_35_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_35,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractPrecisionApproachRadarExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractPrecisionApproachRadarExtension", &inst.AbstractPrecisionApproachRadarExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractRadarEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractRadarEquipmentExtension", &inst.AbstractRadarEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.PrecisionApproachRadarTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.PrecisionApproachRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSliceType]() }, func(owner *aixmfeatures.PrecisionApproachRadarTimeSliceType) *[]*aixmfeatures.A_extension_35 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_36_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_36,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractPrimarySurveillanceRadarExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractPrimarySurveillanceRadarExtension", &inst.AbstractPrimarySurveillanceRadarExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractSurveillanceRadarExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractSurveillanceRadarExtension", &inst.AbstractSurveillanceRadarExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractRadarEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractRadarEquipmentExtension", &inst.AbstractRadarEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.PrimarySurveillanceRadarTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.PrimarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.A_extension_36 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_37_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_37,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractRadarComponentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractRadarComponentExtension", &inst.AbstractRadarComponentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.RadarComponentType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.RadarComponentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarComponentType]() }, func(owner *aixmfeatures.RadarComponentType) *[]*aixmfeatures.A_extension_37 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_38_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_38,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractRadarSystemExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractRadarSystemExtension", &inst.AbstractRadarSystemExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.RadarSystemTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.RadarSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() }, func(owner *aixmfeatures.RadarSystemTimeSliceType) *[]*aixmfeatures.A_extension_38 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_39_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_39,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractReflectorExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractReflectorExtension", &inst.AbstractReflectorExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.ReflectorType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.ReflectorType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ReflectorType]() }, func(owner *aixmfeatures.ReflectorType) *[]*aixmfeatures.A_extension_39 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_4_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_4,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractAzimuthExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractAzimuthExtension", &inst.AbstractAzimuthExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.AzimuthTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.AzimuthTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() }, func(owner *aixmfeatures.AzimuthTimeSliceType) *[]*aixmfeatures.A_extension_4 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_40_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_40,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractSecondarySurveillanceRadarExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractSecondarySurveillanceRadarExtension", &inst.AbstractSecondarySurveillanceRadarExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractSurveillanceRadarExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractSurveillanceRadarExtension", &inst.AbstractSurveillanceRadarExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractRadarEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractRadarEquipmentExtension", &inst.AbstractRadarEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.SecondarySurveillanceRadarTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.SecondarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.A_extension_40 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_41_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_41,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractSurveillanceGroundStationExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractSurveillanceGroundStationExtension", &inst.AbstractSurveillanceGroundStationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.SurveillanceGroundStationType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.SurveillanceGroundStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurveillanceGroundStationType]() }, func(owner *aixmfeatures.SurveillanceGroundStationType) *[]*aixmfeatures.A_extension_41 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_5_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_5,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractCheckpointINSExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractCheckpointINSExtension", &inst.AbstractCheckpointINSExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavigationSystemCheckpointExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavigationSystemCheckpointExtension", &inst.AbstractNavigationSystemCheckpointExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.CheckpointINSTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.CheckpointINSTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSTimeSliceType]() }, func(owner *aixmfeatures.CheckpointINSTimeSliceType) *[]*aixmfeatures.A_extension_5 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_6_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_6,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractCheckpointVORExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractCheckpointVORExtension", &inst.AbstractCheckpointVORExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavigationSystemCheckpointExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavigationSystemCheckpointExtension", &inst.AbstractNavigationSystemCheckpointExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.CheckpointVORTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.CheckpointVORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORTimeSliceType]() }, func(owner *aixmfeatures.CheckpointVORTimeSliceType) *[]*aixmfeatures.A_extension_6 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_7_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_7,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractDirectionFinderExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractDirectionFinderExtension", &inst.AbstractDirectionFinderExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.DirectionFinderTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*aixmfeatures.A_extension_7 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_8_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_8,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractDMEExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractDMEExtension", &inst.AbstractDMEExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.DMETimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.DMETimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() }, func(owner *aixmfeatures.DMETimeSliceType) *[]*aixmfeatures.A_extension_8 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_A_extension_9_AixmfeaturesStage(
	inst *aixmfeatures.A_extension_9,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AbstractElevationExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractElevationExtension", &inst.AbstractElevationExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "AbstractNavaidEquipmentExtension":
			StageSetFormDivSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", &inst.AbstractNavaidEquipmentExtension, func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, formDiv, probe)
		case "aixmfeatures.ElevationTimeSliceType:Extension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Extension", func() []*aixmfeatures.ElevationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() }, func(owner *aixmfeatures.ElevationTimeSliceType) *[]*aixmfeatures.A_extension_9 { return &owner.Extension }, formDiv, probe)
		}
	}
}

func saveStageSet_AbstractNavaidEquipmentType_AixmfeaturesStage(
	inst *aixmfeatures.AbstractNavaidEquipmentType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		}
	}
}

func saveStageSet_AbstractNavigationSystemCheckpointType_AixmfeaturesStage(
	inst *aixmfeatures.AbstractNavigationSystemCheckpointType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		}
	}
}

func saveStageSet_AbstractPropertiesWithScheduleType_AixmfeaturesStage(
	inst *aixmfeatures.AbstractPropertiesWithScheduleType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_AbstractRadarEquipmentType_AixmfeaturesStage(
	inst *aixmfeatures.AbstractRadarEquipmentType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		}
	}
}

func saveStageSet_AbstractSurveillanceRadarType_AixmfeaturesStage(
	inst *aixmfeatures.AbstractSurveillanceRadarType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		}
	}
}

func saveStageSet_AirportHeliportPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.AirportHeliportPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		case "aixmfeatures.NavaidTimeSliceType:ServedAirport":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ServedAirport", func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.AirportHeliportPropertyType { return &owner.ServedAirport }, formDiv, probe)
		}
	}
}

func saveStageSet_AirspacePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.AirspacePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		}
	}
}

func saveStageSet_AngleIndicationTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.AngleIndicationTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AngleIndicationTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.AngleIndicationTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AngleIndicationTimeSliceType](), formDiv)
		case "aixmfeatures.AngleIndicationType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.AngleIndicationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationType]() }, func(owner *aixmfeatures.AngleIndicationType) *[]*aixmfeatures.AngleIndicationTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_AngleIndicationTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.AngleIndicationTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Angle":
			StageSetFormDivSelectFieldToField(&inst.Angle, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "AngleType":
			StageSetFormDivSelectFieldToField(&inst.AngleType, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeBearingType](), formDiv)
		case "IndicationDirection":
			StageSetFormDivSelectFieldToField(&inst.IndicationDirection, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDirectionReferenceType](), formDiv)
		case "TrueAngle":
			StageSetFormDivSelectFieldToField(&inst.TrueAngle, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "CardinalDirection":
			StageSetFormDivSelectFieldToField(&inst.CardinalDirection, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCardinalDirectionType](), formDiv)
		case "MinimumReceptionAltitude":
			StageSetFormDivSelectFieldToField(&inst.MinimumReceptionAltitude, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), formDiv)
		case "Fix":
			StageSetFormDivSelectFieldToField(&inst.Fix, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), formDiv)
		case "PointChoice_fixDesignatedPoint":
			StageSetFormDivSelectFieldToField(&inst.PointChoice_fixDesignatedPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), formDiv)
		case "PointChoice_navaidSystem":
			StageSetFormDivSelectFieldToField(&inst.PointChoice_navaidSystem, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidPropertyType](), formDiv)
		case "PointChoice_position":
			StageSetFormDivSelectFieldToField(&inst.PointChoice_position, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointPropertyType](), formDiv)
		case "PointChoice_runwayPoint":
			StageSetFormDivSelectFieldToField(&inst.PointChoice_runwayPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RunwayCentrelinePointPropertyType](), formDiv)
		case "PointChoice_aimingPoint":
			StageSetFormDivSelectFieldToField(&inst.PointChoice_aimingPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TouchDownLiftOffPropertyType](), formDiv)
		case "PointChoice_airportReferencePoint":
			StageSetFormDivSelectFieldToField(&inst.PointChoice_airportReferencePoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_24 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_24]() }, formDiv, probe)
		}
	}
}

func saveStageSet_AngleIndicationType_AixmfeaturesStage(
	inst *aixmfeatures.AngleIndicationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.AngleIndicationTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_AuthorityForNavaidEquipmentPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.AuthorityForNavaidEquipmentPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "AuthorityForNavaidEquipment":
			StageSetFormDivSelectFieldToField(&inst.AuthorityForNavaidEquipment, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AuthorityForNavaidEquipmentType](), formDiv)
		case "aixmfeatures.AzimuthTimeSliceType:Authority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Authority", func() []*aixmfeatures.AzimuthTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() }, func(owner *aixmfeatures.AzimuthTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formDiv, probe)
		case "aixmfeatures.DMETimeSliceType:Authority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Authority", func() []*aixmfeatures.DMETimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() }, func(owner *aixmfeatures.DMETimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formDiv, probe)
		case "aixmfeatures.DirectionFinderTimeSliceType:Authority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Authority", func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formDiv, probe)
		case "aixmfeatures.ElevationTimeSliceType:Authority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Authority", func() []*aixmfeatures.ElevationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() }, func(owner *aixmfeatures.ElevationTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formDiv, probe)
		case "aixmfeatures.GlidepathTimeSliceType:Authority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Authority", func() []*aixmfeatures.GlidepathTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() }, func(owner *aixmfeatures.GlidepathTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formDiv, probe)
		case "aixmfeatures.LocalizerTimeSliceType:Authority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Authority", func() []*aixmfeatures.LocalizerTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() }, func(owner *aixmfeatures.LocalizerTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formDiv, probe)
		case "aixmfeatures.MarkerBeaconTimeSliceType:Authority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Authority", func() []*aixmfeatures.MarkerBeaconTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() }, func(owner *aixmfeatures.MarkerBeaconTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formDiv, probe)
		case "aixmfeatures.NDBTimeSliceType:Authority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Authority", func() []*aixmfeatures.NDBTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() }, func(owner *aixmfeatures.NDBTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formDiv, probe)
		case "aixmfeatures.SDFTimeSliceType:Authority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Authority", func() []*aixmfeatures.SDFTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() }, func(owner *aixmfeatures.SDFTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formDiv, probe)
		case "aixmfeatures.TACANTimeSliceType:Authority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Authority", func() []*aixmfeatures.TACANTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() }, func(owner *aixmfeatures.TACANTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formDiv, probe)
		case "aixmfeatures.VORTimeSliceType:Authority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Authority", func() []*aixmfeatures.VORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() }, func(owner *aixmfeatures.VORTimeSliceType) *[]*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return &owner.Authority }, formDiv, probe)
		}
	}
}

func saveStageSet_AuthorityForNavaidEquipmentType_AixmfeaturesStage(
	inst *aixmfeatures.AuthorityForNavaidEquipmentType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAuthorityRoleType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "TheOrganisationAuthority":
			StageSetFormDivSelectFieldToField(&inst.TheOrganisationAuthority, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OrganisationAuthorityPropertyType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_1 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_1]() }, formDiv, probe)
		}
	}
}

func saveStageSet_AuthorityForSpecialNavigationStationPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.AuthorityForSpecialNavigationStationPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "AuthorityForSpecialNavigationStation":
			StageSetFormDivSelectFieldToField(&inst.AuthorityForSpecialNavigationStation, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AuthorityForSpecialNavigationStationType](), formDiv)
		}
	}
}

func saveStageSet_AuthorityForSpecialNavigationStationType_AixmfeaturesStage(
	inst *aixmfeatures.AuthorityForSpecialNavigationStationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAuthorityRoleType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "TheOrganisationAuthority":
			StageSetFormDivSelectFieldToField(&inst.TheOrganisationAuthority, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OrganisationAuthorityPropertyType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_2 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_2]() }, formDiv, probe)
		}
	}
}

func saveStageSet_AuthorityForSpecialNavigationSystemPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.AuthorityForSpecialNavigationSystemPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "AuthorityForSpecialNavigationSystem":
			StageSetFormDivSelectFieldToField(&inst.AuthorityForSpecialNavigationSystem, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AuthorityForSpecialNavigationSystemType](), formDiv)
		}
	}
}

func saveStageSet_AuthorityForSpecialNavigationSystemType_AixmfeaturesStage(
	inst *aixmfeatures.AuthorityForSpecialNavigationSystemType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAuthorityRoleType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "TheOrganisationAuthority":
			StageSetFormDivSelectFieldToField(&inst.TheOrganisationAuthority, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OrganisationAuthorityPropertyType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_3 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_3]() }, formDiv, probe)
		}
	}
}

func saveStageSet_AzimuthTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.AzimuthTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "AzimuthTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.AzimuthTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AzimuthTimeSliceType](), formDiv)
		case "aixmfeatures.AzimuthType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.AzimuthType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthType]() }, func(owner *aixmfeatures.AzimuthType) *[]*aixmfeatures.AzimuthTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_AzimuthTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.AzimuthTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), formDiv)
		case "EmissionClass":
			StageSetFormDivSelectFieldToField(&inst.EmissionClass, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), formDiv)
		case "Mobile":
			StageSetFormDivSelectFieldToField(&inst.Mobile, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "FlightChecked":
			StageSetFormDivSelectFieldToField(&inst.FlightChecked, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Authority":
			StageSetFormDivSliceOfPointersToField(inst, "Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, formDiv, probe)
		case "Monitoring":
			StageSetFormDivSliceOfPointersToField(inst, "Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, formDiv, probe)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeMLSAzimuthType](), formDiv)
		case "TrueBearing":
			StageSetFormDivSelectFieldToField(&inst.TrueBearing, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "TrueBearingAccuracy":
			StageSetFormDivSelectFieldToField(&inst.TrueBearingAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "MagneticBearing":
			StageSetFormDivSelectFieldToField(&inst.MagneticBearing, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "AngleProportionalLeft":
			StageSetFormDivSelectFieldToField(&inst.AngleProportionalLeft, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "AngleProportionalRight":
			StageSetFormDivSelectFieldToField(&inst.AngleProportionalRight, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "AngleCoverLeft":
			StageSetFormDivSelectFieldToField(&inst.AngleCoverLeft, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "AngleCoverRight":
			StageSetFormDivSelectFieldToField(&inst.AngleCoverRight, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "Channel":
			StageSetFormDivSelectFieldToField(&inst.Channel, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeMLSChannelType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_4 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_4]() }, formDiv, probe)
		}
	}
}

func saveStageSet_AzimuthType_AixmfeaturesStage(
	inst *aixmfeatures.AzimuthType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.AzimuthTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_CheckpointINSTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.CheckpointINSTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "CheckpointINSTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.CheckpointINSTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.CheckpointINSTimeSliceType](), formDiv)
		case "aixmfeatures.CheckpointINSType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.CheckpointINSType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSType]() }, func(owner *aixmfeatures.CheckpointINSType) *[]*aixmfeatures.CheckpointINSTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_CheckpointINSTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.CheckpointINSTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Category":
			StageSetFormDivSelectFieldToField(&inst.Category, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCheckpointCategoryType](), formDiv)
		case "UpperLimit":
			StageSetFormDivSelectFieldToField(&inst.UpperLimit, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), formDiv)
		case "UpperLimitReference":
			StageSetFormDivSelectFieldToField(&inst.UpperLimitReference, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeVerticalReferenceType](), formDiv)
		case "LowerLimit":
			StageSetFormDivSelectFieldToField(&inst.LowerLimit, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), formDiv)
		case "LowerLimitReference":
			StageSetFormDivSelectFieldToField(&inst.LowerLimitReference, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeVerticalReferenceType](), formDiv)
		case "AltitudeInterpretation":
			StageSetFormDivSelectFieldToField(&inst.AltitudeInterpretation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAltitudeUseType](), formDiv)
		case "Distance":
			StageSetFormDivSelectFieldToField(&inst.Distance, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "Angle":
			StageSetFormDivSelectFieldToField(&inst.Angle, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "Position":
			StageSetFormDivSelectFieldToField(&inst.Position, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "AirportHeliport":
			StageSetFormDivSelectFieldToField(&inst.AirportHeliport, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_5 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_5]() }, formDiv, probe)
		}
	}
}

func saveStageSet_CheckpointINSType_AixmfeaturesStage(
	inst *aixmfeatures.CheckpointINSType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.CheckpointINSTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_CheckpointVORTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.CheckpointVORTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "CheckpointVORTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.CheckpointVORTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.CheckpointVORTimeSliceType](), formDiv)
		case "aixmfeatures.CheckpointVORType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.CheckpointVORType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORType]() }, func(owner *aixmfeatures.CheckpointVORType) *[]*aixmfeatures.CheckpointVORTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_CheckpointVORTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.CheckpointVORTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Category":
			StageSetFormDivSelectFieldToField(&inst.Category, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCheckpointCategoryType](), formDiv)
		case "UpperLimit":
			StageSetFormDivSelectFieldToField(&inst.UpperLimit, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), formDiv)
		case "UpperLimitReference":
			StageSetFormDivSelectFieldToField(&inst.UpperLimitReference, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeVerticalReferenceType](), formDiv)
		case "LowerLimit":
			StageSetFormDivSelectFieldToField(&inst.LowerLimit, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), formDiv)
		case "LowerLimitReference":
			StageSetFormDivSelectFieldToField(&inst.LowerLimitReference, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeVerticalReferenceType](), formDiv)
		case "AltitudeInterpretation":
			StageSetFormDivSelectFieldToField(&inst.AltitudeInterpretation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAltitudeUseType](), formDiv)
		case "Distance":
			StageSetFormDivSelectFieldToField(&inst.Distance, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "Angle":
			StageSetFormDivSelectFieldToField(&inst.Angle, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "Position":
			StageSetFormDivSelectFieldToField(&inst.Position, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "AirportHeliport":
			StageSetFormDivSelectFieldToField(&inst.AirportHeliport, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "CheckPointFacility":
			StageSetFormDivSelectFieldToField(&inst.CheckPointFacility, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.VORPropertyType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_6 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_6]() }, formDiv, probe)
		}
	}
}

func saveStageSet_CheckpointVORType_AixmfeaturesStage(
	inst *aixmfeatures.CheckpointVORType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.CheckpointVORTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_ContactInformationPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.ContactInformationPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "ContactInformation":
			StageSetFormDivSelectFieldToField(&inst.ContactInformation, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ContactInformationType](), formDiv)
		case "aixmfeatures.PrecisionApproachRadarTimeSliceType:Contact":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Contact", func() []*aixmfeatures.PrecisionApproachRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSliceType]() }, func(owner *aixmfeatures.PrecisionApproachRadarTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.Contact }, formDiv, probe)
		case "aixmfeatures.PrimarySurveillanceRadarTimeSliceType:Contact":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Contact", func() []*aixmfeatures.PrimarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.Contact }, formDiv, probe)
		case "aixmfeatures.SecondarySurveillanceRadarTimeSliceType:Contact":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Contact", func() []*aixmfeatures.SecondarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.ContactInformationPropertyType { return &owner.Contact }, formDiv, probe)
		}
	}
}

func saveStageSet_ContactInformationType_AixmfeaturesStage(
	inst *aixmfeatures.ContactInformationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "Title":
			StageSetFormDivSelectFieldToField(&inst.Title, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), formDiv)
		case "Address":
			StageSetFormDivSliceOfPointersToField(inst, "Address", &inst.Address, func() []*aixmfeatures.PostalAddressPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressPropertyType]() }, formDiv, probe)
		case "NetworkNode":
			StageSetFormDivSliceOfPointersToField(inst, "NetworkNode", &inst.NetworkNode, func() []*aixmfeatures.OnlineContactPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactPropertyType]() }, formDiv, probe)
		case "PhoneFax":
			StageSetFormDivSliceOfPointersToField(inst, "PhoneFax", &inst.PhoneFax, func() []*aixmfeatures.TelephoneContactPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_30 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_30]() }, formDiv, probe)
		}
	}
}

func saveStageSet_DMETimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.DMETimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "DMETimeSlice":
			StageSetFormDivSelectFieldToField(&inst.DMETimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DMETimeSliceType](), formDiv)
		case "aixmfeatures.DMEType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.DMEType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMEType]() }, func(owner *aixmfeatures.DMEType) *[]*aixmfeatures.DMETimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_DMETimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.DMETimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), formDiv)
		case "EmissionClass":
			StageSetFormDivSelectFieldToField(&inst.EmissionClass, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), formDiv)
		case "Mobile":
			StageSetFormDivSelectFieldToField(&inst.Mobile, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "FlightChecked":
			StageSetFormDivSelectFieldToField(&inst.FlightChecked, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Authority":
			StageSetFormDivSliceOfPointersToField(inst, "Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, formDiv, probe)
		case "Monitoring":
			StageSetFormDivSliceOfPointersToField(inst, "Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, formDiv, probe)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDMEType](), formDiv)
		case "Channel":
			StageSetFormDivSelectFieldToField(&inst.Channel, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDMEChannelType](), formDiv)
		case "GhostFrequency":
			StageSetFormDivSelectFieldToField(&inst.GhostFrequency, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), formDiv)
		case "Displace":
			StageSetFormDivSelectFieldToField(&inst.Displace, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_8 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_8]() }, formDiv, probe)
		}
	}
}

func saveStageSet_DMEType_AixmfeaturesStage(
	inst *aixmfeatures.DMEType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.DMETimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_DesignatedPointPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.DesignatedPointPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		}
	}
}

func saveStageSet_DesignatedPointTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.DesignatedPointTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "DesignatedPointTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.DesignatedPointTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointTimeSliceType](), formDiv)
		case "aixmfeatures.DesignatedPointType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.DesignatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointType]() }, func(owner *aixmfeatures.DesignatedPointType) *[]*aixmfeatures.DesignatedPointTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_DesignatedPointTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.DesignatedPointTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDesignatedPointDesignatorType](), formDiv)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDesignatedPointType](), formDiv)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointPropertyType](), formDiv)
		case "AimingPoint":
			StageSetFormDivSelectFieldToField(&inst.AimingPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TouchDownLiftOffPropertyType](), formDiv)
		case "AirportHeliport":
			StageSetFormDivSelectFieldToField(&inst.AirportHeliport, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), formDiv)
		case "RunwayPoint":
			StageSetFormDivSelectFieldToField(&inst.RunwayPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RunwayCentrelinePointPropertyType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_26 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_26]() }, formDiv, probe)
		}
	}
}

func saveStageSet_DesignatedPointType_AixmfeaturesStage(
	inst *aixmfeatures.DesignatedPointType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.DesignatedPointTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_DirectionFinderTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.DirectionFinderTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "DirectionFinderTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.DirectionFinderTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DirectionFinderTimeSliceType](), formDiv)
		case "aixmfeatures.DirectionFinderType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.DirectionFinderType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderType]() }, func(owner *aixmfeatures.DirectionFinderType) *[]*aixmfeatures.DirectionFinderTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_DirectionFinderTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.DirectionFinderTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), formDiv)
		case "EmissionClass":
			StageSetFormDivSelectFieldToField(&inst.EmissionClass, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), formDiv)
		case "Mobile":
			StageSetFormDivSelectFieldToField(&inst.Mobile, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "FlightChecked":
			StageSetFormDivSelectFieldToField(&inst.FlightChecked, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Authority":
			StageSetFormDivSliceOfPointersToField(inst, "Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, formDiv, probe)
		case "Monitoring":
			StageSetFormDivSliceOfPointersToField(inst, "Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, formDiv, probe)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Doppler":
			StageSetFormDivSelectFieldToField(&inst.Doppler, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "InformationProvision":
			StageSetFormDivSliceOfPointersToField(inst, "InformationProvision", &inst.InformationProvision, func() []*aixmfeatures.InformationServicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServicePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_7 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_7]() }, formDiv, probe)
		}
	}
}

func saveStageSet_DirectionFinderType_AixmfeaturesStage(
	inst *aixmfeatures.DirectionFinderType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.DirectionFinderTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_DistanceIndicationTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.DistanceIndicationTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "DistanceIndicationTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.DistanceIndicationTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DistanceIndicationTimeSliceType](), formDiv)
		case "aixmfeatures.DistanceIndicationType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.DistanceIndicationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationType]() }, func(owner *aixmfeatures.DistanceIndicationType) *[]*aixmfeatures.DistanceIndicationTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_DistanceIndicationTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.DistanceIndicationTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Distance":
			StageSetFormDivSelectFieldToField(&inst.Distance, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "MinimumReceptionAltitude":
			StageSetFormDivSelectFieldToField(&inst.MinimumReceptionAltitude, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), formDiv)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDistanceIndicationType](), formDiv)
		case "Fix":
			StageSetFormDivSelectFieldToField(&inst.Fix, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), formDiv)
		case "PointChoice_fixDesignatedPoint":
			StageSetFormDivSelectFieldToField(&inst.PointChoice_fixDesignatedPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), formDiv)
		case "PointChoice_navaidSystem":
			StageSetFormDivSelectFieldToField(&inst.PointChoice_navaidSystem, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidPropertyType](), formDiv)
		case "PointChoice_position":
			StageSetFormDivSelectFieldToField(&inst.PointChoice_position, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointPropertyType](), formDiv)
		case "PointChoice_runwayPoint":
			StageSetFormDivSelectFieldToField(&inst.PointChoice_runwayPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RunwayCentrelinePointPropertyType](), formDiv)
		case "PointChoice_aimingPoint":
			StageSetFormDivSelectFieldToField(&inst.PointChoice_aimingPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TouchDownLiftOffPropertyType](), formDiv)
		case "PointChoice_airportReferencePoint":
			StageSetFormDivSelectFieldToField(&inst.PointChoice_airportReferencePoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_25 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_25]() }, formDiv, probe)
		}
	}
}

func saveStageSet_DistanceIndicationType_AixmfeaturesStage(
	inst *aixmfeatures.DistanceIndicationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.DistanceIndicationTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_ElevatedPointPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.ElevatedPointPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "ElevatedPoint":
			StageSetFormDivSelectFieldToField(&inst.ElevatedPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointType](), formDiv)
		}
	}
}

func saveStageSet_ElevatedPointType_AixmfeaturesStage(
	inst *aixmfeatures.ElevatedPointType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "SrsName":
			FormDivBasicFieldToField(&inst.SrsName, formDiv)
		case "Pos":
			StageSetFormDivSelectFieldToField(&inst.Pos, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.DirectPositionType](), formDiv)
		case "HorizontalAccuracy":
			StageSetFormDivSelectFieldToField(&inst.HorizontalAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Elevation":
			StageSetFormDivSelectFieldToField(&inst.Elevation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), formDiv)
		case "GeoidUndulation":
			StageSetFormDivSelectFieldToField(&inst.GeoidUndulation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceSignedType](), formDiv)
		case "VerticalDatum":
			StageSetFormDivSelectFieldToField(&inst.VerticalDatum, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeVerticalDatumType](), formDiv)
		case "VerticalAccuracy":
			StageSetFormDivSelectFieldToField(&inst.VerticalAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension]() }, formDiv, probe)
		}
	}
}

func saveStageSet_ElevationTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.ElevationTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "ElevationTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.ElevationTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevationTimeSliceType](), formDiv)
		case "aixmfeatures.ElevationType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.ElevationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationType]() }, func(owner *aixmfeatures.ElevationType) *[]*aixmfeatures.ElevationTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_ElevationTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.ElevationTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), formDiv)
		case "EmissionClass":
			StageSetFormDivSelectFieldToField(&inst.EmissionClass, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), formDiv)
		case "Mobile":
			StageSetFormDivSelectFieldToField(&inst.Mobile, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "FlightChecked":
			StageSetFormDivSelectFieldToField(&inst.FlightChecked, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Authority":
			StageSetFormDivSliceOfPointersToField(inst, "Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, formDiv, probe)
		case "Monitoring":
			StageSetFormDivSliceOfPointersToField(inst, "Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, formDiv, probe)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "AngleNominal":
			StageSetFormDivSelectFieldToField(&inst.AngleNominal, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "AngleMinimum":
			StageSetFormDivSelectFieldToField(&inst.AngleMinimum, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "AngleSpan":
			StageSetFormDivSelectFieldToField(&inst.AngleSpan, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "AngleAccuracy":
			StageSetFormDivSelectFieldToField(&inst.AngleAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_9 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_9]() }, formDiv, probe)
		}
	}
}

func saveStageSet_ElevationType_AixmfeaturesStage(
	inst *aixmfeatures.ElevationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.ElevationTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_GlidepathTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.GlidepathTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "GlidepathTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.GlidepathTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.GlidepathTimeSliceType](), formDiv)
		case "aixmfeatures.GlidepathType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.GlidepathType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathType]() }, func(owner *aixmfeatures.GlidepathType) *[]*aixmfeatures.GlidepathTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_GlidepathTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.GlidepathTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), formDiv)
		case "EmissionClass":
			StageSetFormDivSelectFieldToField(&inst.EmissionClass, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), formDiv)
		case "Mobile":
			StageSetFormDivSelectFieldToField(&inst.Mobile, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "FlightChecked":
			StageSetFormDivSelectFieldToField(&inst.FlightChecked, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Authority":
			StageSetFormDivSliceOfPointersToField(inst, "Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, formDiv, probe)
		case "Monitoring":
			StageSetFormDivSliceOfPointersToField(inst, "Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, formDiv, probe)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Frequency":
			StageSetFormDivSelectFieldToField(&inst.Frequency, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), formDiv)
		case "Slope":
			StageSetFormDivSelectFieldToField(&inst.Slope, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "AngleAccuracy":
			StageSetFormDivSelectFieldToField(&inst.AngleAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "Rdh":
			StageSetFormDivSelectFieldToField(&inst.Rdh, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), formDiv)
		case "RdhAccuracy":
			StageSetFormDivSelectFieldToField(&inst.RdhAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_10 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_10]() }, formDiv, probe)
		}
	}
}

func saveStageSet_GlidepathType_AixmfeaturesStage(
	inst *aixmfeatures.GlidepathType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.GlidepathTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_InformationServicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.InformationServicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		case "aixmfeatures.DirectionFinderTimeSliceType:InformationProvision":
			StageSetFormDivReverseSliceOfPointersToField(inst, "InformationProvision", func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*aixmfeatures.InformationServicePropertyType { return &owner.InformationProvision }, formDiv, probe)
		}
	}
}

func saveStageSet_LinguisticNotePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.LinguisticNotePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "LinguisticNote":
			StageSetFormDivSelectFieldToField(&inst.LinguisticNote, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.LinguisticNoteType](), formDiv)
		case "aixmfeatures.NoteType:TranslatedNote":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TranslatedNote", func() []*aixmfeatures.NoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NoteType]() }, func(owner *aixmfeatures.NoteType) *[]*aixmfeatures.LinguisticNotePropertyType { return &owner.TranslatedNote }, formDiv, probe)
		}
	}
}

func saveStageSet_LinguisticNoteType_AixmfeaturesStage(
	inst *aixmfeatures.LinguisticNoteType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNoteType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_28 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_28]() }, formDiv, probe)
		}
	}
}

func saveStageSet_LocalizerTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.LocalizerTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "LocalizerTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.LocalizerTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.LocalizerTimeSliceType](), formDiv)
		case "aixmfeatures.LocalizerType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.LocalizerType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerType]() }, func(owner *aixmfeatures.LocalizerType) *[]*aixmfeatures.LocalizerTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_LocalizerTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.LocalizerTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), formDiv)
		case "EmissionClass":
			StageSetFormDivSelectFieldToField(&inst.EmissionClass, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), formDiv)
		case "Mobile":
			StageSetFormDivSelectFieldToField(&inst.Mobile, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "FlightChecked":
			StageSetFormDivSelectFieldToField(&inst.FlightChecked, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Authority":
			StageSetFormDivSliceOfPointersToField(inst, "Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, formDiv, probe)
		case "Monitoring":
			StageSetFormDivSliceOfPointersToField(inst, "Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, formDiv, probe)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Frequency":
			StageSetFormDivSelectFieldToField(&inst.Frequency, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), formDiv)
		case "MagneticBearing":
			StageSetFormDivSelectFieldToField(&inst.MagneticBearing, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "MagneticBearingAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticBearingAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "TrueBearing":
			StageSetFormDivSelectFieldToField(&inst.TrueBearing, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "TrueBearingAccuracy":
			StageSetFormDivSelectFieldToField(&inst.TrueBearingAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "Declination":
			StageSetFormDivSelectFieldToField(&inst.Declination, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "WidthCourse":
			StageSetFormDivSelectFieldToField(&inst.WidthCourse, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "WidthCourseAccuracy":
			StageSetFormDivSelectFieldToField(&inst.WidthCourseAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "BackCourseUsable":
			StageSetFormDivSelectFieldToField(&inst.BackCourseUsable, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeILSBackCourseType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_11 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_11]() }, formDiv, probe)
		}
	}
}

func saveStageSet_LocalizerType_AixmfeaturesStage(
	inst *aixmfeatures.LocalizerType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.LocalizerTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_MarkerBeaconTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.MarkerBeaconTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "MarkerBeaconTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.MarkerBeaconTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.MarkerBeaconTimeSliceType](), formDiv)
		case "aixmfeatures.MarkerBeaconType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.MarkerBeaconType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconType]() }, func(owner *aixmfeatures.MarkerBeaconType) *[]*aixmfeatures.MarkerBeaconTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_MarkerBeaconTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.MarkerBeaconTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), formDiv)
		case "EmissionClass":
			StageSetFormDivSelectFieldToField(&inst.EmissionClass, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), formDiv)
		case "Mobile":
			StageSetFormDivSelectFieldToField(&inst.Mobile, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "FlightChecked":
			StageSetFormDivSelectFieldToField(&inst.FlightChecked, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Authority":
			StageSetFormDivSliceOfPointersToField(inst, "Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, formDiv, probe)
		case "Monitoring":
			StageSetFormDivSliceOfPointersToField(inst, "Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, formDiv, probe)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Class":
			StageSetFormDivSelectFieldToField(&inst.Class, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeMarkerBeaconSignalType](), formDiv)
		case "Frequency":
			StageSetFormDivSelectFieldToField(&inst.Frequency, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), formDiv)
		case "AxisBearing":
			StageSetFormDivSelectFieldToField(&inst.AxisBearing, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "AuralMorseCode":
			StageSetFormDivSelectFieldToField(&inst.AuralMorseCode, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAuralMorseType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_12 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_12]() }, formDiv, probe)
		}
	}
}

func saveStageSet_MarkerBeaconType_AixmfeaturesStage(
	inst *aixmfeatures.MarkerBeaconType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.MarkerBeaconTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_NDBTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.NDBTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NDBTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.NDBTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NDBTimeSliceType](), formDiv)
		case "aixmfeatures.NDBType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.NDBType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBType]() }, func(owner *aixmfeatures.NDBType) *[]*aixmfeatures.NDBTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_NDBTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.NDBTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), formDiv)
		case "EmissionClass":
			StageSetFormDivSelectFieldToField(&inst.EmissionClass, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), formDiv)
		case "Mobile":
			StageSetFormDivSelectFieldToField(&inst.Mobile, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "FlightChecked":
			StageSetFormDivSelectFieldToField(&inst.FlightChecked, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Authority":
			StageSetFormDivSliceOfPointersToField(inst, "Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, formDiv, probe)
		case "Monitoring":
			StageSetFormDivSliceOfPointersToField(inst, "Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, formDiv, probe)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Frequency":
			StageSetFormDivSelectFieldToField(&inst.Frequency, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), formDiv)
		case "Class":
			StageSetFormDivSelectFieldToField(&inst.Class, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNDBUsageType](), formDiv)
		case "EmissionBand":
			StageSetFormDivSelectFieldToField(&inst.EmissionBand, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeEmissionBandType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_17 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_17]() }, formDiv, probe)
		}
	}
}

func saveStageSet_NDBType_AixmfeaturesStage(
	inst *aixmfeatures.NDBType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.NDBTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_NavaidComponentPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.NavaidComponentPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "NavaidComponent":
			StageSetFormDivSelectFieldToField(&inst.NavaidComponent, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidComponentType](), formDiv)
		case "aixmfeatures.NavaidTimeSliceType:NavaidEquipment":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NavaidEquipment", func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.NavaidComponentPropertyType { return &owner.NavaidEquipment }, formDiv, probe)
		}
	}
}

func saveStageSet_NavaidComponentType_AixmfeaturesStage(
	inst *aixmfeatures.NavaidComponentType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "CollocationGroup":
			StageSetFormDivSelectFieldToField(&inst.CollocationGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.NoSequenceType](), formDiv)
		case "MarkerPosition":
			StageSetFormDivSelectFieldToField(&inst.MarkerPosition, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodePositionInILSType](), formDiv)
		case "ProvidesNavigableLocation":
			StageSetFormDivSelectFieldToField(&inst.ProvidesNavigableLocation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "TheNavaidEquipment":
			StageSetFormDivSelectFieldToField(&inst.TheNavaidEquipment, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidEquipmentPropertyType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_14 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_14]() }, formDiv, probe)
		}
	}
}

func saveStageSet_NavaidEquipmentMonitoringPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.NavaidEquipmentMonitoringPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "NavaidEquipmentMonitoring":
			StageSetFormDivSelectFieldToField(&inst.NavaidEquipmentMonitoring, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidEquipmentMonitoringType](), formDiv)
		case "aixmfeatures.AzimuthTimeSliceType:Monitoring":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Monitoring", func() []*aixmfeatures.AzimuthTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() }, func(owner *aixmfeatures.AzimuthTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formDiv, probe)
		case "aixmfeatures.DMETimeSliceType:Monitoring":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Monitoring", func() []*aixmfeatures.DMETimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() }, func(owner *aixmfeatures.DMETimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formDiv, probe)
		case "aixmfeatures.DirectionFinderTimeSliceType:Monitoring":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Monitoring", func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formDiv, probe)
		case "aixmfeatures.ElevationTimeSliceType:Monitoring":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Monitoring", func() []*aixmfeatures.ElevationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() }, func(owner *aixmfeatures.ElevationTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formDiv, probe)
		case "aixmfeatures.GlidepathTimeSliceType:Monitoring":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Monitoring", func() []*aixmfeatures.GlidepathTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() }, func(owner *aixmfeatures.GlidepathTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formDiv, probe)
		case "aixmfeatures.LocalizerTimeSliceType:Monitoring":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Monitoring", func() []*aixmfeatures.LocalizerTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() }, func(owner *aixmfeatures.LocalizerTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formDiv, probe)
		case "aixmfeatures.MarkerBeaconTimeSliceType:Monitoring":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Monitoring", func() []*aixmfeatures.MarkerBeaconTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() }, func(owner *aixmfeatures.MarkerBeaconTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formDiv, probe)
		case "aixmfeatures.NDBTimeSliceType:Monitoring":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Monitoring", func() []*aixmfeatures.NDBTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() }, func(owner *aixmfeatures.NDBTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formDiv, probe)
		case "aixmfeatures.SDFTimeSliceType:Monitoring":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Monitoring", func() []*aixmfeatures.SDFTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() }, func(owner *aixmfeatures.SDFTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formDiv, probe)
		case "aixmfeatures.TACANTimeSliceType:Monitoring":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Monitoring", func() []*aixmfeatures.TACANTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() }, func(owner *aixmfeatures.TACANTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formDiv, probe)
		case "aixmfeatures.VORTimeSliceType:Monitoring":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Monitoring", func() []*aixmfeatures.VORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() }, func(owner *aixmfeatures.VORTimeSliceType) *[]*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return &owner.Monitoring }, formDiv, probe)
		}
	}
}

func saveStageSet_NavaidEquipmentMonitoringType_AixmfeaturesStage(
	inst *aixmfeatures.NavaidEquipmentMonitoringType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "TimeInterval":
			StageSetFormDivSliceOfPointersToField(inst, "TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "SpecialDateAuthority":
			StageSetFormDivSliceOfPointersToField(inst, "SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, formDiv, probe)
		case "Monitored":
			StageSetFormDivSelectFieldToField(&inst.Monitored, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_15 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_15]() }, formDiv, probe)
		}
	}
}

func saveStageSet_NavaidEquipmentPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.NavaidEquipmentPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		}
	}
}

func saveStageSet_NavaidOperationalStatusPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.NavaidOperationalStatusPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "NavaidOperationalStatus":
			StageSetFormDivSelectFieldToField(&inst.NavaidOperationalStatus, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidOperationalStatusType](), formDiv)
		case "aixmfeatures.AzimuthTimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.AzimuthTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() }, func(owner *aixmfeatures.AzimuthTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formDiv, probe)
		case "aixmfeatures.DMETimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.DMETimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() }, func(owner *aixmfeatures.DMETimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formDiv, probe)
		case "aixmfeatures.DirectionFinderTimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formDiv, probe)
		case "aixmfeatures.ElevationTimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.ElevationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() }, func(owner *aixmfeatures.ElevationTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formDiv, probe)
		case "aixmfeatures.GlidepathTimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.GlidepathTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() }, func(owner *aixmfeatures.GlidepathTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formDiv, probe)
		case "aixmfeatures.LocalizerTimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.LocalizerTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() }, func(owner *aixmfeatures.LocalizerTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formDiv, probe)
		case "aixmfeatures.MarkerBeaconTimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.MarkerBeaconTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() }, func(owner *aixmfeatures.MarkerBeaconTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formDiv, probe)
		case "aixmfeatures.NDBTimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.NDBTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() }, func(owner *aixmfeatures.NDBTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formDiv, probe)
		case "aixmfeatures.NavaidTimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formDiv, probe)
		case "aixmfeatures.SDFTimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.SDFTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() }, func(owner *aixmfeatures.SDFTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formDiv, probe)
		case "aixmfeatures.TACANTimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.TACANTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() }, func(owner *aixmfeatures.TACANTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formDiv, probe)
		case "aixmfeatures.VORTimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.VORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() }, func(owner *aixmfeatures.VORTimeSliceType) *[]*aixmfeatures.NavaidOperationalStatusPropertyType { return &owner.Availability }, formDiv, probe)
		}
	}
}

func saveStageSet_NavaidOperationalStatusType_AixmfeaturesStage(
	inst *aixmfeatures.NavaidOperationalStatusType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "TimeInterval":
			StageSetFormDivSliceOfPointersToField(inst, "TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "SpecialDateAuthority":
			StageSetFormDivSliceOfPointersToField(inst, "SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, formDiv, probe)
		case "OperationalStatus":
			StageSetFormDivSelectFieldToField(&inst.OperationalStatus, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStatusNavaidType](), formDiv)
		case "SignalType":
			StageSetFormDivSelectFieldToField(&inst.SignalType, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioSignalType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_16 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_16]() }, formDiv, probe)
		}
	}
}

func saveStageSet_NavaidPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.NavaidPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		}
	}
}

func saveStageSet_NavaidTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.NavaidTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NavaidTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.NavaidTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidTimeSliceType](), formDiv)
		case "aixmfeatures.NavaidType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.NavaidType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidType]() }, func(owner *aixmfeatures.NavaidType) *[]*aixmfeatures.NavaidTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_NavaidTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.NavaidTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidServiceType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), formDiv)
		case "FlightChecked":
			StageSetFormDivSelectFieldToField(&inst.FlightChecked, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Purpose":
			StageSetFormDivSelectFieldToField(&inst.Purpose, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidPurposeType](), formDiv)
		case "SignalPerformance":
			StageSetFormDivSelectFieldToField(&inst.SignalPerformance, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeSignalPerformanceILSType](), formDiv)
		case "CourseQuality":
			StageSetFormDivSelectFieldToField(&inst.CourseQuality, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeCourseQualityILSType](), formDiv)
		case "IntegrityLevel":
			StageSetFormDivSelectFieldToField(&inst.IntegrityLevel, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeIntegrityLevelILSType](), formDiv)
		case "TouchDownLiftOff":
			StageSetFormDivSliceOfPointersToField(inst, "TouchDownLiftOff", &inst.TouchDownLiftOff, func() []*aixmfeatures.TouchDownLiftOffPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TouchDownLiftOffPropertyType]() }, formDiv, probe)
		case "NavaidEquipment":
			StageSetFormDivSliceOfPointersToField(inst, "NavaidEquipment", &inst.NavaidEquipment, func() []*aixmfeatures.NavaidComponentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidComponentPropertyType]() }, formDiv, probe)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "RunwayDirection":
			StageSetFormDivSliceOfPointersToField(inst, "RunwayDirection", &inst.RunwayDirection, func() []*aixmfeatures.RunwayDirectionPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RunwayDirectionPropertyType]() }, formDiv, probe)
		case "ServedAirport":
			StageSetFormDivSliceOfPointersToField(inst, "ServedAirport", &inst.ServedAirport, func() []*aixmfeatures.AirportHeliportPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportHeliportPropertyType]() }, formDiv, probe)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_13 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_13]() }, formDiv, probe)
		}
	}
}

func saveStageSet_NavaidType_AixmfeaturesStage(
	inst *aixmfeatures.NavaidType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.NavaidTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_NotePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.NotePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NoteType](), formDiv)
		case "aixmfeatures.AngleIndicationTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.AngleIndicationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationTimeSliceType]() }, func(owner *aixmfeatures.AngleIndicationTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.AuthorityForNavaidEquipmentType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.AuthorityForNavaidEquipmentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentType]() }, func(owner *aixmfeatures.AuthorityForNavaidEquipmentType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.AuthorityForSpecialNavigationStationType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.AuthorityForSpecialNavigationStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationStationType]() }, func(owner *aixmfeatures.AuthorityForSpecialNavigationStationType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.AuthorityForSpecialNavigationSystemType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.AuthorityForSpecialNavigationSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationSystemType]() }, func(owner *aixmfeatures.AuthorityForSpecialNavigationSystemType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.AzimuthTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.AzimuthTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() }, func(owner *aixmfeatures.AzimuthTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.CheckpointINSTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.CheckpointINSTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSTimeSliceType]() }, func(owner *aixmfeatures.CheckpointINSTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.CheckpointVORTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.CheckpointVORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORTimeSliceType]() }, func(owner *aixmfeatures.CheckpointVORTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.ContactInformationType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.DMETimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.DMETimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() }, func(owner *aixmfeatures.DMETimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.DesignatedPointTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.DesignatedPointTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointTimeSliceType]() }, func(owner *aixmfeatures.DesignatedPointTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.DirectionFinderTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.DistanceIndicationTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.DistanceIndicationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationTimeSliceType]() }, func(owner *aixmfeatures.DistanceIndicationTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.ElevatedPointType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.ElevatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedPointType]() }, func(owner *aixmfeatures.ElevatedPointType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.ElevationTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.ElevationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() }, func(owner *aixmfeatures.ElevationTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.GlidepathTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.GlidepathTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() }, func(owner *aixmfeatures.GlidepathTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.LocalizerTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.LocalizerTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() }, func(owner *aixmfeatures.LocalizerTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.MarkerBeaconTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.MarkerBeaconTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() }, func(owner *aixmfeatures.MarkerBeaconTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.NDBTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.NDBTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() }, func(owner *aixmfeatures.NDBTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.NavaidComponentType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.NavaidComponentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidComponentType]() }, func(owner *aixmfeatures.NavaidComponentType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.NavaidEquipmentMonitoringType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.NavaidEquipmentMonitoringType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringType]() }, func(owner *aixmfeatures.NavaidEquipmentMonitoringType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.NavaidOperationalStatusType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.NavaidOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusType]() }, func(owner *aixmfeatures.NavaidOperationalStatusType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.NavaidTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.OnlineContactType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.PointType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.PointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PointType]() }, func(owner *aixmfeatures.PointType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.PostalAddressType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.PrecisionApproachRadarTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.PrecisionApproachRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSliceType]() }, func(owner *aixmfeatures.PrecisionApproachRadarTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.PrimarySurveillanceRadarTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.PrimarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.RadarComponentType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.RadarComponentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarComponentType]() }, func(owner *aixmfeatures.RadarComponentType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.RadarSystemTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.RadarSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() }, func(owner *aixmfeatures.RadarSystemTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.ReflectorType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.ReflectorType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ReflectorType]() }, func(owner *aixmfeatures.ReflectorType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.SDFTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.SDFTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() }, func(owner *aixmfeatures.SDFTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.SecondarySurveillanceRadarTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.SecondarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.SignificantPointInAirspaceTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.SignificantPointInAirspaceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceTimeSliceType]() }, func(owner *aixmfeatures.SignificantPointInAirspaceTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationStationStatusType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.SpecialNavigationStationStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusType]() }, func(owner *aixmfeatures.SpecialNavigationStationStatusType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationStationTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.SpecialNavigationStationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationStationTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationSystemTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.SpecialNavigationSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationSystemTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.SurveillanceGroundStationType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.SurveillanceGroundStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurveillanceGroundStationType]() }, func(owner *aixmfeatures.SurveillanceGroundStationType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.TACANTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.TACANTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() }, func(owner *aixmfeatures.TACANTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.TelephoneContactType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.TimesheetType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.TimesheetType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetType]() }, func(owner *aixmfeatures.TimesheetType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		case "aixmfeatures.VORTimeSliceType:Annotation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Annotation", func() []*aixmfeatures.VORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() }, func(owner *aixmfeatures.VORTimeSliceType) *[]*aixmfeatures.NotePropertyType { return &owner.Annotation }, formDiv, probe)
		}
	}
}

func saveStageSet_NoteType_AixmfeaturesStage(
	inst *aixmfeatures.NoteType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "PropertyName":
			StageSetFormDivSelectFieldToField(&inst.PropertyName, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextPropertyNameType](), formDiv)
		case "Purpose":
			StageSetFormDivSelectFieldToField(&inst.Purpose, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNotePurposeType](), formDiv)
		case "TranslatedNote":
			StageSetFormDivSliceOfPointersToField(inst, "TranslatedNote", &inst.TranslatedNote, func() []*aixmfeatures.LinguisticNotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LinguisticNotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_29 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_29]() }, formDiv, probe)
		}
	}
}

func saveStageSet_OnlineContactPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.OnlineContactPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "OnlineContact":
			StageSetFormDivSelectFieldToField(&inst.OnlineContact, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.OnlineContactType](), formDiv)
		case "aixmfeatures.ContactInformationType:NetworkNode":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NetworkNode", func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*aixmfeatures.OnlineContactPropertyType { return &owner.NetworkNode }, formDiv, probe)
		}
	}
}

func saveStageSet_OnlineContactType_AixmfeaturesStage(
	inst *aixmfeatures.OnlineContactType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "TimeInterval":
			StageSetFormDivSliceOfPointersToField(inst, "TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "SpecialDateAuthority":
			StageSetFormDivSliceOfPointersToField(inst, "SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, formDiv, probe)
		case "Network":
			StageSetFormDivSelectFieldToField(&inst.Network, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTelecomNetworkType](), formDiv)
		case "Linkage":
			StageSetFormDivSelectFieldToField(&inst.Linkage, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextAddressType](), formDiv)
		case "Protocol":
			StageSetFormDivSelectFieldToField(&inst.Protocol, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), formDiv)
		case "EMail":
			StageSetFormDivSelectFieldToField(&inst.EMail, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextAddressType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_31 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_31]() }, formDiv, probe)
		}
	}
}

func saveStageSet_OrganisationAuthorityPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.OrganisationAuthorityPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		case "aixmfeatures.NavaidEquipmentMonitoringType:SpecialDateAuthority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecialDateAuthority", func() []*aixmfeatures.NavaidEquipmentMonitoringType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringType]() }, func(owner *aixmfeatures.NavaidEquipmentMonitoringType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formDiv, probe)
		case "aixmfeatures.NavaidOperationalStatusType:SpecialDateAuthority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecialDateAuthority", func() []*aixmfeatures.NavaidOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusType]() }, func(owner *aixmfeatures.NavaidOperationalStatusType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formDiv, probe)
		case "aixmfeatures.OnlineContactType:SpecialDateAuthority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecialDateAuthority", func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formDiv, probe)
		case "aixmfeatures.PostalAddressType:SpecialDateAuthority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecialDateAuthority", func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formDiv, probe)
		case "aixmfeatures.RadarSystemTimeSliceType:Office":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Office", func() []*aixmfeatures.RadarSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() }, func(owner *aixmfeatures.RadarSystemTimeSliceType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.Office }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationStationStatusType:SpecialDateAuthority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecialDateAuthority", func() []*aixmfeatures.SpecialNavigationStationStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusType]() }, func(owner *aixmfeatures.SpecialNavigationStationStatusType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formDiv, probe)
		case "aixmfeatures.TelephoneContactType:SpecialDateAuthority":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SpecialDateAuthority", func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*aixmfeatures.OrganisationAuthorityPropertyType { return &owner.SpecialDateAuthority }, formDiv, probe)
		}
	}
}

func saveStageSet_PointPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.PointPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Point":
			StageSetFormDivSelectFieldToField(&inst.Point, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointType](), formDiv)
		case "ElevatedPoint":
			StageSetFormDivSelectFieldToField(&inst.ElevatedPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointType](), formDiv)
		}
	}
}

func saveStageSet_PointType_AixmfeaturesStage(
	inst *aixmfeatures.PointType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "SrsName":
			FormDivBasicFieldToField(&inst.SrsName, formDiv)
		case "Pos":
			StageSetFormDivSelectFieldToField(&inst.Pos, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.DirectPositionType](), formDiv)
		case "HorizontalAccuracy":
			StageSetFormDivSelectFieldToField(&inst.HorizontalAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_PostalAddressPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.PostalAddressPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "PostalAddress":
			StageSetFormDivSelectFieldToField(&inst.PostalAddress, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PostalAddressType](), formDiv)
		case "aixmfeatures.ContactInformationType:Address":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Address", func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*aixmfeatures.PostalAddressPropertyType { return &owner.Address }, formDiv, probe)
		}
	}
}

func saveStageSet_PostalAddressType_AixmfeaturesStage(
	inst *aixmfeatures.PostalAddressType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "TimeInterval":
			StageSetFormDivSliceOfPointersToField(inst, "TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "SpecialDateAuthority":
			StageSetFormDivSliceOfPointersToField(inst, "SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, formDiv, probe)
		case "DeliveryPoint":
			StageSetFormDivSelectFieldToField(&inst.DeliveryPoint, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextAddressType](), formDiv)
		case "City":
			StageSetFormDivSelectFieldToField(&inst.City, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), formDiv)
		case "AdministrativeArea":
			StageSetFormDivSelectFieldToField(&inst.AdministrativeArea, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), formDiv)
		case "PostalCode":
			StageSetFormDivSelectFieldToField(&inst.PostalCode, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), formDiv)
		case "Country":
			StageSetFormDivSelectFieldToField(&inst.Country, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_32 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_32]() }, formDiv, probe)
		}
	}
}

func saveStageSet_PrecisionApproachRadarTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "PrecisionApproachRadarTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.PrecisionApproachRadarTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PrecisionApproachRadarTimeSliceType](), formDiv)
		case "aixmfeatures.PrecisionApproachRadarType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.PrecisionApproachRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarType]() }, func(owner *aixmfeatures.PrecisionApproachRadarType) *[]*aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_PrecisionApproachRadarTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.PrecisionApproachRadarTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "SerialNumber":
			StageSetFormDivSelectFieldToField(&inst.SerialNumber, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), formDiv)
		case "Range_XSD":
			StageSetFormDivSelectFieldToField(&inst.Range_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "RangeAccuracy":
			StageSetFormDivSelectFieldToField(&inst.RangeAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "DualChannel":
			StageSetFormDivSelectFieldToField(&inst.DualChannel, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MovingTargetIndicator":
			StageSetFormDivSelectFieldToField(&inst.MovingTargetIndicator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "StandbyPower":
			StageSetFormDivSelectFieldToField(&inst.StandbyPower, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStandbyPowerType](), formDiv)
		case "Digital":
			StageSetFormDivSelectFieldToField(&inst.Digital, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MilitaryUseOnly":
			StageSetFormDivSelectFieldToField(&inst.MilitaryUseOnly, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "SpecialUseOnly":
			StageSetFormDivSelectFieldToField(&inst.SpecialUseOnly, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "SpecialAircraftOnly":
			StageSetFormDivSelectFieldToField(&inst.SpecialAircraftOnly, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "Contact":
			StageSetFormDivSliceOfPointersToField(inst, "Contact", &inst.Contact, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, formDiv, probe)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "PrecisionApproachRadarType":
			StageSetFormDivSelectFieldToField(&inst.PrecisionApproachRadarType, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodePARType](), formDiv)
		case "Slope":
			StageSetFormDivSelectFieldToField(&inst.Slope, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "SlopeAccuracy":
			StageSetFormDivSelectFieldToField(&inst.SlopeAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "Reflector":
			StageSetFormDivSliceOfPointersToField(inst, "Reflector", &inst.Reflector, func() []*aixmfeatures.ReflectorPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ReflectorPropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_35 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_35]() }, formDiv, probe)
		}
	}
}

func saveStageSet_PrecisionApproachRadarType_AixmfeaturesStage(
	inst *aixmfeatures.PrecisionApproachRadarType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_PrimarySurveillanceRadarTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "PrimarySurveillanceRadarTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.PrimarySurveillanceRadarTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType](), formDiv)
		case "aixmfeatures.PrimarySurveillanceRadarType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.PrimarySurveillanceRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarType) *[]*aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_PrimarySurveillanceRadarTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.PrimarySurveillanceRadarTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "SerialNumber":
			StageSetFormDivSelectFieldToField(&inst.SerialNumber, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), formDiv)
		case "Range_XSD":
			StageSetFormDivSelectFieldToField(&inst.Range_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "RangeAccuracy":
			StageSetFormDivSelectFieldToField(&inst.RangeAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "DualChannel":
			StageSetFormDivSelectFieldToField(&inst.DualChannel, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MovingTargetIndicator":
			StageSetFormDivSelectFieldToField(&inst.MovingTargetIndicator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "StandbyPower":
			StageSetFormDivSelectFieldToField(&inst.StandbyPower, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStandbyPowerType](), formDiv)
		case "Digital":
			StageSetFormDivSelectFieldToField(&inst.Digital, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MilitaryUseOnly":
			StageSetFormDivSelectFieldToField(&inst.MilitaryUseOnly, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "SpecialUseOnly":
			StageSetFormDivSelectFieldToField(&inst.SpecialUseOnly, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "SpecialAircraftOnly":
			StageSetFormDivSelectFieldToField(&inst.SpecialAircraftOnly, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "Contact":
			StageSetFormDivSliceOfPointersToField(inst, "Contact", &inst.Contact, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, formDiv, probe)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "VerticalCoverageAltitude":
			StageSetFormDivSelectFieldToField(&inst.VerticalCoverageAltitude, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), formDiv)
		case "VerticalCoverageDistance":
			StageSetFormDivSelectFieldToField(&inst.VerticalCoverageDistance, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "VerticalCoverageAzimuth":
			StageSetFormDivSelectFieldToField(&inst.VerticalCoverageAzimuth, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "AntennaTiltFixed":
			StageSetFormDivSelectFieldToField(&inst.AntennaTiltFixed, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "TiltAngle":
			StageSetFormDivSelectFieldToField(&inst.TiltAngle, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "AutomatedRadarTerminalSystem":
			StageSetFormDivSelectFieldToField(&inst.AutomatedRadarTerminalSystem, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), formDiv)
		case "GroundStation":
			StageSetFormDivSliceOfPointersToField(inst, "GroundStation", &inst.GroundStation, func() []*aixmfeatures.SurveillanceGroundStationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurveillanceGroundStationPropertyType]() }, formDiv, probe)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodePrimaryRadarType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_36 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_36]() }, formDiv, probe)
		}
	}
}

func saveStageSet_PrimarySurveillanceRadarType_AixmfeaturesStage(
	inst *aixmfeatures.PrimarySurveillanceRadarType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_RadarComponentPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.RadarComponentPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "RadarComponent":
			StageSetFormDivSelectFieldToField(&inst.RadarComponent, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RadarComponentType](), formDiv)
		case "aixmfeatures.RadarSystemTimeSliceType:RadarEquipment":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RadarEquipment", func() []*aixmfeatures.RadarSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() }, func(owner *aixmfeatures.RadarSystemTimeSliceType) *[]*aixmfeatures.RadarComponentPropertyType { return &owner.RadarEquipment }, formDiv, probe)
		}
	}
}

func saveStageSet_RadarComponentType_AixmfeaturesStage(
	inst *aixmfeatures.RadarComponentType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "CollocationGroup":
			StageSetFormDivSelectFieldToField(&inst.CollocationGroup, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.NoSequenceType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "TheRadarEquipment":
			StageSetFormDivSelectFieldToField(&inst.TheRadarEquipment, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RadarEquipmentPropertyType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_37 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_37]() }, formDiv, probe)
		}
	}
}

func saveStageSet_RadarEquipmentPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.RadarEquipmentPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		}
	}
}

func saveStageSet_RadarSystemTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.RadarSystemTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "RadarSystemTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.RadarSystemTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RadarSystemTimeSliceType](), formDiv)
		case "aixmfeatures.RadarSystemType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.RadarSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemType]() }, func(owner *aixmfeatures.RadarSystemType) *[]*aixmfeatures.RadarSystemTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_RadarSystemTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.RadarSystemTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadarServiceType](), formDiv)
		case "Model":
			StageSetFormDivSelectFieldToField(&inst.Model, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextNameType](), formDiv)
		case "GeneralTerrainMonitor":
			StageSetFormDivSelectFieldToField(&inst.GeneralTerrainMonitor, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "BroadcastIdentifier":
			StageSetFormDivSelectFieldToField(&inst.BroadcastIdentifier, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), formDiv)
		case "RadarEquipment":
			StageSetFormDivSliceOfPointersToField(inst, "RadarEquipment", &inst.RadarEquipment, func() []*aixmfeatures.RadarComponentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarComponentPropertyType]() }, formDiv, probe)
		case "Office":
			StageSetFormDivSliceOfPointersToField(inst, "Office", &inst.Office, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, formDiv, probe)
		case "AirportHeliport":
			StageSetFormDivSelectFieldToField(&inst.AirportHeliport, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), formDiv)
		case "PARRunway":
			StageSetFormDivSliceOfPointersToField(inst, "PARRunway", &inst.PARRunway, func() []*aixmfeatures.RunwayPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RunwayPropertyType]() }, formDiv, probe)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_38 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_38]() }, formDiv, probe)
		}
	}
}

func saveStageSet_RadarSystemType_AixmfeaturesStage(
	inst *aixmfeatures.RadarSystemType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.RadarSystemTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_ReflectorPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.ReflectorPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Reflector":
			StageSetFormDivSelectFieldToField(&inst.Reflector, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ReflectorType](), formDiv)
		case "aixmfeatures.PrecisionApproachRadarTimeSliceType:Reflector":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Reflector", func() []*aixmfeatures.PrecisionApproachRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSliceType]() }, func(owner *aixmfeatures.PrecisionApproachRadarTimeSliceType) *[]*aixmfeatures.ReflectorPropertyType { return &owner.Reflector }, formDiv, probe)
		}
	}
}

func saveStageSet_ReflectorType_AixmfeaturesStage(
	inst *aixmfeatures.ReflectorType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeReflectorType](), formDiv)
		case "TouchdownReflector":
			StageSetFormDivSelectFieldToField(&inst.TouchdownReflector, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_39 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_39]() }, formDiv, probe)
		}
	}
}

func saveStageSet_RunwayCentrelinePointPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.RunwayCentrelinePointPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		}
	}
}

func saveStageSet_RunwayDirectionPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.RunwayDirectionPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		case "aixmfeatures.NavaidTimeSliceType:RunwayDirection":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RunwayDirection", func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.RunwayDirectionPropertyType { return &owner.RunwayDirection }, formDiv, probe)
		}
	}
}

func saveStageSet_RunwayPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.RunwayPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		case "aixmfeatures.RadarSystemTimeSliceType:PARRunway":
			StageSetFormDivReverseSliceOfPointersToField(inst, "PARRunway", func() []*aixmfeatures.RadarSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() }, func(owner *aixmfeatures.RadarSystemTimeSliceType) *[]*aixmfeatures.RunwayPropertyType { return &owner.PARRunway }, formDiv, probe)
		}
	}
}

func saveStageSet_SDFTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.SDFTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "SDFTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.SDFTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SDFTimeSliceType](), formDiv)
		case "aixmfeatures.SDFType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.SDFType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFType]() }, func(owner *aixmfeatures.SDFType) *[]*aixmfeatures.SDFTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_SDFTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.SDFTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), formDiv)
		case "EmissionClass":
			StageSetFormDivSelectFieldToField(&inst.EmissionClass, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), formDiv)
		case "Mobile":
			StageSetFormDivSelectFieldToField(&inst.Mobile, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "FlightChecked":
			StageSetFormDivSelectFieldToField(&inst.FlightChecked, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Authority":
			StageSetFormDivSliceOfPointersToField(inst, "Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, formDiv, probe)
		case "Monitoring":
			StageSetFormDivSliceOfPointersToField(inst, "Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, formDiv, probe)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Frequency":
			StageSetFormDivSelectFieldToField(&inst.Frequency, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), formDiv)
		case "MagneticBearing":
			StageSetFormDivSelectFieldToField(&inst.MagneticBearing, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "TrueBearing":
			StageSetFormDivSelectFieldToField(&inst.TrueBearing, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_18 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_18]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SDFType_AixmfeaturesStage(
	inst *aixmfeatures.SDFType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.SDFTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SecondarySurveillanceRadarTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "SecondarySurveillanceRadarTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.SecondarySurveillanceRadarTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType](), formDiv)
		case "aixmfeatures.SecondarySurveillanceRadarType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.SecondarySurveillanceRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarType) *[]*aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_SecondarySurveillanceRadarTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.SecondarySurveillanceRadarTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "SerialNumber":
			StageSetFormDivSelectFieldToField(&inst.SerialNumber, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), formDiv)
		case "Range_XSD":
			StageSetFormDivSelectFieldToField(&inst.Range_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "RangeAccuracy":
			StageSetFormDivSelectFieldToField(&inst.RangeAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "DualChannel":
			StageSetFormDivSelectFieldToField(&inst.DualChannel, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MovingTargetIndicator":
			StageSetFormDivSelectFieldToField(&inst.MovingTargetIndicator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "StandbyPower":
			StageSetFormDivSelectFieldToField(&inst.StandbyPower, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStandbyPowerType](), formDiv)
		case "Digital":
			StageSetFormDivSelectFieldToField(&inst.Digital, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MilitaryUseOnly":
			StageSetFormDivSelectFieldToField(&inst.MilitaryUseOnly, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "SpecialUseOnly":
			StageSetFormDivSelectFieldToField(&inst.SpecialUseOnly, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "SpecialAircraftOnly":
			StageSetFormDivSelectFieldToField(&inst.SpecialAircraftOnly, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "Contact":
			StageSetFormDivSliceOfPointersToField(inst, "Contact", &inst.Contact, func() []*aixmfeatures.ContactInformationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() }, formDiv, probe)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "VerticalCoverageAltitude":
			StageSetFormDivSelectFieldToField(&inst.VerticalCoverageAltitude, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceVerticalType](), formDiv)
		case "VerticalCoverageDistance":
			StageSetFormDivSelectFieldToField(&inst.VerticalCoverageDistance, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDistanceType](), formDiv)
		case "VerticalCoverageAzimuth":
			StageSetFormDivSelectFieldToField(&inst.VerticalCoverageAzimuth, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValBearingType](), formDiv)
		case "AntennaTiltFixed":
			StageSetFormDivSelectFieldToField(&inst.AntennaTiltFixed, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "TiltAngle":
			StageSetFormDivSelectFieldToField(&inst.TiltAngle, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "AutomatedRadarTerminalSystem":
			StageSetFormDivSelectFieldToField(&inst.AutomatedRadarTerminalSystem, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextDesignatorType](), formDiv)
		case "GroundStation":
			StageSetFormDivSliceOfPointersToField(inst, "GroundStation", &inst.GroundStation, func() []*aixmfeatures.SurveillanceGroundStationPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurveillanceGroundStationPropertyType]() }, formDiv, probe)
		case "Transponder":
			StageSetFormDivSelectFieldToField(&inst.Transponder, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTransponderType](), formDiv)
		case "Autonomous":
			StageSetFormDivSelectFieldToField(&inst.Autonomous, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Monopulse":
			StageSetFormDivSelectFieldToField(&inst.Monopulse, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_40 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_40]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SecondarySurveillanceRadarType_AixmfeaturesStage(
	inst *aixmfeatures.SecondarySurveillanceRadarType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SignificantPointInAirspaceTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "SignificantPointInAirspaceTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.SignificantPointInAirspaceTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SignificantPointInAirspaceTimeSliceType](), formDiv)
		case "aixmfeatures.SignificantPointInAirspaceType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.SignificantPointInAirspaceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceType]() }, func(owner *aixmfeatures.SignificantPointInAirspaceType) *[]*aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_SignificantPointInAirspaceTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.SignificantPointInAirspaceTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAirspacePointRoleType](), formDiv)
		case "RelativeLocation":
			StageSetFormDivSelectFieldToField(&inst.RelativeLocation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeAirspacePointPositionType](), formDiv)
		case "ContainingAirspace":
			StageSetFormDivSelectFieldToField(&inst.ContainingAirspace, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirspacePropertyType](), formDiv)
		case "Location_fixDesignatedPoint":
			StageSetFormDivSelectFieldToField(&inst.Location_fixDesignatedPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.DesignatedPointPropertyType](), formDiv)
		case "Location_navaidSystem":
			StageSetFormDivSelectFieldToField(&inst.Location_navaidSystem, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.NavaidPropertyType](), formDiv)
		case "Location_position":
			StageSetFormDivSelectFieldToField(&inst.Location_position, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.PointPropertyType](), formDiv)
		case "Location_runwayPoint":
			StageSetFormDivSelectFieldToField(&inst.Location_runwayPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.RunwayCentrelinePointPropertyType](), formDiv)
		case "Location_aimingPoint":
			StageSetFormDivSelectFieldToField(&inst.Location_aimingPoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TouchDownLiftOffPropertyType](), formDiv)
		case "Location_airportReferencePoint":
			StageSetFormDivSelectFieldToField(&inst.Location_airportReferencePoint, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AirportHeliportPropertyType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_27 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_27]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SignificantPointInAirspaceType_AixmfeaturesStage(
	inst *aixmfeatures.SignificantPointInAirspaceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecialNavigationStationStatusPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.SpecialNavigationStationStatusPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "SpecialNavigationStationStatus":
			StageSetFormDivSelectFieldToField(&inst.SpecialNavigationStationStatus, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialNavigationStationStatusType](), formDiv)
		case "aixmfeatures.SpecialNavigationStationTimeSliceType:Availability":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Availability", func() []*aixmfeatures.SpecialNavigationStationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationStationTimeSliceType) *[]*aixmfeatures.SpecialNavigationStationStatusPropertyType { return &owner.Availability }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecialNavigationStationStatusType_AixmfeaturesStage(
	inst *aixmfeatures.SpecialNavigationStationStatusType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "TimeInterval":
			StageSetFormDivSliceOfPointersToField(inst, "TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "SpecialDateAuthority":
			StageSetFormDivSliceOfPointersToField(inst, "SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, formDiv, probe)
		case "OperationalStatus":
			StageSetFormDivSelectFieldToField(&inst.OperationalStatus, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeStatusNavaidType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_20 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_20]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecialNavigationStationTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.SpecialNavigationStationTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "SpecialNavigationStationTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.SpecialNavigationStationTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialNavigationStationTimeSliceType](), formDiv)
		case "aixmfeatures.SpecialNavigationStationType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.SpecialNavigationStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationType]() }, func(owner *aixmfeatures.SpecialNavigationStationType) *[]*aixmfeatures.SpecialNavigationStationTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecialNavigationStationTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.SpecialNavigationStationTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeSpecialNavigationStationType](), formDiv)
		case "Frequency":
			StageSetFormDivSelectFieldToField(&inst.Frequency, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), formDiv)
		case "Emission":
			StageSetFormDivSelectFieldToField(&inst.Emission, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), formDiv)
		case "SystemChain":
			StageSetFormDivSelectFieldToField(&inst.SystemChain, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialNavigationSystemPropertyType](), formDiv)
		case "ResponsibleOrganisation":
			StageSetFormDivSelectFieldToField(&inst.ResponsibleOrganisation, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AuthorityForSpecialNavigationStationPropertyType](), formDiv)
		case "Position":
			StageSetFormDivSelectFieldToField(&inst.Position, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.SpecialNavigationStationStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_19 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_19]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecialNavigationStationType_AixmfeaturesStage(
	inst *aixmfeatures.SpecialNavigationStationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.SpecialNavigationStationTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecialNavigationSystemPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.SpecialNavigationSystemPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		}
	}
}

func saveStageSet_SpecialNavigationSystemTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "SpecialNavigationSystemTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.SpecialNavigationSystemTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SpecialNavigationSystemTimeSliceType](), formDiv)
		case "aixmfeatures.SpecialNavigationSystemType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.SpecialNavigationSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemType]() }, func(owner *aixmfeatures.SpecialNavigationSystemType) *[]*aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecialNavigationSystemTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.SpecialNavigationSystemTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeSpecialNavigationSystemType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeSpecialNavigationChainDesignatorType](), formDiv)
		case "ResponsibleOrganisation":
			StageSetFormDivSelectFieldToField(&inst.ResponsibleOrganisation, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.AuthorityForSpecialNavigationSystemPropertyType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_21 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_21]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SpecialNavigationSystemType_AixmfeaturesStage(
	inst *aixmfeatures.SpecialNavigationSystemType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SurveillanceGroundStationPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.SurveillanceGroundStationPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "SurveillanceGroundStation":
			StageSetFormDivSelectFieldToField(&inst.SurveillanceGroundStation, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.SurveillanceGroundStationType](), formDiv)
		case "aixmfeatures.PrimarySurveillanceRadarTimeSliceType:GroundStation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "GroundStation", func() []*aixmfeatures.PrimarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.SurveillanceGroundStationPropertyType { return &owner.GroundStation }, formDiv, probe)
		case "aixmfeatures.SecondarySurveillanceRadarTimeSliceType:GroundStation":
			StageSetFormDivReverseSliceOfPointersToField(inst, "GroundStation", func() []*aixmfeatures.SecondarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarTimeSliceType) *[]*aixmfeatures.SurveillanceGroundStationPropertyType { return &owner.GroundStation }, formDiv, probe)
		}
	}
}

func saveStageSet_SurveillanceGroundStationType_AixmfeaturesStage(
	inst *aixmfeatures.SurveillanceGroundStationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "VideoMap":
			StageSetFormDivSelectFieldToField(&inst.VideoMap, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "TheUnit":
			StageSetFormDivSelectFieldToField(&inst.TheUnit, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.UnitPropertyType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_41 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_41]() }, formDiv, probe)
		}
	}
}

func saveStageSet_TACANTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.TACANTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "TACANTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.TACANTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TACANTimeSliceType](), formDiv)
		case "aixmfeatures.TACANType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.TACANType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANType]() }, func(owner *aixmfeatures.TACANType) *[]*aixmfeatures.TACANTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_TACANTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.TACANTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), formDiv)
		case "EmissionClass":
			StageSetFormDivSelectFieldToField(&inst.EmissionClass, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), formDiv)
		case "Mobile":
			StageSetFormDivSelectFieldToField(&inst.Mobile, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "FlightChecked":
			StageSetFormDivSelectFieldToField(&inst.FlightChecked, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Authority":
			StageSetFormDivSliceOfPointersToField(inst, "Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, formDiv, probe)
		case "Monitoring":
			StageSetFormDivSliceOfPointersToField(inst, "Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, formDiv, probe)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Channel":
			StageSetFormDivSelectFieldToField(&inst.Channel, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTACANChannelType](), formDiv)
		case "Declination":
			StageSetFormDivSelectFieldToField(&inst.Declination, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_22 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_22]() }, formDiv, probe)
		}
	}
}

func saveStageSet_TACANType_AixmfeaturesStage(
	inst *aixmfeatures.TACANType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.TACANTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_TelephoneContactPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.TelephoneContactPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "TelephoneContact":
			StageSetFormDivSelectFieldToField(&inst.TelephoneContact, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TelephoneContactType](), formDiv)
		case "aixmfeatures.ContactInformationType:PhoneFax":
			StageSetFormDivReverseSliceOfPointersToField(inst, "PhoneFax", func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*aixmfeatures.TelephoneContactPropertyType { return &owner.PhoneFax }, formDiv, probe)
		}
	}
}

func saveStageSet_TelephoneContactType_AixmfeaturesStage(
	inst *aixmfeatures.TelephoneContactType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "TimeInterval":
			StageSetFormDivSliceOfPointersToField(inst, "TimeInterval", &inst.TimeInterval, func() []*aixmfeatures.TimesheetPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "SpecialDateAuthority":
			StageSetFormDivSliceOfPointersToField(inst, "SpecialDateAuthority", &inst.SpecialDateAuthority, func() []*aixmfeatures.OrganisationAuthorityPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() }, formDiv, probe)
		case "Voice":
			StageSetFormDivSelectFieldToField(&inst.Voice, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextPhoneType](), formDiv)
		case "Facsimile":
			StageSetFormDivSelectFieldToField(&inst.Facsimile, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TextPhoneType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_33 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_33]() }, formDiv, probe)
		}
	}
}

func saveStageSet_TimesheetPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.TimesheetPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Timesheet":
			StageSetFormDivSelectFieldToField(&inst.Timesheet, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.TimesheetType](), formDiv)
		case "aixmfeatures.NavaidEquipmentMonitoringType:TimeInterval":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeInterval", func() []*aixmfeatures.NavaidEquipmentMonitoringType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringType]() }, func(owner *aixmfeatures.NavaidEquipmentMonitoringType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formDiv, probe)
		case "aixmfeatures.NavaidOperationalStatusType:TimeInterval":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeInterval", func() []*aixmfeatures.NavaidOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusType]() }, func(owner *aixmfeatures.NavaidOperationalStatusType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formDiv, probe)
		case "aixmfeatures.OnlineContactType:TimeInterval":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeInterval", func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formDiv, probe)
		case "aixmfeatures.PostalAddressType:TimeInterval":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeInterval", func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationStationStatusType:TimeInterval":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeInterval", func() []*aixmfeatures.SpecialNavigationStationStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusType]() }, func(owner *aixmfeatures.SpecialNavigationStationStatusType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formDiv, probe)
		case "aixmfeatures.TelephoneContactType:TimeInterval":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeInterval", func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*aixmfeatures.TimesheetPropertyType { return &owner.TimeInterval }, formDiv, probe)
		}
	}
}

func saveStageSet_TimesheetType_AixmfeaturesStage(
	inst *aixmfeatures.TimesheetType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "TimeReference":
			StageSetFormDivSelectFieldToField(&inst.TimeReference, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTimeReferenceType](), formDiv)
		case "StartDate":
			StageSetFormDivSelectFieldToField(&inst.StartDate, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateMonthDayType](), formDiv)
		case "EndDate":
			StageSetFormDivSelectFieldToField(&inst.EndDate, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateMonthDayType](), formDiv)
		case "Day":
			StageSetFormDivSelectFieldToField(&inst.Day, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDayType](), formDiv)
		case "DayTil":
			StageSetFormDivSelectFieldToField(&inst.DayTil, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeDayType](), formDiv)
		case "StartTime":
			StageSetFormDivSelectFieldToField(&inst.StartTime, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TimeType](), formDiv)
		case "StartEvent":
			StageSetFormDivSelectFieldToField(&inst.StartEvent, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTimeEventType](), formDiv)
		case "StartTimeRelativeEvent":
			StageSetFormDivSelectFieldToField(&inst.StartTimeRelativeEvent, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDurationType](), formDiv)
		case "StartEventInterpretation":
			StageSetFormDivSelectFieldToField(&inst.StartEventInterpretation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTimeEventCombinationType](), formDiv)
		case "EndTime":
			StageSetFormDivSelectFieldToField(&inst.EndTime, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.TimeType](), formDiv)
		case "EndEvent":
			StageSetFormDivSelectFieldToField(&inst.EndEvent, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTimeEventType](), formDiv)
		case "EndTimeRelativeEvent":
			StageSetFormDivSelectFieldToField(&inst.EndTimeRelativeEvent, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValDurationType](), formDiv)
		case "EndEventInterpretation":
			StageSetFormDivSelectFieldToField(&inst.EndEventInterpretation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeTimeEventCombinationType](), formDiv)
		case "DaylightSavingAdjust":
			StageSetFormDivSelectFieldToField(&inst.DaylightSavingAdjust, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Excluded":
			StageSetFormDivSelectFieldToField(&inst.Excluded, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_34 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_34]() }, formDiv, probe)
		}
	}
}

func saveStageSet_TouchDownLiftOffPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.TouchDownLiftOffPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		case "aixmfeatures.NavaidTimeSliceType:TouchDownLiftOff":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TouchDownLiftOff", func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*aixmfeatures.TouchDownLiftOffPropertyType { return &owner.TouchDownLiftOff }, formDiv, probe)
		}
	}
}

func saveStageSet_UnitPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.UnitPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		}
	}
}

func saveStageSet_VORPropertyType_AixmfeaturesStage(
	inst *aixmfeatures.VORPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		}
	}
}

func saveStageSet_VORTimeSlicePropertyType_AixmfeaturesStage(
	inst *aixmfeatures.VORTimeSlicePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		case "VORTimeSlice":
			StageSetFormDivSelectFieldToField(&inst.VORTimeSlice, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.VORTimeSliceType](), formDiv)
		case "aixmfeatures.VORType:TimeSlice":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TimeSlice", func() []*aixmfeatures.VORType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORType]() }, func(owner *aixmfeatures.VORType) *[]*aixmfeatures.VORTimeSlicePropertyType { return &owner.TimeSlice }, formDiv, probe)
		}
	}
}

func saveStageSet_VORTimeSliceType_AixmfeaturesStage(
	inst *aixmfeatures.VORTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			FormDivBasicFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Designator":
			StageSetFormDivSelectFieldToField(&inst.Designator, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNavaidDesignatorType](), formDiv)
		case "EmissionClass":
			StageSetFormDivSelectFieldToField(&inst.EmissionClass, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeRadioEmissionType](), formDiv)
		case "Mobile":
			StageSetFormDivSelectFieldToField(&inst.Mobile, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "MagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "MagneticVariationAccuracy":
			StageSetFormDivSelectFieldToField(&inst.MagneticVariationAccuracy, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValAngleType](), formDiv)
		case "DateMagneticVariation":
			StageSetFormDivSelectFieldToField(&inst.DateMagneticVariation, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.DateYearType](), formDiv)
		case "FlightChecked":
			StageSetFormDivSelectFieldToField(&inst.FlightChecked, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeYesNoType](), formDiv)
		case "Location":
			StageSetFormDivSelectFieldToField(&inst.Location, probe.stageOfInterest.AixmfeaturesStage.GetInstancesSet[*aixmfeatures.ElevatedPointPropertyType](), formDiv)
		case "Authority":
			StageSetFormDivSliceOfPointersToField(inst, "Authority", &inst.Authority, func() []*aixmfeatures.AuthorityForNavaidEquipmentPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() }, formDiv, probe)
		case "Monitoring":
			StageSetFormDivSliceOfPointersToField(inst, "Monitoring", &inst.Monitoring, func() []*aixmfeatures.NavaidEquipmentMonitoringPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() }, formDiv, probe)
		case "Availability":
			StageSetFormDivSliceOfPointersToField(inst, "Availability", &inst.Availability, func() []*aixmfeatures.NavaidOperationalStatusPropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() }, formDiv, probe)
		case "Annotation":
			StageSetFormDivSliceOfPointersToField(inst, "Annotation", &inst.Annotation, func() []*aixmfeatures.NotePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() }, formDiv, probe)
		case "Type_XSD":
			StageSetFormDivSelectFieldToField(&inst.Type_XSD, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeVORType](), formDiv)
		case "Frequency":
			StageSetFormDivSelectFieldToField(&inst.Frequency, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValFrequencyType](), formDiv)
		case "ZeroBearingDirection":
			StageSetFormDivSelectFieldToField(&inst.ZeroBearingDirection, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.CodeNorthReferenceType](), formDiv)
		case "Declination":
			StageSetFormDivSelectFieldToField(&inst.Declination, probe.stageOfInterest.AixmdatatypesStage.GetInstancesSet[*aixmdatatypes.ValMagneticVariationType](), formDiv)
		case "Extension":
			StageSetFormDivSliceOfPointersToField(inst, "Extension", &inst.Extension, func() []*aixmfeatures.A_extension_23 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_23]() }, formDiv, probe)
		}
	}
}

func saveStageSet_VORType_AixmfeaturesStage(
	inst *aixmfeatures.VORType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		case "TimeSlice":
			StageSetFormDivSliceOfPointersToField(inst, "TimeSlice", &inst.TimeSlice, func() []*aixmfeatures.VORTimeSlicePropertyType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSlicePropertyType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_CodeAirspacePointPositionType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeAirspacePointPositionType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeAirspacePointRoleType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeAirspacePointRoleType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeAltitudeUseType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeAltitudeUseType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeAuralMorseType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeAuralMorseType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeAuthorityRoleType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeAuthorityRoleType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeBearingType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeBearingType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeCardinalDirectionType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeCardinalDirectionType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeCheckpointCategoryType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeCheckpointCategoryType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeCourseQualityILSType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeCourseQualityILSType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeDMEChannelType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeDMEChannelType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeDMEType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeDMEType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeDayType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeDayType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeDesignatedPointDesignatorType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeDesignatedPointDesignatorType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeDesignatedPointType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeDesignatedPointType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeDirectionReferenceType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeDirectionReferenceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeDistanceIndicationType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeDistanceIndicationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeEmissionBandType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeEmissionBandType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeILSBackCourseType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeILSBackCourseType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeIntegrityLevelILSType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeIntegrityLevelILSType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeMLSAzimuthType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeMLSAzimuthType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeMLSChannelType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeMLSChannelType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeMarkerBeaconSignalType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeMarkerBeaconSignalType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeNDBUsageType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeNDBUsageType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeNavaidDesignatorType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeNavaidDesignatorType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeNavaidPurposeType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeNavaidPurposeType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeNavaidServiceType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeNavaidServiceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeNorthReferenceType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeNorthReferenceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeNotePurposeType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeNotePurposeType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodePARType_AixmdatatypesStage(
	inst *aixmdatatypes.CodePARType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodePositionInILSType_AixmdatatypesStage(
	inst *aixmdatatypes.CodePositionInILSType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodePrimaryRadarType_AixmdatatypesStage(
	inst *aixmdatatypes.CodePrimaryRadarType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeRadarServiceType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeRadarServiceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeRadioEmissionType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeRadioEmissionType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeRadioSignalType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeRadioSignalType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeReflectorType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeReflectorType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeSignalPerformanceILSType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeSignalPerformanceILSType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeSpecialNavigationChainDesignatorType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeSpecialNavigationChainDesignatorType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeSpecialNavigationStationType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeSpecialNavigationStationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeSpecialNavigationSystemType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeSpecialNavigationSystemType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeStandbyPowerType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeStandbyPowerType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeStatusNavaidType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeStatusNavaidType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeTACANChannelType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeTACANChannelType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeTelecomNetworkType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeTelecomNetworkType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeTimeEventCombinationType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeTimeEventCombinationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeTimeEventType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeTimeEventType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeTimeReferenceType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeTimeReferenceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeTransponderType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeTransponderType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeVORType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeVORType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeVerticalDatumType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeVerticalDatumType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeVerticalReferenceType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeVerticalReferenceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_CodeYesNoType_AixmdatatypesStage(
	inst *aixmdatatypes.CodeYesNoType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_DateMonthDayType_AixmdatatypesStage(
	inst *aixmdatatypes.DateMonthDayType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_DateYearType_AixmdatatypesStage(
	inst *aixmdatatypes.DateYearType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_NoSequenceType_AixmdatatypesStage(
	inst *aixmdatatypes.NoSequenceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_TextAddressType_AixmdatatypesStage(
	inst *aixmdatatypes.TextAddressType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_TextDesignatorType_AixmdatatypesStage(
	inst *aixmdatatypes.TextDesignatorType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_TextNameType_AixmdatatypesStage(
	inst *aixmdatatypes.TextNameType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_TextNoteType_AixmdatatypesStage(
	inst *aixmdatatypes.TextNoteType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Lang":
			FormDivBasicFieldToField(&inst.Lang, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_TextPhoneType_AixmdatatypesStage(
	inst *aixmdatatypes.TextPhoneType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_TextPropertyNameType_AixmdatatypesStage(
	inst *aixmdatatypes.TextPropertyNameType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_TimeType_AixmdatatypesStage(
	inst *aixmdatatypes.TimeType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_ValAngleType_AixmdatatypesStage(
	inst *aixmdatatypes.ValAngleType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_ValBearingType_AixmdatatypesStage(
	inst *aixmdatatypes.ValBearingType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_ValDistanceSignedType_AixmdatatypesStage(
	inst *aixmdatatypes.ValDistanceSignedType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Uom":
			FormDivBasicFieldToField(&inst.Uom, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_ValDistanceType_AixmdatatypesStage(
	inst *aixmdatatypes.ValDistanceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Uom":
			FormDivBasicFieldToField(&inst.Uom, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_ValDistanceVerticalType_AixmdatatypesStage(
	inst *aixmdatatypes.ValDistanceVerticalType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Uom":
			FormDivBasicFieldToField(&inst.Uom, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_ValDurationType_AixmdatatypesStage(
	inst *aixmdatatypes.ValDurationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Uom":
			FormDivBasicFieldToField(&inst.Uom, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_ValFrequencyType_AixmdatatypesStage(
	inst *aixmdatatypes.ValFrequencyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Uom":
			FormDivBasicFieldToField(&inst.Uom, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_ValMagneticVariationType_AixmdatatypesStage(
	inst *aixmdatatypes.ValMagneticVariationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_AbstractAIXMFeatureBaseType_AixmabstractgmlobjecttypesStage(
	inst *aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		}
	}
}

func saveStageSet_AbstractAIXMFeatureType_AixmabstractgmlobjecttypesStage(
	inst *aixmabstractgmlobjecttypes.AbstractAIXMFeatureType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "FeatureMetadata":
			StageSetFormDivSelectFieldToField(&inst.FeatureMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType](), formDiv)
		}
	}
}

func saveStageSet_AbstractAIXMMessageBaseType_AixmabstractgmlobjecttypesStage(
	inst *aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "MessageMetadata":
			StageSetFormDivSelectFieldToField(&inst.MessageMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.MessageMetadataPropertyType](), formDiv)
		}
	}
}

func saveStageSet_AbstractAIXMMessageType_AixmabstractgmlobjecttypesStage(
	inst *aixmabstractgmlobjecttypes.AbstractAIXMMessageType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "MessageMetadata":
			StageSetFormDivSelectFieldToField(&inst.MessageMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.MessageMetadataPropertyType](), formDiv)
		case "AggregationType":
			FormDivBasicFieldToField(&inst.AggregationType, formDiv)
		}
	}
}

func saveStageSet_AbstractAIXMObjectType_AixmabstractgmlobjecttypesStage(
	inst *aixmabstractgmlobjecttypes.AbstractAIXMObjectType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		}
	}
}

func saveStageSet_AbstractAIXMPropertyType_AixmabstractgmlobjecttypesStage(
	inst *aixmabstractgmlobjecttypes.AbstractAIXMPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		}
	}
}

func saveStageSet_AbstractAIXMTimeSliceBaseType_AixmabstractgmlobjecttypesStage(
	inst *aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceBaseType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		}
	}
}

func saveStageSet_AbstractAIXMTimeSliceType_AixmabstractgmlobjecttypesStage(
	inst *aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		case "Interpretation":
			StageSetFormDivEnumStringFieldToField(&inst.Interpretation, formDiv)
		case "SequenceNumber":
			FormDivBasicFieldToField(&inst.SequenceNumber, formDiv)
		case "CorrectionNumber":
			FormDivBasicFieldToField(&inst.CorrectionNumber, formDiv)
		case "TimeSliceMetadata":
			StageSetFormDivSelectFieldToField(&inst.TimeSliceMetadata, probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesSet[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType](), formDiv)
		case "FeatureLifetime":
			StageSetFormDivSelectFieldToField(&inst.FeatureLifetime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		}
	}
}

func saveStageSet_AbstractExtensionType_AixmabstractgmlobjecttypesStage(
	inst *aixmabstractgmlobjecttypes.AbstractExtensionType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "aixmfeatures.A_extension:AbstractElevatedPointExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractElevatedPointExtension", func() []*aixmfeatures.A_extension { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension]() }, func(owner *aixmfeatures.A_extension) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractElevatedPointExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_1:AbstractAuthorityForNavaidEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractAuthorityForNavaidEquipmentExtension", func() []*aixmfeatures.A_extension_1 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_1]() }, func(owner *aixmfeatures.A_extension_1) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAuthorityForNavaidEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_10:AbstractGlidepathExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractGlidepathExtension", func() []*aixmfeatures.A_extension_10 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_10]() }, func(owner *aixmfeatures.A_extension_10) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractGlidepathExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_10:AbstractNavaidEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", func() []*aixmfeatures.A_extension_10 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_10]() }, func(owner *aixmfeatures.A_extension_10) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_11:AbstractLocalizerExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractLocalizerExtension", func() []*aixmfeatures.A_extension_11 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_11]() }, func(owner *aixmfeatures.A_extension_11) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractLocalizerExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_11:AbstractNavaidEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", func() []*aixmfeatures.A_extension_11 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_11]() }, func(owner *aixmfeatures.A_extension_11) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_12:AbstractMarkerBeaconExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractMarkerBeaconExtension", func() []*aixmfeatures.A_extension_12 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_12]() }, func(owner *aixmfeatures.A_extension_12) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractMarkerBeaconExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_12:AbstractNavaidEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", func() []*aixmfeatures.A_extension_12 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_12]() }, func(owner *aixmfeatures.A_extension_12) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_13:AbstractNavaidExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidExtension", func() []*aixmfeatures.A_extension_13 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_13]() }, func(owner *aixmfeatures.A_extension_13) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_14:AbstractNavaidComponentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidComponentExtension", func() []*aixmfeatures.A_extension_14 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_14]() }, func(owner *aixmfeatures.A_extension_14) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidComponentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_15:AbstractPropertiesWithScheduleExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractPropertiesWithScheduleExtension", func() []*aixmfeatures.A_extension_15 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_15]() }, func(owner *aixmfeatures.A_extension_15) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_15:AbstractNavaidEquipmentMonitoringExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidEquipmentMonitoringExtension", func() []*aixmfeatures.A_extension_15 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_15]() }, func(owner *aixmfeatures.A_extension_15) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentMonitoringExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_16:AbstractPropertiesWithScheduleExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractPropertiesWithScheduleExtension", func() []*aixmfeatures.A_extension_16 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_16]() }, func(owner *aixmfeatures.A_extension_16) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_16:AbstractNavaidOperationalStatusExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidOperationalStatusExtension", func() []*aixmfeatures.A_extension_16 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_16]() }, func(owner *aixmfeatures.A_extension_16) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidOperationalStatusExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_17:AbstractNDBExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNDBExtension", func() []*aixmfeatures.A_extension_17 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_17]() }, func(owner *aixmfeatures.A_extension_17) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNDBExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_17:AbstractNavaidEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", func() []*aixmfeatures.A_extension_17 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_17]() }, func(owner *aixmfeatures.A_extension_17) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_18:AbstractSDFExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractSDFExtension", func() []*aixmfeatures.A_extension_18 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_18]() }, func(owner *aixmfeatures.A_extension_18) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSDFExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_18:AbstractNavaidEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", func() []*aixmfeatures.A_extension_18 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_18]() }, func(owner *aixmfeatures.A_extension_18) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_19:AbstractSpecialNavigationStationExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractSpecialNavigationStationExtension", func() []*aixmfeatures.A_extension_19 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_19]() }, func(owner *aixmfeatures.A_extension_19) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSpecialNavigationStationExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_2:AbstractAuthorityForSpecialNavigationStationExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractAuthorityForSpecialNavigationStationExtension", func() []*aixmfeatures.A_extension_2 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_2]() }, func(owner *aixmfeatures.A_extension_2) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAuthorityForSpecialNavigationStationExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_20:AbstractPropertiesWithScheduleExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractPropertiesWithScheduleExtension", func() []*aixmfeatures.A_extension_20 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_20]() }, func(owner *aixmfeatures.A_extension_20) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_20:AbstractSpecialNavigationStationStatusExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractSpecialNavigationStationStatusExtension", func() []*aixmfeatures.A_extension_20 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_20]() }, func(owner *aixmfeatures.A_extension_20) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSpecialNavigationStationStatusExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_21:AbstractSpecialNavigationSystemExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractSpecialNavigationSystemExtension", func() []*aixmfeatures.A_extension_21 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_21]() }, func(owner *aixmfeatures.A_extension_21) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSpecialNavigationSystemExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_22:AbstractTACANExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractTACANExtension", func() []*aixmfeatures.A_extension_22 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_22]() }, func(owner *aixmfeatures.A_extension_22) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractTACANExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_22:AbstractNavaidEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", func() []*aixmfeatures.A_extension_22 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_22]() }, func(owner *aixmfeatures.A_extension_22) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_23:AbstractVORExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractVORExtension", func() []*aixmfeatures.A_extension_23 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_23]() }, func(owner *aixmfeatures.A_extension_23) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractVORExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_23:AbstractNavaidEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", func() []*aixmfeatures.A_extension_23 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_23]() }, func(owner *aixmfeatures.A_extension_23) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_24:AbstractAngleIndicationExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractAngleIndicationExtension", func() []*aixmfeatures.A_extension_24 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_24]() }, func(owner *aixmfeatures.A_extension_24) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAngleIndicationExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_25:AbstractDistanceIndicationExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractDistanceIndicationExtension", func() []*aixmfeatures.A_extension_25 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_25]() }, func(owner *aixmfeatures.A_extension_25) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractDistanceIndicationExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_26:AbstractDesignatedPointExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractDesignatedPointExtension", func() []*aixmfeatures.A_extension_26 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_26]() }, func(owner *aixmfeatures.A_extension_26) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractDesignatedPointExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_27:AbstractSignificantPointInAirspaceExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractSignificantPointInAirspaceExtension", func() []*aixmfeatures.A_extension_27 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_27]() }, func(owner *aixmfeatures.A_extension_27) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSignificantPointInAirspaceExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_28:AbstractLinguisticNoteExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractLinguisticNoteExtension", func() []*aixmfeatures.A_extension_28 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_28]() }, func(owner *aixmfeatures.A_extension_28) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractLinguisticNoteExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_29:AbstractNoteExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNoteExtension", func() []*aixmfeatures.A_extension_29 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_29]() }, func(owner *aixmfeatures.A_extension_29) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNoteExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_3:AbstractAuthorityForSpecialNavigationSystemExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractAuthorityForSpecialNavigationSystemExtension", func() []*aixmfeatures.A_extension_3 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_3]() }, func(owner *aixmfeatures.A_extension_3) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAuthorityForSpecialNavigationSystemExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_30:AbstractContactInformationExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractContactInformationExtension", func() []*aixmfeatures.A_extension_30 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_30]() }, func(owner *aixmfeatures.A_extension_30) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractContactInformationExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_31:AbstractPropertiesWithScheduleExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractPropertiesWithScheduleExtension", func() []*aixmfeatures.A_extension_31 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_31]() }, func(owner *aixmfeatures.A_extension_31) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_31:AbstractOnlineContactExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractOnlineContactExtension", func() []*aixmfeatures.A_extension_31 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_31]() }, func(owner *aixmfeatures.A_extension_31) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractOnlineContactExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_32:AbstractPropertiesWithScheduleExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractPropertiesWithScheduleExtension", func() []*aixmfeatures.A_extension_32 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_32]() }, func(owner *aixmfeatures.A_extension_32) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_32:AbstractPostalAddressExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractPostalAddressExtension", func() []*aixmfeatures.A_extension_32 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_32]() }, func(owner *aixmfeatures.A_extension_32) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPostalAddressExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_33:AbstractPropertiesWithScheduleExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractPropertiesWithScheduleExtension", func() []*aixmfeatures.A_extension_33 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_33]() }, func(owner *aixmfeatures.A_extension_33) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPropertiesWithScheduleExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_33:AbstractTelephoneContactExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractTelephoneContactExtension", func() []*aixmfeatures.A_extension_33 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_33]() }, func(owner *aixmfeatures.A_extension_33) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractTelephoneContactExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_34:AbstractTimesheetExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractTimesheetExtension", func() []*aixmfeatures.A_extension_34 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_34]() }, func(owner *aixmfeatures.A_extension_34) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractTimesheetExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_35:AbstractPrecisionApproachRadarExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractPrecisionApproachRadarExtension", func() []*aixmfeatures.A_extension_35 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_35]() }, func(owner *aixmfeatures.A_extension_35) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPrecisionApproachRadarExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_35:AbstractRadarEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractRadarEquipmentExtension", func() []*aixmfeatures.A_extension_35 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_35]() }, func(owner *aixmfeatures.A_extension_35) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRadarEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_36:AbstractPrimarySurveillanceRadarExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractPrimarySurveillanceRadarExtension", func() []*aixmfeatures.A_extension_36 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_36]() }, func(owner *aixmfeatures.A_extension_36) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractPrimarySurveillanceRadarExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_36:AbstractSurveillanceRadarExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractSurveillanceRadarExtension", func() []*aixmfeatures.A_extension_36 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_36]() }, func(owner *aixmfeatures.A_extension_36) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSurveillanceRadarExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_36:AbstractRadarEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractRadarEquipmentExtension", func() []*aixmfeatures.A_extension_36 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_36]() }, func(owner *aixmfeatures.A_extension_36) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRadarEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_37:AbstractRadarComponentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractRadarComponentExtension", func() []*aixmfeatures.A_extension_37 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_37]() }, func(owner *aixmfeatures.A_extension_37) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRadarComponentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_38:AbstractRadarSystemExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractRadarSystemExtension", func() []*aixmfeatures.A_extension_38 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_38]() }, func(owner *aixmfeatures.A_extension_38) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRadarSystemExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_39:AbstractReflectorExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractReflectorExtension", func() []*aixmfeatures.A_extension_39 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_39]() }, func(owner *aixmfeatures.A_extension_39) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractReflectorExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_4:AbstractAzimuthExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractAzimuthExtension", func() []*aixmfeatures.A_extension_4 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_4]() }, func(owner *aixmfeatures.A_extension_4) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractAzimuthExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_4:AbstractNavaidEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", func() []*aixmfeatures.A_extension_4 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_4]() }, func(owner *aixmfeatures.A_extension_4) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_40:AbstractSecondarySurveillanceRadarExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractSecondarySurveillanceRadarExtension", func() []*aixmfeatures.A_extension_40 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_40]() }, func(owner *aixmfeatures.A_extension_40) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSecondarySurveillanceRadarExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_40:AbstractSurveillanceRadarExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractSurveillanceRadarExtension", func() []*aixmfeatures.A_extension_40 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_40]() }, func(owner *aixmfeatures.A_extension_40) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSurveillanceRadarExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_40:AbstractRadarEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractRadarEquipmentExtension", func() []*aixmfeatures.A_extension_40 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_40]() }, func(owner *aixmfeatures.A_extension_40) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractRadarEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_41:AbstractSurveillanceGroundStationExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractSurveillanceGroundStationExtension", func() []*aixmfeatures.A_extension_41 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_41]() }, func(owner *aixmfeatures.A_extension_41) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractSurveillanceGroundStationExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_5:AbstractCheckpointINSExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractCheckpointINSExtension", func() []*aixmfeatures.A_extension_5 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_5]() }, func(owner *aixmfeatures.A_extension_5) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractCheckpointINSExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_5:AbstractNavigationSystemCheckpointExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavigationSystemCheckpointExtension", func() []*aixmfeatures.A_extension_5 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_5]() }, func(owner *aixmfeatures.A_extension_5) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavigationSystemCheckpointExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_6:AbstractCheckpointVORExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractCheckpointVORExtension", func() []*aixmfeatures.A_extension_6 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_6]() }, func(owner *aixmfeatures.A_extension_6) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractCheckpointVORExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_6:AbstractNavigationSystemCheckpointExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavigationSystemCheckpointExtension", func() []*aixmfeatures.A_extension_6 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_6]() }, func(owner *aixmfeatures.A_extension_6) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavigationSystemCheckpointExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_7:AbstractDirectionFinderExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractDirectionFinderExtension", func() []*aixmfeatures.A_extension_7 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_7]() }, func(owner *aixmfeatures.A_extension_7) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractDirectionFinderExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_7:AbstractNavaidEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", func() []*aixmfeatures.A_extension_7 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_7]() }, func(owner *aixmfeatures.A_extension_7) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_8:AbstractDMEExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractDMEExtension", func() []*aixmfeatures.A_extension_8 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_8]() }, func(owner *aixmfeatures.A_extension_8) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractDMEExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_8:AbstractNavaidEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", func() []*aixmfeatures.A_extension_8 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_8]() }, func(owner *aixmfeatures.A_extension_8) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_9:AbstractElevationExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractElevationExtension", func() []*aixmfeatures.A_extension_9 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_9]() }, func(owner *aixmfeatures.A_extension_9) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractElevationExtension }, formDiv, probe)
		case "aixmfeatures.A_extension_9:AbstractNavaidEquipmentExtension":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AbstractNavaidEquipmentExtension", func() []*aixmfeatures.A_extension_9 { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_9]() }, func(owner *aixmfeatures.A_extension_9) *[]*aixmabstractgmlobjecttypes.AbstractExtensionType { return &owner.AbstractNavaidEquipmentExtension }, formDiv, probe)
		}
	}
}

func saveStageSet_FeatureMetadataPropertyType_AixmabstractgmlobjecttypesStage(
	inst *aixmabstractgmlobjecttypes.FeatureMetadataPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		}
	}
}

func saveStageSet_FeatureTimeSliceMetadataPropertyType_AixmabstractgmlobjecttypesStage(
	inst *aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		}
	}
}

func saveStageSet_MessageMetadataPropertyType_AixmabstractgmlobjecttypesStage(
	inst *aixmabstractgmlobjecttypes.MessageMetadataPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		}
	}
}

func saveStageSet_AbstractFeatureMemberType_GmlStage(
	inst *gml.AbstractFeatureMemberType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}

func saveStageSet_AbstractFeatureType_GmlStage(
	inst *gml.AbstractFeatureType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		}
	}
}

func saveStageSet_AbstractGMLType_GmlStage(
	inst *gml.AbstractGMLType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_AbstractGeometricPrimitiveType_GmlStage(
	inst *gml.AbstractGeometricPrimitiveType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "SrsName":
			FormDivBasicFieldToField(&inst.SrsName, formDiv)
		}
	}
}

func saveStageSet_AbstractGeometryType_GmlStage(
	inst *gml.AbstractGeometryType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "SrsName":
			FormDivBasicFieldToField(&inst.SrsName, formDiv)
		}
	}
}

func saveStageSet_AbstractMetadataPropertyType_GmlStage(
	inst *gml.AbstractMetadataPropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Owns":
			FormDivBasicFieldToField(&inst.Owns, formDiv)
		}
	}
}

func saveStageSet_AbstractTimeGeometricPrimitiveType_GmlStage(
	inst *gml.AbstractTimeGeometricPrimitiveType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "Frame":
			FormDivBasicFieldToField(&inst.Frame, formDiv)
		}
	}
}

func saveStageSet_AbstractTimeObjectType_GmlStage(
	inst *gml.AbstractTimeObjectType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_AbstractTimePrimitiveType_GmlStage(
	inst *gml.AbstractTimePrimitiveType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		}
	}
}

func saveStageSet_AbstractTimeSliceType_GmlStage(
	inst *gml.AbstractTimeSliceType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "ValidTime":
			StageSetFormDivSelectFieldToField(&inst.ValidTime, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePrimitivePropertyType](), formDiv)
		}
	}
}

func saveStageSet_BoundingShapeType_GmlStage(
	inst *gml.BoundingShapeType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Envelope":
			StageSetFormDivSelectFieldToField(&inst.Envelope, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.EnvelopeType](), formDiv)
		}
	}
}

func saveStageSet_CodeType_GmlStage(
	inst *gml.CodeType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "CodeSpace":
			FormDivBasicFieldToField(&inst.CodeSpace, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		case "models.AIXMBasicMessage:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*models.AIXMBasicMessage { return probe.stageOfInterest.GetInstancesByOrder[*models.AIXMBasicMessage]() }, func(owner *models.AIXMBasicMessage) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "models.AIXMBasicMessageType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*models.AIXMBasicMessageType { return probe.stageOfInterest.GetInstancesByOrder[*models.AIXMBasicMessageType]() }, func(owner *models.AIXMBasicMessageType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.AbstractNavaidEquipmentType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.AbstractNavaidEquipmentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractNavaidEquipmentType]() }, func(owner *aixmfeatures.AbstractNavaidEquipmentType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.AbstractNavigationSystemCheckpointType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.AbstractNavigationSystemCheckpointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractNavigationSystemCheckpointType]() }, func(owner *aixmfeatures.AbstractNavigationSystemCheckpointType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.AbstractPropertiesWithScheduleType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.AbstractPropertiesWithScheduleType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractPropertiesWithScheduleType]() }, func(owner *aixmfeatures.AbstractPropertiesWithScheduleType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.AbstractRadarEquipmentType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.AbstractRadarEquipmentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractRadarEquipmentType]() }, func(owner *aixmfeatures.AbstractRadarEquipmentType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.AbstractSurveillanceRadarType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.AbstractSurveillanceRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractSurveillanceRadarType]() }, func(owner *aixmfeatures.AbstractSurveillanceRadarType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.AngleIndicationTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.AngleIndicationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationTimeSliceType]() }, func(owner *aixmfeatures.AngleIndicationTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.AngleIndicationType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.AngleIndicationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationType]() }, func(owner *aixmfeatures.AngleIndicationType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.AuthorityForNavaidEquipmentType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.AuthorityForNavaidEquipmentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentType]() }, func(owner *aixmfeatures.AuthorityForNavaidEquipmentType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.AuthorityForSpecialNavigationStationType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.AuthorityForSpecialNavigationStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationStationType]() }, func(owner *aixmfeatures.AuthorityForSpecialNavigationStationType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.AuthorityForSpecialNavigationSystemType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.AuthorityForSpecialNavigationSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationSystemType]() }, func(owner *aixmfeatures.AuthorityForSpecialNavigationSystemType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.AzimuthTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.AzimuthTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() }, func(owner *aixmfeatures.AzimuthTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.AzimuthType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.AzimuthType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthType]() }, func(owner *aixmfeatures.AzimuthType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.CheckpointINSTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.CheckpointINSTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSTimeSliceType]() }, func(owner *aixmfeatures.CheckpointINSTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.CheckpointINSType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.CheckpointINSType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSType]() }, func(owner *aixmfeatures.CheckpointINSType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.CheckpointVORTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.CheckpointVORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORTimeSliceType]() }, func(owner *aixmfeatures.CheckpointVORTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.CheckpointVORType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.CheckpointVORType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORType]() }, func(owner *aixmfeatures.CheckpointVORType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.ContactInformationType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.ContactInformationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() }, func(owner *aixmfeatures.ContactInformationType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.DMETimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.DMETimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() }, func(owner *aixmfeatures.DMETimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.DMEType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.DMEType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMEType]() }, func(owner *aixmfeatures.DMEType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.DesignatedPointTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.DesignatedPointTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointTimeSliceType]() }, func(owner *aixmfeatures.DesignatedPointTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.DesignatedPointType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.DesignatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointType]() }, func(owner *aixmfeatures.DesignatedPointType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.DirectionFinderTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.DirectionFinderTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() }, func(owner *aixmfeatures.DirectionFinderTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.DirectionFinderType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.DirectionFinderType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderType]() }, func(owner *aixmfeatures.DirectionFinderType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.DistanceIndicationTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.DistanceIndicationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationTimeSliceType]() }, func(owner *aixmfeatures.DistanceIndicationTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.DistanceIndicationType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.DistanceIndicationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationType]() }, func(owner *aixmfeatures.DistanceIndicationType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.ElevatedPointType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.ElevatedPointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedPointType]() }, func(owner *aixmfeatures.ElevatedPointType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.ElevationTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.ElevationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() }, func(owner *aixmfeatures.ElevationTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.ElevationType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.ElevationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationType]() }, func(owner *aixmfeatures.ElevationType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.GlidepathTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.GlidepathTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() }, func(owner *aixmfeatures.GlidepathTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.GlidepathType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.GlidepathType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathType]() }, func(owner *aixmfeatures.GlidepathType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.LinguisticNoteType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.LinguisticNoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LinguisticNoteType]() }, func(owner *aixmfeatures.LinguisticNoteType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.LocalizerTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.LocalizerTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() }, func(owner *aixmfeatures.LocalizerTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.LocalizerType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.LocalizerType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerType]() }, func(owner *aixmfeatures.LocalizerType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.MarkerBeaconTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.MarkerBeaconTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() }, func(owner *aixmfeatures.MarkerBeaconTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.MarkerBeaconType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.MarkerBeaconType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconType]() }, func(owner *aixmfeatures.MarkerBeaconType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.NDBTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.NDBTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() }, func(owner *aixmfeatures.NDBTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.NDBType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.NDBType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBType]() }, func(owner *aixmfeatures.NDBType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.NavaidComponentType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.NavaidComponentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidComponentType]() }, func(owner *aixmfeatures.NavaidComponentType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.NavaidEquipmentMonitoringType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.NavaidEquipmentMonitoringType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringType]() }, func(owner *aixmfeatures.NavaidEquipmentMonitoringType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.NavaidOperationalStatusType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.NavaidOperationalStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusType]() }, func(owner *aixmfeatures.NavaidOperationalStatusType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.NavaidTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.NavaidTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() }, func(owner *aixmfeatures.NavaidTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.NavaidType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.NavaidType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidType]() }, func(owner *aixmfeatures.NavaidType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.NoteType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.NoteType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NoteType]() }, func(owner *aixmfeatures.NoteType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.OnlineContactType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.OnlineContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() }, func(owner *aixmfeatures.OnlineContactType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.PointType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.PointType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PointType]() }, func(owner *aixmfeatures.PointType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.PostalAddressType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.PostalAddressType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() }, func(owner *aixmfeatures.PostalAddressType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.PrecisionApproachRadarTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.PrecisionApproachRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSliceType]() }, func(owner *aixmfeatures.PrecisionApproachRadarTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.PrecisionApproachRadarType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.PrecisionApproachRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarType]() }, func(owner *aixmfeatures.PrecisionApproachRadarType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.PrimarySurveillanceRadarTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.PrimarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.PrimarySurveillanceRadarType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.PrimarySurveillanceRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarType]() }, func(owner *aixmfeatures.PrimarySurveillanceRadarType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.RadarComponentType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.RadarComponentType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarComponentType]() }, func(owner *aixmfeatures.RadarComponentType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.RadarSystemTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.RadarSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() }, func(owner *aixmfeatures.RadarSystemTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.RadarSystemType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.RadarSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemType]() }, func(owner *aixmfeatures.RadarSystemType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.ReflectorType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.ReflectorType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ReflectorType]() }, func(owner *aixmfeatures.ReflectorType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.SDFTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.SDFTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() }, func(owner *aixmfeatures.SDFTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.SDFType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.SDFType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFType]() }, func(owner *aixmfeatures.SDFType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.SecondarySurveillanceRadarTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.SecondarySurveillanceRadarTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.SecondarySurveillanceRadarType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.SecondarySurveillanceRadarType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarType]() }, func(owner *aixmfeatures.SecondarySurveillanceRadarType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.SignificantPointInAirspaceTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.SignificantPointInAirspaceTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceTimeSliceType]() }, func(owner *aixmfeatures.SignificantPointInAirspaceTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.SignificantPointInAirspaceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.SignificantPointInAirspaceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceType]() }, func(owner *aixmfeatures.SignificantPointInAirspaceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationStationStatusType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.SpecialNavigationStationStatusType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusType]() }, func(owner *aixmfeatures.SpecialNavigationStationStatusType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationStationTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.SpecialNavigationStationTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationStationTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationStationType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.SpecialNavigationStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationType]() }, func(owner *aixmfeatures.SpecialNavigationStationType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationSystemTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.SpecialNavigationSystemTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemTimeSliceType]() }, func(owner *aixmfeatures.SpecialNavigationSystemTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.SpecialNavigationSystemType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.SpecialNavigationSystemType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemType]() }, func(owner *aixmfeatures.SpecialNavigationSystemType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.SurveillanceGroundStationType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.SurveillanceGroundStationType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurveillanceGroundStationType]() }, func(owner *aixmfeatures.SurveillanceGroundStationType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.TACANTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.TACANTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() }, func(owner *aixmfeatures.TACANTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.TACANType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.TACANType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANType]() }, func(owner *aixmfeatures.TACANType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.TelephoneContactType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.TelephoneContactType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() }, func(owner *aixmfeatures.TelephoneContactType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.TimesheetType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.TimesheetType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetType]() }, func(owner *aixmfeatures.TimesheetType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.VORTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.VORTimeSliceType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() }, func(owner *aixmfeatures.VORTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmfeatures.VORType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmfeatures.VORType { return probe.stageOfInterest.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORType]() }, func(owner *aixmfeatures.VORType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType]() }, func(owner *aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmabstractgmlobjecttypes.AbstractAIXMFeatureType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmabstractgmlobjecttypes.AbstractAIXMFeatureType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMFeatureType]() }, func(owner *aixmabstractgmlobjecttypes.AbstractAIXMFeatureType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType]() }, func(owner *aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmabstractgmlobjecttypes.AbstractAIXMMessageType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmabstractgmlobjecttypes.AbstractAIXMMessageType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMMessageType]() }, func(owner *aixmabstractgmlobjecttypes.AbstractAIXMMessageType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType]() }, func(owner *aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "aixmabstractgmlobjecttypes.AbstractExtensionType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*aixmabstractgmlobjecttypes.AbstractExtensionType { return probe.stageOfInterest.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() }, func(owner *aixmabstractgmlobjecttypes.AbstractExtensionType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "gml.AbstractFeatureType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*gml.AbstractFeatureType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractFeatureType]() }, func(owner *gml.AbstractFeatureType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "gml.AbstractGMLType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*gml.AbstractGMLType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractGMLType]() }, func(owner *gml.AbstractGMLType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "gml.AbstractGeometricPrimitiveType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*gml.AbstractGeometricPrimitiveType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractGeometricPrimitiveType]() }, func(owner *gml.AbstractGeometricPrimitiveType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "gml.AbstractGeometryType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*gml.AbstractGeometryType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractGeometryType]() }, func(owner *gml.AbstractGeometryType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "gml.AbstractTimeGeometricPrimitiveType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*gml.AbstractTimeGeometricPrimitiveType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractTimeGeometricPrimitiveType]() }, func(owner *gml.AbstractTimeGeometricPrimitiveType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "gml.AbstractTimeObjectType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*gml.AbstractTimeObjectType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractTimeObjectType]() }, func(owner *gml.AbstractTimeObjectType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "gml.AbstractTimePrimitiveType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*gml.AbstractTimePrimitiveType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractTimePrimitiveType]() }, func(owner *gml.AbstractTimePrimitiveType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "gml.AbstractTimeSliceType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*gml.AbstractTimeSliceType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.AbstractTimeSliceType]() }, func(owner *gml.AbstractTimeSliceType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "gml.DynamicFeatureType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*gml.DynamicFeatureType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.DynamicFeatureType]() }, func(owner *gml.DynamicFeatureType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "gml.PointType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*gml.PointType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.PointType]() }, func(owner *gml.PointType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "gml.TimeInstantType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*gml.TimeInstantType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.TimeInstantType]() }, func(owner *gml.TimeInstantType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		case "gml.TimePeriodType:NameXSD":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NameXSD", func() []*gml.TimePeriodType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.TimePeriodType]() }, func(owner *gml.TimePeriodType) *[]*gml.CodeType { return &owner.NameXSD }, formDiv, probe)
		}
	}
}

func saveStageSet_CodeWithAuthorityType_GmlStage(
	inst *gml.CodeWithAuthorityType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "CodeSpace":
			FormDivBasicFieldToField(&inst.CodeSpace, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_DirectPositionType_GmlStage(
	inst *gml.DirectPositionType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "SrsName":
			FormDivBasicFieldToField(&inst.SrsName, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_DynamicFeatureType_GmlStage(
	inst *gml.DynamicFeatureType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "BoundedBy":
			StageSetFormDivSelectFieldToField(&inst.BoundedBy, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.BoundingShapeType](), formDiv)
		}
	}
}

func saveStageSet_EnvelopeType_GmlStage(
	inst *gml.EnvelopeType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "SrsName":
			FormDivBasicFieldToField(&inst.SrsName, formDiv)
		case "LowerCorner":
			StageSetFormDivSelectFieldToField(&inst.LowerCorner, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.DirectPositionType](), formDiv)
		case "UpperCorner":
			StageSetFormDivSelectFieldToField(&inst.UpperCorner, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.DirectPositionType](), formDiv)
		}
	}
}

func saveStageSet_PointType_GmlStage(
	inst *gml.PointType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "SrsName":
			FormDivBasicFieldToField(&inst.SrsName, formDiv)
		case "Pos":
			StageSetFormDivSelectFieldToField(&inst.Pos, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.DirectPositionType](), formDiv)
		}
	}
}

func saveStageSet_TimeInstantType_GmlStage(
	inst *gml.TimeInstantType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "Frame":
			FormDivBasicFieldToField(&inst.Frame, formDiv)
		case "TimePosition":
			StageSetFormDivSelectFieldToField(&inst.TimePosition, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePositionType](), formDiv)
		}
	}
}

func saveStageSet_TimePeriodType_GmlStage(
	inst *gml.TimePeriodType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Id":
			FormDivBasicFieldToField(&inst.Id, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Identifier":
			StageSetFormDivSelectFieldToField(&inst.Identifier, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.CodeWithAuthorityType](), formDiv)
		case "NameXSD":
			StageSetFormDivSliceOfPointersToField(inst, "NameXSD", &inst.NameXSD, func() []*gml.CodeType { return probe.stageOfInterest.GmlStage.GetInstancesByOrder[*gml.CodeType]() }, formDiv, probe)
		case "Frame":
			FormDivBasicFieldToField(&inst.Frame, formDiv)
		case "BeginPosition":
			StageSetFormDivSelectFieldToField(&inst.BeginPosition, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePositionType](), formDiv)
		case "EndPosition":
			StageSetFormDivSelectFieldToField(&inst.EndPosition, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePositionType](), formDiv)
		}
	}
}

func saveStageSet_TimePositionType_GmlStage(
	inst *gml.TimePositionType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Frame":
			FormDivBasicFieldToField(&inst.Frame, formDiv)
		case "IndeterminatePosition":
			StageSetFormDivEnumStringFieldToField(&inst.IndeterminatePosition, formDiv)
		case "EnclosedText":
			FormDivBasicFieldToField(&inst.EnclosedText, formDiv)
		}
	}
}

func saveStageSet_TimePrimitivePropertyType_GmlStage(
	inst *gml.TimePrimitivePropertyType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "NilReason":
			FormDivBasicFieldToField(&inst.NilReason, formDiv)
		case "Type_XSD":
			FormDivBasicFieldToField(&inst.Type_XSD, formDiv)
		case "Href":
			FormDivBasicFieldToField(&inst.Href, formDiv)
		case "Role":
			FormDivBasicFieldToField(&inst.Role, formDiv)
		case "Arcrole":
			FormDivBasicFieldToField(&inst.Arcrole, formDiv)
		case "Title":
			FormDivBasicFieldToField(&inst.Title, formDiv)
		case "Show":
			FormDivBasicFieldToField(&inst.Show, formDiv)
		case "Actuate":
			FormDivBasicFieldToField(&inst.Actuate, formDiv)
		case "TimeInstant":
			StageSetFormDivSelectFieldToField(&inst.TimeInstant, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimeInstantType](), formDiv)
		case "TimePeriod":
			StageSetFormDivSelectFieldToField(&inst.TimePeriod, probe.stageOfInterest.GmlStage.GetInstancesSet[*gml.TimePeriodType](), formDiv)
		}
	}
}

func saveStageSet_Xlink_SchemaElement_XlinkStage(
	inst *xlink.Xlink_SchemaElement,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		}
	}
}


func StageSetNewInstance_AIXMBasicMessage_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AIXMBasicMessage",
	}).Stage(probe.formStage)
	inst := new(models.AIXMBasicMessage)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_AIXMBasicMessage_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_AIXMBasicMessage_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AIXMBasicMessageType_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AIXMBasicMessageType",
	}).Stage(probe.formStage)
	inst := new(models.AIXMBasicMessageType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_AIXMBasicMessageType_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_AIXMBasicMessageType_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_BasicMessageMemberAIXMPropertyType_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New BasicMessageMemberAIXMPropertyType",
	}).Stage(probe.formStage)
	inst := new(models.BasicMessageMemberAIXMPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_BasicMessageMemberAIXMPropertyType_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_BasicMessageMemberAIXMPropertyType_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_1_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_1",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_1)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_1_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_1_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_10_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_10",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_10)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_10_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_10_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_11_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_11",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_11)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_11_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_11_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_12_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_12",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_12)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_12_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_12_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_13_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_13",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_13)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_13_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_13_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_14_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_14",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_14)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_14_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_14_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_15_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_15",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_15)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_15_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_15_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_16_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_16",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_16)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_16_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_16_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_17_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_17",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_17)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_17_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_17_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_18_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_18",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_18)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_18_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_18_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_19_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_19",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_19)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_19_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_19_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_2_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_2",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_2)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_2_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_2_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_20_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_20",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_20)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_20_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_20_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_21_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_21",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_21)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_21_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_21_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_22_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_22",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_22)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_22_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_22_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_23_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_23",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_23)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_23_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_23_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_24_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_24",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_24)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_24_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_24_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_25_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_25",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_25)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_25_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_25_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_26_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_26",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_26)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_26_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_26_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_27_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_27",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_27)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_27_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_27_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_28_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_28",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_28)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_28_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_28_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_29_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_29",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_29)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_29_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_29_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_3_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_3",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_3)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_3_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_3_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_30_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_30",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_30)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_30_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_30_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_31_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_31",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_31)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_31_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_31_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_32_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_32",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_32)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_32_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_32_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_33_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_33",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_33)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_33_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_33_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_34_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_34",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_34)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_34_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_34_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_35_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_35",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_35)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_35_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_35_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_36_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_36",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_36)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_36_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_36_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_37_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_37",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_37)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_37_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_37_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_38_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_38",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_38)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_38_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_38_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_39_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_39",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_39)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_39_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_39_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_4_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_4",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_4)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_4_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_4_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_40_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_40",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_40)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_40_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_40_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_41_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_41",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_41)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_41_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_41_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_5_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_5",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_5)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_5_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_5_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_6_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_6",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_6)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_6_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_6_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_7_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_7",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_7)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_7_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_7_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_8_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_8",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_8)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_8_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_8_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_A_extension_9_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New A_extension_9",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.A_extension_9)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_A_extension_9_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_A_extension_9_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractNavaidEquipmentType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractNavaidEquipmentType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AbstractNavaidEquipmentType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AbstractNavaidEquipmentType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AbstractNavaidEquipmentType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractNavigationSystemCheckpointType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractNavigationSystemCheckpointType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AbstractNavigationSystemCheckpointType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AbstractNavigationSystemCheckpointType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AbstractNavigationSystemCheckpointType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractPropertiesWithScheduleType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractPropertiesWithScheduleType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AbstractPropertiesWithScheduleType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AbstractPropertiesWithScheduleType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AbstractPropertiesWithScheduleType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractRadarEquipmentType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractRadarEquipmentType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AbstractRadarEquipmentType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AbstractRadarEquipmentType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AbstractRadarEquipmentType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractSurveillanceRadarType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractSurveillanceRadarType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AbstractSurveillanceRadarType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AbstractSurveillanceRadarType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AbstractSurveillanceRadarType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AirportHeliportPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AirportHeliportPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AirportHeliportPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AirportHeliportPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AirportHeliportPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AirspacePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AirspacePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AirspacePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AirspacePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AirspacePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AngleIndicationTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AngleIndicationTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AngleIndicationTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AngleIndicationTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AngleIndicationTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AngleIndicationTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AngleIndicationTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AngleIndicationTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AngleIndicationTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AngleIndicationTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AngleIndicationType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AngleIndicationType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AngleIndicationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AngleIndicationType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AngleIndicationType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AuthorityForNavaidEquipmentPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AuthorityForNavaidEquipmentPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AuthorityForNavaidEquipmentPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AuthorityForNavaidEquipmentPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AuthorityForNavaidEquipmentPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AuthorityForNavaidEquipmentType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AuthorityForNavaidEquipmentType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AuthorityForNavaidEquipmentType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AuthorityForNavaidEquipmentType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AuthorityForNavaidEquipmentType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AuthorityForSpecialNavigationStationPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AuthorityForSpecialNavigationStationPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AuthorityForSpecialNavigationStationPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AuthorityForSpecialNavigationStationPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AuthorityForSpecialNavigationStationPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AuthorityForSpecialNavigationStationType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AuthorityForSpecialNavigationStationType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AuthorityForSpecialNavigationStationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AuthorityForSpecialNavigationStationType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AuthorityForSpecialNavigationStationType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AuthorityForSpecialNavigationSystemPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AuthorityForSpecialNavigationSystemPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AuthorityForSpecialNavigationSystemPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AuthorityForSpecialNavigationSystemPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AuthorityForSpecialNavigationSystemPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AuthorityForSpecialNavigationSystemType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AuthorityForSpecialNavigationSystemType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AuthorityForSpecialNavigationSystemType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AuthorityForSpecialNavigationSystemType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AuthorityForSpecialNavigationSystemType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AzimuthTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AzimuthTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AzimuthTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AzimuthTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AzimuthTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AzimuthTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AzimuthTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AzimuthTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AzimuthTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AzimuthTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AzimuthType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AzimuthType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.AzimuthType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_AzimuthType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_AzimuthType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CheckpointINSTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CheckpointINSTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.CheckpointINSTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_CheckpointINSTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_CheckpointINSTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CheckpointINSTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CheckpointINSTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.CheckpointINSTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_CheckpointINSTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_CheckpointINSTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CheckpointINSType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CheckpointINSType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.CheckpointINSType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_CheckpointINSType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_CheckpointINSType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CheckpointVORTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CheckpointVORTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.CheckpointVORTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_CheckpointVORTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_CheckpointVORTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CheckpointVORTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CheckpointVORTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.CheckpointVORTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_CheckpointVORTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_CheckpointVORTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CheckpointVORType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CheckpointVORType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.CheckpointVORType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_CheckpointVORType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_CheckpointVORType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ContactInformationPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ContactInformationPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.ContactInformationPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_ContactInformationPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_ContactInformationPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ContactInformationType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ContactInformationType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.ContactInformationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_ContactInformationType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_ContactInformationType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DMETimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DMETimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DMETimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DMETimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DMETimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DMETimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DMETimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DMETimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DMETimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DMETimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DMEType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DMEType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DMEType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DMEType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DMEType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DesignatedPointPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DesignatedPointPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DesignatedPointPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DesignatedPointPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DesignatedPointPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DesignatedPointTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DesignatedPointTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DesignatedPointTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DesignatedPointTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DesignatedPointTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DesignatedPointTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DesignatedPointTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DesignatedPointTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DesignatedPointTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DesignatedPointTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DesignatedPointType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DesignatedPointType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DesignatedPointType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DesignatedPointType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DesignatedPointType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DirectionFinderTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DirectionFinderTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DirectionFinderTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DirectionFinderTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DirectionFinderTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DirectionFinderTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DirectionFinderTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DirectionFinderTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DirectionFinderTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DirectionFinderTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DirectionFinderType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DirectionFinderType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DirectionFinderType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DirectionFinderType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DirectionFinderType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DistanceIndicationTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DistanceIndicationTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DistanceIndicationTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DistanceIndicationTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DistanceIndicationTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DistanceIndicationTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DistanceIndicationTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DistanceIndicationTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DistanceIndicationTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DistanceIndicationTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DistanceIndicationType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DistanceIndicationType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.DistanceIndicationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_DistanceIndicationType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_DistanceIndicationType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ElevatedPointPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ElevatedPointPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.ElevatedPointPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_ElevatedPointPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_ElevatedPointPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ElevatedPointType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ElevatedPointType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.ElevatedPointType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_ElevatedPointType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_ElevatedPointType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ElevationTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ElevationTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.ElevationTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_ElevationTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_ElevationTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ElevationTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ElevationTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.ElevationTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_ElevationTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_ElevationTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ElevationType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ElevationType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.ElevationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_ElevationType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_ElevationType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_GlidepathTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New GlidepathTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.GlidepathTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_GlidepathTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_GlidepathTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_GlidepathTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New GlidepathTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.GlidepathTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_GlidepathTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_GlidepathTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_GlidepathType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New GlidepathType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.GlidepathType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_GlidepathType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_GlidepathType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_InformationServicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New InformationServicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.InformationServicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_InformationServicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_InformationServicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_LinguisticNotePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New LinguisticNotePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.LinguisticNotePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_LinguisticNotePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_LinguisticNotePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_LinguisticNoteType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New LinguisticNoteType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.LinguisticNoteType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_LinguisticNoteType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_LinguisticNoteType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_LocalizerTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New LocalizerTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.LocalizerTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_LocalizerTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_LocalizerTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_LocalizerTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New LocalizerTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.LocalizerTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_LocalizerTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_LocalizerTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_LocalizerType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New LocalizerType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.LocalizerType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_LocalizerType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_LocalizerType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_MarkerBeaconTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New MarkerBeaconTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.MarkerBeaconTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_MarkerBeaconTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_MarkerBeaconTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_MarkerBeaconTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New MarkerBeaconTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.MarkerBeaconTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_MarkerBeaconTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_MarkerBeaconTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_MarkerBeaconType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New MarkerBeaconType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.MarkerBeaconType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_MarkerBeaconType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_MarkerBeaconType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NDBTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NDBTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NDBTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NDBTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NDBTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NDBTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NDBTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NDBTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NDBTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NDBTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NDBType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NDBType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NDBType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NDBType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NDBType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NavaidComponentPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NavaidComponentPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NavaidComponentPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NavaidComponentPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NavaidComponentPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NavaidComponentType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NavaidComponentType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NavaidComponentType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NavaidComponentType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NavaidComponentType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NavaidEquipmentMonitoringPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NavaidEquipmentMonitoringPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NavaidEquipmentMonitoringPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NavaidEquipmentMonitoringPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NavaidEquipmentMonitoringPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NavaidEquipmentMonitoringType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NavaidEquipmentMonitoringType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NavaidEquipmentMonitoringType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NavaidEquipmentMonitoringType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NavaidEquipmentMonitoringType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NavaidEquipmentPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NavaidEquipmentPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NavaidEquipmentPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NavaidEquipmentPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NavaidEquipmentPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NavaidOperationalStatusPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NavaidOperationalStatusPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NavaidOperationalStatusPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NavaidOperationalStatusPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NavaidOperationalStatusPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NavaidOperationalStatusType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NavaidOperationalStatusType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NavaidOperationalStatusType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NavaidOperationalStatusType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NavaidOperationalStatusType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NavaidPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NavaidPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NavaidPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NavaidPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NavaidPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NavaidTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NavaidTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NavaidTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NavaidTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NavaidTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NavaidTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NavaidTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NavaidTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NavaidTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NavaidTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NavaidType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NavaidType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NavaidType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NavaidType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NavaidType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NotePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NotePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NotePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NotePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NotePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NoteType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.NoteType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_NoteType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_NoteType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_OnlineContactPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New OnlineContactPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.OnlineContactPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_OnlineContactPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_OnlineContactPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_OnlineContactType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New OnlineContactType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.OnlineContactType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_OnlineContactType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_OnlineContactType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_OrganisationAuthorityPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New OrganisationAuthorityPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.OrganisationAuthorityPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_OrganisationAuthorityPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_OrganisationAuthorityPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PointPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PointPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.PointPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_PointPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_PointPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PointType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PointType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.PointType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_PointType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_PointType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PostalAddressPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PostalAddressPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.PostalAddressPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_PostalAddressPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_PostalAddressPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PostalAddressType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PostalAddressType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.PostalAddressType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_PostalAddressType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_PostalAddressType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PrecisionApproachRadarTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PrecisionApproachRadarTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_PrecisionApproachRadarTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_PrecisionApproachRadarTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PrecisionApproachRadarTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PrecisionApproachRadarTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.PrecisionApproachRadarTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_PrecisionApproachRadarTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_PrecisionApproachRadarTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PrecisionApproachRadarType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PrecisionApproachRadarType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.PrecisionApproachRadarType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_PrecisionApproachRadarType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_PrecisionApproachRadarType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PrimarySurveillanceRadarTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PrimarySurveillanceRadarTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_PrimarySurveillanceRadarTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_PrimarySurveillanceRadarTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PrimarySurveillanceRadarTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PrimarySurveillanceRadarTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.PrimarySurveillanceRadarTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_PrimarySurveillanceRadarTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_PrimarySurveillanceRadarTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PrimarySurveillanceRadarType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PrimarySurveillanceRadarType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.PrimarySurveillanceRadarType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_PrimarySurveillanceRadarType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_PrimarySurveillanceRadarType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_RadarComponentPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RadarComponentPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.RadarComponentPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_RadarComponentPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_RadarComponentPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_RadarComponentType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RadarComponentType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.RadarComponentType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_RadarComponentType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_RadarComponentType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_RadarEquipmentPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RadarEquipmentPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.RadarEquipmentPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_RadarEquipmentPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_RadarEquipmentPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_RadarSystemTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RadarSystemTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.RadarSystemTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_RadarSystemTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_RadarSystemTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_RadarSystemTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RadarSystemTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.RadarSystemTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_RadarSystemTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_RadarSystemTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_RadarSystemType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RadarSystemType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.RadarSystemType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_RadarSystemType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_RadarSystemType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ReflectorPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ReflectorPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.ReflectorPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_ReflectorPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_ReflectorPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ReflectorType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ReflectorType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.ReflectorType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_ReflectorType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_ReflectorType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_RunwayCentrelinePointPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RunwayCentrelinePointPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.RunwayCentrelinePointPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_RunwayCentrelinePointPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_RunwayCentrelinePointPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_RunwayDirectionPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RunwayDirectionPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.RunwayDirectionPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_RunwayDirectionPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_RunwayDirectionPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_RunwayPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RunwayPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.RunwayPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_RunwayPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_RunwayPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SDFTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SDFTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SDFTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SDFTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SDFTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SDFTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SDFTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SDFTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SDFTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SDFTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SDFType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SDFType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SDFType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SDFType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SDFType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SecondarySurveillanceRadarTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SecondarySurveillanceRadarTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SecondarySurveillanceRadarTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SecondarySurveillanceRadarTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SecondarySurveillanceRadarTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SecondarySurveillanceRadarTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SecondarySurveillanceRadarTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SecondarySurveillanceRadarTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SecondarySurveillanceRadarTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SecondarySurveillanceRadarType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SecondarySurveillanceRadarType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SecondarySurveillanceRadarType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SecondarySurveillanceRadarType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SecondarySurveillanceRadarType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SignificantPointInAirspaceTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SignificantPointInAirspaceTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SignificantPointInAirspaceTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SignificantPointInAirspaceTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SignificantPointInAirspaceTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SignificantPointInAirspaceTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SignificantPointInAirspaceTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SignificantPointInAirspaceTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SignificantPointInAirspaceTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SignificantPointInAirspaceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SignificantPointInAirspaceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SignificantPointInAirspaceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SignificantPointInAirspaceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SignificantPointInAirspaceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SpecialNavigationStationStatusPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecialNavigationStationStatusPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SpecialNavigationStationStatusPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SpecialNavigationStationStatusPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SpecialNavigationStationStatusPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SpecialNavigationStationStatusType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecialNavigationStationStatusType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SpecialNavigationStationStatusType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SpecialNavigationStationStatusType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SpecialNavigationStationStatusType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SpecialNavigationStationTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecialNavigationStationTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SpecialNavigationStationTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SpecialNavigationStationTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SpecialNavigationStationTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SpecialNavigationStationTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecialNavigationStationTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SpecialNavigationStationTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SpecialNavigationStationTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SpecialNavigationStationTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SpecialNavigationStationType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecialNavigationStationType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SpecialNavigationStationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SpecialNavigationStationType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SpecialNavigationStationType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SpecialNavigationSystemPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecialNavigationSystemPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SpecialNavigationSystemPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SpecialNavigationSystemPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SpecialNavigationSystemPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SpecialNavigationSystemTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecialNavigationSystemTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SpecialNavigationSystemTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SpecialNavigationSystemTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SpecialNavigationSystemTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecialNavigationSystemTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SpecialNavigationSystemTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SpecialNavigationSystemTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SpecialNavigationSystemTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SpecialNavigationSystemType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SpecialNavigationSystemType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SpecialNavigationSystemType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SpecialNavigationSystemType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SpecialNavigationSystemType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SurveillanceGroundStationPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SurveillanceGroundStationPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SurveillanceGroundStationPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SurveillanceGroundStationPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SurveillanceGroundStationPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SurveillanceGroundStationType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SurveillanceGroundStationType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.SurveillanceGroundStationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_SurveillanceGroundStationType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_SurveillanceGroundStationType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TACANTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TACANTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.TACANTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_TACANTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_TACANTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TACANTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TACANTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.TACANTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_TACANTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_TACANTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TACANType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TACANType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.TACANType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_TACANType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_TACANType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TelephoneContactPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TelephoneContactPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.TelephoneContactPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_TelephoneContactPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_TelephoneContactPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TelephoneContactType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TelephoneContactType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.TelephoneContactType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_TelephoneContactType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_TelephoneContactType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TimesheetPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TimesheetPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.TimesheetPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_TimesheetPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_TimesheetPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TimesheetType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TimesheetType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.TimesheetType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_TimesheetType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_TimesheetType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TouchDownLiftOffPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TouchDownLiftOffPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.TouchDownLiftOffPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_TouchDownLiftOffPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_TouchDownLiftOffPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_UnitPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New UnitPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.UnitPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_UnitPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_UnitPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_VORPropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New VORPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.VORPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_VORPropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_VORPropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_VORTimeSlicePropertyType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New VORTimeSlicePropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.VORTimeSlicePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_VORTimeSlicePropertyType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_VORTimeSlicePropertyType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_VORTimeSliceType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New VORTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.VORTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_VORTimeSliceType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_VORTimeSliceType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_VORType_AixmfeaturesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New VORType",
	}).Stage(probe.formStage)
	inst := new(aixmfeatures.VORType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmfeaturesStage.Lock()
			defer probe.stageOfInterest.AixmfeaturesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmfeaturesStage)
			saveStageSet_VORType_AixmfeaturesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmfeaturesStage.Commit()
			updateStageSetTable_VORType_AixmfeaturesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeAirspacePointPositionType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeAirspacePointPositionType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeAirspacePointPositionType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeAirspacePointPositionType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeAirspacePointPositionType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeAirspacePointRoleType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeAirspacePointRoleType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeAirspacePointRoleType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeAirspacePointRoleType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeAirspacePointRoleType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeAltitudeUseType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeAltitudeUseType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeAltitudeUseType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeAltitudeUseType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeAltitudeUseType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeAuralMorseType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeAuralMorseType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeAuralMorseType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeAuralMorseType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeAuralMorseType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeAuthorityRoleType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeAuthorityRoleType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeAuthorityRoleType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeAuthorityRoleType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeAuthorityRoleType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeBearingType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeBearingType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeBearingType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeBearingType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeBearingType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeCardinalDirectionType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeCardinalDirectionType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeCardinalDirectionType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeCardinalDirectionType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeCardinalDirectionType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeCheckpointCategoryType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeCheckpointCategoryType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeCheckpointCategoryType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeCheckpointCategoryType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeCheckpointCategoryType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeCourseQualityILSType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeCourseQualityILSType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeCourseQualityILSType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeCourseQualityILSType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeCourseQualityILSType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeDMEChannelType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeDMEChannelType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeDMEChannelType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeDMEChannelType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeDMEChannelType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeDMEType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeDMEType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeDMEType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeDMEType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeDMEType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeDayType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeDayType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeDayType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeDayType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeDayType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeDesignatedPointDesignatorType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeDesignatedPointDesignatorType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeDesignatedPointDesignatorType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeDesignatedPointDesignatorType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeDesignatedPointDesignatorType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeDesignatedPointType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeDesignatedPointType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeDesignatedPointType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeDesignatedPointType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeDesignatedPointType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeDirectionReferenceType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeDirectionReferenceType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeDirectionReferenceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeDirectionReferenceType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeDirectionReferenceType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeDistanceIndicationType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeDistanceIndicationType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeDistanceIndicationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeDistanceIndicationType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeDistanceIndicationType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeEmissionBandType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeEmissionBandType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeEmissionBandType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeEmissionBandType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeEmissionBandType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeILSBackCourseType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeILSBackCourseType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeILSBackCourseType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeILSBackCourseType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeILSBackCourseType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeIntegrityLevelILSType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeIntegrityLevelILSType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeIntegrityLevelILSType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeIntegrityLevelILSType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeIntegrityLevelILSType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeMLSAzimuthType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeMLSAzimuthType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeMLSAzimuthType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeMLSAzimuthType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeMLSAzimuthType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeMLSChannelType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeMLSChannelType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeMLSChannelType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeMLSChannelType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeMLSChannelType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeMarkerBeaconSignalType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeMarkerBeaconSignalType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeMarkerBeaconSignalType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeMarkerBeaconSignalType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeMarkerBeaconSignalType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeNDBUsageType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeNDBUsageType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeNDBUsageType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeNDBUsageType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeNDBUsageType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeNavaidDesignatorType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeNavaidDesignatorType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeNavaidDesignatorType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeNavaidDesignatorType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeNavaidDesignatorType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeNavaidPurposeType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeNavaidPurposeType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeNavaidPurposeType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeNavaidPurposeType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeNavaidPurposeType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeNavaidServiceType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeNavaidServiceType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeNavaidServiceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeNavaidServiceType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeNavaidServiceType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeNorthReferenceType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeNorthReferenceType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeNorthReferenceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeNorthReferenceType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeNorthReferenceType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeNotePurposeType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeNotePurposeType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeNotePurposeType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeNotePurposeType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeNotePurposeType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodePARType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodePARType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodePARType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodePARType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodePARType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodePositionInILSType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodePositionInILSType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodePositionInILSType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodePositionInILSType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodePositionInILSType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodePrimaryRadarType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodePrimaryRadarType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodePrimaryRadarType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodePrimaryRadarType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodePrimaryRadarType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeRadarServiceType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeRadarServiceType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeRadarServiceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeRadarServiceType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeRadarServiceType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeRadioEmissionType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeRadioEmissionType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeRadioEmissionType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeRadioEmissionType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeRadioEmissionType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeRadioSignalType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeRadioSignalType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeRadioSignalType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeRadioSignalType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeRadioSignalType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeReflectorType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeReflectorType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeReflectorType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeReflectorType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeReflectorType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeSignalPerformanceILSType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeSignalPerformanceILSType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeSignalPerformanceILSType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeSignalPerformanceILSType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeSignalPerformanceILSType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeSpecialNavigationChainDesignatorType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeSpecialNavigationChainDesignatorType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeSpecialNavigationChainDesignatorType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeSpecialNavigationChainDesignatorType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeSpecialNavigationChainDesignatorType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeSpecialNavigationStationType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeSpecialNavigationStationType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeSpecialNavigationStationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeSpecialNavigationStationType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeSpecialNavigationStationType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeSpecialNavigationSystemType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeSpecialNavigationSystemType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeSpecialNavigationSystemType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeSpecialNavigationSystemType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeSpecialNavigationSystemType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeStandbyPowerType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeStandbyPowerType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeStandbyPowerType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeStandbyPowerType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeStandbyPowerType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeStatusNavaidType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeStatusNavaidType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeStatusNavaidType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeStatusNavaidType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeStatusNavaidType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeTACANChannelType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeTACANChannelType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeTACANChannelType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeTACANChannelType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeTACANChannelType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeTelecomNetworkType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeTelecomNetworkType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeTelecomNetworkType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeTelecomNetworkType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeTelecomNetworkType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeTimeEventCombinationType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeTimeEventCombinationType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeTimeEventCombinationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeTimeEventCombinationType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeTimeEventCombinationType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeTimeEventType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeTimeEventType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeTimeEventType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeTimeEventType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeTimeEventType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeTimeReferenceType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeTimeReferenceType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeTimeReferenceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeTimeReferenceType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeTimeReferenceType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeTransponderType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeTransponderType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeTransponderType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeTransponderType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeTransponderType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeVORType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeVORType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeVORType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeVORType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeVORType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeVerticalDatumType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeVerticalDatumType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeVerticalDatumType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeVerticalDatumType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeVerticalDatumType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeVerticalReferenceType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeVerticalReferenceType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeVerticalReferenceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeVerticalReferenceType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeVerticalReferenceType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeYesNoType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeYesNoType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.CodeYesNoType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_CodeYesNoType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_CodeYesNoType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DateMonthDayType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DateMonthDayType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.DateMonthDayType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_DateMonthDayType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_DateMonthDayType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DateYearType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DateYearType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.DateYearType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_DateYearType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_DateYearType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NoSequenceType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoSequenceType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.NoSequenceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_NoSequenceType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_NoSequenceType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TextAddressType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TextAddressType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.TextAddressType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_TextAddressType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_TextAddressType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TextDesignatorType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TextDesignatorType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.TextDesignatorType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_TextDesignatorType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_TextDesignatorType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TextNameType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TextNameType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.TextNameType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_TextNameType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_TextNameType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TextNoteType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TextNoteType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.TextNoteType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_TextNoteType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_TextNoteType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TextPhoneType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TextPhoneType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.TextPhoneType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_TextPhoneType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_TextPhoneType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TextPropertyNameType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TextPropertyNameType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.TextPropertyNameType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_TextPropertyNameType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_TextPropertyNameType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TimeType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TimeType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.TimeType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_TimeType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_TimeType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ValAngleType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ValAngleType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.ValAngleType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_ValAngleType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_ValAngleType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ValBearingType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ValBearingType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.ValBearingType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_ValBearingType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_ValBearingType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ValDistanceSignedType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ValDistanceSignedType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.ValDistanceSignedType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_ValDistanceSignedType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_ValDistanceSignedType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ValDistanceType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ValDistanceType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.ValDistanceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_ValDistanceType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_ValDistanceType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ValDistanceVerticalType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ValDistanceVerticalType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.ValDistanceVerticalType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_ValDistanceVerticalType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_ValDistanceVerticalType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ValDurationType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ValDurationType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.ValDurationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_ValDurationType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_ValDurationType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ValFrequencyType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ValFrequencyType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.ValFrequencyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_ValFrequencyType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_ValFrequencyType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ValMagneticVariationType_AixmdatatypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ValMagneticVariationType",
	}).Stage(probe.formStage)
	inst := new(aixmdatatypes.ValMagneticVariationType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmdatatypesStage.Lock()
			defer probe.stageOfInterest.AixmdatatypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmdatatypesStage)
			saveStageSet_ValMagneticVariationType_AixmdatatypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmdatatypesStage.Commit()
			updateStageSetTable_ValMagneticVariationType_AixmdatatypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractAIXMFeatureBaseType_AixmabstractgmlobjecttypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractAIXMFeatureBaseType",
	}).Stage(probe.formStage)
	inst := new(aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Lock()
			defer probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmabstractgmlobjecttypesStage)
			saveStageSet_AbstractAIXMFeatureBaseType_AixmabstractgmlobjecttypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Commit()
			updateStageSetTable_AbstractAIXMFeatureBaseType_AixmabstractgmlobjecttypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractAIXMFeatureType_AixmabstractgmlobjecttypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractAIXMFeatureType",
	}).Stage(probe.formStage)
	inst := new(aixmabstractgmlobjecttypes.AbstractAIXMFeatureType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Lock()
			defer probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmabstractgmlobjecttypesStage)
			saveStageSet_AbstractAIXMFeatureType_AixmabstractgmlobjecttypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Commit()
			updateStageSetTable_AbstractAIXMFeatureType_AixmabstractgmlobjecttypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractAIXMMessageBaseType_AixmabstractgmlobjecttypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractAIXMMessageBaseType",
	}).Stage(probe.formStage)
	inst := new(aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Lock()
			defer probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmabstractgmlobjecttypesStage)
			saveStageSet_AbstractAIXMMessageBaseType_AixmabstractgmlobjecttypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Commit()
			updateStageSetTable_AbstractAIXMMessageBaseType_AixmabstractgmlobjecttypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractAIXMMessageType_AixmabstractgmlobjecttypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractAIXMMessageType",
	}).Stage(probe.formStage)
	inst := new(aixmabstractgmlobjecttypes.AbstractAIXMMessageType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Lock()
			defer probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmabstractgmlobjecttypesStage)
			saveStageSet_AbstractAIXMMessageType_AixmabstractgmlobjecttypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Commit()
			updateStageSetTable_AbstractAIXMMessageType_AixmabstractgmlobjecttypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractAIXMObjectType_AixmabstractgmlobjecttypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractAIXMObjectType",
	}).Stage(probe.formStage)
	inst := new(aixmabstractgmlobjecttypes.AbstractAIXMObjectType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Lock()
			defer probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmabstractgmlobjecttypesStage)
			saveStageSet_AbstractAIXMObjectType_AixmabstractgmlobjecttypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Commit()
			updateStageSetTable_AbstractAIXMObjectType_AixmabstractgmlobjecttypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractAIXMPropertyType_AixmabstractgmlobjecttypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractAIXMPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmabstractgmlobjecttypes.AbstractAIXMPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Lock()
			defer probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmabstractgmlobjecttypesStage)
			saveStageSet_AbstractAIXMPropertyType_AixmabstractgmlobjecttypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Commit()
			updateStageSetTable_AbstractAIXMPropertyType_AixmabstractgmlobjecttypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractAIXMTimeSliceBaseType_AixmabstractgmlobjecttypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractAIXMTimeSliceBaseType",
	}).Stage(probe.formStage)
	inst := new(aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceBaseType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Lock()
			defer probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmabstractgmlobjecttypesStage)
			saveStageSet_AbstractAIXMTimeSliceBaseType_AixmabstractgmlobjecttypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Commit()
			updateStageSetTable_AbstractAIXMTimeSliceBaseType_AixmabstractgmlobjecttypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractAIXMTimeSliceType_AixmabstractgmlobjecttypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractAIXMTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Lock()
			defer probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmabstractgmlobjecttypesStage)
			saveStageSet_AbstractAIXMTimeSliceType_AixmabstractgmlobjecttypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Commit()
			updateStageSetTable_AbstractAIXMTimeSliceType_AixmabstractgmlobjecttypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractExtensionType_AixmabstractgmlobjecttypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractExtensionType",
	}).Stage(probe.formStage)
	inst := new(aixmabstractgmlobjecttypes.AbstractExtensionType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Lock()
			defer probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmabstractgmlobjecttypesStage)
			saveStageSet_AbstractExtensionType_AixmabstractgmlobjecttypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Commit()
			updateStageSetTable_AbstractExtensionType_AixmabstractgmlobjecttypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_FeatureMetadataPropertyType_AixmabstractgmlobjecttypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New FeatureMetadataPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmabstractgmlobjecttypes.FeatureMetadataPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Lock()
			defer probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmabstractgmlobjecttypesStage)
			saveStageSet_FeatureMetadataPropertyType_AixmabstractgmlobjecttypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Commit()
			updateStageSetTable_FeatureMetadataPropertyType_AixmabstractgmlobjecttypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_FeatureTimeSliceMetadataPropertyType_AixmabstractgmlobjecttypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New FeatureTimeSliceMetadataPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Lock()
			defer probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmabstractgmlobjecttypesStage)
			saveStageSet_FeatureTimeSliceMetadataPropertyType_AixmabstractgmlobjecttypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Commit()
			updateStageSetTable_FeatureTimeSliceMetadataPropertyType_AixmabstractgmlobjecttypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_MessageMetadataPropertyType_AixmabstractgmlobjecttypesStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New MessageMetadataPropertyType",
	}).Stage(probe.formStage)
	inst := new(aixmabstractgmlobjecttypes.MessageMetadataPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Lock()
			defer probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.AixmabstractgmlobjecttypesStage)
			saveStageSet_MessageMetadataPropertyType_AixmabstractgmlobjecttypesStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.AixmabstractgmlobjecttypesStage.Commit()
			updateStageSetTable_MessageMetadataPropertyType_AixmabstractgmlobjecttypesStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractFeatureMemberType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractFeatureMemberType",
	}).Stage(probe.formStage)
	inst := new(gml.AbstractFeatureMemberType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_AbstractFeatureMemberType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_AbstractFeatureMemberType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractFeatureType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractFeatureType",
	}).Stage(probe.formStage)
	inst := new(gml.AbstractFeatureType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_AbstractFeatureType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_AbstractFeatureType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractGMLType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractGMLType",
	}).Stage(probe.formStage)
	inst := new(gml.AbstractGMLType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_AbstractGMLType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_AbstractGMLType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractGeometricPrimitiveType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractGeometricPrimitiveType",
	}).Stage(probe.formStage)
	inst := new(gml.AbstractGeometricPrimitiveType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_AbstractGeometricPrimitiveType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_AbstractGeometricPrimitiveType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractGeometryType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractGeometryType",
	}).Stage(probe.formStage)
	inst := new(gml.AbstractGeometryType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_AbstractGeometryType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_AbstractGeometryType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractMetadataPropertyType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractMetadataPropertyType",
	}).Stage(probe.formStage)
	inst := new(gml.AbstractMetadataPropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_AbstractMetadataPropertyType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_AbstractMetadataPropertyType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractTimeGeometricPrimitiveType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractTimeGeometricPrimitiveType",
	}).Stage(probe.formStage)
	inst := new(gml.AbstractTimeGeometricPrimitiveType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_AbstractTimeGeometricPrimitiveType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_AbstractTimeGeometricPrimitiveType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractTimeObjectType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractTimeObjectType",
	}).Stage(probe.formStage)
	inst := new(gml.AbstractTimeObjectType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_AbstractTimeObjectType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_AbstractTimeObjectType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractTimePrimitiveType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractTimePrimitiveType",
	}).Stage(probe.formStage)
	inst := new(gml.AbstractTimePrimitiveType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_AbstractTimePrimitiveType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_AbstractTimePrimitiveType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AbstractTimeSliceType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AbstractTimeSliceType",
	}).Stage(probe.formStage)
	inst := new(gml.AbstractTimeSliceType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_AbstractTimeSliceType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_AbstractTimeSliceType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_BoundingShapeType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New BoundingShapeType",
	}).Stage(probe.formStage)
	inst := new(gml.BoundingShapeType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_BoundingShapeType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_BoundingShapeType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeType",
	}).Stage(probe.formStage)
	inst := new(gml.CodeType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_CodeType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_CodeType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_CodeWithAuthorityType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CodeWithAuthorityType",
	}).Stage(probe.formStage)
	inst := new(gml.CodeWithAuthorityType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_CodeWithAuthorityType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_CodeWithAuthorityType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DirectPositionType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DirectPositionType",
	}).Stage(probe.formStage)
	inst := new(gml.DirectPositionType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_DirectPositionType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_DirectPositionType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DynamicFeatureType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DynamicFeatureType",
	}).Stage(probe.formStage)
	inst := new(gml.DynamicFeatureType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_DynamicFeatureType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_DynamicFeatureType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_EnvelopeType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New EnvelopeType",
	}).Stage(probe.formStage)
	inst := new(gml.EnvelopeType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_EnvelopeType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_EnvelopeType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PointType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PointType",
	}).Stage(probe.formStage)
	inst := new(gml.PointType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_PointType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_PointType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TimeInstantType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TimeInstantType",
	}).Stage(probe.formStage)
	inst := new(gml.TimeInstantType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_TimeInstantType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_TimeInstantType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TimePeriodType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TimePeriodType",
	}).Stage(probe.formStage)
	inst := new(gml.TimePeriodType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_TimePeriodType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_TimePeriodType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TimePositionType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TimePositionType",
	}).Stage(probe.formStage)
	inst := new(gml.TimePositionType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_TimePositionType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_TimePositionType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TimePrimitivePropertyType_GmlStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TimePrimitivePropertyType",
	}).Stage(probe.formStage)
	inst := new(gml.TimePrimitivePropertyType)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.GmlStage.Lock()
			defer probe.stageOfInterest.GmlStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.GmlStage)
			saveStageSet_TimePrimitivePropertyType_GmlStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.GmlStage.Commit()
			updateStageSetTable_TimePrimitivePropertyType_GmlStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Xlink_SchemaElement_XlinkStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Xlink_SchemaElement",
	}).Stage(probe.formStage)
	inst := new(xlink.Xlink_SchemaElement)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.XlinkStage.Lock()
			defer probe.stageOfInterest.XlinkStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.XlinkStage)
			saveStageSet_Xlink_SchemaElement_XlinkStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.XlinkStage.Commit()
			updateStageSetTable_Xlink_SchemaElement_XlinkStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

