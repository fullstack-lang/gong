// generated code - do not edit
package models

// insertion point of enum utility functions
// Utility function for AccessType
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (accesstype AccessType) ToString() (res string) {

	// migration of former implementation of enum
	switch accesstype {
	// insertion code per enum code
	case AccessWrite:
		res = "Write"
	case AccessRead:
		res = "Read"
	case AccessAccess:
		res = "Access"
	case AccessReadWrite:
		res = "ReadWrite"
	}
	return
}

func (accesstype *AccessType) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Write":
		*accesstype = AccessWrite
		return
	case "Read":
		*accesstype = AccessRead
		return
	case "Access":
		*accesstype = AccessAccess
		return
	case "ReadWrite":
		*accesstype = AccessReadWrite
		return
	default:
		return errUnkownEnum
	}
}

func (accesstype *AccessType) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "AccessWrite":
		*accesstype = AccessWrite
	case "AccessRead":
		*accesstype = AccessRead
	case "AccessAccess":
		*accesstype = AccessAccess
	case "AccessReadWrite":
		*accesstype = AccessReadWrite
	default:
		err = errUnkownEnum
	}
	return
}

func (accesstype *AccessType) ToCodeString() (res string) {

	switch *accesstype {
	// insertion code per enum code
	case AccessWrite:
		res = "AccessWrite"
	case AccessRead:
		res = "AccessRead"
	case AccessAccess:
		res = "AccessAccess"
	case AccessReadWrite:
		res = "AccessReadWrite"
	}
	return
}

func (accesstype AccessType) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "AccessWrite")
	res = append(res, "AccessRead")
	res = append(res, "AccessAccess")
	res = append(res, "AccessReadWrite")

	return
}

func (accesstype AccessType) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Write")
	res = append(res, "Read")
	res = append(res, "Access")
	res = append(res, "ReadWrite")

	return
}

// Utility function for ArchimateLayer
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (archimatelayer ArchimateLayer) ToString() (res string) {

	// migration of former implementation of enum
	switch archimatelayer {
	// insertion code per enum code
	case LayerStrategy:
		res = "Strategy"
	case LayerBusiness:
		res = "Business"
	case LayerApplication:
		res = "Application"
	case LayerTechnology:
		res = "Technology"
	case LayerPhysical:
		res = "Physical"
	case LayerMotivation:
		res = "Motivation"
	case LayerImplementation:
		res = "Implementation & Migration"
	case LayerOther:
		res = "Other"
	}
	return
}

func (archimatelayer *ArchimateLayer) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Strategy":
		*archimatelayer = LayerStrategy
		return
	case "Business":
		*archimatelayer = LayerBusiness
		return
	case "Application":
		*archimatelayer = LayerApplication
		return
	case "Technology":
		*archimatelayer = LayerTechnology
		return
	case "Physical":
		*archimatelayer = LayerPhysical
		return
	case "Motivation":
		*archimatelayer = LayerMotivation
		return
	case "Implementation & Migration":
		*archimatelayer = LayerImplementation
		return
	case "Other":
		*archimatelayer = LayerOther
		return
	default:
		return errUnkownEnum
	}
}

func (archimatelayer *ArchimateLayer) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "LayerStrategy":
		*archimatelayer = LayerStrategy
	case "LayerBusiness":
		*archimatelayer = LayerBusiness
	case "LayerApplication":
		*archimatelayer = LayerApplication
	case "LayerTechnology":
		*archimatelayer = LayerTechnology
	case "LayerPhysical":
		*archimatelayer = LayerPhysical
	case "LayerMotivation":
		*archimatelayer = LayerMotivation
	case "LayerImplementation":
		*archimatelayer = LayerImplementation
	case "LayerOther":
		*archimatelayer = LayerOther
	default:
		err = errUnkownEnum
	}
	return
}

func (archimatelayer *ArchimateLayer) ToCodeString() (res string) {

	switch *archimatelayer {
	// insertion code per enum code
	case LayerStrategy:
		res = "LayerStrategy"
	case LayerBusiness:
		res = "LayerBusiness"
	case LayerApplication:
		res = "LayerApplication"
	case LayerTechnology:
		res = "LayerTechnology"
	case LayerPhysical:
		res = "LayerPhysical"
	case LayerMotivation:
		res = "LayerMotivation"
	case LayerImplementation:
		res = "LayerImplementation"
	case LayerOther:
		res = "LayerOther"
	}
	return
}

func (archimatelayer ArchimateLayer) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "LayerStrategy")
	res = append(res, "LayerBusiness")
	res = append(res, "LayerApplication")
	res = append(res, "LayerTechnology")
	res = append(res, "LayerPhysical")
	res = append(res, "LayerMotivation")
	res = append(res, "LayerImplementation")
	res = append(res, "LayerOther")

	return
}

func (archimatelayer ArchimateLayer) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Strategy")
	res = append(res, "Business")
	res = append(res, "Application")
	res = append(res, "Technology")
	res = append(res, "Physical")
	res = append(res, "Motivation")
	res = append(res, "Implementation & Migration")
	res = append(res, "Other")

	return
}

// Utility function for ArchimateViewpoint
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (archimateviewpoint ArchimateViewpoint) ToString() (res string) {

	// migration of former implementation of enum
	switch archimateviewpoint {
	// insertion code per enum code
	case ViewpointNone:
		res = "none"
	case ViewpointOrganization:
		res = "organization"
	case ViewpointBusinessProcessCooperation:
		res = "business_process_cooperation"
	case ViewpointProduct:
		res = "product"
	case ViewpointApplicationCooperation:
		res = "application_cooperation"
	case ViewpointApplicationUsage:
		res = "application_usage"
	case ViewpointImplementationDeployment:
		res = "implementation_deployment"
	case ViewpointTechnology:
		res = "technology"
	case ViewpointTechnologyUsage:
		res = "technology_usage"
	case ViewpointInformationStructure:
		res = "information_structure"
	case ViewpointServiceRealization:
		res = "service_realization"
	case ViewpointPhysical:
		res = "physical"
	case ViewpointLayered:
		res = "layered"
	case ViewpointStakeholder:
		res = "stakeholder"
	case ViewpointGoalRealization:
		res = "goal_realization"
	case ViewpointRequirementsRealization:
		res = "requirements_realization"
	case ViewpointMotivation:
		res = "motivation"
	case ViewpointStrategy:
		res = "strategy"
	case ViewpointCapability:
		res = "capability"
	case ViewpointOutcomeRealization:
		res = "outcome_realization"
	case ViewpointResource:
		res = "resource"
	case ViewpointValueStream:
		res = "value_stream"
	case ViewpointProject:
		res = "project"
	case ViewpointMigration:
		res = "migration"
	case ViewpointImplementationMigration:
		res = "implementation_migration"
	}
	return
}

