package models

import "strings"

// AllArchimateLayers returns layers in canonical Archi folder order.
func AllArchimateLayers() []ArchimateLayer {
	return []ArchimateLayer{
		LayerStrategy,
		LayerBusiness,
		LayerApplication,
		LayerTechnology,
		LayerPhysical,
		LayerMotivation,
		LayerImplementation,
		LayerOther,
	}
}

// ElementTypesForLayer returns all ArchiMate 3.2 element concepts belonging to layer.
func ElementTypesForLayer(layer ArchimateLayer) []ElementType {
	switch layer {
	case LayerStrategy:
		return []ElementType{
			ElementResource,
			ElementCapability,
			ElementValueStream,
			ElementCourseOfAction,
		}
	case LayerBusiness:
		return []ElementType{
			ElementBusinessActor,
			ElementBusinessRole,
			ElementBusinessCollaboration,
			ElementBusinessInterface,
			ElementBusinessProcess,
			ElementBusinessFunction,
			ElementBusinessInteraction,
			ElementBusinessEvent,
			ElementBusinessService,
			ElementBusinessObject,
			ElementContract,
			ElementRepresentation,
			ElementProduct,
		}
	case LayerApplication:
		return []ElementType{
			ElementApplicationComponent,
			ElementApplicationCollaboration,
			ElementApplicationInterface,
			ElementApplicationFunction,
			ElementApplicationInteraction,
			ElementApplicationProcess,
			ElementApplicationEvent,
			ElementApplicationService,
			ElementDataObject,
		}
	case LayerTechnology:
		return []ElementType{
			ElementNode,
			ElementDevice,
			ElementSystemSoftware,
			ElementTechnologyCollaboration,
			ElementTechnologyInterface,
			ElementPath,
			ElementCommunicationNetwork,
			ElementTechnologyFunction,
			ElementTechnologyProcess,
			ElementTechnologyInteraction,
			ElementTechnologyEvent,
			ElementTechnologyService,
			ElementArtifact,
		}
	case LayerPhysical:
		return []ElementType{
			ElementEquipment,
			ElementFacility,
			ElementDistributionNetwork,
			ElementMaterial,
		}
	case LayerMotivation:
		return []ElementType{
			ElementStakeholder,
			ElementDriver,
			ElementAssessment,
			ElementGoal,
			ElementOutcome,
			ElementPrinciple,
			ElementRequirement,
			ElementConstraint,
			ElementMeaning,
			ElementValue,
		}
	case LayerImplementation:
		return []ElementType{
			ElementWorkPackage,
			ElementDeliverable,
			ElementImplementationEvent,
			ElementPlateau,
			ElementGap,
		}
	case LayerOther:
		return []ElementType{
			ElementLocation,
			ElementGrouping,
			ElementJunction,
		}
	default:
		return nil
	}
}

// AllElementTypes returns all 61 ArchiMate 3.2 element concepts in layer order.
func AllElementTypes() []ElementType {
	var all []ElementType
	for _, layer := range AllArchimateLayers() {
		all = append(all, ElementTypesForLayer(layer)...)
	}
	return all
}

// LayerForElementType returns the canonical ArchiMate 3.2 layer for et.
func LayerForElementType(et ElementType) ArchimateLayer {
	switch et {
	case ElementResource, ElementCapability, ElementValueStream, ElementCourseOfAction:
		return LayerStrategy
	case ElementBusinessActor, ElementBusinessRole, ElementBusinessCollaboration,
		ElementBusinessInterface, ElementBusinessProcess, ElementBusinessFunction,
		ElementBusinessInteraction, ElementBusinessEvent, ElementBusinessService,
		ElementBusinessObject, ElementContract, ElementRepresentation, ElementProduct:
		return LayerBusiness
	case ElementApplicationComponent, ElementApplicationCollaboration, ElementApplicationInterface,
		ElementApplicationFunction, ElementApplicationInteraction, ElementApplicationProcess,
		ElementApplicationEvent, ElementApplicationService, ElementDataObject:
		return LayerApplication
	case ElementNode, ElementDevice, ElementSystemSoftware, ElementTechnologyCollaboration,
		ElementTechnologyInterface, ElementPath, ElementCommunicationNetwork,
		ElementTechnologyFunction, ElementTechnologyProcess, ElementTechnologyInteraction,
		ElementTechnologyEvent, ElementTechnologyService, ElementArtifact:
		return LayerTechnology
	case ElementEquipment, ElementFacility, ElementDistributionNetwork, ElementMaterial:
		return LayerPhysical
	case ElementStakeholder, ElementDriver, ElementAssessment, ElementGoal, ElementOutcome,
		ElementPrinciple, ElementRequirement, ElementConstraint, ElementMeaning, ElementValue:
		return LayerMotivation
	case ElementWorkPackage, ElementDeliverable, ElementImplementationEvent, ElementPlateau, ElementGap:
		return LayerImplementation
	default:
		return LayerOther
	}
}

