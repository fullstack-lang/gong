package models

import (
	"log"
	"slices"
	"strings"

	gong "github.com/fullstack-lang/gong/go/models"
)

type ModelElement any

type Shape any

func (stager *Stager) compute_map_modelElement_shape(
	classdiagram *Classdiagram,
	gongStage *gong.Stage) (
	map_ModelElement_Shape map[ModelElement]Shape) {
	map_ModelElement_Shape = make(map[ModelElement]Shape)

	var rootPkgPath string
	for _, imp := range stager.stage.MetaPackageImports {
		if imp.Alias == "ref_models" {
			rootPkgPath = strings.Trim(imp.Path, "\"")
			break
		}
	}

	map_Pkg_StructName_GongStruct := make(map[string]*gong.GongStruct)
	for gongStruct := range *stager.gongStage.GetInstancesSet[*gong.GongStruct]() {
		pkgName := "models"
		if gongStruct.ModelPkg != nil && gongStruct.ModelPkg.PkgGoName != "" {
			pkgName = gongStruct.ModelPkg.PkgGoName
		}
		isRoot := gongStruct.ModelPkg != nil && rootPkgPath != "" && gongStruct.ModelPkg.PkgPath == rootPkgPath
		if _, exists := map_Pkg_StructName_GongStruct[pkgName+"."+gongStruct.Name]; !exists || isRoot {
			map_Pkg_StructName_GongStruct[pkgName+"."+gongStruct.Name] = gongStruct
		}
		if len(stager.stage.MetaPackageImports) > 0 && gongStruct.ModelPkg != nil {
			for _, imp := range stager.stage.MetaPackageImports {
				cleanPath := strings.Trim(imp.Path, "\"")
				if cleanPath == gongStruct.ModelPkg.PkgPath {
					aliasPkg := strings.TrimPrefix(imp.Alias, "ref_")
					map_Pkg_StructName_GongStruct[aliasPkg+"."+gongStruct.Name] = gongStruct
				}
			}
		}
		if _, exists := map_Pkg_StructName_GongStruct[gongStruct.Name]; !exists || isRoot {
			map_Pkg_StructName_GongStruct[gongStruct.Name] = gongStruct
		}
	}

	map_Pkg_InterfaceName_GongInterface := make(map[string]*gong.GongInterface)
	for gongInterface := range *stager.gongStage.GetInstancesSet[*gong.GongInterface]() {
		pkgName := "models"
		if gongInterface.ModelPkg != nil && gongInterface.ModelPkg.PkgGoName != "" {
			pkgName = gongInterface.ModelPkg.PkgGoName
		}
		isRoot := gongInterface.ModelPkg != nil && rootPkgPath != "" && gongInterface.ModelPkg.PkgPath == rootPkgPath
		if _, exists := map_Pkg_InterfaceName_GongInterface[pkgName+"."+gongInterface.Name]; !exists || isRoot {
			map_Pkg_InterfaceName_GongInterface[pkgName+"."+gongInterface.Name] = gongInterface
		}
		if len(stager.stage.MetaPackageImports) > 0 && gongInterface.ModelPkg != nil {
			for _, imp := range stager.stage.MetaPackageImports {
				cleanPath := strings.Trim(imp.Path, "\"")
				if cleanPath == gongInterface.ModelPkg.PkgPath {
					aliasPkg := strings.TrimPrefix(imp.Alias, "ref_")
					map_Pkg_InterfaceName_GongInterface[aliasPkg+"."+gongInterface.Name] = gongInterface
				}
			}
		}
		if _, exists := map_Pkg_InterfaceName_GongInterface[gongInterface.Name]; !exists || isRoot {
			map_Pkg_InterfaceName_GongInterface[gongInterface.Name] = gongInterface
		}
	}

	validGongInterfaceShapes := make([]*GongInterfaceShape, 0, len(classdiagram.GongInterfaceShapes))
	for _, gongInterfaceShape := range classdiagram.GongInterfaceShapes {
		pkgName, ifaceName := IdentifierMetaToPackageAndGongStructName(gongInterfaceShape.IdentifierMeta)
		gongInterface, ok := map_Pkg_InterfaceName_GongInterface[pkgName+"."+ifaceName]
		if !ok {
			gongInterface, ok = map_Pkg_InterfaceName_GongInterface[ifaceName]
		}
		if !ok {
			log.Println("Diagram", classdiagram.GetName(), "has an interface shape named", ifaceName, "but no gonginterface exists. Removing it.")
			gongInterfaceShape.Unstage(stager.stage)
			continue
		}
		validGongInterfaceShapes = append(validGongInterfaceShapes, gongInterfaceShape)
		map_ModelElement_Shape[gongInterface] = gongInterfaceShape

		validMethodShapes := make([]*GongInterfaceMethodShape, 0, len(gongInterfaceShape.GongInterfaceMethodShapes))
		for _, methodShape := range gongInterfaceShape.GongInterfaceMethodShapes {
			var methodFound bool
			for _, method := range gongInterface.GongInterfaceMethods {
				if method.Name == methodShape.Name {
					map_ModelElement_Shape[method] = methodShape
					methodFound = true
					break
				}
			}
			if !methodFound {
				methodShape.Unstage(stager.stage)
			} else {
				validMethodShapes = append(validMethodShapes, methodShape)
			}
		}
		gongInterfaceShape.GongInterfaceMethodShapes = validMethodShapes
	}
	classdiagram.GongInterfaceShapes = validGongInterfaceShapes

	//
	// Filter valid GongStructShapes (Fix for missing Structs)
	//
	validGongStructShapes := make([]*GongStructShape, 0)
	for _, gongStructShape := range classdiagram.GongStructShapes {

		pkgName, gongStructName := IdentifierMetaToPackageAndGongStructName(gongStructShape.IdentifierMeta)
		gongStruct, ok := map_Pkg_StructName_GongStruct[pkgName+"."+gongStructName]
		if !ok {
			gongStruct, ok = map_Pkg_StructName_GongStruct[gongStructName]
		}

		if !ok {
			log.Panicln("Diagram", classdiagram.GetName(), "has a shape named", gongStructName, "but no gongstruct exists. Removing it.")
			gongStructShape.Unstage(stager.stage)
			continue
		}

		validGongStructShapes = append(validGongStructShapes, gongStructShape)
		map_ModelElement_Shape[gongStruct] = gongStructShape

		//
		// Filter valid AttributeShapes (Fix for missing Fields)
		//
		validAttributeShapes := make([]*AttributeShape, 0)
		for _, fieldShape := range gongStructShape.AttributeShapes {
			fieldShapeName := IdentifierMetaToFieldName(fieldShape.IdentifierMeta)

			var fieldFound bool
			for _, field := range gongStruct.Fields {
				if field.GetName() == fieldShapeName {
					switch field.(type) {
					case *gong.GongBasicField, *gong.GongTimeField:
						map_ModelElement_Shape[field] = fieldShape
						fieldFound = true
					}
				}
			}
			if !fieldFound {
				log.Println("Diagram", classdiagram.GetName(), "has a shape named", fieldShapeName, "but no gongstruct field exists. Removing it.")
				fieldShape.Unstage(stager.stage)
			} else {
				validAttributeShapes = append(validAttributeShapes, fieldShape)
			}
		}
		gongStructShape.AttributeShapes = validAttributeShapes

		//
		// Filter valid LinkShapes (Fix for missing Pointers and Interfaces)
		//
		validLinkShapes := make([]*LinkShape, 0)
		for _, linkShape := range gongStructShape.LinkShapes {
			linkShapeName := IdentifierMetaToFieldName(linkShape.IdentifierMeta)
			var linkFound bool

			for _, link := range gongStruct.SliceOfPointerToGongStructFields {
				if link.GetName() == linkShapeName {
					map_ModelElement_Shape[link] = linkShape
					linkFound = true
				}
			}

			for _, link := range gongStruct.PointerToGongStructFields {
				if link.GetName() == linkShapeName {
					map_ModelElement_Shape[link] = linkShape
					linkFound = true
				}
			}

			for _, link := range gongStruct.GongInterfaceFields {
				if link.GetName() == linkShapeName {
					map_ModelElement_Shape[link] = linkShape
					linkFound = true
				}
			}

			if !linkFound {
				log.Println("Diagram", classdiagram.GetName(), "has a link shape named", linkShapeName, "but no gongstruct link exists. Removing it.")
				linkShape.Unstage(stager.stage)
			} else {
				validLinkShapes = append(validLinkShapes, linkShape)
			}
		}
		gongStructShape.LinkShapes = validLinkShapes

		//
		// Filter valid ImplementsLinkShapes
		//
		validImplementsLinks := make([]*ImplementsLinkShape, 0, len(gongStructShape.ImplementsLinkShapes))
		for _, implLink := range gongStructShape.ImplementsLinkShapes {
			ifacePkg, ifaceName := IdentifierMetaToPackageAndGongStructName(implLink.InterfaceIdentifierMeta)
			gongInterface, ok := map_Pkg_InterfaceName_GongInterface[ifacePkg+"."+ifaceName]
			if !ok {
				gongInterface, ok = map_Pkg_InterfaceName_GongInterface[ifaceName]
			}
			_, ifaceInDiagram := map_ModelElement_Shape[gongInterface]
			if !ok || !ifaceInDiagram || !slices.Contains(gongInterface.ImplementingGongStructs, gongStruct) {
				implLink.Unstage(stager.stage)
			} else {
				map_ModelElement_Shape[ImplementsRelationKey{
					GongStruct:    gongStruct,
					GongInterface: gongInterface,
				}] = implLink
				validImplementsLinks = append(validImplementsLinks, implLink)
			}
		}
		gongStructShape.ImplementsLinkShapes = validImplementsLinks
	}
	// Update the diagram with only valid structs
	classdiagram.GongStructShapes = validGongStructShapes

	gongEnumSet := gongStage.GetInstancesMapByName[*gong.GongEnum]()
	for _, gongEnumShape := range classdiagram.GongEnumShapes {

		gongEnumName := GongEnumIdentifierMetaToGongEnumName(gongEnumShape.IdentifierMeta)
		gongEnum, ok := gongEnumSet[gongEnumName]
		if !ok {
			log.Println("unkown element", gongEnumName)
			continue
		}

		map_ModelElement_Shape[gongEnum] = gongEnumShape

		for _, gongEnumValueShape := range gongEnumShape.GongEnumValueShapes {
			valueShapeName := GongEnumValueShapeIdentifierMetaToValueName(gongEnumValueShape.IdentifierMeta)

			for _, value := range gongEnum.GongEnumValues {
				if value.GetName() == valueShapeName {
					map_ModelElement_Shape[value] = gongEnumValueShape
				}
			}
		}
	}

	gongNoteSet := gongStage.GetInstancesMapByName[*gong.GongNote]()
	for _, gongNoteShape := range classdiagram.GongNoteShapes {

		gongNoteName := IdentifierToGongStructName(gongNoteShape.Identifier)
		gongNote, ok := gongNoteSet[gongNoteName]
		if !ok {
			log.Println("unkown element", gongNoteShape.Identifier)
			continue
		}

		map_ModelElement_Shape[gongNote] = gongNoteShape

		for _, noteLinkShape := range gongNoteShape.GongNoteLinkShapes {

			switch noteLinkShape.Type {
			case NOTE_SHAPE_LINK_TO_GONG_STRUCT_OR_ENUM_SHAPE:
				nodeLinkShapeTarget := IdentifierToGongStructName(noteLinkShape.Identifier)
				for _, link := range gongNote.Links {
					if link.GetName() == nodeLinkShapeTarget {
						map_ModelElement_Shape[link] = noteLinkShape
					}
				}
			case NOTE_SHAPE_LINK_TO_GONG_FIELD:
				receiver, fieldName := IdentifierToReceiverAndFieldName(noteLinkShape.Identifier)
				for _, link := range gongNote.Links {
					if link.GetName() == fieldName && link.Recv == receiver {
						map_ModelElement_Shape[link] = noteLinkShape
					}
				}

			}
		}
	}
	return
}