func (archimateviewpoint *ArchimateViewpoint) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "none":
		*archimateviewpoint = ViewpointNone
		return
	case "organization":
		*archimateviewpoint = ViewpointOrganization
		return
	case "business_process_cooperation":
		*archimateviewpoint = ViewpointBusinessProcessCooperation
		return
	case "product":
		*archimateviewpoint = ViewpointProduct
		return
	case "application_cooperation":
		*archimateviewpoint = ViewpointApplicationCooperation
		return
	case "application_usage":
		*archimateviewpoint = ViewpointApplicationUsage
		return
	case "implementation_deployment":
		*archimateviewpoint = ViewpointImplementationDeployment
		return
	case "technology":
		*archimateviewpoint = ViewpointTechnology
		return
	case "technology_usage":
		*archimateviewpoint = ViewpointTechnologyUsage
		return
	case "information_structure":
		*archimateviewpoint = ViewpointInformationStructure
		return
	case "service_realization":
		*archimateviewpoint = ViewpointServiceRealization
		return
	case "physical":
		*archimateviewpoint = ViewpointPhysical
		return
	case "layered":
		*archimateviewpoint = ViewpointLayered
		return
	case "stakeholder":
		*archimateviewpoint = ViewpointStakeholder
		return
	case "goal_realization":
		*archimateviewpoint = ViewpointGoalRealization
		return
	case "requirements_realization":
		*archimateviewpoint = ViewpointRequirementsRealization
		return
	case "motivation":
		*archimateviewpoint = ViewpointMotivation
		return
	case "strategy":
		*archimateviewpoint = ViewpointStrategy
		return
	case "capability":
		*archimateviewpoint = ViewpointCapability
		return
	case "outcome_realization":
		*archimateviewpoint = ViewpointOutcomeRealization
		return
	case "resource":
		*archimateviewpoint = ViewpointResource
		return
	case "value_stream":
		*archimateviewpoint = ViewpointValueStream
		return
	case "project":
		*archimateviewpoint = ViewpointProject
		return
	case "migration":
		*archimateviewpoint = ViewpointMigration
		return
	case "implementation_migration":
		*archimateviewpoint = ViewpointImplementationMigration
		return
	default:
		return errUnkownEnum
	}
}

func (archimateviewpoint *ArchimateViewpoint) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "ViewpointNone":
		*archimateviewpoint = ViewpointNone
	case "ViewpointOrganization":
		*archimateviewpoint = ViewpointOrganization
	case "ViewpointBusinessProcessCooperation":
		*archimateviewpoint = ViewpointBusinessProcessCooperation
	case "ViewpointProduct":
		*archimateviewpoint = ViewpointProduct
	case "ViewpointApplicationCooperation":
		*archimateviewpoint = ViewpointApplicationCooperation
	case "ViewpointApplicationUsage":
		*archimateviewpoint = ViewpointApplicationUsage
	case "ViewpointImplementationDeployment":
		*archimateviewpoint = ViewpointImplementationDeployment
	case "ViewpointTechnology":
		*archimateviewpoint = ViewpointTechnology
	case "ViewpointTechnologyUsage":
		*archimateviewpoint = ViewpointTechnologyUsage
	case "ViewpointInformationStructure":
		*archimateviewpoint = ViewpointInformationStructure
	case "ViewpointServiceRealization":
		*archimateviewpoint = ViewpointServiceRealization
	case "ViewpointPhysical":
		*archimateviewpoint = ViewpointPhysical
	case "ViewpointLayered":
		*archimateviewpoint = ViewpointLayered
	case "ViewpointStakeholder":
		*archimateviewpoint = ViewpointStakeholder
	case "ViewpointGoalRealization":
		*archimateviewpoint = ViewpointGoalRealization
	case "ViewpointRequirementsRealization":
		*archimateviewpoint = ViewpointRequirementsRealization
	case "ViewpointMotivation":
		*archimateviewpoint = ViewpointMotivation
	case "ViewpointStrategy":
		*archimateviewpoint = ViewpointStrategy
	case "ViewpointCapability":
		*archimateviewpoint = ViewpointCapability
	case "ViewpointOutcomeRealization":
		*archimateviewpoint = ViewpointOutcomeRealization
	case "ViewpointResource":
		*archimateviewpoint = ViewpointResource
	case "ViewpointValueStream":
		*archimateviewpoint = ViewpointValueStream
	case "ViewpointProject":
		*archimateviewpoint = ViewpointProject
	case "ViewpointMigration":
		*archimateviewpoint = ViewpointMigration
	case "ViewpointImplementationMigration":
		*archimateviewpoint = ViewpointImplementationMigration
	default:
		err = errUnkownEnum
	}
	return
}

func (archimateviewpoint *ArchimateViewpoint) ToCodeString() (res string) {

	switch *archimateviewpoint {
	// insertion code per enum code
	case ViewpointNone:
		res = "ViewpointNone"
	case ViewpointOrganization:
		res = "ViewpointOrganization"
	case ViewpointBusinessProcessCooperation:
		res = "ViewpointBusinessProcessCooperation"
	case ViewpointProduct:
		res = "ViewpointProduct"
	case ViewpointApplicationCooperation:
		res = "ViewpointApplicationCooperation"
	case ViewpointApplicationUsage:
		res = "ViewpointApplicationUsage"
	case ViewpointImplementationDeployment:
		res = "ViewpointImplementationDeployment"
	case ViewpointTechnology:
		res = "ViewpointTechnology"
	case ViewpointTechnologyUsage:
		res = "ViewpointTechnologyUsage"
	case ViewpointInformationStructure:
		res = "ViewpointInformationStructure"
	case ViewpointServiceRealization:
		res = "ViewpointServiceRealization"
	case ViewpointPhysical:
		res = "ViewpointPhysical"
	case ViewpointLayered:
		res = "ViewpointLayered"
	case ViewpointStakeholder:
		res = "ViewpointStakeholder"
	case ViewpointGoalRealization:
		res = "ViewpointGoalRealization"
	case ViewpointRequirementsRealization:
		res = "ViewpointRequirementsRealization"
	case ViewpointMotivation:
		res = "ViewpointMotivation"
	case ViewpointStrategy:
		res = "ViewpointStrategy"
	case ViewpointCapability:
		res = "ViewpointCapability"
	case ViewpointOutcomeRealization:
		res = "ViewpointOutcomeRealization"
	case ViewpointResource:
		res = "ViewpointResource"
	case ViewpointValueStream:
		res = "ViewpointValueStream"
	case ViewpointProject:
		res = "ViewpointProject"
	case ViewpointMigration:
		res = "ViewpointMigration"
	case ViewpointImplementationMigration:
		res = "ViewpointImplementationMigration"
	}
	return
}

