package models

// ArchimateLayer categorizes ArchiMate 3.2 elements into their canonical architecture layer.
type ArchimateLayer string

const (
	LayerStrategy       ArchimateLayer = "Strategy"
	LayerBusiness       ArchimateLayer = "Business"
	LayerApplication    ArchimateLayer = "Application"
	LayerTechnology     ArchimateLayer = "Technology"
	LayerPhysical       ArchimateLayer = "Physical"
	LayerMotivation     ArchimateLayer = "Motivation"
	LayerImplementation ArchimateLayer = "Implementation & Migration"
	LayerOther          ArchimateLayer = "Other"
)

// ElementType enumerates all 61 ArchiMate 3.2 element concepts across all layers.
type ElementType string

const (
	// Strategy Layer (4)
	ElementResource       ElementType = "Resource"
	ElementCapability     ElementType = "Capability"
	ElementValueStream    ElementType = "ValueStream"
	ElementCourseOfAction ElementType = "CourseOfAction"

	// Business Layer (13)
	ElementBusinessActor         ElementType = "BusinessActor"
	ElementBusinessRole          ElementType = "BusinessRole"
	ElementBusinessCollaboration ElementType = "BusinessCollaboration"
	ElementBusinessInterface     ElementType = "BusinessInterface"
	ElementBusinessProcess       ElementType = "BusinessProcess"
	ElementBusinessFunction      ElementType = "BusinessFunction"
	ElementBusinessInteraction   ElementType = "BusinessInteraction"
	ElementBusinessEvent         ElementType = "BusinessEvent"
	ElementBusinessService       ElementType = "BusinessService"
	ElementBusinessObject        ElementType = "BusinessObject"
	ElementContract              ElementType = "Contract"
	ElementRepresentation        ElementType = "Representation"
	ElementProduct               ElementType = "Product"

	// Application Layer (9)
	ElementApplicationComponent     ElementType = "ApplicationComponent"
	ElementApplicationCollaboration ElementType = "ApplicationCollaboration"
	ElementApplicationInterface     ElementType = "ApplicationInterface"
	ElementApplicationFunction      ElementType = "ApplicationFunction"
	ElementApplicationInteraction   ElementType = "ApplicationInteraction"
	ElementApplicationProcess       ElementType = "ApplicationProcess"
	ElementApplicationEvent         ElementType = "ApplicationEvent"
	ElementApplicationService       ElementType = "ApplicationService"
	ElementDataObject               ElementType = "DataObject"

	// Technology Layer (13)
	ElementNode                    ElementType = "Node"
	ElementDevice                  ElementType = "Device"
	ElementSystemSoftware          ElementType = "SystemSoftware"
	ElementTechnologyCollaboration ElementType = "TechnologyCollaboration"
	ElementTechnologyInterface     ElementType = "TechnologyInterface"
	ElementPath                    ElementType = "Path"
	ElementCommunicationNetwork    ElementType = "CommunicationNetwork"
	ElementTechnologyFunction      ElementType = "TechnologyFunction"
	ElementTechnologyProcess       ElementType = "TechnologyProcess"
	ElementTechnologyInteraction   ElementType = "TechnologyInteraction"
	ElementTechnologyEvent         ElementType = "TechnologyEvent"
	ElementTechnologyService       ElementType = "TechnologyService"
	ElementArtifact                ElementType = "Artifact"

	// Physical Layer (4)
	ElementEquipment           ElementType = "Equipment"
	ElementFacility            ElementType = "Facility"
	ElementDistributionNetwork ElementType = "DistributionNetwork"
	ElementMaterial            ElementType = "Material"

	// Motivation Layer (10)
	ElementStakeholder ElementType = "Stakeholder"
	ElementDriver      ElementType = "Driver"
	ElementAssessment  ElementType = "Assessment"
	ElementGoal        ElementType = "Goal"
	ElementOutcome     ElementType = "Outcome"
	ElementPrinciple   ElementType = "Principle"
	ElementRequirement ElementType = "Requirement"
	ElementConstraint  ElementType = "Constraint"
	ElementMeaning     ElementType = "Meaning"
	ElementValue       ElementType = "Value"

	// Implementation & Migration Layer (5)
	ElementWorkPackage         ElementType = "WorkPackage"
	ElementDeliverable         ElementType = "Deliverable"
	ElementImplementationEvent ElementType = "ImplementationEvent"
	ElementPlateau             ElementType = "Plateau"
	ElementGap                 ElementType = "Gap"

	// Other / Composite & Connectors (3)
	ElementLocation ElementType = "Location"
	ElementGrouping ElementType = "Grouping"
	ElementJunction ElementType = "Junction"
)

