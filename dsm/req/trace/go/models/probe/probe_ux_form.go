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
	case "req.AttributeDefinition":
		StageSetNewInstance_AttributeDefinition_ReqStage(probe)
	case "req.AttributeValue":
		StageSetNewInstance_AttributeValue_ReqStage(probe)
	case "req.DatatypeDefinition":
		StageSetNewInstance_DatatypeDefinition_ReqStage(probe)
	case "req.DiagramReq":
		StageSetNewInstance_DiagramReq_ReqStage(probe)
	case "req.EnumValue":
		StageSetNewInstance_EnumValue_ReqStage(probe)
	case "req.Library":
		StageSetNewInstance_Library_ReqStage(probe)
	case "req.SpecHierarchy":
		StageSetNewInstance_SpecHierarchy_ReqStage(probe)
	case "req.SpecObject":
		StageSetNewInstance_SpecObject_ReqStage(probe)
	case "req.SpecObjectShape":
		StageSetNewInstance_SpecObjectShape_ReqStage(probe)
	case "req.SpecObjectType":
		StageSetNewInstance_SpecObjectType_ReqStage(probe)
	case "req.SpecRelation":
		StageSetNewInstance_SpecRelation_ReqStage(probe)
	case "req.SpecRelationShape":
		StageSetNewInstance_SpecRelationShape_ReqStage(probe)
	case "req.SpecRelationType":
		StageSetNewInstance_SpecRelationType_ReqStage(probe)
	case "req.Specification":
		StageSetNewInstance_Specification_ReqStage(probe)
	case "req.SpecificationType":
		StageSetNewInstance_SpecificationType_ReqStage(probe)
	}
}