func (archimateviewpoint ArchimateViewpoint) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "ViewpointNone")
	res = append(res, "ViewpointOrganization")
	res = append(res, "ViewpointBusinessProcessCooperation")
	res = append(res, "ViewpointProduct")
	res = append(res, "ViewpointApplicationCooperation")
	res = append(res, "ViewpointApplicationUsage")
	res = append(res, "ViewpointImplementationDeployment")
	res = append(res, "ViewpointTechnology")
	res = append(res, "ViewpointTechnologyUsage")
	res = append(res, "ViewpointInformationStructure")
	res = append(res, "ViewpointServiceRealization")
	res = append(res, "ViewpointPhysical")
	res = append(res, "ViewpointLayered")
	res = append(res, "ViewpointStakeholder")
	res = append(res, "ViewpointGoalRealization")
	res = append(res, "ViewpointRequirementsRealization")
	res = append(res, "ViewpointMotivation")
	res = append(res, "ViewpointStrategy")
	res = append(res, "ViewpointCapability")
	res = append(res, "ViewpointOutcomeRealization")
	res = append(res, "ViewpointResource")
	res = append(res, "ViewpointValueStream")
	res = append(res, "ViewpointProject")
	res = append(res, "ViewpointMigration")
	res = append(res, "ViewpointImplementationMigration")

	return
}

func (archimateviewpoint ArchimateViewpoint) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "none")
	res = append(res, "organization")
	res = append(res, "business_process_cooperation")
	res = append(res, "product")
	res = append(res, "application_cooperation")
	res = append(res, "application_usage")
	res = append(res, "implementation_deployment")
	res = append(res, "technology")
	res = append(res, "technology_usage")
	res = append(res, "information_structure")
	res = append(res, "service_realization")
	res = append(res, "physical")
	res = append(res, "layered")
	res = append(res, "stakeholder")
	res = append(res, "goal_realization")
	res = append(res, "requirements_realization")
	res = append(res, "motivation")
	res = append(res, "strategy")
	res = append(res, "capability")
	res = append(res, "outcome_realization")
	res = append(res, "resource")
	res = append(res, "value_stream")
	res = append(res, "project")
	res = append(res, "migration")
	res = append(res, "implementation_migration")

	return
}

// Utility function for ArchimateXMLFormat
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (archimatexmlformat ArchimateXMLFormat) ToString() (res string) {

	// migration of former implementation of enum
	switch archimatexmlformat {
	// insertion code per enum code
	case FormatArchiNative:
		res = "archi"
	case FormatOpenExchange:
		res = "exchange"
	}
	return
}

func (archimatexmlformat *ArchimateXMLFormat) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "archi":
		*archimatexmlformat = FormatArchiNative
		return
	case "exchange":
		*archimatexmlformat = FormatOpenExchange
		return
	default:
		return errUnkownEnum
	}
}

func (archimatexmlformat *ArchimateXMLFormat) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "FormatArchiNative":
		*archimatexmlformat = FormatArchiNative
	case "FormatOpenExchange":
		*archimatexmlformat = FormatOpenExchange
	default:
		err = errUnkownEnum
	}
	return
}

func (archimatexmlformat *ArchimateXMLFormat) ToCodeString() (res string) {

	switch *archimatexmlformat {
	// insertion code per enum code
	case FormatArchiNative:
		res = "FormatArchiNative"
	case FormatOpenExchange:
		res = "FormatOpenExchange"
	}
	return
}

func (archimatexmlformat ArchimateXMLFormat) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "FormatArchiNative")
	res = append(res, "FormatOpenExchange")

	return
}

func (archimatexmlformat ArchimateXMLFormat) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "archi")
	res = append(res, "exchange")

	return
}

// Utility function for DiagramKind
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (diagramkind DiagramKind) ToString() (res string) {

	// migration of former implementation of enum
	switch diagramkind {
	// insertion code per enum code
	case DiagramKindArchimate:
		res = "ArchimateDiagramModel"
	case DiagramKindSketch:
		res = "SketchModel"
	case DiagramKindCanvas:
		res = "CanvasModel"
	}
	return
}

func (diagramkind *DiagramKind) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "ArchimateDiagramModel":
		*diagramkind = DiagramKindArchimate
		return
	case "SketchModel":
		*diagramkind = DiagramKindSketch
		return
	case "CanvasModel":
		*diagramkind = DiagramKindCanvas
		return
	default:
		return errUnkownEnum
	}
}

func (diagramkind *DiagramKind) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "DiagramKindArchimate":
		*diagramkind = DiagramKindArchimate
	case "DiagramKindSketch":
		*diagramkind = DiagramKindSketch
	case "DiagramKindCanvas":
		*diagramkind = DiagramKindCanvas
	default:
		err = errUnkownEnum
	}
	return
}

func (diagramkind *DiagramKind) ToCodeString() (res string) {

	switch *diagramkind {
	// insertion code per enum code
	case DiagramKindArchimate:
		res = "DiagramKindArchimate"
	case DiagramKindSketch:
		res = "DiagramKindSketch"
	case DiagramKindCanvas:
		res = "DiagramKindCanvas"
	}
	return
}

func (diagramkind DiagramKind) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "DiagramKindArchimate")
	res = append(res, "DiagramKindSketch")
	res = append(res, "DiagramKindCanvas")

	return
}

func (diagramkind DiagramKind) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "ArchimateDiagramModel")
	res = append(res, "SketchModel")
	res = append(res, "CanvasModel")

	return
}

