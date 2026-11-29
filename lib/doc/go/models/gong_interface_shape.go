package models

import (
	"math/rand"

	svg_models "github.com/fullstack-lang/gong/lib/svg/go/models"
)

const GongInterfaceShapeDefaultWidth = 240.0
const GongInterfaceShapeDefaultHeight = 63.0

// GongInterfaceShape represents a UML «interface» box on a Classdiagram.
// swagger:model GongInterfaceShape
type GongInterfaceShape struct {
	Name string

	svg_models.RectShape

	//gong:meta
	IdentifierMeta any

	GongInterfaceMethodShapes []*GongInterfaceMethodShape

	IsExpanded bool
}

func GongInterfaceIdentifierMetaToInterfaceName(identifierMeta any) string {
	return GongEnumIdentifierMetaToGongEnumName(identifierMeta)
}

func (classdiagram *Classdiagram) HasGongInterfaceShapeWithPackage(pkgName, interfaceName string) (found bool, shape *GongInterfaceShape) {
	for _, s := range classdiagram.GongInterfaceShapes {
		pkg, name := IdentifierMetaToPackageAndGongStructName(s.IdentifierMeta)
		if (pkgName == "" || pkg == pkgName) && name == interfaceName && !found {
			found = true
			shape = s
		}
	}
	return
}

func (classdiagram *Classdiagram) AddGongInterfaceShapeWithPackage(stage *Stage, diagramPackage *DiagramPackage, pkgName string, interfaceName string) {
	if pkgName == "" {
		pkgName = "models"
	}
	var ifaceShape GongInterfaceShape
	ifaceShape.Name = classdiagram.Name + "-" + interfaceName
	ifaceShape.IdentifierMeta = "new(" + GongStructNameToIdentifierWithPackage(pkgName, interfaceName) + ")"
	ifaceShape.Width = GongInterfaceShapeDefaultWidth
	ifaceShape.Height = GongInterfaceShapeDefaultHeight

	ifaceShape.Stage(stage)

	ifaceShape.X = float64(int(rand.Float32()*100) + 10)
	ifaceShape.Y = float64(int(rand.Float32()*100) + 10)

	classdiagram.GongInterfaceShapes = append(classdiagram.GongInterfaceShapes, &ifaceShape)
}

func (classdiagram *Classdiagram) RemoveGongInterfaceShapeWithPackage(stage *Stage, pkgName, interfaceName string) {
	found, ifaceShape := classdiagram.HasGongInterfaceShapeWithPackage(pkgName, interfaceName)
	if !found {
		for _, s := range classdiagram.GongInterfaceShapes {
			if IdentifierToGongStructName(GongInterfaceIdentifierMetaToInterfaceName(s.IdentifierMeta)) == interfaceName {
				found = true
				ifaceShape = s
				break
			}
		}
	}
	if ifaceShape == nil {
		return
	}

	targetPkg, targetName := IdentifierMetaToPackageAndGongStructName(ifaceShape.IdentifierMeta)

	classdiagram.GongInterfaceShapes = remove(classdiagram.GongInterfaceShapes, ifaceShape)
	ifaceShape.Unstage(stage)

	for _, methodShape := range ifaceShape.GongInterfaceMethodShapes {
		methodShape.Unstage(stage)
	}

	// Remove any association LinkShapes and ImplementsLinkShapes pointing to this interface
	for _, fromStructShape := range classdiagram.GongStructShapes {
		keptLinks := make([]*LinkShape, 0, len(fromStructShape.LinkShapes))
		for _, linkShape := range fromStructShape.LinkShapes {
			linkPkg, linkTarget := IdentifierMetaToPackageAndGongStructName(linkShape.FieldTypeIdentifierMeta)
			if linkTarget == targetName && (targetPkg == linkPkg || targetPkg == "" || linkPkg == "") {
				linkShape.Unstage(stage)
			} else {
				keptLinks = append(keptLinks, linkShape)
			}
		}
		fromStructShape.LinkShapes = keptLinks

		keptImplLinks := make([]*ImplementsLinkShape, 0, len(fromStructShape.ImplementsLinkShapes))
		for _, implLink := range fromStructShape.ImplementsLinkShapes {
			linkPkg, linkTarget := IdentifierMetaToPackageAndGongStructName(implLink.InterfaceIdentifierMeta)
			if linkTarget == targetName && (targetPkg == linkPkg || targetPkg == "" || linkPkg == "") {
				implLink.Unstage(stage)
			} else {
				keptImplLinks = append(keptImplLinks, implLink)
			}
		}
		fromStructShape.ImplementsLinkShapes = keptImplLinks
	}

	// Remove documentation note links pointing to this interface
	fieldName := GongGetAssociationName[GongNoteShape]().GongNoteLinkShapes[0].Name
	map_NoteShapeLink_NodeShape := stage.GetSliceOfPointersReverseMap[GongNoteShape, GongNoteLinkShape](fieldName)
	for noteShapeLink := range *stage.GetInstancesSet[*GongNoteLinkShape]() {
		if noteShapeLink.Name == interfaceName {
			noteShapes := map_NoteShapeLink_NodeShape[noteShapeLink]
			if len(noteShapes) > 0 {
				noteShapes[0].GongNoteLinkShapes = remove(noteShapes[0].GongNoteLinkShapes, noteShapeLink)
			}
			noteShapeLink.Unstage(stage)
		}
	}
}