// DefaultFolderTypeForElement returns the canonical Archi top-level folder type for et.
func DefaultFolderTypeForElement(et ElementType) FolderType {
	switch LayerForElementType(et) {
	case LayerStrategy:
		return FolderStrategy
	case LayerBusiness:
		return FolderBusiness
	case LayerApplication:
		return FolderApplication
	case LayerTechnology, LayerPhysical:
		return FolderTechnology
	case LayerMotivation:
		return FolderMotivation
	case LayerImplementation:
		return FolderImplementationMigration
	default:
		return FolderOther
	}
}

// CanonicalFolderName returns Archi's standard top-level folder display name.
func CanonicalFolderName(ft FolderType) string {
	switch ft {
	case FolderStrategy:
		return "Strategy"
	case FolderBusiness:
		return "Business"
	case FolderApplication:
		return "Application"
	case FolderTechnology:
		return "Technology & Physical"
	case FolderMotivation:
		return "Motivation"
	case FolderImplementationMigration:
		return "Implementation & Migration"
	case FolderOther:
		return "Other"
	case FolderRelations:
		return "Relations"
	case FolderDiagrams:
		return "Views"
	default:
		return "Folder"
	}
}

// DefaultStyleForElement returns the official Archi palette fill color, stroke color, and corner radius (RX).
func DefaultStyleForElement(et ElementType, jt JunctionType) (fill string, stroke string, rx float64) {
	if et == ElementJunction {
		if jt == JunctionOr {
			return "#FFFFFF", "#222222", 12
		}
		return "#222222", "#222222", 12
	}
	if et == ElementGrouping {
		return "#F7F8FA", "#6E7781", 2
	}
	if et == ElementLocation {
		return "#FBDFB8", "#B38A52", 2
	}

	switch LayerForElementType(et) {
	case LayerStrategy:
		fill, stroke = "#F5DEAA", "#A68B4B"
	case LayerBusiness:
		fill, stroke = "#FFFFB5", "#B3B359"
	case LayerApplication:
		fill, stroke = "#B5FFFF", "#59A6B3"
	case LayerTechnology:
		fill, stroke = "#C9E7B7", "#6E9C58"
	case LayerPhysical:
		fill, stroke = "#C9E7B7", "#5A8C46"
	case LayerMotivation:
		fill, stroke = "#CCCCFF", "#7A7ACC"
	case LayerImplementation:
		if et == ElementPlateau || et == ElementGap {
			fill, stroke = "#E0FFE0", "#6E9C6E"
		} else {
			fill, stroke = "#FFE0E0", "#B87A7A"
		}
	default:
		fill, stroke = "#F2F2F2", "#777777"
	}

	// Behavioral & motivational elements use rounded corners; services use deeper rounding.
	switch et {
	case ElementBusinessService, ElementApplicationService, ElementTechnologyService:
		rx = 16
	case ElementCapability, ElementValueStream, ElementCourseOfAction,
		ElementBusinessProcess, ElementBusinessFunction, ElementBusinessInteraction, ElementBusinessEvent,
		ElementApplicationFunction, ElementApplicationInteraction, ElementApplicationProcess, ElementApplicationEvent,
		ElementTechnologyFunction, ElementTechnologyProcess, ElementTechnologyInteraction, ElementTechnologyEvent,
		ElementWorkPackage, ElementImplementationEvent:
		rx = 10
	case ElementStakeholder, ElementDriver, ElementAssessment, ElementGoal, ElementOutcome,
		ElementPrinciple, ElementRequirement, ElementConstraint, ElementMeaning, ElementValue:
		rx = 8
	default:
		rx = 2
	}
	return fill, stroke, rx
}

