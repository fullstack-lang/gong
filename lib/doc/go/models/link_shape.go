package models

import (
	"log"
	"strings"

	gong "github.com/fullstack-lang/gong/go/models"
)

// LinkShape represent the UML LinkShape in any diagram
// uni-directional https://en.wikipedia.org/wiki/Association_(object-oriented_programming)
// More specificaly It is a 0..1 ---> 0..1
// swagger:model LinkShape
type LinkShape struct {
	Name string

	// for storing the reference as a renaming target for gopls
	// for instance 'ref_models.Astruct.Anarrayofb'
	//gong:meta
	IdentifierMeta any

	//gong:meta
	FieldTypeIdentifierMeta any

	// position of the field text relative to the
	// arrow end
	FieldOffsetX float64
	FieldOffsetY float64

	TargetMultiplicity MultiplicityType

	// position of the TargetMultiplicity text relative to the
	// arrow end
	TargetMultiplicityOffsetX float64
	TargetMultiplicityOffsetY float64

	SourceMultiplicity MultiplicityType

	// position of the SourceMultiplicity text relative to the
	// arrow end
	SourceMultiplicityOffsetX float64
	SourceMultiplicityOffsetY float64

	// for links with floating anchors
	// if link type is floating orthogonal ratio, from 0 to 1,
	// where the anchor starts on the edge (horizontal / vertical)
	// Vertice in the middle
	X                float64
	Y                float64
	StartOrientation OrientationType
	StartRatio       float64
	EndOrientation   OrientationType
	EndRatio         float64

	// in case StartOrientation is the same as EndOrientation,
	// there is a perpendicular line that reach the corner at
	// CornerOffsetRatio
	CornerOffsetRatio float64

	IsHidden bool
}

func (s *LinkShape) SetIsHidden(isHidden bool) {
	s.IsHidden = isHidden
}

func (s *LinkShape) GetIsHidden() bool {
	return s.IsHidden
}