// Utility function for ElementType
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (elementtype ElementType) ToString() (res string) {

	// migration of former implementation of enum
	switch elementtype {
	// insertion code per enum code
	case ElementResource:
		res = "Resource"
	case ElementCapability:
		res = "Capability"
	case ElementValueStream:
		res = "ValueStream"
	case ElementCourseOfAction:
		res = "CourseOfAction"
	case ElementBusinessActor:
		res = "BusinessActor"
	case ElementBusinessRole:
		res = "BusinessRole"
	case ElementBusinessCollaboration:
		res = "BusinessCollaboration"
	case ElementBusinessInterface:
		res = "BusinessInterface"
	case ElementBusinessProcess:
		res = "BusinessProcess"
	case ElementBusinessFunction:
		res = "BusinessFunction"
	case ElementBusinessInteraction:
		res = "BusinessInteraction"
	case ElementBusinessEvent:
		res = "BusinessEvent"
	case ElementBusinessService:
		res = "BusinessService"
	case ElementBusinessObject:
		res = "BusinessObject"
	case ElementContract:
		res = "Contract"
	case ElementRepresentation:
		res = "Representation"
	case ElementProduct:
		res = "Product"
	case ElementApplicationComponent:
		res = "ApplicationComponent"
	case ElementApplicationCollaboration:
		res = "ApplicationCollaboration"
	case ElementApplicationInterface:
		res = "ApplicationInterface"
	case ElementApplicationFunction:
		res = "ApplicationFunction"
	case ElementApplicationInteraction:
		res = "ApplicationInteraction"
	case ElementApplicationProcess:
		res = "ApplicationProcess"
	case ElementApplicationEvent:
		res = "ApplicationEvent"
	case ElementApplicationService:
		res = "ApplicationService"
	case ElementDataObject:
		res = "DataObject"
	case ElementNode:
		res = "Node"
	case ElementDevice:
		res = "Device"
	case ElementSystemSoftware:
		res = "SystemSoftware"
	case ElementTechnologyCollaboration:
		res = "TechnologyCollaboration"
	case ElementTechnologyInterface:
		res = "TechnologyInterface"
	case ElementPath:
		res = "Path"
	case ElementCommunicationNetwork:
		res = "CommunicationNetwork"
	case ElementTechnologyFunction:
		res = "TechnologyFunction"
	case ElementTechnologyProcess:
		res = "TechnologyProcess"
	case ElementTechnologyInteraction:
		res = "TechnologyInteraction"
	case ElementTechnologyEvent:
		res = "TechnologyEvent"
	case ElementTechnologyService:
		res = "TechnologyService"
	case ElementArtifact:
		res = "Artifact"
	case ElementEquipment:
		res = "Equipment"
	case ElementFacility:
		res = "Facility"
	case ElementDistributionNetwork:
		res = "DistributionNetwork"
	case ElementMaterial:
		res = "Material"
	case ElementStakeholder:
		res = "Stakeholder"
	case ElementDriver:
		res = "Driver"
	case ElementAssessment:
		res = "Assessment"
	case ElementGoal:
		res = "Goal"
	case ElementOutcome:
		res = "Outcome"
	case ElementPrinciple:
		res = "Principle"
	case ElementRequirement:
		res = "Requirement"
	case ElementConstraint:
		res = "Constraint"
	case ElementMeaning:
		res = "Meaning"
	case ElementValue:
		res = "Value"
	case ElementWorkPackage:
		res = "WorkPackage"
	case ElementDeliverable:
		res = "Deliverable"
	case ElementImplementationEvent:
		res = "ImplementationEvent"
	case ElementPlateau:
		res = "Plateau"
	case ElementGap:
		res = "Gap"
	case ElementLocation:
		res = "Location"
	case ElementGrouping:
		res = "Grouping"
	case ElementJunction:
		res = "Junction"
	}
	return
}

func (elementtype *ElementType) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Resource":
		*elementtype = ElementResource
		return
	case "Capability":
		*elementtype = ElementCapability
		return
	case "ValueStream":
		*elementtype = ElementValueStream
		return
	case "CourseOfAction":
		*elementtype = ElementCourseOfAction
		return
	case "BusinessActor":
		*elementtype = ElementBusinessActor
		return
	case "BusinessRole":
		*elementtype = ElementBusinessRole
		return
	case "BusinessCollaboration":
		*elementtype = ElementBusinessCollaboration
		return
	case "BusinessInterface":
		*elementtype = ElementBusinessInterface
		return
	case "BusinessProcess":
		*elementtype = ElementBusinessProcess
		return
	case "BusinessFunction":
		*elementtype = ElementBusinessFunction
		return
	case "BusinessInteraction":
		*elementtype = ElementBusinessInteraction
		return
	case "BusinessEvent":
		*elementtype = ElementBusinessEvent
		return
	case "BusinessService":
		*elementtype = ElementBusinessService
		return
	case "BusinessObject":
		*elementtype = ElementBusinessObject
		return
	case "Contract":
		*elementtype = ElementContract
		return
	case "Representation":
		*elementtype = ElementRepresentation
		return
	case "Product":
		*elementtype = ElementProduct
		return
	case "ApplicationComponent":
		*elementtype = ElementApplicationComponent
		return
	case "ApplicationCollaboration":
		*elementtype = ElementApplicationCollaboration
		return
	case "ApplicationInterface":
		*elementtype = ElementApplicationInterface
		return
	case "ApplicationFunction":
		*elementtype = ElementApplicationFunction
		return
	case "ApplicationInteraction":
		*elementtype = ElementApplicationInteraction
		return
	case "ApplicationProcess":
		*elementtype = ElementApplicationProcess
		return
	case "ApplicationEvent":
		*elementtype = ElementApplicationEvent
		return
	case "ApplicationService":
		*elementtype = ElementApplicationService
		return
	case "DataObject":
		*elementtype = ElementDataObject
		return
	case "Node":
		*elementtype = ElementNode
		return
	case "Device":
		*elementtype = ElementDevice
		return
	case "SystemSoftware":
		*elementtype = ElementSystemSoftware
		return
	case "TechnologyCollaboration":
		*elementtype = ElementTechnologyCollaboration
		return
	case "TechnologyInterface":
		*elementtype = ElementTechnologyInterface
		return
	case "Path":
		*elementtype = ElementPath
		return
	case "CommunicationNetwork":
		*elementtype = ElementCommunicationNetwork
		return
	case "TechnologyFunction":
		*elementtype = ElementTechnologyFunction
		return
	case "TechnologyProcess":
		*elementtype = ElementTechnologyProcess
		return
	case "TechnologyInteraction":
		*elementtype = ElementTechnologyInteraction
		return
	case "TechnologyEvent":
		*elementtype = ElementTechnologyEvent
		return
	case "TechnologyService":
		*elementtype = ElementTechnologyService
		return
	case "Artifact":
		*elementtype = ElementArtifact
		return
	case "Equipment":
		*elementtype = ElementEquipment
		return
	case "Facility":
		*elementtype = ElementFacility
		return
	case "DistributionNetwork":
		*elementtype = ElementDistributionNetwork
		return
	case "Material":
		*elementtype = ElementMaterial
		return
	case "Stakeholder":
		*elementtype = ElementStakeholder
		return
	case "Driver":
		*elementtype = ElementDriver
		return
	case "Assessment":
		*elementtype = ElementAssessment
		return
	case "Goal":
		*elementtype = ElementGoal
		return
	case "Outcome":
		*elementtype = ElementOutcome
		return
	case "Principle":
		*elementtype = ElementPrinciple
		return
	case "Requirement":
		*elementtype = ElementRequirement
		return
	case "Constraint":
		*elementtype = ElementConstraint
		return
	case "Meaning":
		*elementtype = ElementMeaning
		return
	case "Value":
		*elementtype = ElementValue
		return
	case "WorkPackage":
		*elementtype = ElementWorkPackage
		return
	case "Deliverable":
		*elementtype = ElementDeliverable
		return
	case "ImplementationEvent":
		*elementtype = ElementImplementationEvent
		return
	case "Plateau":
		*elementtype = ElementPlateau
		return
	case "Gap":
		*elementtype = ElementGap
		return
	case "Location":
		*elementtype = ElementLocation
		return
	case "Grouping":
		*elementtype = ElementGrouping
		return
	case "Junction":
		*elementtype = ElementJunction
		return
	default:
		return errUnkownEnum
	}
}

