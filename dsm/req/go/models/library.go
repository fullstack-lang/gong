package models

type Library struct {
	//gong:text
	Name string

	//gong:text width:400 height:120
	Description string

	// OMG ReqIF THE-HEADER / REQ-IF-HEADER metadata
	Identifier   string
	Title        string
	Comment      string
	CreationTime string
	RepositoryID string
	ReqIFToolID  string
	ReqIFVersion string
	SourceToolID string

	LibraryAbstractFields
	AbstractTypeFields

	// Core ReqIF Content Collections
	SubLibraries        []*Library
	DatatypeDefinitions []*DatatypeDefinition
	SpecObjectTypes     []*SpecObjectType
	SpecificationTypes  []*SpecificationType
	SpecRelationTypes   []*SpecRelationType
	SpecObjects         []*SpecObject
	SpecRelations       []*SpecRelation
	Specifications      []*Specification
	Diagrams            []*DiagramReq

	// Mandatory DSM technical fields
	IsRootLibrary     bool
	objects           []AbstractType
	NbPixPerCharacter float64

	//gong:width 600 gong:height 300
	LogoSVGFile string

	// UX tree expansion state
	IsSubLibrariesNodeExpanded      bool
	SubLibrariesWhoseNodeIsExpanded []*Library

	IsSpecificationsNodeExpanded      bool
	SpecificationsWhoseNodeIsExpanded []*Specification

	IsSpecObjectsNodeExpanded      bool
	SpecObjectsWhoseNodeIsExpanded []*SpecObject

	IsSpecRelationsNodeExpanded      bool
	SpecRelationsWhoseNodeIsExpanded []*SpecRelation

	IsSpecTypesNodeExpanded       bool
	SpecObjectTypesNodeExpanded   []*SpecObjectType
	SpecificationTypesExpanded    []*SpecificationType
	SpecRelationTypesNodeExpanded []*SpecRelationType

	IsDatatypesNodeExpanded      bool
	DatatypesWhoseNodeIsExpanded []*DatatypeDefinition

	IsDiagramsNodeExpanded      bool
	DiagramsWhoseNodeIsExpanded []*DiagramReq
}

var _ AbstractType = (*Library)(nil)