func (classdiagram *Classdiagram) AddLinkShape(
	stage *Stage,
	gongStage *gong.Stage,
	gongStruct *gong.GongStruct,
	field gong.FieldInterface,
	gongStructShape *GongStructShape) {
	activeDiagram := classdiagram
	if activeDiagram == nil {
		diagramPackage := getTheDiagramPackage(stage)
		activeDiagram = diagramPackage.SelectedClassdiagram
	}

	switch realField := field.(type) {
	case *gong.PointerToGongStructField, *gong.SliceOfPointerToGongStructField:

		var targetStructName string
		var targetPkgName string
		var sourceMultiplicity MultiplicityType
		var targetMultiplicity MultiplicityType

		switch rf := realField.(type) {
		case *gong.PointerToGongStructField:
			targetStructName = rf.GongStruct.Name
			if rf.GongStruct.ModelPkg != nil && rf.GongStruct.ModelPkg.PkgGoName != "" {
				targetPkgName = rf.GongStruct.ModelPkg.PkgGoName
			}
			sourceMultiplicity = MANY
			targetMultiplicity = ZERO_ONE
		case *gong.SliceOfPointerToGongStructField:
			targetStructName = rf.GongStruct.Name
			if rf.GongStruct.ModelPkg != nil && rf.GongStruct.ModelPkg.PkgGoName != "" {
				targetPkgName = rf.GongStruct.ModelPkg.PkgGoName
			}
			sourceMultiplicity = MANY
			targetMultiplicity = MANY
		}
		targetSourceGongStructShape := false
		var targetGongStructShape *GongStructShape
		for _, _gongstructshape := range activeDiagram.GongStructShapes {
			pkg, name := IdentifierMetaToPackageAndGongStructName(_gongstructshape.IdentifierMeta)
			if (targetPkgName == "" || pkg == targetPkgName) && name == targetStructName && !targetSourceGongStructShape {
				targetSourceGongStructShape = true
				targetGongStructShape = _gongstructshape
			}
		}
		if !targetSourceGongStructShape {
			for _, _gongstructshape := range activeDiagram.GongStructShapes {
				if IdentifierMetaToGongStructName(_gongstructshape.IdentifierMeta) == targetStructName && !targetSourceGongStructShape {
					targetSourceGongStructShape = true
					targetGongStructShape = _gongstructshape
				}
			}
		}
		if !targetSourceGongStructShape {
			log.Panicf("GongStructShape %s of field not present ", targetStructName)
		}

		linkShape := new(LinkShape).Stage(stage)
		linkShape.Name = field.GetName()
		linkShape.SourceMultiplicity = sourceMultiplicity
		linkShape.TargetMultiplicity = targetMultiplicity

		if metaStr, ok := gongStructShape.IdentifierMeta.(string); ok {
			linkShape.IdentifierMeta = metaStr + "." + field.GetName()
		} else {
			fieldIdentifier := GongstructAndFieldnameToFieldIdentifier(gongStruct.Name, field.GetName())
			linkShape.IdentifierMeta = moveStructLiteralToType(fieldIdentifier)
		}
		linkShape.FieldTypeIdentifierMeta = targetGongStructShape.IdentifierMeta

		gongStructShape.LinkShapes = append(gongStructShape.LinkShapes, linkShape)

		linkShape.X = (gongStructShape.X+targetGongStructShape.X)/2.0 +
			gongStructShape.Width*1.5
		linkShape.Y = (gongStructShape.Y+targetGongStructShape.Y)/2.0 +
			gongStructShape.Height/2.0

		linkShape.StartOrientation = ORIENTATION_HORIZONTAL
		linkShape.StartRatio = 0.5
		linkShape.EndOrientation = ORIENTATION_HORIZONTAL
		linkShape.EndRatio = 0.5
		linkShape.CornerOffsetRatio = 1.38

	case *gong.GongInterfaceField:
		targetInterfaceName := realField.InterfaceName
		var targetPkgName string
		if realField.GongInterface != nil && realField.GongInterface.ModelPkg != nil && realField.GongInterface.ModelPkg.PkgGoName != "" {
			targetPkgName = realField.GongInterface.ModelPkg.PkgGoName
		}

		foundTarget, targetInterfaceShape := activeDiagram.HasGongInterfaceShapeWithPackage(targetPkgName, targetInterfaceName)
		if !foundTarget {
			foundTarget, targetInterfaceShape = activeDiagram.HasGongInterfaceShapeWithPackage("", targetInterfaceName)
		}
		if !foundTarget || targetInterfaceShape == nil {
			log.Panicf("GongInterfaceShape %s of field not present ", targetInterfaceName)
		}

		linkShape := new(LinkShape).Stage(stage)
		linkShape.Name = field.GetName()
		linkShape.SourceMultiplicity = MANY
		if realField.IsSlice {
			linkShape.TargetMultiplicity = MANY
		} else {
			linkShape.TargetMultiplicity = ZERO_ONE
		}

		if metaStr, ok := gongStructShape.IdentifierMeta.(string); ok {
			linkShape.IdentifierMeta = metaStr + "." + field.GetName()
		} else {
			fieldIdentifier := GongstructAndFieldnameToFieldIdentifier(gongStruct.Name, field.GetName())
			linkShape.IdentifierMeta = moveStructLiteralToType(fieldIdentifier)
		}
		linkShape.FieldTypeIdentifierMeta = targetInterfaceShape.IdentifierMeta

		gongStructShape.LinkShapes = append(gongStructShape.LinkShapes, linkShape)

		linkShape.X = (gongStructShape.X+targetInterfaceShape.X)/2.0 +
			gongStructShape.Width*1.5
		linkShape.Y = (gongStructShape.Y+targetInterfaceShape.Y)/2.0 +
			gongStructShape.Height/2.0

		linkShape.StartOrientation = ORIENTATION_HORIZONTAL
		linkShape.StartRatio = 0.5
		linkShape.EndOrientation = ORIENTATION_HORIZONTAL
		linkShape.EndRatio = 0.5
		linkShape.CornerOffsetRatio = 1.38
	}
}

// moveStructLiteralToType converts "Type.Field{}" to "Type{}.Field"
func moveStructLiteralToType(input string) string {

	// Find the last dot to separate type from field
	lastDotIndex := strings.LastIndex(input, ".")
	if lastDotIndex == -1 {
		// No dot found, return as is
		return input
	}

	// Split into type part and field part
	typePart := input[:lastDotIndex]    // Everything before the last dot
	fieldPart := input[lastDotIndex+1:] // Everything after the last dot

	// Rebuild as "Type{}.Field" and add quotes back
	return typePart + "{}." + fieldPart
}
