package models

import (
	"slices"

	gong "github.com/fullstack-lang/gong/go/models"
)

// ImplementsRelationKey uniquely identifies a UML realization link (GongStruct implements GongInterface)
// inside map_modelElement_shape without string key collisions.
type ImplementsRelationKey struct {
	GongStruct    *gong.GongStruct
	GongInterface *gong.GongInterface
}

// ImplementsLinkShape represents a dashed UML realization / implementation arrow
// from a concrete GongStructShape to a GongInterfaceShape.
// swagger:model ImplementsLinkShape
type ImplementsLinkShape struct {
	Name string

	// IdentifierMeta references the implementing GongStruct, e.g. ref_models.Movement{}
	//gong:meta
	IdentifierMeta any

	// InterfaceIdentifierMeta references the implemented GongInterface, e.g. new(ref_models.ArtElement)
	//gong:meta
	InterfaceIdentifierMeta any

	StartOrientation  OrientationType
	StartRatio        float64
	EndOrientation    OrientationType
	EndRatio          float64
	CornerOffsetRatio float64

	IsHidden bool
}

func (s *ImplementsLinkShape) SetIsHidden(isHidden bool) {
	s.IsHidden = isHidden
}

func (s *ImplementsLinkShape) GetIsHidden() bool {
	return s.IsHidden
}

func (classdiagram *Classdiagram) AddImplementsLinkShape(
	stage *Stage,
	gongStructShape *GongStructShape,
	gongInterfaceShape *GongInterfaceShape,
) *ImplementsLinkShape {
	if gongStructShape == nil || gongInterfaceShape == nil {
		return nil
	}
	structName := IdentifierMetaToGongStructName(gongStructShape.IdentifierMeta)
	ifaceName := GongInterfaceIdentifierMetaToInterfaceName(gongInterfaceShape.IdentifierMeta)

	implLink := new(ImplementsLinkShape).Stage(stage)
	implLink.Name = structName + " implements " + ifaceName
	implLink.IdentifierMeta = gongStructShape.IdentifierMeta
	implLink.InterfaceIdentifierMeta = gongInterfaceShape.IdentifierMeta
	implLink.StartOrientation = ORIENTATION_HORIZONTAL
	implLink.StartRatio = 0.5
	implLink.EndOrientation = ORIENTATION_HORIZONTAL
	implLink.EndRatio = 0.5
	implLink.CornerOffsetRatio = -0.38

	gongStructShape.ImplementsLinkShapes = append(gongStructShape.ImplementsLinkShapes, implLink)
	return implLink
}

func (classdiagram *Classdiagram) RemoveImplementsLinkShape(
	stage *Stage,
	implLink *ImplementsLinkShape,
	gongStructShape *GongStructShape,
) {
	if implLink == nil || gongStructShape == nil {
		return
	}
	idx := slices.Index(gongStructShape.ImplementsLinkShapes, implLink)
	if idx >= 0 {
		gongStructShape.ImplementsLinkShapes = slices.Delete(gongStructShape.ImplementsLinkShapes, idx, idx+1)
	}
	implLink.Unstage(stage)
}
