// generated code - do not edit
package probe

func (probe *Probe) ux_form() {
}

func FillUpFormFromGongstructName(
	probe *Probe,
	gongstructName string,
	isNewInstance bool,
) {
	_ = isNewInstance
	switch gongstructName {
	case "ArchitecturalAllocation", "models.ArchitecturalAllocation":
		StageSetNewInstance_ArchitecturalAllocation_Stage(probe)
	case "VerificationCase", "models.VerificationCase":
		StageSetNewInstance_VerificationCase_Stage(probe)
	case "reqif.AttributeDefinition":
		StageSetNewInstance_AttributeDefinition_ReqifStage(probe)
	case "reqif.AttributeValue":
		StageSetNewInstance_AttributeValue_ReqifStage(probe)
	case "reqif.DatatypeDefinition":
		StageSetNewInstance_DatatypeDefinition_ReqifStage(probe)
	case "reqif.DiagramReqIF":
		StageSetNewInstance_DiagramReqIF_ReqifStage(probe)
	case "reqif.EnumValue":
		StageSetNewInstance_EnumValue_ReqifStage(probe)
	case "reqif.Library":
		StageSetNewInstance_Library_ReqifStage(probe)
	case "reqif.SpecHierarchy":
		StageSetNewInstance_SpecHierarchy_ReqifStage(probe)
	case "reqif.SpecObject":
		StageSetNewInstance_SpecObject_ReqifStage(probe)
	case "reqif.SpecObjectShape":
		StageSetNewInstance_SpecObjectShape_ReqifStage(probe)
	case "reqif.SpecObjectType":
		StageSetNewInstance_SpecObjectType_ReqifStage(probe)
	case "reqif.SpecRelation":
		StageSetNewInstance_SpecRelation_ReqifStage(probe)
	case "reqif.SpecRelationShape":
		StageSetNewInstance_SpecRelationShape_ReqifStage(probe)
	case "reqif.SpecRelationType":
		StageSetNewInstance_SpecRelationType_ReqifStage(probe)
	case "reqif.Specification":
		StageSetNewInstance_Specification_ReqifStage(probe)
	case "reqif.SpecificationType":
		StageSetNewInstance_SpecificationType_ReqifStage(probe)
	}
}