func (elementtype *ElementType) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "ElementResource":
		*elementtype = ElementResource
	case "ElementCapability":
		*elementtype = ElementCapability
	case "ElementValueStream":
		*elementtype = ElementValueStream
	case "ElementCourseOfAction":
		*elementtype = ElementCourseOfAction
	case "ElementBusinessActor":
		*elementtype = ElementBusinessActor
	case "ElementBusinessRole":
		*elementtype = ElementBusinessRole
	case "ElementBusinessCollaboration":
		*elementtype = ElementBusinessCollaboration
	case "ElementBusinessInterface":
		*elementtype = ElementBusinessInterface
	case "ElementBusinessProcess":
		*elementtype = ElementBusinessProcess
	case "ElementBusinessFunction":
		*elementtype = ElementBusinessFunction
	case "ElementBusinessInteraction":
		*elementtype = ElementBusinessInteraction
	case "ElementBusinessEvent":
		*elementtype = ElementBusinessEvent
	case "ElementBusinessService":
		*elementtype = ElementBusinessService
	case "ElementBusinessObject":
		*elementtype = ElementBusinessObject
	case "ElementContract":
		*elementtype = ElementContract
	case "ElementRepresentation":
		*elementtype = ElementRepresentation
	case "ElementProduct":
		*elementtype = ElementProduct
	case "ElementApplicationComponent":
		*elementtype = ElementApplicationComponent
	case "ElementApplicationCollaboration":
		*elementtype = ElementApplicationCollaboration
	case "ElementApplicationInterface":
		*elementtype = ElementApplicationInterface
	case "ElementApplicationFunction":
		*elementtype = ElementApplicationFunction
	case "ElementApplicationInteraction":
		*elementtype = ElementApplicationInteraction
	case "ElementApplicationProcess":
		*elementtype = ElementApplicationProcess
	case "ElementApplicationEvent":
		*elementtype = ElementApplicationEvent
	case "ElementApplicationService":
		*elementtype = ElementApplicationService
	case "ElementDataObject":
		*elementtype = ElementDataObject
	case "ElementNode":
		*elementtype = ElementNode
	case "ElementDevice":
		*elementtype = ElementDevice
	case "ElementSystemSoftware":
		*elementtype = ElementSystemSoftware
	case "ElementTechnologyCollaboration":
		*elementtype = ElementTechnologyCollaboration
	case "ElementTechnologyInterface":
		*elementtype = ElementTechnologyInterface
	case "ElementPath":
		*elementtype = ElementPath
	case "ElementCommunicationNetwork":
		*elementtype = ElementCommunicationNetwork
	case "ElementTechnologyFunction":
		*elementtype = ElementTechnologyFunction
	case "ElementTechnologyProcess":
		*elementtype = ElementTechnologyProcess
	case "ElementTechnologyInteraction":
		*elementtype = ElementTechnologyInteraction
	case "ElementTechnologyEvent":
		*elementtype = ElementTechnologyEvent
	case "ElementTechnologyService":
		*elementtype = ElementTechnologyService
	case "ElementArtifact":
		*elementtype = ElementArtifact
	case "ElementEquipment":
		*elementtype = ElementEquipment
	case "ElementFacility":
		*elementtype = ElementFacility
	case "ElementDistributionNetwork":
		*elementtype = ElementDistributionNetwork
	case "ElementMaterial":
		*elementtype = ElementMaterial
	case "ElementStakeholder":
		*elementtype = ElementStakeholder
	case "ElementDriver":
		*elementtype = ElementDriver
	case "ElementAssessment":
		*elementtype = ElementAssessment
	case "ElementGoal":
		*elementtype = ElementGoal
	case "ElementOutcome":
		*elementtype = ElementOutcome
	case "ElementPrinciple":
		*elementtype = ElementPrinciple
	case "ElementRequirement":
		*elementtype = ElementRequirement
	case "ElementConstraint":
		*elementtype = ElementConstraint
	case "ElementMeaning":
		*elementtype = ElementMeaning
	case "ElementValue":
		*elementtype = ElementValue
	case "ElementWorkPackage":
		*elementtype = ElementWorkPackage
	case "ElementDeliverable":
		*elementtype = ElementDeliverable
	case "ElementImplementationEvent":
		*elementtype = ElementImplementationEvent
	case "ElementPlateau":
		*elementtype = ElementPlateau
	case "ElementGap":
		*elementtype = ElementGap
	case "ElementLocation":
		*elementtype = ElementLocation
	case "ElementGrouping":
		*elementtype = ElementGrouping
	case "ElementJunction":
		*elementtype = ElementJunction
	default:
		err = errUnkownEnum
	}
	return
}