// HumanElementTypeLabel formats PascalCase ElementType values into readable labels (e.g. "Business Actor").
func HumanElementTypeLabel(et ElementType) string {
	s := string(et)
	if s == "" {
		return "Element"
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ParseElementTypeAlias resolves Archi xsi:type ("archimate:BusinessActor"), Open Exchange xsi:type ("BusinessActor"),
// and legacy ArchiMate 2.x type names into canonical ArchiMate 3.2 ElementType and JunctionType.
func ParseElementTypeAlias(raw string) (ElementType, JunctionType, bool) {
	clean := strings.TrimSpace(raw)
	if idx := strings.LastIndex(clean, ":"); idx != -1 {
		clean = clean[idx+1:]
	}
	switch clean {
	// Legacy ArchiMate 2.x & junction aliases
	case "AndJunction":
		return ElementJunction, JunctionAnd, true
	case "OrJunction":
		return ElementJunction, JunctionOr, true
	case "Junction", "NetworkConnector":
		return ElementJunction, JunctionAnd, true
	case "InfrastructureInterface":
		return ElementTechnologyInterface, "", true
	case "InfrastructureFunction":
		return ElementTechnologyFunction, "", true
	case "InfrastructureService":
		return ElementTechnologyService, "", true
	case "CommunicationPath":
		return ElementPath, "", true
	case "Network":
		return ElementCommunicationNetwork, "", true
	}

	for _, candidate := range AllElementTypes() {
		if strings.EqualFold(string(candidate), clean) {
			jt := JunctionType("")
			if candidate == ElementJunction {
				jt = JunctionAnd
			}
			return candidate, jt, true
		}
	}
	return "", "", false
}

// ParseRelationshipTypeAlias resolves Archi ("archimate:ServingRelationship" / "archimate:UsedByRelationship")
// and Open Exchange ("Serving" / "ServingRelationship") relationship type identifiers.
func ParseRelationshipTypeAlias(raw string) (RelationshipType, bool) {
	clean := strings.TrimSpace(raw)
	if idx := strings.LastIndex(clean, ":"); idx != -1 {
		clean = clean[idx+1:]
	}
	clean = strings.TrimSuffix(clean, "Relationship")

	switch strings.ToLower(clean) {
	case "composition":
		return RelComposition, true
	case "aggregation":
		return RelAggregation, true
	case "assignment":
		return RelAssignment, true
	case "realization", "realisation":
		return RelRealization, true
	case "serving", "usedby":
		return RelServing, true
	case "access":
		return RelAccess, true
	case "influence":
		return RelInfluence, true
	case "triggering":
		return RelTriggering, true
	case "flow":
		return RelFlow, true
	case "specialization", "specialisation":
		return RelSpecialization, true
	case "association":
		return RelAssociation, true
	default:
		return "", false
	}
}

// ArchiRelationshipXSIType returns the canonical Archi .archimate xsi:type for rt.
func ArchiRelationshipXSIType(rt RelationshipType) string {
	if rt == "" {
		return "archimate:AssociationRelationship"
	}
	return "archimate:" + string(rt) + "Relationship"
}

// ViewpointLabel returns the human-readable name for vp (also used in Open Exchange viewpoint attributes).
func ViewpointLabel(vp ArchimateViewpoint) string {
	switch vp {
	case ViewpointOrganization:
		return "Organization"
	case ViewpointBusinessProcessCooperation:
		return "Business Process Cooperation"
	case ViewpointProduct:
		return "Product"
	case ViewpointApplicationCooperation:
		return "Application Cooperation"
	case ViewpointApplicationUsage:
		return "Application Usage"
	case ViewpointImplementationDeployment:
		return "Implementation and Deployment"
	case ViewpointTechnology:
		return "Technology"
	case ViewpointTechnologyUsage:
		return "Technology Usage"
	case ViewpointInformationStructure:
		return "Information Structure"
	case ViewpointServiceRealization:
		return "Service Realization"
	case ViewpointPhysical:
		return "Physical"
	case ViewpointLayered:
		return "Layered"
	case ViewpointStakeholder:
		return "Stakeholder"
	case ViewpointGoalRealization:
		return "Goal Realization"
	case ViewpointRequirementsRealization:
		return "Requirements Realization"
	case ViewpointMotivation:
		return "Motivation"
	case ViewpointStrategy:
		return "Strategy"
	case ViewpointCapability:
		return "Capability Map"
	case ViewpointOutcomeRealization:
		return "Outcome Realization"
	case ViewpointResource:
		return "Resource Map"
	case ViewpointValueStream:
		return "Value Stream"
	case ViewpointProject:
		return "Project"
	case ViewpointMigration:
		return "Migration"
	case ViewpointImplementationMigration:
		return "Implementation and Migration"
	default:
		return "Total (All Concepts)"
	}
}

// ParseViewpointAlias maps Archi viewpoint IDs, Archi legacy numeric IDs, and Open Exchange viewpoint names to ArchimateViewpoint.
func ParseViewpointAlias(raw string) ArchimateViewpoint {
	clean := strings.TrimSpace(strings.ToLower(raw))
	clean = strings.ReplaceAll(clean, " ", "_")
	clean = strings.ReplaceAll(clean, "-", "_")
	clean = strings.ReplaceAll(clean, "_viewpoint", "")
	switch clean {
	case "", "none", "total", "default":
		return ViewpointNone
	case "organization", "organisation", "actor_cooperation", "1":
		return ViewpointOrganization
	case "business_process_cooperation", "business_process", "4":
		return ViewpointBusinessProcessCooperation
	case "product", "11":
		return ViewpointProduct
	case "application_cooperation", "application_structure", "application_behaviour", "2", "3":
		return ViewpointApplicationCooperation
	case "application_usage", "5":
		return ViewpointApplicationUsage
	case "implementation_deployment", "implementation_and_deployment", "6":
		return ViewpointImplementationDeployment
	case "technology", "infrastructure", "7":
		return ViewpointTechnology
	case "technology_usage", "infrastructure_usage", "8":
		return ViewpointTechnologyUsage
	case "information_structure", "9":
		return ViewpointInformationStructure
	case "service_realization", "service_realisation", "10":
		return ViewpointServiceRealization
	case "physical":
		return ViewpointPhysical
	case "layered", "12":
		return ViewpointLayered
	case "stakeholder", "13":
		return ViewpointStakeholder
	case "goal_realization", "goal_realisation", "goal_contribution", "14":
		return ViewpointGoalRealization
	case "requirements_realization", "requirements_realisation", "principles", "15", "16":
		return ViewpointRequirementsRealization
	case "motivation", "17":
		return ViewpointMotivation
	case "strategy":
		return ViewpointStrategy
	case "capability", "capability_map":
		return ViewpointCapability
	case "outcome_realization", "outcome_realisation":
		return ViewpointOutcomeRealization
	case "resource", "resource_map":
		return ViewpointResource
	case "value_stream":
		return ViewpointValueStream
	case "project", "18":
		return ViewpointProject
	case "migration", "19":
		return ViewpointMigration
	case "implementation_migration", "implementation_and_migration", "20":
		return ViewpointImplementationMigration
	default:
		return ViewpointNone
	}
}

// ViewpointAllowedLayers returns the primary layers emphasized by vp (all layers when ViewpointNone or ViewpointLayered).
func ViewpointAllowedLayers(vp ArchimateViewpoint) []ArchimateLayer {
	switch vp {
	case ViewpointOrganization, ViewpointBusinessProcessCooperation, ViewpointProduct:
		return []ArchimateLayer{LayerBusiness, LayerOther}
	case ViewpointApplicationCooperation:
		return []ArchimateLayer{LayerApplication, LayerOther}
	case ViewpointApplicationUsage, ViewpointServiceRealization:
		return []ArchimateLayer{LayerBusiness, LayerApplication, LayerOther}
	case ViewpointImplementationDeployment, ViewpointTechnologyUsage:
		return []ArchimateLayer{LayerApplication, LayerTechnology, LayerOther}
	case ViewpointTechnology:
		return []ArchimateLayer{LayerTechnology, LayerPhysical, LayerOther}
	case ViewpointPhysical:
		return []ArchimateLayer{LayerPhysical, LayerTechnology, LayerOther}
	case ViewpointInformationStructure:
		return []ArchimateLayer{LayerBusiness, LayerApplication, LayerTechnology, LayerMotivation, LayerOther}
	case ViewpointStakeholder, ViewpointGoalRealization, ViewpointMotivation:
		return []ArchimateLayer{LayerMotivation, LayerBusiness, LayerOther}
	case ViewpointRequirementsRealization:
		return []ArchimateLayer{LayerMotivation, LayerBusiness, LayerApplication, LayerTechnology, LayerOther}
	case ViewpointStrategy, ViewpointCapability, ViewpointResource, ViewpointValueStream:
		return []ArchimateLayer{LayerStrategy, LayerMotivation, LayerBusiness, LayerOther}
	case ViewpointOutcomeRealization:
		return []ArchimateLayer{LayerStrategy, LayerMotivation, LayerBusiness, LayerApplication, LayerOther}
	case ViewpointProject, ViewpointMigration:
		return []ArchimateLayer{LayerImplementation, LayerBusiness, LayerOther}
	case ViewpointImplementationMigration:
		return []ArchimateLayer{LayerImplementation, LayerMotivation, LayerBusiness, LayerApplication, LayerTechnology, LayerOther}
	default:
		return AllArchimateLayers()
	}
}

// IsLayerAllowedInViewpoint reports whether layer is part of vp's primary viewpoint scope.
func IsLayerAllowedInViewpoint(vp ArchimateViewpoint, layer ArchimateLayer) bool {
	if vp == "" || vp == ViewpointNone || vp == ViewpointLayered {
		return true
	}
	for _, allowed := range ViewpointAllowedLayers(vp) {
		if allowed == layer {
			return true
		}
	}
	return false
}