// JunctionType distinguishes AND and OR relationship junctions in ArchiMate 3.2.
type JunctionType string

const (
	JunctionAnd JunctionType = "and"
	JunctionOr  JunctionType = "or"
)

// RelationshipType enumerates all 11 ArchiMate 3.2 relationship concepts.
type RelationshipType string

const (
	RelComposition    RelationshipType = "Composition"
	RelAggregation    RelationshipType = "Aggregation"
	RelAssignment     RelationshipType = "Assignment"
	RelRealization    RelationshipType = "Realization"
	RelServing        RelationshipType = "Serving"
	RelAccess         RelationshipType = "Access"
	RelInfluence      RelationshipType = "Influence"
	RelTriggering     RelationshipType = "Triggering"
	RelFlow           RelationshipType = "Flow"
	RelSpecialization RelationshipType = "Specialization"
	RelAssociation    RelationshipType = "Association"
)

// AccessType specifies the directionality of an ArchiMate Access relationship.
type AccessType string

const (
	AccessWrite     AccessType = "Write"
	AccessRead      AccessType = "Read"
	AccessAccess    AccessType = "Access"
	AccessReadWrite AccessType = "ReadWrite"
)

// FolderType matches Archi's top-level and user folder taxonomy.
type FolderType string

const (
	FolderStrategy                FolderType = "strategy"
	FolderBusiness                FolderType = "business"
	FolderApplication             FolderType = "application"
	FolderTechnology              FolderType = "technology"
	FolderMotivation              FolderType = "motivation"
	FolderImplementationMigration FolderType = "implementation_migration"
	FolderOther                   FolderType = "other"
	FolderRelations               FolderType = "relations"
	FolderDiagrams                FolderType = "diagrams"
	FolderUser                    FolderType = "user"
)

// DiagramKind matches the three view model kinds in Archi.
type DiagramKind string

const (
	DiagramKindArchimate DiagramKind = "ArchimateDiagramModel"
	DiagramKindSketch    DiagramKind = "SketchModel"
	DiagramKindCanvas    DiagramKind = "CanvasModel"
)

// ArchimateViewpoint enumerates all 25 standard ArchiMate 3.2 viewpoints plus Total (unrestricted).
type ArchimateViewpoint string

const (
	ViewpointNone                       ArchimateViewpoint = "none"
	ViewpointOrganization               ArchimateViewpoint = "organization"
	ViewpointBusinessProcessCooperation ArchimateViewpoint = "business_process_cooperation"
	ViewpointProduct                    ArchimateViewpoint = "product"
	ViewpointApplicationCooperation     ArchimateViewpoint = "application_cooperation"
	ViewpointApplicationUsage           ArchimateViewpoint = "application_usage"
	ViewpointImplementationDeployment   ArchimateViewpoint = "implementation_deployment"
	ViewpointTechnology                 ArchimateViewpoint = "technology"
	ViewpointTechnologyUsage            ArchimateViewpoint = "technology_usage"
	ViewpointInformationStructure       ArchimateViewpoint = "information_structure"
	ViewpointServiceRealization         ArchimateViewpoint = "service_realization"
	ViewpointPhysical                   ArchimateViewpoint = "physical"
	ViewpointLayered                    ArchimateViewpoint = "layered"
	ViewpointStakeholder                ArchimateViewpoint = "stakeholder"
	ViewpointGoalRealization            ArchimateViewpoint = "goal_realization"
	ViewpointRequirementsRealization    ArchimateViewpoint = "requirements_realization"
	ViewpointMotivation                 ArchimateViewpoint = "motivation"
	ViewpointStrategy                   ArchimateViewpoint = "strategy"
	ViewpointCapability                 ArchimateViewpoint = "capability"
	ViewpointOutcomeRealization         ArchimateViewpoint = "outcome_realization"
	ViewpointResource                   ArchimateViewpoint = "resource"
	ViewpointValueStream                ArchimateViewpoint = "value_stream"
	ViewpointProject                    ArchimateViewpoint = "project"
	ViewpointMigration                  ArchimateViewpoint = "migration"
	ViewpointImplementationMigration    ArchimateViewpoint = "implementation_migration"
)

// VisualNoteKind distinguishes non-element visual annotations across ArchiMate, Sketch, and Canvas views.
type VisualNoteKind string

const (
	VisualKindNote         VisualNoteKind = "Note"
	VisualKindDiagramRef   VisualNoteKind = "DiagramReference"
	VisualKindSketchSticky VisualNoteKind = "SketchSticky"
	VisualKindSketchActor  VisualNoteKind = "SketchActor"
	VisualKindCanvasSticky VisualNoteKind = "CanvasSticky"
	VisualKindCanvasImage  VisualNoteKind = "CanvasImage"
)