func (elementtype *ElementType) ToCodeString() (res string) {

	switch *elementtype {
	// insertion code per enum code
	case ElementResource:
		res = "ElementResource"
	case ElementCapability:
		res = "ElementCapability"
	case ElementValueStream:
		res = "ElementValueStream"
	case ElementCourseOfAction:
		res = "ElementCourseOfAction"
	case ElementBusinessActor:
		res = "ElementBusinessActor"
	case ElementBusinessRole:
		res = "ElementBusinessRole"
	case ElementBusinessCollaboration:
		res = "ElementBusinessCollaboration"
	case ElementBusinessInterface:
		res = "ElementBusinessInterface"
	case ElementBusinessProcess:
		res = "ElementBusinessProcess"
	case ElementBusinessFunction:
		res = "ElementBusinessFunction"
	case ElementBusinessInteraction:
		res = "ElementBusinessInteraction"
	case ElementBusinessEvent:
		res = "ElementBusinessEvent"
	case ElementBusinessService:
		res = "ElementBusinessService"
	case ElementBusinessObject:
		res = "ElementBusinessObject"
	case ElementContract:
		res = "ElementContract"
	case ElementRepresentation:
		res = "ElementRepresentation"
	case ElementProduct:
		res = "ElementProduct"
	case ElementApplicationComponent:
		res = "ElementApplicationComponent"
	case ElementApplicationCollaboration:
		res = "ElementApplicationCollaboration"
	case ElementApplicationInterface:
		res = "ElementApplicationInterface"
	case ElementApplicationFunction:
		res = "ElementApplicationFunction"
	case ElementApplicationInteraction:
		res = "ElementApplicationInteraction"
	case ElementApplicationProcess:
		res = "ElementApplicationProcess"
	case ElementApplicationEvent:
		res = "ElementApplicationEvent"
	case ElementApplicationService:
		res = "ElementApplicationService"
	case ElementDataObject:
		res = "ElementDataObject"
	case ElementNode:
		res = "ElementNode"
	case ElementDevice:
		res = "ElementDevice"
	case ElementSystemSoftware:
		res = "ElementSystemSoftware"
	case ElementTechnologyCollaboration:
		res = "ElementTechnologyCollaboration"
	case ElementTechnologyInterface:
		res = "ElementTechnologyInterface"
	case ElementPath:
		res = "ElementPath"
	case ElementCommunicationNetwork:
		res = "ElementCommunicationNetwork"
	case ElementTechnologyFunction:
		res = "ElementTechnologyFunction"
	case ElementTechnologyProcess:
		res = "ElementTechnologyProcess"
	case ElementTechnologyInteraction:
		res = "ElementTechnologyInteraction"
	case ElementTechnologyEvent:
		res = "ElementTechnologyEvent"
	case ElementTechnologyService:
		res = "ElementTechnologyService"
	case ElementArtifact:
		res = "ElementArtifact"
	case ElementEquipment:
		res = "ElementEquipment"
	case ElementFacility:
		res = "ElementFacility"
	case ElementDistributionNetwork:
		res = "ElementDistributionNetwork"
	case ElementMaterial:
		res = "ElementMaterial"
	case ElementStakeholder:
		res = "ElementStakeholder"
	case ElementDriver:
		res = "ElementDriver"
	case ElementAssessment:
		res = "ElementAssessment"
	case ElementGoal:
		res = "ElementGoal"
	case ElementOutcome:
		res = "ElementOutcome"
	case ElementPrinciple:
		res = "ElementPrinciple"
	case ElementRequirement:
		res = "ElementRequirement"
	case ElementConstraint:
		res = "ElementConstraint"
	case ElementMeaning:
		res = "ElementMeaning"
	case ElementValue:
		res = "ElementValue"
	case ElementWorkPackage:
		res = "ElementWorkPackage"
	case ElementDeliverable:
		res = "ElementDeliverable"
	case ElementImplementationEvent:
		res = "ElementImplementationEvent"
	case ElementPlateau:
		res = "ElementPlateau"
	case ElementGap:
		res = "ElementGap"
	case ElementLocation:
		res = "ElementLocation"
	case ElementGrouping:
		res = "ElementGrouping"
	case ElementJunction:
		res = "ElementJunction"
	}
	return
}

func (elementtype ElementType) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "ElementResource")
	res = append(res, "ElementCapability")
	res = append(res, "ElementValueStream")
	res = append(res, "ElementCourseOfAction")
	res = append(res, "ElementBusinessActor")
	res = append(res, "ElementBusinessRole")
	res = append(res, "ElementBusinessCollaboration")
	res = append(res, "ElementBusinessInterface")
	res = append(res, "ElementBusinessProcess")
	res = append(res, "ElementBusinessFunction")
	res = append(res, "ElementBusinessInteraction")
	res = append(res, "ElementBusinessEvent")
	res = append(res, "ElementBusinessService")
	res = append(res, "ElementBusinessObject")
	res = append(res, "ElementContract")
	res = append(res, "ElementRepresentation")
	res = append(res, "ElementProduct")
	res = append(res, "ElementApplicationComponent")
	res = append(res, "ElementApplicationCollaboration")
	res = append(res, "ElementApplicationInterface")
	res = append(res, "ElementApplicationFunction")
	res = append(res, "ElementApplicationInteraction")
	res = append(res, "ElementApplicationProcess")
	res = append(res, "ElementApplicationEvent")
	res = append(res, "ElementApplicationService")
	res = append(res, "ElementDataObject")
	res = append(res, "ElementNode")
	res = append(res, "ElementDevice")
	res = append(res, "ElementSystemSoftware")
	res = append(res, "ElementTechnologyCollaboration")
	res = append(res, "ElementTechnologyInterface")
	res = append(res, "ElementPath")
	res = append(res, "ElementCommunicationNetwork")
	res = append(res, "ElementTechnologyFunction")
	res = append(res, "ElementTechnologyProcess")
	res = append(res, "ElementTechnologyInteraction")
	res = append(res, "ElementTechnologyEvent")
	res = append(res, "ElementTechnologyService")
	res = append(res, "ElementArtifact")
	res = append(res, "ElementEquipment")
	res = append(res, "ElementFacility")
	res = append(res, "ElementDistributionNetwork")
	res = append(res, "ElementMaterial")
	res = append(res, "ElementStakeholder")
	res = append(res, "ElementDriver")
	res = append(res, "ElementAssessment")
	res = append(res, "ElementGoal")
	res = append(res, "ElementOutcome")
	res = append(res, "ElementPrinciple")
	res = append(res, "ElementRequirement")
	res = append(res, "ElementConstraint")
	res = append(res, "ElementMeaning")
	res = append(res, "ElementValue")
	res = append(res, "ElementWorkPackage")
	res = append(res, "ElementDeliverable")
	res = append(res, "ElementImplementationEvent")
	res = append(res, "ElementPlateau")
	res = append(res, "ElementGap")
	res = append(res, "ElementLocation")
	res = append(res, "ElementGrouping")
	res = append(res, "ElementJunction")

	return
}

