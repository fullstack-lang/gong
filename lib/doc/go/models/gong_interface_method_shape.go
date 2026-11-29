package models

import (
	"slices"

	gong "github.com/fullstack-lang/gong/go/models"
)

type GongInterfaceMethodShape struct {
	Name      string
	Signature string
	IsHidden  bool
}

func (s *GongInterfaceMethodShape) SetIsHidden(isHidden bool) {
	s.IsHidden = isHidden
}

func (s *GongInterfaceMethodShape) GetIsHidden() bool {
	return s.IsHidden
}

func (classdiagram *Classdiagram) AddGongInterfaceMethodShapeToDiagram(
	stage *Stage,
	gongInterfaceShape *GongInterfaceShape,
	gongInterface *gong.GongInterface,
	method *gong.GongInterfaceMethod,
) {
	gongInterfaceShape.Height = gongInterfaceShape.Height + HeightBetween2AttributeShapes

	sig := method.Signature
	if sig == "" {
		sig = method.Name + "()"
	}
	methodShape := (&GongInterfaceMethodShape{
		Name:      method.Name,
		Signature: sig,
	}).Stage(stage)

	mapRank := make(map[string]int, len(gongInterface.GongInterfaceMethods))
	for idx, m := range gongInterface.GongInterfaceMethods {
		mapRank[m.Name] = idx
	}
	targetRank := mapRank[method.Name]

	insertionIndex := 0
	for idx, existing := range gongInterfaceShape.GongInterfaceMethodShapes {
		if targetRank > mapRank[existing.Name] {
			insertionIndex = idx + 1
		}
	}

	if insertionIndex == len(gongInterfaceShape.GongInterfaceMethodShapes) {
		gongInterfaceShape.GongInterfaceMethodShapes = append(gongInterfaceShape.GongInterfaceMethodShapes, methodShape)
	} else {
		gongInterfaceShape.GongInterfaceMethodShapes = append(
			gongInterfaceShape.GongInterfaceMethodShapes[:insertionIndex+1],
			gongInterfaceShape.GongInterfaceMethodShapes[insertionIndex:]...,
		)
		gongInterfaceShape.GongInterfaceMethodShapes[insertionIndex] = methodShape
	}
}

func (classdiagram *Classdiagram) RemoveGongInterfaceMethodShapeFromDiagram(
	stage *Stage,
	gongInterfaceShape *GongInterfaceShape,
	method *gong.GongInterfaceMethod,
) {
	var found *GongInterfaceMethodShape
	for _, ms := range gongInterfaceShape.GongInterfaceMethodShapes {
		if ms.Name == method.Name {
			found = ms
			break
		}
	}
	if found != nil {
		idx := slices.Index(gongInterfaceShape.GongInterfaceMethodShapes, found)
		gongInterfaceShape.GongInterfaceMethodShapes = slices.Delete(gongInterfaceShape.GongInterfaceMethodShapes, idx, idx+1)
		gongInterfaceShape.Height = gongInterfaceShape.Height - HeightBetween2AttributeShapes
		found.Unstage(stage)
	}
}