func (elementtype ElementType) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Resource")
	res = append(res, "Capability")
	res = append(res, "ValueStream")
	res = append(res, "CourseOfAction")
	res = append(res, "BusinessActor")
	res = append(res, "BusinessRole")
	res = append(res, "BusinessCollaboration")
	res = append(res, "BusinessInterface")
	res = append(res, "BusinessProcess")
	res = append(res, "BusinessFunction")
	res = append(res, "BusinessInteraction")
	res = append(res, "BusinessEvent")
	res = append(res, "BusinessService")
	res = append(res, "BusinessObject")
	res = append(res, "Contract")
	res = append(res, "Representation")
	res = append(res, "Product")
	res = append(res, "ApplicationComponent")
	res = append(res, "ApplicationCollaboration")
	res = append(res, "ApplicationInterface")
	res = append(res, "ApplicationFunction")
	res = append(res, "ApplicationInteraction")
	res = append(res, "ApplicationProcess")
	res = append(res, "ApplicationEvent")
	res = append(res, "ApplicationService")
	res = append(res, "DataObject")
	res = append(res, "Node")
	res = append(res, "Device")
	res = append(res, "SystemSoftware")
	res = append(res, "TechnologyCollaboration")
	res = append(res, "TechnologyInterface")
	res = append(res, "Path")
	res = append(res, "CommunicationNetwork")
	res = append(res, "TechnologyFunction")
	res = append(res, "TechnologyProcess")
	res = append(res, "TechnologyInteraction")
	res = append(res, "TechnologyEvent")
	res = append(res, "TechnologyService")
	res = append(res, "Artifact")
	res = append(res, "Equipment")
	res = append(res, "Facility")
	res = append(res, "DistributionNetwork")
	res = append(res, "Material")
	res = append(res, "Stakeholder")
	res = append(res, "Driver")
	res = append(res, "Assessment")
	res = append(res, "Goal")
	res = append(res, "Outcome")
	res = append(res, "Principle")
	res = append(res, "Requirement")
	res = append(res, "Constraint")
	res = append(res, "Meaning")
	res = append(res, "Value")
	res = append(res, "WorkPackage")
	res = append(res, "Deliverable")
	res = append(res, "ImplementationEvent")
	res = append(res, "Plateau")
	res = append(res, "Gap")
	res = append(res, "Location")
	res = append(res, "Grouping")
	res = append(res, "Junction")

	return
}

// Utility function for FolderType
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (foldertype FolderType) ToString() (res string) {

	// migration of former implementation of enum
	switch foldertype {
	// insertion code per enum code
	case FolderStrategy:
		res = "strategy"
	case FolderBusiness:
		res = "business"
	case FolderApplication:
		res = "application"
	case FolderTechnology:
		res = "technology"
	case FolderMotivation:
		res = "motivation"
	case FolderImplementationMigration:
		res = "implementation_migration"
	case FolderOther:
		res = "other"
	case FolderRelations:
		res = "relations"
	case FolderDiagrams:
		res = "diagrams"
	case FolderUser:
		res = "user"
	}
	return
}

func (foldertype *FolderType) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "strategy":
		*foldertype = FolderStrategy
		return
	case "business":
		*foldertype = FolderBusiness
		return
	case "application":
		*foldertype = FolderApplication
		return
	case "technology":
		*foldertype = FolderTechnology
		return
	case "motivation":
		*foldertype = FolderMotivation
		return
	case "implementation_migration":
		*foldertype = FolderImplementationMigration
		return
	case "other":
		*foldertype = FolderOther
		return
	case "relations":
		*foldertype = FolderRelations
		return
	case "diagrams":
		*foldertype = FolderDiagrams
		return
	case "user":
		*foldertype = FolderUser
		return
	default:
		return errUnkownEnum
	}
}

func (foldertype *FolderType) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "FolderStrategy":
		*foldertype = FolderStrategy
	case "FolderBusiness":
		*foldertype = FolderBusiness
	case "FolderApplication":
		*foldertype = FolderApplication
	case "FolderTechnology":
		*foldertype = FolderTechnology
	case "FolderMotivation":
		*foldertype = FolderMotivation
	case "FolderImplementationMigration":
		*foldertype = FolderImplementationMigration
	case "FolderOther":
		*foldertype = FolderOther
	case "FolderRelations":
		*foldertype = FolderRelations
	case "FolderDiagrams":
		*foldertype = FolderDiagrams
	case "FolderUser":
		*foldertype = FolderUser
	default:
		err = errUnkownEnum
	}
	return
}

func (foldertype *FolderType) ToCodeString() (res string) {

	switch *foldertype {
	// insertion code per enum code
	case FolderStrategy:
		res = "FolderStrategy"
	case FolderBusiness:
		res = "FolderBusiness"
	case FolderApplication:
		res = "FolderApplication"
	case FolderTechnology:
		res = "FolderTechnology"
	case FolderMotivation:
		res = "FolderMotivation"
	case FolderImplementationMigration:
		res = "FolderImplementationMigration"
	case FolderOther:
		res = "FolderOther"
	case FolderRelations:
		res = "FolderRelations"
	case FolderDiagrams:
		res = "FolderDiagrams"
	case FolderUser:
		res = "FolderUser"
	}
	return
}

func (foldertype FolderType) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "FolderStrategy")
	res = append(res, "FolderBusiness")
	res = append(res, "FolderApplication")
	res = append(res, "FolderTechnology")
	res = append(res, "FolderMotivation")
	res = append(res, "FolderImplementationMigration")
	res = append(res, "FolderOther")
	res = append(res, "FolderRelations")
	res = append(res, "FolderDiagrams")
	res = append(res, "FolderUser")

	return
}

func (foldertype FolderType) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "strategy")
	res = append(res, "business")
	res = append(res, "application")
	res = append(res, "technology")
	res = append(res, "motivation")
	res = append(res, "implementation_migration")
	res = append(res, "other")
	res = append(res, "relations")
	res = append(res, "diagrams")
	res = append(res, "user")

	return
}

// Utility function for JunctionType
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (junctiontype JunctionType) ToString() (res string) {

	// migration of former implementation of enum
	switch junctiontype {
	// insertion code per enum code
	case JunctionAnd:
		res = "and"
	case JunctionOr:
		res = "or"
	}
	return
}

func (junctiontype *JunctionType) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "and":
		*junctiontype = JunctionAnd
		return
	case "or":
		*junctiontype = JunctionOr
		return
	default:
		return errUnkownEnum
	}
}

func (junctiontype *JunctionType) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "JunctionAnd":
		*junctiontype = JunctionAnd
	case "JunctionOr":
		*junctiontype = JunctionOr
	default:
		err = errUnkownEnum
	}
	return
}

func (junctiontype *JunctionType) ToCodeString() (res string) {

	switch *junctiontype {
	// insertion code per enum code
	case JunctionAnd:
		res = "JunctionAnd"
	case JunctionOr:
		res = "JunctionOr"
	}
	return
}

func (junctiontype JunctionType) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "JunctionAnd")
	res = append(res, "JunctionOr")

	return
}

func (junctiontype JunctionType) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "and")
	res = append(res, "or")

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

// Utility function for RelationshipType
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (relationshiptype RelationshipType) ToString() (res string) {

	// migration of former implementation of enum
	switch relationshiptype {
	// insertion code per enum code
	case RelComposition:
		res = "Composition"
	case RelAggregation:
		res = "Aggregation"
	case RelAssignment:
		res = "Assignment"
	case RelRealization:
		res = "Realization"
	case RelServing:
		res = "Serving"
	case RelAccess:
		res = "Access"
	case RelInfluence:
		res = "Influence"
	case RelTriggering:
		res = "Triggering"
	case RelFlow:
		res = "Flow"
	case RelSpecialization:
		res = "Specialization"
	case RelAssociation:
		res = "Association"
	}
	return
}

func (relationshiptype *RelationshipType) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Composition":
		*relationshiptype = RelComposition
		return
	case "Aggregation":
		*relationshiptype = RelAggregation
		return
	case "Assignment":
		*relationshiptype = RelAssignment
		return
	case "Realization":
		*relationshiptype = RelRealization
		return
	case "Serving":
		*relationshiptype = RelServing
		return
	case "Access":
		*relationshiptype = RelAccess
		return
	case "Influence":
		*relationshiptype = RelInfluence
		return
	case "Triggering":
		*relationshiptype = RelTriggering
		return
	case "Flow":
		*relationshiptype = RelFlow
		return
	case "Specialization":
		*relationshiptype = RelSpecialization
		return
	case "Association":
		*relationshiptype = RelAssociation
		return
	default:
		return errUnkownEnum
	}
}

func (relationshiptype *RelationshipType) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "RelComposition":
		*relationshiptype = RelComposition
	case "RelAggregation":
		*relationshiptype = RelAggregation
	case "RelAssignment":
		*relationshiptype = RelAssignment
	case "RelRealization":
		*relationshiptype = RelRealization
	case "RelServing":
		*relationshiptype = RelServing
	case "RelAccess":
		*relationshiptype = RelAccess
	case "RelInfluence":
		*relationshiptype = RelInfluence
	case "RelTriggering":
		*relationshiptype = RelTriggering
	case "RelFlow":
		*relationshiptype = RelFlow
	case "RelSpecialization":
		*relationshiptype = RelSpecialization
	case "RelAssociation":
		*relationshiptype = RelAssociation
	default:
		err = errUnkownEnum
	}
	return
}

func (relationshiptype *RelationshipType) ToCodeString() (res string) {

	switch *relationshiptype {
	// insertion code per enum code
	case RelComposition:
		res = "RelComposition"
	case RelAggregation:
		res = "RelAggregation"
	case RelAssignment:
		res = "RelAssignment"
	case RelRealization:
		res = "RelRealization"
	case RelServing:
		res = "RelServing"
	case RelAccess:
		res = "RelAccess"
	case RelInfluence:
		res = "RelInfluence"
	case RelTriggering:
		res = "RelTriggering"
	case RelFlow:
		res = "RelFlow"
	case RelSpecialization:
		res = "RelSpecialization"
	case RelAssociation:
		res = "RelAssociation"
	}
	return
}

func (relationshiptype RelationshipType) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "RelComposition")
	res = append(res, "RelAggregation")
	res = append(res, "RelAssignment")
	res = append(res, "RelRealization")
	res = append(res, "RelServing")
	res = append(res, "RelAccess")
	res = append(res, "RelInfluence")
	res = append(res, "RelTriggering")
	res = append(res, "RelFlow")
	res = append(res, "RelSpecialization")
	res = append(res, "RelAssociation")

	return
}

func (relationshiptype RelationshipType) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Composition")
	res = append(res, "Aggregation")
	res = append(res, "Assignment")
	res = append(res, "Realization")
	res = append(res, "Serving")
	res = append(res, "Access")
	res = append(res, "Influence")
	res = append(res, "Triggering")
	res = append(res, "Flow")
	res = append(res, "Specialization")
	res = append(res, "Association")

	return
}

// Utility function for VisualNoteKind
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (visualnotekind VisualNoteKind) ToString() (res string) {

	// migration of former implementation of enum
	switch visualnotekind {
	// insertion code per enum code
	case VisualKindNote:
		res = "Note"
	case VisualKindDiagramRef:
		res = "DiagramReference"
	case VisualKindSketchSticky:
		res = "SketchSticky"
	case VisualKindSketchActor:
		res = "SketchActor"
	case VisualKindCanvasSticky:
		res = "CanvasSticky"
	case VisualKindCanvasImage:
		res = "CanvasImage"
	}
	return
}

func (visualnotekind *VisualNoteKind) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Note":
		*visualnotekind = VisualKindNote
		return
	case "DiagramReference":
		*visualnotekind = VisualKindDiagramRef
		return
	case "SketchSticky":
		*visualnotekind = VisualKindSketchSticky
		return
	case "SketchActor":
		*visualnotekind = VisualKindSketchActor
		return
	case "CanvasSticky":
		*visualnotekind = VisualKindCanvasSticky
		return
	case "CanvasImage":
		*visualnotekind = VisualKindCanvasImage
		return
	default:
		return errUnkownEnum
	}
}

func (visualnotekind *VisualNoteKind) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "VisualKindNote":
		*visualnotekind = VisualKindNote
	case "VisualKindDiagramRef":
		*visualnotekind = VisualKindDiagramRef
	case "VisualKindSketchSticky":
		*visualnotekind = VisualKindSketchSticky
	case "VisualKindSketchActor":
		*visualnotekind = VisualKindSketchActor
	case "VisualKindCanvasSticky":
		*visualnotekind = VisualKindCanvasSticky
	case "VisualKindCanvasImage":
		*visualnotekind = VisualKindCanvasImage
	default:
		err = errUnkownEnum
	}
	return
}

func (visualnotekind *VisualNoteKind) ToCodeString() (res string) {

	switch *visualnotekind {
	// insertion code per enum code
	case VisualKindNote:
		res = "VisualKindNote"
	case VisualKindDiagramRef:
		res = "VisualKindDiagramRef"
	case VisualKindSketchSticky:
		res = "VisualKindSketchSticky"
	case VisualKindSketchActor:
		res = "VisualKindSketchActor"
	case VisualKindCanvasSticky:
		res = "VisualKindCanvasSticky"
	case VisualKindCanvasImage:
		res = "VisualKindCanvasImage"
	}
	return
}

func (visualnotekind VisualNoteKind) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "VisualKindNote")
	res = append(res, "VisualKindDiagramRef")
	res = append(res, "VisualKindSketchSticky")
	res = append(res, "VisualKindSketchActor")
	res = append(res, "VisualKindCanvasSticky")
	res = append(res, "VisualKindCanvasImage")

	return
}

func (visualnotekind VisualNoteKind) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Note")
	res = append(res, "DiagramReference")
	res = append(res, "SketchSticky")
	res = append(res, "SketchActor")
	res = append(res, "CanvasSticky")
	res = append(res, "CanvasImage")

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
	int | LayoutDirection
	Codes() []string
	CodeValues() []int
}

type GongEnumIntPointer interface {
	//insertion point for pointers to enum int types | *LayoutDirection
	FromCodeString(input string) (err error)
}

type PointerToGongstructEnumIntField = GongEnumIntPointer

// Last line of the template
