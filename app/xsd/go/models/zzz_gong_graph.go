// generated code - do not edit
package models

import (
	"fmt"
	"slices"
)

// IsStaged is the Stage method checking if a gongstruct instance is staged.
func (stage *Stage) IsStaged(instance GongstructIF) (ok bool) {
	if instance != nil {
		return instance.GongIsStaged(stage)
	}
	return false
}

// insertion point for stage per struct
func (all *All) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Alls[all]
	return ok
}

func (annotation *Annotation) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Annotations[annotation]
	return ok
}

func (attribute *Attribute) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Attributes[attribute]
	return ok
}

func (attributegroup *AttributeGroup) GongIsStaged(stage *Stage) bool {
	_, ok := stage.AttributeGroups[attributegroup]
	return ok
}

func (choice *Choice) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Choices[choice]
	return ok
}

func (complexcontent *ComplexContent) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ComplexContents[complexcontent]
	return ok
}

func (complextype *ComplexType) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ComplexTypes[complextype]
	return ok
}

func (documentation *Documentation) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Documentations[documentation]
	return ok
}

func (element *Element) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Elements[element]
	return ok
}

func (enumeration *Enumeration) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Enumerations[enumeration]
	return ok
}

func (extension *Extension) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Extensions[extension]
	return ok
}

func (fieldxpath *FieldXPath) GongIsStaged(stage *Stage) bool {
	_, ok := stage.FieldXPaths[fieldxpath]
	return ok
}

func (fractiondigit *FractionDigit) GongIsStaged(stage *Stage) bool {
	_, ok := stage.FractionDigits[fractiondigit]
	return ok
}

func (group *Group) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Groups[group]
	return ok
}

func (key *Key) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Keys[key]
	return ok
}

func (keyref *KeyRef) GongIsStaged(stage *Stage) bool {
	_, ok := stage.KeyRefs[keyref]
	return ok
}

func (length *Length) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Lengths[length]
	return ok
}

func (list *List) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Lists[list]
	return ok
}

func (maxexclusive *MaxExclusive) GongIsStaged(stage *Stage) bool {
	_, ok := stage.MaxExclusives[maxexclusive]
	return ok
}

func (maxinclusive *MaxInclusive) GongIsStaged(stage *Stage) bool {
	_, ok := stage.MaxInclusives[maxinclusive]
	return ok
}

func (maxlength *MaxLength) GongIsStaged(stage *Stage) bool {
	_, ok := stage.MaxLengths[maxlength]
	return ok
}

func (minexclusive *MinExclusive) GongIsStaged(stage *Stage) bool {
	_, ok := stage.MinExclusives[minexclusive]
	return ok
}

func (mininclusive *MinInclusive) GongIsStaged(stage *Stage) bool {
	_, ok := stage.MinInclusives[mininclusive]
	return ok
}

func (minlength *MinLength) GongIsStaged(stage *Stage) bool {
	_, ok := stage.MinLengths[minlength]
	return ok
}

func (pattern *Pattern) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Patterns[pattern]
	return ok
}

func (restriction *Restriction) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Restrictions[restriction]
	return ok
}

func (schema *Schema) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Schemas[schema]
	return ok
}

func (selector *Selector) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Selectors[selector]
	return ok
}

func (sequence *Sequence) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Sequences[sequence]
	return ok
}

func (simplecontent *SimpleContent) GongIsStaged(stage *Stage) bool {
	_, ok := stage.SimpleContents[simplecontent]
	return ok
}

func (simpletype *SimpleType) GongIsStaged(stage *Stage) bool {
	_, ok := stage.SimpleTypes[simpletype]
	return ok
}

func (totaldigit *TotalDigit) GongIsStaged(stage *Stage) bool {
	_, ok := stage.TotalDigits[totaldigit]
	return ok
}

func (union *Union) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Unions[union]
	return ok
}

func (unique *Unique) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Uniques[unique]
	return ok
}

func (whitespace *WhiteSpace) GongIsStaged(stage *Stage) bool {
	_, ok := stage.WhiteSpaces[whitespace]
	return ok
}

func (xsdimport *XSDImport) GongIsStaged(stage *Stage) bool {
	_, ok := stage.XSDImports[xsdimport]
	return ok
}

func (xsdinclude *XSDInclude) GongIsStaged(stage *Stage) bool {
	_, ok := stage.XSDIncludes[xsdinclude]
	return ok
}

// StageBranch is the Stage method that stages instance and applies StageBranch recursively.
func (stage *Stage) StageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongStageBranch(stage)
	}
}

// insertion point for stage branch per struct
func (all *All) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(all) {
		return
	}

	all.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if all.Annotation != nil {
		stage.StageBranch(all.Annotation)
	}
	if __inst__, ok := GongUnwrapInterface(all.Parent); ok {
		stage.StageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range all.Sequences {
		stage.StageBranch(_sequence)
	}
	for _, _all := range all.Alls {
		stage.StageBranch(_all)
	}
	for _, _choice := range all.Choices {
		stage.StageBranch(_choice)
	}
	for _, _group := range all.Groups {
		stage.StageBranch(_group)
	}
	for _, _element := range all.Elements {
		stage.StageBranch(_element)
	}
	for _, __raw__ := range all.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.StageBranch(__inst__)
		}
	}

}

func (annotation *Annotation) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(annotation) {
		return
	}

	annotation.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _documentation := range annotation.Documentations {
		stage.StageBranch(_documentation)
	}

}

func (attribute *Attribute) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(attribute) {
		return
	}

	attribute.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if attribute.Annotation != nil {
		stage.StageBranch(attribute.Annotation)
	}
	if attribute.InnerSimpleType != nil {
		stage.StageBranch(attribute.InnerSimpleType)
	}
	if __inst__, ok := GongUnwrapInterface(attribute.Parent); ok {
		stage.StageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, __raw__ := range attribute.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.StageBranch(__inst__)
		}
	}

}

func (attributegroup *AttributeGroup) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(attributegroup) {
		return
	}

	attributegroup.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if attributegroup.Annotation != nil {
		stage.StageBranch(attributegroup.Annotation)
	}
	if __inst__, ok := GongUnwrapInterface(attributegroup.Parent); ok {
		stage.StageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributegroup := range attributegroup.AttributeGroups {
		stage.StageBranch(_attributegroup)
	}
	for _, _attribute := range attributegroup.Attributes {
		stage.StageBranch(_attribute)
	}
	for _, __raw__ := range attributegroup.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.StageBranch(__inst__)
		}
	}

}

func (choice *Choice) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(choice) {
		return
	}

	choice.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if choice.Annotation != nil {
		stage.StageBranch(choice.Annotation)
	}
	if __inst__, ok := GongUnwrapInterface(choice.Parent); ok {
		stage.StageBranch(__inst__)
	}
	if __inst__, ok := GongUnwrapInterface(choice.OuterParticle); ok {
		stage.StageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range choice.Sequences {
		stage.StageBranch(_sequence)
	}
	for _, _all := range choice.Alls {
		stage.StageBranch(_all)
	}
	for _, _choice := range choice.Choices {
		stage.StageBranch(_choice)
	}
	for _, _group := range choice.Groups {
		stage.StageBranch(_group)
	}
	for _, _element := range choice.Elements {
		stage.StageBranch(_element)
	}
	for _, __raw__ := range choice.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.StageBranch(__inst__)
		}
	}

}

func (complexcontent *ComplexContent) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(complexcontent) {
		return
	}

	complexcontent.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if complexcontent.Annotation != nil {
		stage.StageBranch(complexcontent.Annotation)
	}
	if complexcontent.Extension != nil {
		stage.StageBranch(complexcontent.Extension)
	}
	if complexcontent.Restriction != nil {
		stage.StageBranch(complexcontent.Restriction)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (complextype *ComplexType) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(complextype) {
		return
	}

	complextype.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if complextype.OuterElement != nil {
		stage.StageBranch(complextype.OuterElement)
	}
	if complextype.Annotation != nil {
		stage.StageBranch(complextype.Annotation)
	}
	if __inst__, ok := GongUnwrapInterface(complextype.Parent); ok {
		stage.StageBranch(__inst__)
	}
	if complextype.Extension != nil {
		stage.StageBranch(complextype.Extension)
	}
	if complextype.SimpleContent != nil {
		stage.StageBranch(complextype.SimpleContent)
	}
	if complextype.ComplexContent != nil {
		stage.StageBranch(complextype.ComplexContent)
	}
	if __inst__, ok := GongUnwrapInterface(complextype.OuterParticle); ok {
		stage.StageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range complextype.Sequences {
		stage.StageBranch(_sequence)
	}
	for _, _all := range complextype.Alls {
		stage.StageBranch(_all)
	}
	for _, _choice := range complextype.Choices {
		stage.StageBranch(_choice)
	}
	for _, _group := range complextype.Groups {
		stage.StageBranch(_group)
	}
	for _, _element := range complextype.Elements {
		stage.StageBranch(_element)
	}
	for _, __raw__ := range complextype.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.StageBranch(__inst__)
		}
	}
	for _, _attribute := range complextype.Attributes {
		stage.StageBranch(_attribute)
	}
	for _, _attributegroup := range complextype.AttributeGroups {
		stage.StageBranch(_attributegroup)
	}

}

func (documentation *Documentation) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(documentation) {
		return
	}

	documentation.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (element *Element) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(element) {
		return
	}

	element.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if __inst__, ok := GongUnwrapInterface(element.Parent); ok {
		stage.StageBranch(__inst__)
	}
	if element.Annotation != nil {
		stage.StageBranch(element.Annotation)
	}
	if element.SimpleType != nil {
		stage.StageBranch(element.SimpleType)
	}
	if element.ComplexType != nil {
		stage.StageBranch(element.ComplexType)
	}
	if __inst__, ok := GongUnwrapInterface(element.OuterParticle); ok {
		stage.StageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, __raw__ := range element.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.StageBranch(__inst__)
		}
	}
	for _, _group := range element.Groups {
		stage.StageBranch(_group)
	}
	for _, _key := range element.Keys {
		stage.StageBranch(_key)
	}
	for _, _unique := range element.Uniques {
		stage.StageBranch(_unique)
	}
	for _, _keyref := range element.KeyRefs {
		stage.StageBranch(_keyref)
	}

}

func (enumeration *Enumeration) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(enumeration) {
		return
	}

	enumeration.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if enumeration.Annotation != nil {
		stage.StageBranch(enumeration.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (extension *Extension) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(extension) {
		return
	}

	extension.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if __inst__, ok := GongUnwrapInterface(extension.Parent); ok {
		stage.StageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range extension.Sequences {
		stage.StageBranch(_sequence)
	}
	for _, _all := range extension.Alls {
		stage.StageBranch(_all)
	}
	for _, _choice := range extension.Choices {
		stage.StageBranch(_choice)
	}
	for _, _group := range extension.Groups {
		stage.StageBranch(_group)
	}
	for _, _element := range extension.Elements {
		stage.StageBranch(_element)
	}
	for _, __raw__ := range extension.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.StageBranch(__inst__)
		}
	}
	for _, _attribute := range extension.Attributes {
		stage.StageBranch(_attribute)
	}
	for _, _attributegroup := range extension.AttributeGroups {
		stage.StageBranch(_attributegroup)
	}

}

func (fieldxpath *FieldXPath) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(fieldxpath) {
		return
	}

	fieldxpath.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (fractiondigit *FractionDigit) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(fractiondigit) {
		return
	}

	fractiondigit.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if fractiondigit.Annotation != nil {
		stage.StageBranch(fractiondigit.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (group *Group) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(group) {
		return
	}

	group.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if group.Annotation != nil {
		stage.StageBranch(group.Annotation)
	}
	if group.OuterElement != nil {
		stage.StageBranch(group.OuterElement)
	}
	if __inst__, ok := GongUnwrapInterface(group.Parent); ok {
		stage.StageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range group.Sequences {
		stage.StageBranch(_sequence)
	}
	for _, _all := range group.Alls {
		stage.StageBranch(_all)
	}
	for _, _choice := range group.Choices {
		stage.StageBranch(_choice)
	}
	for _, _group := range group.Groups {
		stage.StageBranch(_group)
	}
	for _, _element := range group.Elements {
		stage.StageBranch(_element)
	}
	for _, __raw__ := range group.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.StageBranch(__inst__)
		}
	}

}

func (key *Key) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(key) {
		return
	}

	key.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if key.Annotation != nil {
		stage.StageBranch(key.Annotation)
	}
	if key.Selector != nil {
		stage.StageBranch(key.Selector)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _fieldxpath := range key.Fields {
		stage.StageBranch(_fieldxpath)
	}

}

func (keyref *KeyRef) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(keyref) {
		return
	}

	keyref.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if keyref.Annotation != nil {
		stage.StageBranch(keyref.Annotation)
	}
	if keyref.Selector != nil {
		stage.StageBranch(keyref.Selector)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _fieldxpath := range keyref.Fields {
		stage.StageBranch(_fieldxpath)
	}

}

func (length *Length) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(length) {
		return
	}

	length.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if length.Annotation != nil {
		stage.StageBranch(length.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (list *List) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(list) {
		return
	}

	list.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if list.Annotation != nil {
		stage.StageBranch(list.Annotation)
	}
	if list.SimpleType != nil {
		stage.StageBranch(list.SimpleType)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (maxexclusive *MaxExclusive) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(maxexclusive) {
		return
	}

	maxexclusive.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if maxexclusive.Annotation != nil {
		stage.StageBranch(maxexclusive.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (maxinclusive *MaxInclusive) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(maxinclusive) {
		return
	}

	maxinclusive.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if maxinclusive.Annotation != nil {
		stage.StageBranch(maxinclusive.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (maxlength *MaxLength) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(maxlength) {
		return
	}

	maxlength.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if maxlength.Annotation != nil {
		stage.StageBranch(maxlength.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (minexclusive *MinExclusive) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(minexclusive) {
		return
	}

	minexclusive.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if minexclusive.Annotation != nil {
		stage.StageBranch(minexclusive.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (mininclusive *MinInclusive) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(mininclusive) {
		return
	}

	mininclusive.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if mininclusive.Annotation != nil {
		stage.StageBranch(mininclusive.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (minlength *MinLength) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(minlength) {
		return
	}

	minlength.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if minlength.Annotation != nil {
		stage.StageBranch(minlength.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (pattern *Pattern) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(pattern) {
		return
	}

	pattern.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if pattern.Annotation != nil {
		stage.StageBranch(pattern.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (restriction *Restriction) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(restriction) {
		return
	}

	restriction.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if restriction.Annotation != nil {
		stage.StageBranch(restriction.Annotation)
	}
	if restriction.SimpleType != nil {
		stage.StageBranch(restriction.SimpleType)
	}
	if restriction.MinInclusive != nil {
		stage.StageBranch(restriction.MinInclusive)
	}
	if restriction.MaxInclusive != nil {
		stage.StageBranch(restriction.MaxInclusive)
	}
	if restriction.MinExclusive != nil {
		stage.StageBranch(restriction.MinExclusive)
	}
	if restriction.MaxExclusive != nil {
		stage.StageBranch(restriction.MaxExclusive)
	}
	if restriction.Pattern != nil {
		stage.StageBranch(restriction.Pattern)
	}
	if restriction.WhiteSpace != nil {
		stage.StageBranch(restriction.WhiteSpace)
	}
	if restriction.MinLength != nil {
		stage.StageBranch(restriction.MinLength)
	}
	if restriction.MaxLength != nil {
		stage.StageBranch(restriction.MaxLength)
	}
	if restriction.Length != nil {
		stage.StageBranch(restriction.Length)
	}
	if restriction.TotalDigit != nil {
		stage.StageBranch(restriction.TotalDigit)
	}
	if restriction.FractionDigit != nil {
		stage.StageBranch(restriction.FractionDigit)
	}
	if __inst__, ok := GongUnwrapInterface(restriction.Parent); ok {
		stage.StageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _enumeration := range restriction.Enumerations {
		stage.StageBranch(_enumeration)
	}
	for _, _sequence := range restriction.Sequences {
		stage.StageBranch(_sequence)
	}
	for _, _all := range restriction.Alls {
		stage.StageBranch(_all)
	}
	for _, _choice := range restriction.Choices {
		stage.StageBranch(_choice)
	}
	for _, _group := range restriction.Groups {
		stage.StageBranch(_group)
	}
	for _, _element := range restriction.Elements {
		stage.StageBranch(_element)
	}
	for _, __raw__ := range restriction.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.StageBranch(__inst__)
		}
	}
	for _, _attribute := range restriction.Attributes {
		stage.StageBranch(_attribute)
	}
	for _, _attributegroup := range restriction.AttributeGroups {
		stage.StageBranch(_attributegroup)
	}

}

func (schema *Schema) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(schema) {
		return
	}

	schema.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if schema.Annotation != nil {
		stage.StageBranch(schema.Annotation)
	}
	if __inst__, ok := GongUnwrapInterface(schema.Parent); ok {
		stage.StageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _xsdimport := range schema.Imports {
		stage.StageBranch(_xsdimport)
	}
	for _, _xsdinclude := range schema.Includes {
		stage.StageBranch(_xsdinclude)
	}
	for _, _element := range schema.Elements {
		stage.StageBranch(_element)
	}
	for _, _attribute := range schema.Attributes {
		stage.StageBranch(_attribute)
	}
	for _, _simpletype := range schema.SimpleTypes {
		stage.StageBranch(_simpletype)
	}
	for _, _complextype := range schema.ComplexTypes {
		stage.StageBranch(_complextype)
	}
	for _, _attributegroup := range schema.AttributeGroups {
		stage.StageBranch(_attributegroup)
	}
	for _, _group := range schema.Groups {
		stage.StageBranch(_group)
	}
	for _, _key := range schema.Keys {
		stage.StageBranch(_key)
	}
	for _, _unique := range schema.Uniques {
		stage.StageBranch(_unique)
	}
	for _, _keyref := range schema.KeyRefs {
		stage.StageBranch(_keyref)
	}
	for _, __raw__ := range schema.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.StageBranch(__inst__)
		}
	}

}

func (selector *Selector) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(selector) {
		return
	}

	selector.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (sequence *Sequence) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(sequence) {
		return
	}

	sequence.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if sequence.Annotation != nil {
		stage.StageBranch(sequence.Annotation)
	}
	if __inst__, ok := GongUnwrapInterface(sequence.Parent); ok {
		stage.StageBranch(__inst__)
	}
	if __inst__, ok := GongUnwrapInterface(sequence.OuterParticle); ok {
		stage.StageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range sequence.Sequences {
		stage.StageBranch(_sequence)
	}
	for _, _all := range sequence.Alls {
		stage.StageBranch(_all)
	}
	for _, _choice := range sequence.Choices {
		stage.StageBranch(_choice)
	}
	for _, _group := range sequence.Groups {
		stage.StageBranch(_group)
	}
	for _, _element := range sequence.Elements {
		stage.StageBranch(_element)
	}
	for _, __raw__ := range sequence.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.StageBranch(__inst__)
		}
	}

}

func (simplecontent *SimpleContent) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(simplecontent) {
		return
	}

	simplecontent.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if simplecontent.Extension != nil {
		stage.StageBranch(simplecontent.Extension)
	}
	if simplecontent.Restriction != nil {
		stage.StageBranch(simplecontent.Restriction)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (simpletype *SimpleType) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(simpletype) {
		return
	}

	simpletype.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if simpletype.Annotation != nil {
		stage.StageBranch(simpletype.Annotation)
	}
	if simpletype.Restriction != nil {
		stage.StageBranch(simpletype.Restriction)
	}
	if simpletype.Union != nil {
		stage.StageBranch(simpletype.Union)
	}
	if simpletype.List != nil {
		stage.StageBranch(simpletype.List)
	}
	if __inst__, ok := GongUnwrapInterface(simpletype.Parent); ok {
		stage.StageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, __raw__ := range simpletype.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.StageBranch(__inst__)
		}
	}

}

func (totaldigit *TotalDigit) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(totaldigit) {
		return
	}

	totaldigit.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if totaldigit.Annotation != nil {
		stage.StageBranch(totaldigit.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (union *Union) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(union) {
		return
	}

	union.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if union.Annotation != nil {
		stage.StageBranch(union.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _simpletype := range union.SimpleTypes {
		stage.StageBranch(_simpletype)
	}

}

func (unique *Unique) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(unique) {
		return
	}

	unique.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if unique.Annotation != nil {
		stage.StageBranch(unique.Annotation)
	}
	if unique.Selector != nil {
		stage.StageBranch(unique.Selector)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _fieldxpath := range unique.Fields {
		stage.StageBranch(_fieldxpath)
	}

}

func (whitespace *WhiteSpace) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(whitespace) {
		return
	}

	whitespace.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if whitespace.Annotation != nil {
		stage.StageBranch(whitespace.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (xsdimport *XSDImport) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(xsdimport) {
		return
	}

	xsdimport.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if xsdimport.Annotation != nil {
		stage.StageBranch(xsdimport.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (xsdinclude *XSDInclude) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(xsdinclude) {
		return
	}

	xsdinclude.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if xsdinclude.Annotation != nil {
		stage.StageBranch(xsdinclude.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

// GongCopyBranch stages instance and apply GongCopyBranch on all gongstruct instances that are
// referenced by pointers or slices of pointers of the instance
//
// the algorithm stops along the course of graph if a vertex is already staged
func GongCopyBranch[Type Gongstruct](from *Type) (to *Type) {

	mapOrigCopy := make(map[any]any)
	_ = mapOrigCopy

	switch fromT := any(from).(type) {
	// insertion point for stage branch
	case *All:
		toT := GongCopyBranchAll(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Annotation:
		toT := GongCopyBranchAnnotation(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Attribute:
		toT := GongCopyBranchAttribute(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *AttributeGroup:
		toT := GongCopyBranchAttributeGroup(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Choice:
		toT := GongCopyBranchChoice(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ComplexContent:
		toT := GongCopyBranchComplexContent(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ComplexType:
		toT := GongCopyBranchComplexType(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Documentation:
		toT := GongCopyBranchDocumentation(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Element:
		toT := GongCopyBranchElement(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Enumeration:
		toT := GongCopyBranchEnumeration(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Extension:
		toT := GongCopyBranchExtension(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *FieldXPath:
		toT := GongCopyBranchFieldXPath(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *FractionDigit:
		toT := GongCopyBranchFractionDigit(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Group:
		toT := GongCopyBranchGroup(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Key:
		toT := GongCopyBranchKey(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *KeyRef:
		toT := GongCopyBranchKeyRef(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Length:
		toT := GongCopyBranchLength(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *List:
		toT := GongCopyBranchList(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *MaxExclusive:
		toT := GongCopyBranchMaxExclusive(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *MaxInclusive:
		toT := GongCopyBranchMaxInclusive(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *MaxLength:
		toT := GongCopyBranchMaxLength(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *MinExclusive:
		toT := GongCopyBranchMinExclusive(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *MinInclusive:
		toT := GongCopyBranchMinInclusive(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *MinLength:
		toT := GongCopyBranchMinLength(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Pattern:
		toT := GongCopyBranchPattern(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Restriction:
		toT := GongCopyBranchRestriction(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Schema:
		toT := GongCopyBranchSchema(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Selector:
		toT := GongCopyBranchSelector(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Sequence:
		toT := GongCopyBranchSequence(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *SimpleContent:
		toT := GongCopyBranchSimpleContent(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *SimpleType:
		toT := GongCopyBranchSimpleType(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *TotalDigit:
		toT := GongCopyBranchTotalDigit(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Union:
		toT := GongCopyBranchUnion(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Unique:
		toT := GongCopyBranchUnique(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *WhiteSpace:
		toT := GongCopyBranchWhiteSpace(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *XSDImport:
		toT := GongCopyBranchXSDImport(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *XSDInclude:
		toT := GongCopyBranchXSDInclude(mapOrigCopy, fromT)
		return any(toT).(*Type)

	default:
		_ = fromT // to espace compilation issue when model is empty
	}
	return
}

// insertion point for stage branch per struct
func GongCopyBranchAll(mapOrigCopy map[any]any, allFrom *All) (allTo *All) {
	var alreadyCopied bool
	allTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, allFrom)
	if alreadyCopied {
		return
	}
	allFrom.GongCopyBasicFields(allTo)

	//insertion point for the staging of instances referenced by pointers
	if allFrom.Annotation != nil {
		allTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, allFrom.Annotation)
	}
	switch __from__ := allFrom.Parent.(type) {
	case *All:
		if __from__ != nil {
			allTo.Parent = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			allTo.Parent = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			allTo.Parent = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			allTo.Parent = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			allTo.Parent = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			allTo.Parent = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			allTo.Parent = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			allTo.Parent = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			allTo.Parent = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			allTo.Parent = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			allTo.Parent = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			allTo.Parent = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range allFrom.Sequences {
		allTo.Sequences = append(allTo.Sequences, GongCopyBranchSequence(mapOrigCopy, _sequence))
	}
	for _, _all := range allFrom.Alls {
		allTo.Alls = append(allTo.Alls, GongCopyBranchAll(mapOrigCopy, _all))
	}
	for _, _choice := range allFrom.Choices {
		allTo.Choices = append(allTo.Choices, GongCopyBranchChoice(mapOrigCopy, _choice))
	}
	for _, _group := range allFrom.Groups {
		allTo.Groups = append(allTo.Groups, GongCopyBranchGroup(mapOrigCopy, _group))
	}
	for _, _element := range allFrom.Elements {
		allTo.Elements = append(allTo.Elements, GongCopyBranchElement(mapOrigCopy, _element))
	}
	for _, __elem__ := range allFrom.Children {
		switch __from__ := __elem__.(type) {
		case *All:
			if __from__ != nil {
				allTo.Children = append(allTo.Children, GongCopyBranchAll(mapOrigCopy, __from__))
			}
		case *Attribute:
			if __from__ != nil {
				allTo.Children = append(allTo.Children, GongCopyBranchAttribute(mapOrigCopy, __from__))
			}
		case *AttributeGroup:
			if __from__ != nil {
				allTo.Children = append(allTo.Children, GongCopyBranchAttributeGroup(mapOrigCopy, __from__))
			}
		case *Choice:
			if __from__ != nil {
				allTo.Children = append(allTo.Children, GongCopyBranchChoice(mapOrigCopy, __from__))
			}
		case *ComplexType:
			if __from__ != nil {
				allTo.Children = append(allTo.Children, GongCopyBranchComplexType(mapOrigCopy, __from__))
			}
		case *Element:
			if __from__ != nil {
				allTo.Children = append(allTo.Children, GongCopyBranchElement(mapOrigCopy, __from__))
			}
		case *Extension:
			if __from__ != nil {
				allTo.Children = append(allTo.Children, GongCopyBranchExtension(mapOrigCopy, __from__))
			}
		case *Group:
			if __from__ != nil {
				allTo.Children = append(allTo.Children, GongCopyBranchGroup(mapOrigCopy, __from__))
			}
		case *Restriction:
			if __from__ != nil {
				allTo.Children = append(allTo.Children, GongCopyBranchRestriction(mapOrigCopy, __from__))
			}
		case *Schema:
			if __from__ != nil {
				allTo.Children = append(allTo.Children, GongCopyBranchSchema(mapOrigCopy, __from__))
			}
		case *Sequence:
			if __from__ != nil {
				allTo.Children = append(allTo.Children, GongCopyBranchSequence(mapOrigCopy, __from__))
			}
		case *SimpleType:
			if __from__ != nil {
				allTo.Children = append(allTo.Children, GongCopyBranchSimpleType(mapOrigCopy, __from__))
			}
		}
	}

	return
}

func GongCopyBranchAnnotation(mapOrigCopy map[any]any, annotationFrom *Annotation) (annotationTo *Annotation) {
	var alreadyCopied bool
	annotationTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, annotationFrom)
	if alreadyCopied {
		return
	}
	annotationFrom.GongCopyBasicFields(annotationTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _documentation := range annotationFrom.Documentations {
		annotationTo.Documentations = append(annotationTo.Documentations, GongCopyBranchDocumentation(mapOrigCopy, _documentation))
	}

	return
}

func GongCopyBranchAttribute(mapOrigCopy map[any]any, attributeFrom *Attribute) (attributeTo *Attribute) {
	var alreadyCopied bool
	attributeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, attributeFrom)
	if alreadyCopied {
		return
	}
	attributeFrom.GongCopyBasicFields(attributeTo)

	//insertion point for the staging of instances referenced by pointers
	if attributeFrom.Annotation != nil {
		attributeTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, attributeFrom.Annotation)
	}
	if attributeFrom.InnerSimpleType != nil {
		attributeTo.InnerSimpleType = GongCopyBranchSimpleType(mapOrigCopy, attributeFrom.InnerSimpleType)
	}
	switch __from__ := attributeFrom.Parent.(type) {
	case *All:
		if __from__ != nil {
			attributeTo.Parent = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			attributeTo.Parent = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			attributeTo.Parent = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			attributeTo.Parent = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			attributeTo.Parent = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			attributeTo.Parent = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			attributeTo.Parent = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			attributeTo.Parent = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			attributeTo.Parent = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			attributeTo.Parent = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			attributeTo.Parent = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			attributeTo.Parent = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, __elem__ := range attributeFrom.Children {
		switch __from__ := __elem__.(type) {
		case *All:
			if __from__ != nil {
				attributeTo.Children = append(attributeTo.Children, GongCopyBranchAll(mapOrigCopy, __from__))
			}
		case *Attribute:
			if __from__ != nil {
				attributeTo.Children = append(attributeTo.Children, GongCopyBranchAttribute(mapOrigCopy, __from__))
			}
		case *AttributeGroup:
			if __from__ != nil {
				attributeTo.Children = append(attributeTo.Children, GongCopyBranchAttributeGroup(mapOrigCopy, __from__))
			}
		case *Choice:
			if __from__ != nil {
				attributeTo.Children = append(attributeTo.Children, GongCopyBranchChoice(mapOrigCopy, __from__))
			}
		case *ComplexType:
			if __from__ != nil {
				attributeTo.Children = append(attributeTo.Children, GongCopyBranchComplexType(mapOrigCopy, __from__))
			}
		case *Element:
			if __from__ != nil {
				attributeTo.Children = append(attributeTo.Children, GongCopyBranchElement(mapOrigCopy, __from__))
			}
		case *Extension:
			if __from__ != nil {
				attributeTo.Children = append(attributeTo.Children, GongCopyBranchExtension(mapOrigCopy, __from__))
			}
		case *Group:
			if __from__ != nil {
				attributeTo.Children = append(attributeTo.Children, GongCopyBranchGroup(mapOrigCopy, __from__))
			}
		case *Restriction:
			if __from__ != nil {
				attributeTo.Children = append(attributeTo.Children, GongCopyBranchRestriction(mapOrigCopy, __from__))
			}
		case *Schema:
			if __from__ != nil {
				attributeTo.Children = append(attributeTo.Children, GongCopyBranchSchema(mapOrigCopy, __from__))
			}
		case *Sequence:
			if __from__ != nil {
				attributeTo.Children = append(attributeTo.Children, GongCopyBranchSequence(mapOrigCopy, __from__))
			}
		case *SimpleType:
			if __from__ != nil {
				attributeTo.Children = append(attributeTo.Children, GongCopyBranchSimpleType(mapOrigCopy, __from__))
			}
		}
	}

	return
}

func GongCopyBranchAttributeGroup(mapOrigCopy map[any]any, attributegroupFrom *AttributeGroup) (attributegroupTo *AttributeGroup) {
	var alreadyCopied bool
	attributegroupTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, attributegroupFrom)
	if alreadyCopied {
		return
	}
	attributegroupFrom.GongCopyBasicFields(attributegroupTo)

	//insertion point for the staging of instances referenced by pointers
	if attributegroupFrom.Annotation != nil {
		attributegroupTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, attributegroupFrom.Annotation)
	}
	switch __from__ := attributegroupFrom.Parent.(type) {
	case *All:
		if __from__ != nil {
			attributegroupTo.Parent = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			attributegroupTo.Parent = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			attributegroupTo.Parent = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			attributegroupTo.Parent = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			attributegroupTo.Parent = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			attributegroupTo.Parent = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			attributegroupTo.Parent = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			attributegroupTo.Parent = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			attributegroupTo.Parent = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			attributegroupTo.Parent = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			attributegroupTo.Parent = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			attributegroupTo.Parent = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributegroup := range attributegroupFrom.AttributeGroups {
		attributegroupTo.AttributeGroups = append(attributegroupTo.AttributeGroups, GongCopyBranchAttributeGroup(mapOrigCopy, _attributegroup))
	}
	for _, _attribute := range attributegroupFrom.Attributes {
		attributegroupTo.Attributes = append(attributegroupTo.Attributes, GongCopyBranchAttribute(mapOrigCopy, _attribute))
	}
	for _, __elem__ := range attributegroupFrom.Children {
		switch __from__ := __elem__.(type) {
		case *All:
			if __from__ != nil {
				attributegroupTo.Children = append(attributegroupTo.Children, GongCopyBranchAll(mapOrigCopy, __from__))
			}
		case *Attribute:
			if __from__ != nil {
				attributegroupTo.Children = append(attributegroupTo.Children, GongCopyBranchAttribute(mapOrigCopy, __from__))
			}
		case *AttributeGroup:
			if __from__ != nil {
				attributegroupTo.Children = append(attributegroupTo.Children, GongCopyBranchAttributeGroup(mapOrigCopy, __from__))
			}
		case *Choice:
			if __from__ != nil {
				attributegroupTo.Children = append(attributegroupTo.Children, GongCopyBranchChoice(mapOrigCopy, __from__))
			}
		case *ComplexType:
			if __from__ != nil {
				attributegroupTo.Children = append(attributegroupTo.Children, GongCopyBranchComplexType(mapOrigCopy, __from__))
			}
		case *Element:
			if __from__ != nil {
				attributegroupTo.Children = append(attributegroupTo.Children, GongCopyBranchElement(mapOrigCopy, __from__))
			}
		case *Extension:
			if __from__ != nil {
				attributegroupTo.Children = append(attributegroupTo.Children, GongCopyBranchExtension(mapOrigCopy, __from__))
			}
		case *Group:
			if __from__ != nil {
				attributegroupTo.Children = append(attributegroupTo.Children, GongCopyBranchGroup(mapOrigCopy, __from__))
			}
		case *Restriction:
			if __from__ != nil {
				attributegroupTo.Children = append(attributegroupTo.Children, GongCopyBranchRestriction(mapOrigCopy, __from__))
			}
		case *Schema:
			if __from__ != nil {
				attributegroupTo.Children = append(attributegroupTo.Children, GongCopyBranchSchema(mapOrigCopy, __from__))
			}
		case *Sequence:
			if __from__ != nil {
				attributegroupTo.Children = append(attributegroupTo.Children, GongCopyBranchSequence(mapOrigCopy, __from__))
			}
		case *SimpleType:
			if __from__ != nil {
				attributegroupTo.Children = append(attributegroupTo.Children, GongCopyBranchSimpleType(mapOrigCopy, __from__))
			}
		}
	}

	return
}

func GongCopyBranchChoice(mapOrigCopy map[any]any, choiceFrom *Choice) (choiceTo *Choice) {
	var alreadyCopied bool
	choiceTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, choiceFrom)
	if alreadyCopied {
		return
	}
	choiceFrom.GongCopyBasicFields(choiceTo)

	//insertion point for the staging of instances referenced by pointers
	if choiceFrom.Annotation != nil {
		choiceTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, choiceFrom.Annotation)
	}
	switch __from__ := choiceFrom.Parent.(type) {
	case *All:
		if __from__ != nil {
			choiceTo.Parent = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			choiceTo.Parent = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			choiceTo.Parent = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			choiceTo.Parent = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			choiceTo.Parent = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			choiceTo.Parent = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			choiceTo.Parent = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			choiceTo.Parent = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			choiceTo.Parent = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			choiceTo.Parent = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			choiceTo.Parent = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			choiceTo.Parent = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}
	switch __from__ := choiceFrom.OuterParticle.(type) {
	case *All:
		if __from__ != nil {
			choiceTo.OuterParticle = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			choiceTo.OuterParticle = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			choiceTo.OuterParticle = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			choiceTo.OuterParticle = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			choiceTo.OuterParticle = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			choiceTo.OuterParticle = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			choiceTo.OuterParticle = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			choiceTo.OuterParticle = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			choiceTo.OuterParticle = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			choiceTo.OuterParticle = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			choiceTo.OuterParticle = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			choiceTo.OuterParticle = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range choiceFrom.Sequences {
		choiceTo.Sequences = append(choiceTo.Sequences, GongCopyBranchSequence(mapOrigCopy, _sequence))
	}
	for _, _all := range choiceFrom.Alls {
		choiceTo.Alls = append(choiceTo.Alls, GongCopyBranchAll(mapOrigCopy, _all))
	}
	for _, _choice := range choiceFrom.Choices {
		choiceTo.Choices = append(choiceTo.Choices, GongCopyBranchChoice(mapOrigCopy, _choice))
	}
	for _, _group := range choiceFrom.Groups {
		choiceTo.Groups = append(choiceTo.Groups, GongCopyBranchGroup(mapOrigCopy, _group))
	}
	for _, _element := range choiceFrom.Elements {
		choiceTo.Elements = append(choiceTo.Elements, GongCopyBranchElement(mapOrigCopy, _element))
	}
	for _, __elem__ := range choiceFrom.Children {
		switch __from__ := __elem__.(type) {
		case *All:
			if __from__ != nil {
				choiceTo.Children = append(choiceTo.Children, GongCopyBranchAll(mapOrigCopy, __from__))
			}
		case *Attribute:
			if __from__ != nil {
				choiceTo.Children = append(choiceTo.Children, GongCopyBranchAttribute(mapOrigCopy, __from__))
			}
		case *AttributeGroup:
			if __from__ != nil {
				choiceTo.Children = append(choiceTo.Children, GongCopyBranchAttributeGroup(mapOrigCopy, __from__))
			}
		case *Choice:
			if __from__ != nil {
				choiceTo.Children = append(choiceTo.Children, GongCopyBranchChoice(mapOrigCopy, __from__))
			}
		case *ComplexType:
			if __from__ != nil {
				choiceTo.Children = append(choiceTo.Children, GongCopyBranchComplexType(mapOrigCopy, __from__))
			}
		case *Element:
			if __from__ != nil {
				choiceTo.Children = append(choiceTo.Children, GongCopyBranchElement(mapOrigCopy, __from__))
			}
		case *Extension:
			if __from__ != nil {
				choiceTo.Children = append(choiceTo.Children, GongCopyBranchExtension(mapOrigCopy, __from__))
			}
		case *Group:
			if __from__ != nil {
				choiceTo.Children = append(choiceTo.Children, GongCopyBranchGroup(mapOrigCopy, __from__))
			}
		case *Restriction:
			if __from__ != nil {
				choiceTo.Children = append(choiceTo.Children, GongCopyBranchRestriction(mapOrigCopy, __from__))
			}
		case *Schema:
			if __from__ != nil {
				choiceTo.Children = append(choiceTo.Children, GongCopyBranchSchema(mapOrigCopy, __from__))
			}
		case *Sequence:
			if __from__ != nil {
				choiceTo.Children = append(choiceTo.Children, GongCopyBranchSequence(mapOrigCopy, __from__))
			}
		case *SimpleType:
			if __from__ != nil {
				choiceTo.Children = append(choiceTo.Children, GongCopyBranchSimpleType(mapOrigCopy, __from__))
			}
		}
	}

	return
}

func GongCopyBranchComplexContent(mapOrigCopy map[any]any, complexcontentFrom *ComplexContent) (complexcontentTo *ComplexContent) {
	var alreadyCopied bool
	complexcontentTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, complexcontentFrom)
	if alreadyCopied {
		return
	}
	complexcontentFrom.GongCopyBasicFields(complexcontentTo)

	//insertion point for the staging of instances referenced by pointers
	if complexcontentFrom.Annotation != nil {
		complexcontentTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, complexcontentFrom.Annotation)
	}
	if complexcontentFrom.Extension != nil {
		complexcontentTo.Extension = GongCopyBranchExtension(mapOrigCopy, complexcontentFrom.Extension)
	}
	if complexcontentFrom.Restriction != nil {
		complexcontentTo.Restriction = GongCopyBranchRestriction(mapOrigCopy, complexcontentFrom.Restriction)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchComplexType(mapOrigCopy map[any]any, complextypeFrom *ComplexType) (complextypeTo *ComplexType) {
	var alreadyCopied bool
	complextypeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, complextypeFrom)
	if alreadyCopied {
		return
	}
	complextypeFrom.GongCopyBasicFields(complextypeTo)

	//insertion point for the staging of instances referenced by pointers
	if complextypeFrom.OuterElement != nil {
		complextypeTo.OuterElement = GongCopyBranchElement(mapOrigCopy, complextypeFrom.OuterElement)
	}
	if complextypeFrom.Annotation != nil {
		complextypeTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, complextypeFrom.Annotation)
	}
	switch __from__ := complextypeFrom.Parent.(type) {
	case *All:
		if __from__ != nil {
			complextypeTo.Parent = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			complextypeTo.Parent = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			complextypeTo.Parent = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			complextypeTo.Parent = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			complextypeTo.Parent = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			complextypeTo.Parent = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			complextypeTo.Parent = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			complextypeTo.Parent = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			complextypeTo.Parent = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			complextypeTo.Parent = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			complextypeTo.Parent = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			complextypeTo.Parent = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}
	if complextypeFrom.Extension != nil {
		complextypeTo.Extension = GongCopyBranchExtension(mapOrigCopy, complextypeFrom.Extension)
	}
	if complextypeFrom.SimpleContent != nil {
		complextypeTo.SimpleContent = GongCopyBranchSimpleContent(mapOrigCopy, complextypeFrom.SimpleContent)
	}
	if complextypeFrom.ComplexContent != nil {
		complextypeTo.ComplexContent = GongCopyBranchComplexContent(mapOrigCopy, complextypeFrom.ComplexContent)
	}
	switch __from__ := complextypeFrom.OuterParticle.(type) {
	case *All:
		if __from__ != nil {
			complextypeTo.OuterParticle = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			complextypeTo.OuterParticle = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			complextypeTo.OuterParticle = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			complextypeTo.OuterParticle = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			complextypeTo.OuterParticle = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			complextypeTo.OuterParticle = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			complextypeTo.OuterParticle = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			complextypeTo.OuterParticle = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			complextypeTo.OuterParticle = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			complextypeTo.OuterParticle = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			complextypeTo.OuterParticle = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			complextypeTo.OuterParticle = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range complextypeFrom.Sequences {
		complextypeTo.Sequences = append(complextypeTo.Sequences, GongCopyBranchSequence(mapOrigCopy, _sequence))
	}
	for _, _all := range complextypeFrom.Alls {
		complextypeTo.Alls = append(complextypeTo.Alls, GongCopyBranchAll(mapOrigCopy, _all))
	}
	for _, _choice := range complextypeFrom.Choices {
		complextypeTo.Choices = append(complextypeTo.Choices, GongCopyBranchChoice(mapOrigCopy, _choice))
	}
	for _, _group := range complextypeFrom.Groups {
		complextypeTo.Groups = append(complextypeTo.Groups, GongCopyBranchGroup(mapOrigCopy, _group))
	}
	for _, _element := range complextypeFrom.Elements {
		complextypeTo.Elements = append(complextypeTo.Elements, GongCopyBranchElement(mapOrigCopy, _element))
	}
	for _, __elem__ := range complextypeFrom.Children {
		switch __from__ := __elem__.(type) {
		case *All:
			if __from__ != nil {
				complextypeTo.Children = append(complextypeTo.Children, GongCopyBranchAll(mapOrigCopy, __from__))
			}
		case *Attribute:
			if __from__ != nil {
				complextypeTo.Children = append(complextypeTo.Children, GongCopyBranchAttribute(mapOrigCopy, __from__))
			}
		case *AttributeGroup:
			if __from__ != nil {
				complextypeTo.Children = append(complextypeTo.Children, GongCopyBranchAttributeGroup(mapOrigCopy, __from__))
			}
		case *Choice:
			if __from__ != nil {
				complextypeTo.Children = append(complextypeTo.Children, GongCopyBranchChoice(mapOrigCopy, __from__))
			}
		case *ComplexType:
			if __from__ != nil {
				complextypeTo.Children = append(complextypeTo.Children, GongCopyBranchComplexType(mapOrigCopy, __from__))
			}
		case *Element:
			if __from__ != nil {
				complextypeTo.Children = append(complextypeTo.Children, GongCopyBranchElement(mapOrigCopy, __from__))
			}
		case *Extension:
			if __from__ != nil {
				complextypeTo.Children = append(complextypeTo.Children, GongCopyBranchExtension(mapOrigCopy, __from__))
			}
		case *Group:
			if __from__ != nil {
				complextypeTo.Children = append(complextypeTo.Children, GongCopyBranchGroup(mapOrigCopy, __from__))
			}
		case *Restriction:
			if __from__ != nil {
				complextypeTo.Children = append(complextypeTo.Children, GongCopyBranchRestriction(mapOrigCopy, __from__))
			}
		case *Schema:
			if __from__ != nil {
				complextypeTo.Children = append(complextypeTo.Children, GongCopyBranchSchema(mapOrigCopy, __from__))
			}
		case *Sequence:
			if __from__ != nil {
				complextypeTo.Children = append(complextypeTo.Children, GongCopyBranchSequence(mapOrigCopy, __from__))
			}
		case *SimpleType:
			if __from__ != nil {
				complextypeTo.Children = append(complextypeTo.Children, GongCopyBranchSimpleType(mapOrigCopy, __from__))
			}
		}
	}
	for _, _attribute := range complextypeFrom.Attributes {
		complextypeTo.Attributes = append(complextypeTo.Attributes, GongCopyBranchAttribute(mapOrigCopy, _attribute))
	}
	for _, _attributegroup := range complextypeFrom.AttributeGroups {
		complextypeTo.AttributeGroups = append(complextypeTo.AttributeGroups, GongCopyBranchAttributeGroup(mapOrigCopy, _attributegroup))
	}

	return
}

func GongCopyBranchDocumentation(mapOrigCopy map[any]any, documentationFrom *Documentation) (documentationTo *Documentation) {
	var alreadyCopied bool
	documentationTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, documentationFrom)
	if alreadyCopied {
		return
	}
	documentationFrom.GongCopyBasicFields(documentationTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchElement(mapOrigCopy map[any]any, elementFrom *Element) (elementTo *Element) {
	var alreadyCopied bool
	elementTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, elementFrom)
	if alreadyCopied {
		return
	}
	elementFrom.GongCopyBasicFields(elementTo)

	//insertion point for the staging of instances referenced by pointers
	switch __from__ := elementFrom.Parent.(type) {
	case *All:
		if __from__ != nil {
			elementTo.Parent = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			elementTo.Parent = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			elementTo.Parent = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			elementTo.Parent = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			elementTo.Parent = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			elementTo.Parent = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			elementTo.Parent = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			elementTo.Parent = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			elementTo.Parent = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			elementTo.Parent = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			elementTo.Parent = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			elementTo.Parent = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}
	if elementFrom.Annotation != nil {
		elementTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, elementFrom.Annotation)
	}
	if elementFrom.SimpleType != nil {
		elementTo.SimpleType = GongCopyBranchSimpleType(mapOrigCopy, elementFrom.SimpleType)
	}
	if elementFrom.ComplexType != nil {
		elementTo.ComplexType = GongCopyBranchComplexType(mapOrigCopy, elementFrom.ComplexType)
	}
	switch __from__ := elementFrom.OuterParticle.(type) {
	case *All:
		if __from__ != nil {
			elementTo.OuterParticle = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			elementTo.OuterParticle = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			elementTo.OuterParticle = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			elementTo.OuterParticle = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			elementTo.OuterParticle = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			elementTo.OuterParticle = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			elementTo.OuterParticle = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			elementTo.OuterParticle = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			elementTo.OuterParticle = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			elementTo.OuterParticle = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			elementTo.OuterParticle = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			elementTo.OuterParticle = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, __elem__ := range elementFrom.Children {
		switch __from__ := __elem__.(type) {
		case *All:
			if __from__ != nil {
				elementTo.Children = append(elementTo.Children, GongCopyBranchAll(mapOrigCopy, __from__))
			}
		case *Attribute:
			if __from__ != nil {
				elementTo.Children = append(elementTo.Children, GongCopyBranchAttribute(mapOrigCopy, __from__))
			}
		case *AttributeGroup:
			if __from__ != nil {
				elementTo.Children = append(elementTo.Children, GongCopyBranchAttributeGroup(mapOrigCopy, __from__))
			}
		case *Choice:
			if __from__ != nil {
				elementTo.Children = append(elementTo.Children, GongCopyBranchChoice(mapOrigCopy, __from__))
			}
		case *ComplexType:
			if __from__ != nil {
				elementTo.Children = append(elementTo.Children, GongCopyBranchComplexType(mapOrigCopy, __from__))
			}
		case *Element:
			if __from__ != nil {
				elementTo.Children = append(elementTo.Children, GongCopyBranchElement(mapOrigCopy, __from__))
			}
		case *Extension:
			if __from__ != nil {
				elementTo.Children = append(elementTo.Children, GongCopyBranchExtension(mapOrigCopy, __from__))
			}
		case *Group:
			if __from__ != nil {
				elementTo.Children = append(elementTo.Children, GongCopyBranchGroup(mapOrigCopy, __from__))
			}
		case *Restriction:
			if __from__ != nil {
				elementTo.Children = append(elementTo.Children, GongCopyBranchRestriction(mapOrigCopy, __from__))
			}
		case *Schema:
			if __from__ != nil {
				elementTo.Children = append(elementTo.Children, GongCopyBranchSchema(mapOrigCopy, __from__))
			}
		case *Sequence:
			if __from__ != nil {
				elementTo.Children = append(elementTo.Children, GongCopyBranchSequence(mapOrigCopy, __from__))
			}
		case *SimpleType:
			if __from__ != nil {
				elementTo.Children = append(elementTo.Children, GongCopyBranchSimpleType(mapOrigCopy, __from__))
			}
		}
	}
	for _, _group := range elementFrom.Groups {
		elementTo.Groups = append(elementTo.Groups, GongCopyBranchGroup(mapOrigCopy, _group))
	}
	for _, _key := range elementFrom.Keys {
		elementTo.Keys = append(elementTo.Keys, GongCopyBranchKey(mapOrigCopy, _key))
	}
	for _, _unique := range elementFrom.Uniques {
		elementTo.Uniques = append(elementTo.Uniques, GongCopyBranchUnique(mapOrigCopy, _unique))
	}
	for _, _keyref := range elementFrom.KeyRefs {
		elementTo.KeyRefs = append(elementTo.KeyRefs, GongCopyBranchKeyRef(mapOrigCopy, _keyref))
	}

	return
}

func GongCopyBranchEnumeration(mapOrigCopy map[any]any, enumerationFrom *Enumeration) (enumerationTo *Enumeration) {
	var alreadyCopied bool
	enumerationTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, enumerationFrom)
	if alreadyCopied {
		return
	}
	enumerationFrom.GongCopyBasicFields(enumerationTo)

	//insertion point for the staging of instances referenced by pointers
	if enumerationFrom.Annotation != nil {
		enumerationTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, enumerationFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchExtension(mapOrigCopy map[any]any, extensionFrom *Extension) (extensionTo *Extension) {
	var alreadyCopied bool
	extensionTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, extensionFrom)
	if alreadyCopied {
		return
	}
	extensionFrom.GongCopyBasicFields(extensionTo)

	//insertion point for the staging of instances referenced by pointers
	switch __from__ := extensionFrom.Parent.(type) {
	case *All:
		if __from__ != nil {
			extensionTo.Parent = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			extensionTo.Parent = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			extensionTo.Parent = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			extensionTo.Parent = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			extensionTo.Parent = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			extensionTo.Parent = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			extensionTo.Parent = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			extensionTo.Parent = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			extensionTo.Parent = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			extensionTo.Parent = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			extensionTo.Parent = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			extensionTo.Parent = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range extensionFrom.Sequences {
		extensionTo.Sequences = append(extensionTo.Sequences, GongCopyBranchSequence(mapOrigCopy, _sequence))
	}
	for _, _all := range extensionFrom.Alls {
		extensionTo.Alls = append(extensionTo.Alls, GongCopyBranchAll(mapOrigCopy, _all))
	}
	for _, _choice := range extensionFrom.Choices {
		extensionTo.Choices = append(extensionTo.Choices, GongCopyBranchChoice(mapOrigCopy, _choice))
	}
	for _, _group := range extensionFrom.Groups {
		extensionTo.Groups = append(extensionTo.Groups, GongCopyBranchGroup(mapOrigCopy, _group))
	}
	for _, _element := range extensionFrom.Elements {
		extensionTo.Elements = append(extensionTo.Elements, GongCopyBranchElement(mapOrigCopy, _element))
	}
	for _, __elem__ := range extensionFrom.Children {
		switch __from__ := __elem__.(type) {
		case *All:
			if __from__ != nil {
				extensionTo.Children = append(extensionTo.Children, GongCopyBranchAll(mapOrigCopy, __from__))
			}
		case *Attribute:
			if __from__ != nil {
				extensionTo.Children = append(extensionTo.Children, GongCopyBranchAttribute(mapOrigCopy, __from__))
			}
		case *AttributeGroup:
			if __from__ != nil {
				extensionTo.Children = append(extensionTo.Children, GongCopyBranchAttributeGroup(mapOrigCopy, __from__))
			}
		case *Choice:
			if __from__ != nil {
				extensionTo.Children = append(extensionTo.Children, GongCopyBranchChoice(mapOrigCopy, __from__))
			}
		case *ComplexType:
			if __from__ != nil {
				extensionTo.Children = append(extensionTo.Children, GongCopyBranchComplexType(mapOrigCopy, __from__))
			}
		case *Element:
			if __from__ != nil {
				extensionTo.Children = append(extensionTo.Children, GongCopyBranchElement(mapOrigCopy, __from__))
			}
		case *Extension:
			if __from__ != nil {
				extensionTo.Children = append(extensionTo.Children, GongCopyBranchExtension(mapOrigCopy, __from__))
			}
		case *Group:
			if __from__ != nil {
				extensionTo.Children = append(extensionTo.Children, GongCopyBranchGroup(mapOrigCopy, __from__))
			}
		case *Restriction:
			if __from__ != nil {
				extensionTo.Children = append(extensionTo.Children, GongCopyBranchRestriction(mapOrigCopy, __from__))
			}
		case *Schema:
			if __from__ != nil {
				extensionTo.Children = append(extensionTo.Children, GongCopyBranchSchema(mapOrigCopy, __from__))
			}
		case *Sequence:
			if __from__ != nil {
				extensionTo.Children = append(extensionTo.Children, GongCopyBranchSequence(mapOrigCopy, __from__))
			}
		case *SimpleType:
			if __from__ != nil {
				extensionTo.Children = append(extensionTo.Children, GongCopyBranchSimpleType(mapOrigCopy, __from__))
			}
		}
	}
	for _, _attribute := range extensionFrom.Attributes {
		extensionTo.Attributes = append(extensionTo.Attributes, GongCopyBranchAttribute(mapOrigCopy, _attribute))
	}
	for _, _attributegroup := range extensionFrom.AttributeGroups {
		extensionTo.AttributeGroups = append(extensionTo.AttributeGroups, GongCopyBranchAttributeGroup(mapOrigCopy, _attributegroup))
	}

	return
}

func GongCopyBranchFieldXPath(mapOrigCopy map[any]any, fieldxpathFrom *FieldXPath) (fieldxpathTo *FieldXPath) {
	var alreadyCopied bool
	fieldxpathTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, fieldxpathFrom)
	if alreadyCopied {
		return
	}
	fieldxpathFrom.GongCopyBasicFields(fieldxpathTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchFractionDigit(mapOrigCopy map[any]any, fractiondigitFrom *FractionDigit) (fractiondigitTo *FractionDigit) {
	var alreadyCopied bool
	fractiondigitTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, fractiondigitFrom)
	if alreadyCopied {
		return
	}
	fractiondigitFrom.GongCopyBasicFields(fractiondigitTo)

	//insertion point for the staging of instances referenced by pointers
	if fractiondigitFrom.Annotation != nil {
		fractiondigitTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, fractiondigitFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchGroup(mapOrigCopy map[any]any, groupFrom *Group) (groupTo *Group) {
	var alreadyCopied bool
	groupTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, groupFrom)
	if alreadyCopied {
		return
	}
	groupFrom.GongCopyBasicFields(groupTo)

	//insertion point for the staging of instances referenced by pointers
	if groupFrom.Annotation != nil {
		groupTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, groupFrom.Annotation)
	}
	if groupFrom.OuterElement != nil {
		groupTo.OuterElement = GongCopyBranchElement(mapOrigCopy, groupFrom.OuterElement)
	}
	switch __from__ := groupFrom.Parent.(type) {
	case *All:
		if __from__ != nil {
			groupTo.Parent = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			groupTo.Parent = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			groupTo.Parent = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			groupTo.Parent = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			groupTo.Parent = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			groupTo.Parent = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			groupTo.Parent = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			groupTo.Parent = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			groupTo.Parent = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			groupTo.Parent = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			groupTo.Parent = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			groupTo.Parent = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range groupFrom.Sequences {
		groupTo.Sequences = append(groupTo.Sequences, GongCopyBranchSequence(mapOrigCopy, _sequence))
	}
	for _, _all := range groupFrom.Alls {
		groupTo.Alls = append(groupTo.Alls, GongCopyBranchAll(mapOrigCopy, _all))
	}
	for _, _choice := range groupFrom.Choices {
		groupTo.Choices = append(groupTo.Choices, GongCopyBranchChoice(mapOrigCopy, _choice))
	}
	for _, _group := range groupFrom.Groups {
		groupTo.Groups = append(groupTo.Groups, GongCopyBranchGroup(mapOrigCopy, _group))
	}
	for _, _element := range groupFrom.Elements {
		groupTo.Elements = append(groupTo.Elements, GongCopyBranchElement(mapOrigCopy, _element))
	}
	for _, __elem__ := range groupFrom.Children {
		switch __from__ := __elem__.(type) {
		case *All:
			if __from__ != nil {
				groupTo.Children = append(groupTo.Children, GongCopyBranchAll(mapOrigCopy, __from__))
			}
		case *Attribute:
			if __from__ != nil {
				groupTo.Children = append(groupTo.Children, GongCopyBranchAttribute(mapOrigCopy, __from__))
			}
		case *AttributeGroup:
			if __from__ != nil {
				groupTo.Children = append(groupTo.Children, GongCopyBranchAttributeGroup(mapOrigCopy, __from__))
			}
		case *Choice:
			if __from__ != nil {
				groupTo.Children = append(groupTo.Children, GongCopyBranchChoice(mapOrigCopy, __from__))
			}
		case *ComplexType:
			if __from__ != nil {
				groupTo.Children = append(groupTo.Children, GongCopyBranchComplexType(mapOrigCopy, __from__))
			}
		case *Element:
			if __from__ != nil {
				groupTo.Children = append(groupTo.Children, GongCopyBranchElement(mapOrigCopy, __from__))
			}
		case *Extension:
			if __from__ != nil {
				groupTo.Children = append(groupTo.Children, GongCopyBranchExtension(mapOrigCopy, __from__))
			}
		case *Group:
			if __from__ != nil {
				groupTo.Children = append(groupTo.Children, GongCopyBranchGroup(mapOrigCopy, __from__))
			}
		case *Restriction:
			if __from__ != nil {
				groupTo.Children = append(groupTo.Children, GongCopyBranchRestriction(mapOrigCopy, __from__))
			}
		case *Schema:
			if __from__ != nil {
				groupTo.Children = append(groupTo.Children, GongCopyBranchSchema(mapOrigCopy, __from__))
			}
		case *Sequence:
			if __from__ != nil {
				groupTo.Children = append(groupTo.Children, GongCopyBranchSequence(mapOrigCopy, __from__))
			}
		case *SimpleType:
			if __from__ != nil {
				groupTo.Children = append(groupTo.Children, GongCopyBranchSimpleType(mapOrigCopy, __from__))
			}
		}
	}

	return
}

func GongCopyBranchKey(mapOrigCopy map[any]any, keyFrom *Key) (keyTo *Key) {
	var alreadyCopied bool
	keyTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, keyFrom)
	if alreadyCopied {
		return
	}
	keyFrom.GongCopyBasicFields(keyTo)

	//insertion point for the staging of instances referenced by pointers
	if keyFrom.Annotation != nil {
		keyTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, keyFrom.Annotation)
	}
	if keyFrom.Selector != nil {
		keyTo.Selector = GongCopyBranchSelector(mapOrigCopy, keyFrom.Selector)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _fieldxpath := range keyFrom.Fields {
		keyTo.Fields = append(keyTo.Fields, GongCopyBranchFieldXPath(mapOrigCopy, _fieldxpath))
	}

	return
}

func GongCopyBranchKeyRef(mapOrigCopy map[any]any, keyrefFrom *KeyRef) (keyrefTo *KeyRef) {
	var alreadyCopied bool
	keyrefTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, keyrefFrom)
	if alreadyCopied {
		return
	}
	keyrefFrom.GongCopyBasicFields(keyrefTo)

	//insertion point for the staging of instances referenced by pointers
	if keyrefFrom.Annotation != nil {
		keyrefTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, keyrefFrom.Annotation)
	}
	if keyrefFrom.Selector != nil {
		keyrefTo.Selector = GongCopyBranchSelector(mapOrigCopy, keyrefFrom.Selector)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _fieldxpath := range keyrefFrom.Fields {
		keyrefTo.Fields = append(keyrefTo.Fields, GongCopyBranchFieldXPath(mapOrigCopy, _fieldxpath))
	}

	return
}

func GongCopyBranchLength(mapOrigCopy map[any]any, lengthFrom *Length) (lengthTo *Length) {
	var alreadyCopied bool
	lengthTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, lengthFrom)
	if alreadyCopied {
		return
	}
	lengthFrom.GongCopyBasicFields(lengthTo)

	//insertion point for the staging of instances referenced by pointers
	if lengthFrom.Annotation != nil {
		lengthTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, lengthFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchList(mapOrigCopy map[any]any, listFrom *List) (listTo *List) {
	var alreadyCopied bool
	listTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, listFrom)
	if alreadyCopied {
		return
	}
	listFrom.GongCopyBasicFields(listTo)

	//insertion point for the staging of instances referenced by pointers
	if listFrom.Annotation != nil {
		listTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, listFrom.Annotation)
	}
	if listFrom.SimpleType != nil {
		listTo.SimpleType = GongCopyBranchSimpleType(mapOrigCopy, listFrom.SimpleType)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchMaxExclusive(mapOrigCopy map[any]any, maxexclusiveFrom *MaxExclusive) (maxexclusiveTo *MaxExclusive) {
	var alreadyCopied bool
	maxexclusiveTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, maxexclusiveFrom)
	if alreadyCopied {
		return
	}
	maxexclusiveFrom.GongCopyBasicFields(maxexclusiveTo)

	//insertion point for the staging of instances referenced by pointers
	if maxexclusiveFrom.Annotation != nil {
		maxexclusiveTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, maxexclusiveFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchMaxInclusive(mapOrigCopy map[any]any, maxinclusiveFrom *MaxInclusive) (maxinclusiveTo *MaxInclusive) {
	var alreadyCopied bool
	maxinclusiveTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, maxinclusiveFrom)
	if alreadyCopied {
		return
	}
	maxinclusiveFrom.GongCopyBasicFields(maxinclusiveTo)

	//insertion point for the staging of instances referenced by pointers
	if maxinclusiveFrom.Annotation != nil {
		maxinclusiveTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, maxinclusiveFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchMaxLength(mapOrigCopy map[any]any, maxlengthFrom *MaxLength) (maxlengthTo *MaxLength) {
	var alreadyCopied bool
	maxlengthTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, maxlengthFrom)
	if alreadyCopied {
		return
	}
	maxlengthFrom.GongCopyBasicFields(maxlengthTo)

	//insertion point for the staging of instances referenced by pointers
	if maxlengthFrom.Annotation != nil {
		maxlengthTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, maxlengthFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchMinExclusive(mapOrigCopy map[any]any, minexclusiveFrom *MinExclusive) (minexclusiveTo *MinExclusive) {
	var alreadyCopied bool
	minexclusiveTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, minexclusiveFrom)
	if alreadyCopied {
		return
	}
	minexclusiveFrom.GongCopyBasicFields(minexclusiveTo)

	//insertion point for the staging of instances referenced by pointers
	if minexclusiveFrom.Annotation != nil {
		minexclusiveTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, minexclusiveFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchMinInclusive(mapOrigCopy map[any]any, mininclusiveFrom *MinInclusive) (mininclusiveTo *MinInclusive) {
	var alreadyCopied bool
	mininclusiveTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, mininclusiveFrom)
	if alreadyCopied {
		return
	}
	mininclusiveFrom.GongCopyBasicFields(mininclusiveTo)

	//insertion point for the staging of instances referenced by pointers
	if mininclusiveFrom.Annotation != nil {
		mininclusiveTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, mininclusiveFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchMinLength(mapOrigCopy map[any]any, minlengthFrom *MinLength) (minlengthTo *MinLength) {
	var alreadyCopied bool
	minlengthTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, minlengthFrom)
	if alreadyCopied {
		return
	}
	minlengthFrom.GongCopyBasicFields(minlengthTo)

	//insertion point for the staging of instances referenced by pointers
	if minlengthFrom.Annotation != nil {
		minlengthTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, minlengthFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchPattern(mapOrigCopy map[any]any, patternFrom *Pattern) (patternTo *Pattern) {
	var alreadyCopied bool
	patternTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, patternFrom)
	if alreadyCopied {
		return
	}
	patternFrom.GongCopyBasicFields(patternTo)

	//insertion point for the staging of instances referenced by pointers
	if patternFrom.Annotation != nil {
		patternTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, patternFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchRestriction(mapOrigCopy map[any]any, restrictionFrom *Restriction) (restrictionTo *Restriction) {
	var alreadyCopied bool
	restrictionTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, restrictionFrom)
	if alreadyCopied {
		return
	}
	restrictionFrom.GongCopyBasicFields(restrictionTo)

	//insertion point for the staging of instances referenced by pointers
	if restrictionFrom.Annotation != nil {
		restrictionTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, restrictionFrom.Annotation)
	}
	if restrictionFrom.SimpleType != nil {
		restrictionTo.SimpleType = GongCopyBranchSimpleType(mapOrigCopy, restrictionFrom.SimpleType)
	}
	if restrictionFrom.MinInclusive != nil {
		restrictionTo.MinInclusive = GongCopyBranchMinInclusive(mapOrigCopy, restrictionFrom.MinInclusive)
	}
	if restrictionFrom.MaxInclusive != nil {
		restrictionTo.MaxInclusive = GongCopyBranchMaxInclusive(mapOrigCopy, restrictionFrom.MaxInclusive)
	}
	if restrictionFrom.MinExclusive != nil {
		restrictionTo.MinExclusive = GongCopyBranchMinExclusive(mapOrigCopy, restrictionFrom.MinExclusive)
	}
	if restrictionFrom.MaxExclusive != nil {
		restrictionTo.MaxExclusive = GongCopyBranchMaxExclusive(mapOrigCopy, restrictionFrom.MaxExclusive)
	}
	if restrictionFrom.Pattern != nil {
		restrictionTo.Pattern = GongCopyBranchPattern(mapOrigCopy, restrictionFrom.Pattern)
	}
	if restrictionFrom.WhiteSpace != nil {
		restrictionTo.WhiteSpace = GongCopyBranchWhiteSpace(mapOrigCopy, restrictionFrom.WhiteSpace)
	}
	if restrictionFrom.MinLength != nil {
		restrictionTo.MinLength = GongCopyBranchMinLength(mapOrigCopy, restrictionFrom.MinLength)
	}
	if restrictionFrom.MaxLength != nil {
		restrictionTo.MaxLength = GongCopyBranchMaxLength(mapOrigCopy, restrictionFrom.MaxLength)
	}
	if restrictionFrom.Length != nil {
		restrictionTo.Length = GongCopyBranchLength(mapOrigCopy, restrictionFrom.Length)
	}
	if restrictionFrom.TotalDigit != nil {
		restrictionTo.TotalDigit = GongCopyBranchTotalDigit(mapOrigCopy, restrictionFrom.TotalDigit)
	}
	if restrictionFrom.FractionDigit != nil {
		restrictionTo.FractionDigit = GongCopyBranchFractionDigit(mapOrigCopy, restrictionFrom.FractionDigit)
	}
	switch __from__ := restrictionFrom.Parent.(type) {
	case *All:
		if __from__ != nil {
			restrictionTo.Parent = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			restrictionTo.Parent = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			restrictionTo.Parent = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			restrictionTo.Parent = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			restrictionTo.Parent = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			restrictionTo.Parent = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			restrictionTo.Parent = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			restrictionTo.Parent = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			restrictionTo.Parent = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			restrictionTo.Parent = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			restrictionTo.Parent = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			restrictionTo.Parent = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _enumeration := range restrictionFrom.Enumerations {
		restrictionTo.Enumerations = append(restrictionTo.Enumerations, GongCopyBranchEnumeration(mapOrigCopy, _enumeration))
	}
	for _, _sequence := range restrictionFrom.Sequences {
		restrictionTo.Sequences = append(restrictionTo.Sequences, GongCopyBranchSequence(mapOrigCopy, _sequence))
	}
	for _, _all := range restrictionFrom.Alls {
		restrictionTo.Alls = append(restrictionTo.Alls, GongCopyBranchAll(mapOrigCopy, _all))
	}
	for _, _choice := range restrictionFrom.Choices {
		restrictionTo.Choices = append(restrictionTo.Choices, GongCopyBranchChoice(mapOrigCopy, _choice))
	}
	for _, _group := range restrictionFrom.Groups {
		restrictionTo.Groups = append(restrictionTo.Groups, GongCopyBranchGroup(mapOrigCopy, _group))
	}
	for _, _element := range restrictionFrom.Elements {
		restrictionTo.Elements = append(restrictionTo.Elements, GongCopyBranchElement(mapOrigCopy, _element))
	}
	for _, __elem__ := range restrictionFrom.Children {
		switch __from__ := __elem__.(type) {
		case *All:
			if __from__ != nil {
				restrictionTo.Children = append(restrictionTo.Children, GongCopyBranchAll(mapOrigCopy, __from__))
			}
		case *Attribute:
			if __from__ != nil {
				restrictionTo.Children = append(restrictionTo.Children, GongCopyBranchAttribute(mapOrigCopy, __from__))
			}
		case *AttributeGroup:
			if __from__ != nil {
				restrictionTo.Children = append(restrictionTo.Children, GongCopyBranchAttributeGroup(mapOrigCopy, __from__))
			}
		case *Choice:
			if __from__ != nil {
				restrictionTo.Children = append(restrictionTo.Children, GongCopyBranchChoice(mapOrigCopy, __from__))
			}
		case *ComplexType:
			if __from__ != nil {
				restrictionTo.Children = append(restrictionTo.Children, GongCopyBranchComplexType(mapOrigCopy, __from__))
			}
		case *Element:
			if __from__ != nil {
				restrictionTo.Children = append(restrictionTo.Children, GongCopyBranchElement(mapOrigCopy, __from__))
			}
		case *Extension:
			if __from__ != nil {
				restrictionTo.Children = append(restrictionTo.Children, GongCopyBranchExtension(mapOrigCopy, __from__))
			}
		case *Group:
			if __from__ != nil {
				restrictionTo.Children = append(restrictionTo.Children, GongCopyBranchGroup(mapOrigCopy, __from__))
			}
		case *Restriction:
			if __from__ != nil {
				restrictionTo.Children = append(restrictionTo.Children, GongCopyBranchRestriction(mapOrigCopy, __from__))
			}
		case *Schema:
			if __from__ != nil {
				restrictionTo.Children = append(restrictionTo.Children, GongCopyBranchSchema(mapOrigCopy, __from__))
			}
		case *Sequence:
			if __from__ != nil {
				restrictionTo.Children = append(restrictionTo.Children, GongCopyBranchSequence(mapOrigCopy, __from__))
			}
		case *SimpleType:
			if __from__ != nil {
				restrictionTo.Children = append(restrictionTo.Children, GongCopyBranchSimpleType(mapOrigCopy, __from__))
			}
		}
	}
	for _, _attribute := range restrictionFrom.Attributes {
		restrictionTo.Attributes = append(restrictionTo.Attributes, GongCopyBranchAttribute(mapOrigCopy, _attribute))
	}
	for _, _attributegroup := range restrictionFrom.AttributeGroups {
		restrictionTo.AttributeGroups = append(restrictionTo.AttributeGroups, GongCopyBranchAttributeGroup(mapOrigCopy, _attributegroup))
	}

	return
}

func GongCopyBranchSchema(mapOrigCopy map[any]any, schemaFrom *Schema) (schemaTo *Schema) {
	var alreadyCopied bool
	schemaTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, schemaFrom)
	if alreadyCopied {
		return
	}
	schemaFrom.GongCopyBasicFields(schemaTo)

	//insertion point for the staging of instances referenced by pointers
	if schemaFrom.Annotation != nil {
		schemaTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, schemaFrom.Annotation)
	}
	switch __from__ := schemaFrom.Parent.(type) {
	case *All:
		if __from__ != nil {
			schemaTo.Parent = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			schemaTo.Parent = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			schemaTo.Parent = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			schemaTo.Parent = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			schemaTo.Parent = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			schemaTo.Parent = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			schemaTo.Parent = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			schemaTo.Parent = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			schemaTo.Parent = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			schemaTo.Parent = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			schemaTo.Parent = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			schemaTo.Parent = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _xsdimport := range schemaFrom.Imports {
		schemaTo.Imports = append(schemaTo.Imports, GongCopyBranchXSDImport(mapOrigCopy, _xsdimport))
	}
	for _, _xsdinclude := range schemaFrom.Includes {
		schemaTo.Includes = append(schemaTo.Includes, GongCopyBranchXSDInclude(mapOrigCopy, _xsdinclude))
	}
	for _, _element := range schemaFrom.Elements {
		schemaTo.Elements = append(schemaTo.Elements, GongCopyBranchElement(mapOrigCopy, _element))
	}
	for _, _attribute := range schemaFrom.Attributes {
		schemaTo.Attributes = append(schemaTo.Attributes, GongCopyBranchAttribute(mapOrigCopy, _attribute))
	}
	for _, _simpletype := range schemaFrom.SimpleTypes {
		schemaTo.SimpleTypes = append(schemaTo.SimpleTypes, GongCopyBranchSimpleType(mapOrigCopy, _simpletype))
	}
	for _, _complextype := range schemaFrom.ComplexTypes {
		schemaTo.ComplexTypes = append(schemaTo.ComplexTypes, GongCopyBranchComplexType(mapOrigCopy, _complextype))
	}
	for _, _attributegroup := range schemaFrom.AttributeGroups {
		schemaTo.AttributeGroups = append(schemaTo.AttributeGroups, GongCopyBranchAttributeGroup(mapOrigCopy, _attributegroup))
	}
	for _, _group := range schemaFrom.Groups {
		schemaTo.Groups = append(schemaTo.Groups, GongCopyBranchGroup(mapOrigCopy, _group))
	}
	for _, _key := range schemaFrom.Keys {
		schemaTo.Keys = append(schemaTo.Keys, GongCopyBranchKey(mapOrigCopy, _key))
	}
	for _, _unique := range schemaFrom.Uniques {
		schemaTo.Uniques = append(schemaTo.Uniques, GongCopyBranchUnique(mapOrigCopy, _unique))
	}
	for _, _keyref := range schemaFrom.KeyRefs {
		schemaTo.KeyRefs = append(schemaTo.KeyRefs, GongCopyBranchKeyRef(mapOrigCopy, _keyref))
	}
	for _, __elem__ := range schemaFrom.Children {
		switch __from__ := __elem__.(type) {
		case *All:
			if __from__ != nil {
				schemaTo.Children = append(schemaTo.Children, GongCopyBranchAll(mapOrigCopy, __from__))
			}
		case *Attribute:
			if __from__ != nil {
				schemaTo.Children = append(schemaTo.Children, GongCopyBranchAttribute(mapOrigCopy, __from__))
			}
		case *AttributeGroup:
			if __from__ != nil {
				schemaTo.Children = append(schemaTo.Children, GongCopyBranchAttributeGroup(mapOrigCopy, __from__))
			}
		case *Choice:
			if __from__ != nil {
				schemaTo.Children = append(schemaTo.Children, GongCopyBranchChoice(mapOrigCopy, __from__))
			}
		case *ComplexType:
			if __from__ != nil {
				schemaTo.Children = append(schemaTo.Children, GongCopyBranchComplexType(mapOrigCopy, __from__))
			}
		case *Element:
			if __from__ != nil {
				schemaTo.Children = append(schemaTo.Children, GongCopyBranchElement(mapOrigCopy, __from__))
			}
		case *Extension:
			if __from__ != nil {
				schemaTo.Children = append(schemaTo.Children, GongCopyBranchExtension(mapOrigCopy, __from__))
			}
		case *Group:
			if __from__ != nil {
				schemaTo.Children = append(schemaTo.Children, GongCopyBranchGroup(mapOrigCopy, __from__))
			}
		case *Restriction:
			if __from__ != nil {
				schemaTo.Children = append(schemaTo.Children, GongCopyBranchRestriction(mapOrigCopy, __from__))
			}
		case *Schema:
			if __from__ != nil {
				schemaTo.Children = append(schemaTo.Children, GongCopyBranchSchema(mapOrigCopy, __from__))
			}
		case *Sequence:
			if __from__ != nil {
				schemaTo.Children = append(schemaTo.Children, GongCopyBranchSequence(mapOrigCopy, __from__))
			}
		case *SimpleType:
			if __from__ != nil {
				schemaTo.Children = append(schemaTo.Children, GongCopyBranchSimpleType(mapOrigCopy, __from__))
			}
		}
	}

	return
}

func GongCopyBranchSelector(mapOrigCopy map[any]any, selectorFrom *Selector) (selectorTo *Selector) {
	var alreadyCopied bool
	selectorTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, selectorFrom)
	if alreadyCopied {
		return
	}
	selectorFrom.GongCopyBasicFields(selectorTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchSequence(mapOrigCopy map[any]any, sequenceFrom *Sequence) (sequenceTo *Sequence) {
	var alreadyCopied bool
	sequenceTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, sequenceFrom)
	if alreadyCopied {
		return
	}
	sequenceFrom.GongCopyBasicFields(sequenceTo)

	//insertion point for the staging of instances referenced by pointers
	if sequenceFrom.Annotation != nil {
		sequenceTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, sequenceFrom.Annotation)
	}
	switch __from__ := sequenceFrom.Parent.(type) {
	case *All:
		if __from__ != nil {
			sequenceTo.Parent = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			sequenceTo.Parent = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			sequenceTo.Parent = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			sequenceTo.Parent = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			sequenceTo.Parent = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			sequenceTo.Parent = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			sequenceTo.Parent = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			sequenceTo.Parent = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			sequenceTo.Parent = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			sequenceTo.Parent = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			sequenceTo.Parent = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			sequenceTo.Parent = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}
	switch __from__ := sequenceFrom.OuterParticle.(type) {
	case *All:
		if __from__ != nil {
			sequenceTo.OuterParticle = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			sequenceTo.OuterParticle = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			sequenceTo.OuterParticle = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			sequenceTo.OuterParticle = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			sequenceTo.OuterParticle = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			sequenceTo.OuterParticle = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			sequenceTo.OuterParticle = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			sequenceTo.OuterParticle = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			sequenceTo.OuterParticle = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			sequenceTo.OuterParticle = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			sequenceTo.OuterParticle = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			sequenceTo.OuterParticle = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range sequenceFrom.Sequences {
		sequenceTo.Sequences = append(sequenceTo.Sequences, GongCopyBranchSequence(mapOrigCopy, _sequence))
	}
	for _, _all := range sequenceFrom.Alls {
		sequenceTo.Alls = append(sequenceTo.Alls, GongCopyBranchAll(mapOrigCopy, _all))
	}
	for _, _choice := range sequenceFrom.Choices {
		sequenceTo.Choices = append(sequenceTo.Choices, GongCopyBranchChoice(mapOrigCopy, _choice))
	}
	for _, _group := range sequenceFrom.Groups {
		sequenceTo.Groups = append(sequenceTo.Groups, GongCopyBranchGroup(mapOrigCopy, _group))
	}
	for _, _element := range sequenceFrom.Elements {
		sequenceTo.Elements = append(sequenceTo.Elements, GongCopyBranchElement(mapOrigCopy, _element))
	}
	for _, __elem__ := range sequenceFrom.Children {
		switch __from__ := __elem__.(type) {
		case *All:
			if __from__ != nil {
				sequenceTo.Children = append(sequenceTo.Children, GongCopyBranchAll(mapOrigCopy, __from__))
			}
		case *Attribute:
			if __from__ != nil {
				sequenceTo.Children = append(sequenceTo.Children, GongCopyBranchAttribute(mapOrigCopy, __from__))
			}
		case *AttributeGroup:
			if __from__ != nil {
				sequenceTo.Children = append(sequenceTo.Children, GongCopyBranchAttributeGroup(mapOrigCopy, __from__))
			}
		case *Choice:
			if __from__ != nil {
				sequenceTo.Children = append(sequenceTo.Children, GongCopyBranchChoice(mapOrigCopy, __from__))
			}
		case *ComplexType:
			if __from__ != nil {
				sequenceTo.Children = append(sequenceTo.Children, GongCopyBranchComplexType(mapOrigCopy, __from__))
			}
		case *Element:
			if __from__ != nil {
				sequenceTo.Children = append(sequenceTo.Children, GongCopyBranchElement(mapOrigCopy, __from__))
			}
		case *Extension:
			if __from__ != nil {
				sequenceTo.Children = append(sequenceTo.Children, GongCopyBranchExtension(mapOrigCopy, __from__))
			}
		case *Group:
			if __from__ != nil {
				sequenceTo.Children = append(sequenceTo.Children, GongCopyBranchGroup(mapOrigCopy, __from__))
			}
		case *Restriction:
			if __from__ != nil {
				sequenceTo.Children = append(sequenceTo.Children, GongCopyBranchRestriction(mapOrigCopy, __from__))
			}
		case *Schema:
			if __from__ != nil {
				sequenceTo.Children = append(sequenceTo.Children, GongCopyBranchSchema(mapOrigCopy, __from__))
			}
		case *Sequence:
			if __from__ != nil {
				sequenceTo.Children = append(sequenceTo.Children, GongCopyBranchSequence(mapOrigCopy, __from__))
			}
		case *SimpleType:
			if __from__ != nil {
				sequenceTo.Children = append(sequenceTo.Children, GongCopyBranchSimpleType(mapOrigCopy, __from__))
			}
		}
	}

	return
}

func GongCopyBranchSimpleContent(mapOrigCopy map[any]any, simplecontentFrom *SimpleContent) (simplecontentTo *SimpleContent) {
	var alreadyCopied bool
	simplecontentTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, simplecontentFrom)
	if alreadyCopied {
		return
	}
	simplecontentFrom.GongCopyBasicFields(simplecontentTo)

	//insertion point for the staging of instances referenced by pointers
	if simplecontentFrom.Extension != nil {
		simplecontentTo.Extension = GongCopyBranchExtension(mapOrigCopy, simplecontentFrom.Extension)
	}
	if simplecontentFrom.Restriction != nil {
		simplecontentTo.Restriction = GongCopyBranchRestriction(mapOrigCopy, simplecontentFrom.Restriction)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchSimpleType(mapOrigCopy map[any]any, simpletypeFrom *SimpleType) (simpletypeTo *SimpleType) {
	var alreadyCopied bool
	simpletypeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, simpletypeFrom)
	if alreadyCopied {
		return
	}
	simpletypeFrom.GongCopyBasicFields(simpletypeTo)

	//insertion point for the staging of instances referenced by pointers
	if simpletypeFrom.Annotation != nil {
		simpletypeTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, simpletypeFrom.Annotation)
	}
	if simpletypeFrom.Restriction != nil {
		simpletypeTo.Restriction = GongCopyBranchRestriction(mapOrigCopy, simpletypeFrom.Restriction)
	}
	if simpletypeFrom.Union != nil {
		simpletypeTo.Union = GongCopyBranchUnion(mapOrigCopy, simpletypeFrom.Union)
	}
	if simpletypeFrom.List != nil {
		simpletypeTo.List = GongCopyBranchList(mapOrigCopy, simpletypeFrom.List)
	}
	switch __from__ := simpletypeFrom.Parent.(type) {
	case *All:
		if __from__ != nil {
			simpletypeTo.Parent = GongCopyBranchAll(mapOrigCopy, __from__)
		}
	case *Attribute:
		if __from__ != nil {
			simpletypeTo.Parent = GongCopyBranchAttribute(mapOrigCopy, __from__)
		}
	case *AttributeGroup:
		if __from__ != nil {
			simpletypeTo.Parent = GongCopyBranchAttributeGroup(mapOrigCopy, __from__)
		}
	case *Choice:
		if __from__ != nil {
			simpletypeTo.Parent = GongCopyBranchChoice(mapOrigCopy, __from__)
		}
	case *ComplexType:
		if __from__ != nil {
			simpletypeTo.Parent = GongCopyBranchComplexType(mapOrigCopy, __from__)
		}
	case *Element:
		if __from__ != nil {
			simpletypeTo.Parent = GongCopyBranchElement(mapOrigCopy, __from__)
		}
	case *Extension:
		if __from__ != nil {
			simpletypeTo.Parent = GongCopyBranchExtension(mapOrigCopy, __from__)
		}
	case *Group:
		if __from__ != nil {
			simpletypeTo.Parent = GongCopyBranchGroup(mapOrigCopy, __from__)
		}
	case *Restriction:
		if __from__ != nil {
			simpletypeTo.Parent = GongCopyBranchRestriction(mapOrigCopy, __from__)
		}
	case *Schema:
		if __from__ != nil {
			simpletypeTo.Parent = GongCopyBranchSchema(mapOrigCopy, __from__)
		}
	case *Sequence:
		if __from__ != nil {
			simpletypeTo.Parent = GongCopyBranchSequence(mapOrigCopy, __from__)
		}
	case *SimpleType:
		if __from__ != nil {
			simpletypeTo.Parent = GongCopyBranchSimpleType(mapOrigCopy, __from__)
		}
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, __elem__ := range simpletypeFrom.Children {
		switch __from__ := __elem__.(type) {
		case *All:
			if __from__ != nil {
				simpletypeTo.Children = append(simpletypeTo.Children, GongCopyBranchAll(mapOrigCopy, __from__))
			}
		case *Attribute:
			if __from__ != nil {
				simpletypeTo.Children = append(simpletypeTo.Children, GongCopyBranchAttribute(mapOrigCopy, __from__))
			}
		case *AttributeGroup:
			if __from__ != nil {
				simpletypeTo.Children = append(simpletypeTo.Children, GongCopyBranchAttributeGroup(mapOrigCopy, __from__))
			}
		case *Choice:
			if __from__ != nil {
				simpletypeTo.Children = append(simpletypeTo.Children, GongCopyBranchChoice(mapOrigCopy, __from__))
			}
		case *ComplexType:
			if __from__ != nil {
				simpletypeTo.Children = append(simpletypeTo.Children, GongCopyBranchComplexType(mapOrigCopy, __from__))
			}
		case *Element:
			if __from__ != nil {
				simpletypeTo.Children = append(simpletypeTo.Children, GongCopyBranchElement(mapOrigCopy, __from__))
			}
		case *Extension:
			if __from__ != nil {
				simpletypeTo.Children = append(simpletypeTo.Children, GongCopyBranchExtension(mapOrigCopy, __from__))
			}
		case *Group:
			if __from__ != nil {
				simpletypeTo.Children = append(simpletypeTo.Children, GongCopyBranchGroup(mapOrigCopy, __from__))
			}
		case *Restriction:
			if __from__ != nil {
				simpletypeTo.Children = append(simpletypeTo.Children, GongCopyBranchRestriction(mapOrigCopy, __from__))
			}
		case *Schema:
			if __from__ != nil {
				simpletypeTo.Children = append(simpletypeTo.Children, GongCopyBranchSchema(mapOrigCopy, __from__))
			}
		case *Sequence:
			if __from__ != nil {
				simpletypeTo.Children = append(simpletypeTo.Children, GongCopyBranchSequence(mapOrigCopy, __from__))
			}
		case *SimpleType:
			if __from__ != nil {
				simpletypeTo.Children = append(simpletypeTo.Children, GongCopyBranchSimpleType(mapOrigCopy, __from__))
			}
		}
	}

	return
}

func GongCopyBranchTotalDigit(mapOrigCopy map[any]any, totaldigitFrom *TotalDigit) (totaldigitTo *TotalDigit) {
	var alreadyCopied bool
	totaldigitTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, totaldigitFrom)
	if alreadyCopied {
		return
	}
	totaldigitFrom.GongCopyBasicFields(totaldigitTo)

	//insertion point for the staging of instances referenced by pointers
	if totaldigitFrom.Annotation != nil {
		totaldigitTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, totaldigitFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchUnion(mapOrigCopy map[any]any, unionFrom *Union) (unionTo *Union) {
	var alreadyCopied bool
	unionTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, unionFrom)
	if alreadyCopied {
		return
	}
	unionFrom.GongCopyBasicFields(unionTo)

	//insertion point for the staging of instances referenced by pointers
	if unionFrom.Annotation != nil {
		unionTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, unionFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _simpletype := range unionFrom.SimpleTypes {
		unionTo.SimpleTypes = append(unionTo.SimpleTypes, GongCopyBranchSimpleType(mapOrigCopy, _simpletype))
	}

	return
}

func GongCopyBranchUnique(mapOrigCopy map[any]any, uniqueFrom *Unique) (uniqueTo *Unique) {
	var alreadyCopied bool
	uniqueTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, uniqueFrom)
	if alreadyCopied {
		return
	}
	uniqueFrom.GongCopyBasicFields(uniqueTo)

	//insertion point for the staging of instances referenced by pointers
	if uniqueFrom.Annotation != nil {
		uniqueTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, uniqueFrom.Annotation)
	}
	if uniqueFrom.Selector != nil {
		uniqueTo.Selector = GongCopyBranchSelector(mapOrigCopy, uniqueFrom.Selector)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _fieldxpath := range uniqueFrom.Fields {
		uniqueTo.Fields = append(uniqueTo.Fields, GongCopyBranchFieldXPath(mapOrigCopy, _fieldxpath))
	}

	return
}

func GongCopyBranchWhiteSpace(mapOrigCopy map[any]any, whitespaceFrom *WhiteSpace) (whitespaceTo *WhiteSpace) {
	var alreadyCopied bool
	whitespaceTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, whitespaceFrom)
	if alreadyCopied {
		return
	}
	whitespaceFrom.GongCopyBasicFields(whitespaceTo)

	//insertion point for the staging of instances referenced by pointers
	if whitespaceFrom.Annotation != nil {
		whitespaceTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, whitespaceFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchXSDImport(mapOrigCopy map[any]any, xsdimportFrom *XSDImport) (xsdimportTo *XSDImport) {
	var alreadyCopied bool
	xsdimportTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, xsdimportFrom)
	if alreadyCopied {
		return
	}
	xsdimportFrom.GongCopyBasicFields(xsdimportTo)

	//insertion point for the staging of instances referenced by pointers
	if xsdimportFrom.Annotation != nil {
		xsdimportTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, xsdimportFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchXSDInclude(mapOrigCopy map[any]any, xsdincludeFrom *XSDInclude) (xsdincludeTo *XSDInclude) {
	var alreadyCopied bool
	xsdincludeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, xsdincludeFrom)
	if alreadyCopied {
		return
	}
	xsdincludeFrom.GongCopyBasicFields(xsdincludeTo)

	//insertion point for the staging of instances referenced by pointers
	if xsdincludeFrom.Annotation != nil {
		xsdincludeTo.Annotation = GongCopyBranchAnnotation(mapOrigCopy, xsdincludeFrom.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

// UnstageBranch stages instance and apply UnstageBranch on all gongstruct instances that are
// referenced by pointers or slices of pointers of the insance
//
// the algorithm stops along the course of graph if a vertex is already staged
// UnstageBranch is the Stage method that unstages instance and applies UnstageBranch recursively.
func (stage *Stage) UnstageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongUnstageBranch(stage)
	}
}

// insertion point for unstage branch per struct
func (all *All) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(all) {
		return
	}

	all.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if all.Annotation != nil {
		stage.UnstageBranch(all.Annotation)
	}
	if __inst__, ok := GongUnwrapInterface(all.Parent); ok {
		stage.UnstageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range all.Sequences {
		stage.UnstageBranch(_sequence)
	}
	for _, _all := range all.Alls {
		stage.UnstageBranch(_all)
	}
	for _, _choice := range all.Choices {
		stage.UnstageBranch(_choice)
	}
	for _, _group := range all.Groups {
		stage.UnstageBranch(_group)
	}
	for _, _element := range all.Elements {
		stage.UnstageBranch(_element)
	}
	for _, __raw__ := range all.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.UnstageBranch(__inst__)
		}
	}

}

func (annotation *Annotation) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(annotation) {
		return
	}

	annotation.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _documentation := range annotation.Documentations {
		stage.UnstageBranch(_documentation)
	}

}

func (attribute *Attribute) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(attribute) {
		return
	}

	attribute.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if attribute.Annotation != nil {
		stage.UnstageBranch(attribute.Annotation)
	}
	if attribute.InnerSimpleType != nil {
		stage.UnstageBranch(attribute.InnerSimpleType)
	}
	if __inst__, ok := GongUnwrapInterface(attribute.Parent); ok {
		stage.UnstageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, __raw__ := range attribute.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.UnstageBranch(__inst__)
		}
	}

}

func (attributegroup *AttributeGroup) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(attributegroup) {
		return
	}

	attributegroup.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if attributegroup.Annotation != nil {
		stage.UnstageBranch(attributegroup.Annotation)
	}
	if __inst__, ok := GongUnwrapInterface(attributegroup.Parent); ok {
		stage.UnstageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _attributegroup := range attributegroup.AttributeGroups {
		stage.UnstageBranch(_attributegroup)
	}
	for _, _attribute := range attributegroup.Attributes {
		stage.UnstageBranch(_attribute)
	}
	for _, __raw__ := range attributegroup.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.UnstageBranch(__inst__)
		}
	}

}

func (choice *Choice) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(choice) {
		return
	}

	choice.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if choice.Annotation != nil {
		stage.UnstageBranch(choice.Annotation)
	}
	if __inst__, ok := GongUnwrapInterface(choice.Parent); ok {
		stage.UnstageBranch(__inst__)
	}
	if __inst__, ok := GongUnwrapInterface(choice.OuterParticle); ok {
		stage.UnstageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range choice.Sequences {
		stage.UnstageBranch(_sequence)
	}
	for _, _all := range choice.Alls {
		stage.UnstageBranch(_all)
	}
	for _, _choice := range choice.Choices {
		stage.UnstageBranch(_choice)
	}
	for _, _group := range choice.Groups {
		stage.UnstageBranch(_group)
	}
	for _, _element := range choice.Elements {
		stage.UnstageBranch(_element)
	}
	for _, __raw__ := range choice.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.UnstageBranch(__inst__)
		}
	}

}

func (complexcontent *ComplexContent) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(complexcontent) {
		return
	}

	complexcontent.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if complexcontent.Annotation != nil {
		stage.UnstageBranch(complexcontent.Annotation)
	}
	if complexcontent.Extension != nil {
		stage.UnstageBranch(complexcontent.Extension)
	}
	if complexcontent.Restriction != nil {
		stage.UnstageBranch(complexcontent.Restriction)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (complextype *ComplexType) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(complextype) {
		return
	}

	complextype.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if complextype.OuterElement != nil {
		stage.UnstageBranch(complextype.OuterElement)
	}
	if complextype.Annotation != nil {
		stage.UnstageBranch(complextype.Annotation)
	}
	if __inst__, ok := GongUnwrapInterface(complextype.Parent); ok {
		stage.UnstageBranch(__inst__)
	}
	if complextype.Extension != nil {
		stage.UnstageBranch(complextype.Extension)
	}
	if complextype.SimpleContent != nil {
		stage.UnstageBranch(complextype.SimpleContent)
	}
	if complextype.ComplexContent != nil {
		stage.UnstageBranch(complextype.ComplexContent)
	}
	if __inst__, ok := GongUnwrapInterface(complextype.OuterParticle); ok {
		stage.UnstageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range complextype.Sequences {
		stage.UnstageBranch(_sequence)
	}
	for _, _all := range complextype.Alls {
		stage.UnstageBranch(_all)
	}
	for _, _choice := range complextype.Choices {
		stage.UnstageBranch(_choice)
	}
	for _, _group := range complextype.Groups {
		stage.UnstageBranch(_group)
	}
	for _, _element := range complextype.Elements {
		stage.UnstageBranch(_element)
	}
	for _, __raw__ := range complextype.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.UnstageBranch(__inst__)
		}
	}
	for _, _attribute := range complextype.Attributes {
		stage.UnstageBranch(_attribute)
	}
	for _, _attributegroup := range complextype.AttributeGroups {
		stage.UnstageBranch(_attributegroup)
	}

}

func (documentation *Documentation) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(documentation) {
		return
	}

	documentation.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (element *Element) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(element) {
		return
	}

	element.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if __inst__, ok := GongUnwrapInterface(element.Parent); ok {
		stage.UnstageBranch(__inst__)
	}
	if element.Annotation != nil {
		stage.UnstageBranch(element.Annotation)
	}
	if element.SimpleType != nil {
		stage.UnstageBranch(element.SimpleType)
	}
	if element.ComplexType != nil {
		stage.UnstageBranch(element.ComplexType)
	}
	if __inst__, ok := GongUnwrapInterface(element.OuterParticle); ok {
		stage.UnstageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, __raw__ := range element.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.UnstageBranch(__inst__)
		}
	}
	for _, _group := range element.Groups {
		stage.UnstageBranch(_group)
	}
	for _, _key := range element.Keys {
		stage.UnstageBranch(_key)
	}
	for _, _unique := range element.Uniques {
		stage.UnstageBranch(_unique)
	}
	for _, _keyref := range element.KeyRefs {
		stage.UnstageBranch(_keyref)
	}

}

func (enumeration *Enumeration) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(enumeration) {
		return
	}

	enumeration.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if enumeration.Annotation != nil {
		stage.UnstageBranch(enumeration.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (extension *Extension) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(extension) {
		return
	}

	extension.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if __inst__, ok := GongUnwrapInterface(extension.Parent); ok {
		stage.UnstageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range extension.Sequences {
		stage.UnstageBranch(_sequence)
	}
	for _, _all := range extension.Alls {
		stage.UnstageBranch(_all)
	}
	for _, _choice := range extension.Choices {
		stage.UnstageBranch(_choice)
	}
	for _, _group := range extension.Groups {
		stage.UnstageBranch(_group)
	}
	for _, _element := range extension.Elements {
		stage.UnstageBranch(_element)
	}
	for _, __raw__ := range extension.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.UnstageBranch(__inst__)
		}
	}
	for _, _attribute := range extension.Attributes {
		stage.UnstageBranch(_attribute)
	}
	for _, _attributegroup := range extension.AttributeGroups {
		stage.UnstageBranch(_attributegroup)
	}

}

func (fieldxpath *FieldXPath) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(fieldxpath) {
		return
	}

	fieldxpath.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (fractiondigit *FractionDigit) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(fractiondigit) {
		return
	}

	fractiondigit.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if fractiondigit.Annotation != nil {
		stage.UnstageBranch(fractiondigit.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (group *Group) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(group) {
		return
	}

	group.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if group.Annotation != nil {
		stage.UnstageBranch(group.Annotation)
	}
	if group.OuterElement != nil {
		stage.UnstageBranch(group.OuterElement)
	}
	if __inst__, ok := GongUnwrapInterface(group.Parent); ok {
		stage.UnstageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range group.Sequences {
		stage.UnstageBranch(_sequence)
	}
	for _, _all := range group.Alls {
		stage.UnstageBranch(_all)
	}
	for _, _choice := range group.Choices {
		stage.UnstageBranch(_choice)
	}
	for _, _group := range group.Groups {
		stage.UnstageBranch(_group)
	}
	for _, _element := range group.Elements {
		stage.UnstageBranch(_element)
	}
	for _, __raw__ := range group.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.UnstageBranch(__inst__)
		}
	}

}

func (key *Key) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(key) {
		return
	}

	key.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if key.Annotation != nil {
		stage.UnstageBranch(key.Annotation)
	}
	if key.Selector != nil {
		stage.UnstageBranch(key.Selector)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _fieldxpath := range key.Fields {
		stage.UnstageBranch(_fieldxpath)
	}

}

func (keyref *KeyRef) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(keyref) {
		return
	}

	keyref.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if keyref.Annotation != nil {
		stage.UnstageBranch(keyref.Annotation)
	}
	if keyref.Selector != nil {
		stage.UnstageBranch(keyref.Selector)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _fieldxpath := range keyref.Fields {
		stage.UnstageBranch(_fieldxpath)
	}

}

func (length *Length) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(length) {
		return
	}

	length.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if length.Annotation != nil {
		stage.UnstageBranch(length.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (list *List) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(list) {
		return
	}

	list.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if list.Annotation != nil {
		stage.UnstageBranch(list.Annotation)
	}
	if list.SimpleType != nil {
		stage.UnstageBranch(list.SimpleType)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (maxexclusive *MaxExclusive) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(maxexclusive) {
		return
	}

	maxexclusive.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if maxexclusive.Annotation != nil {
		stage.UnstageBranch(maxexclusive.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (maxinclusive *MaxInclusive) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(maxinclusive) {
		return
	}

	maxinclusive.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if maxinclusive.Annotation != nil {
		stage.UnstageBranch(maxinclusive.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (maxlength *MaxLength) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(maxlength) {
		return
	}

	maxlength.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if maxlength.Annotation != nil {
		stage.UnstageBranch(maxlength.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (minexclusive *MinExclusive) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(minexclusive) {
		return
	}

	minexclusive.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if minexclusive.Annotation != nil {
		stage.UnstageBranch(minexclusive.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (mininclusive *MinInclusive) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(mininclusive) {
		return
	}

	mininclusive.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if mininclusive.Annotation != nil {
		stage.UnstageBranch(mininclusive.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (minlength *MinLength) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(minlength) {
		return
	}

	minlength.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if minlength.Annotation != nil {
		stage.UnstageBranch(minlength.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (pattern *Pattern) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(pattern) {
		return
	}

	pattern.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if pattern.Annotation != nil {
		stage.UnstageBranch(pattern.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (restriction *Restriction) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(restriction) {
		return
	}

	restriction.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if restriction.Annotation != nil {
		stage.UnstageBranch(restriction.Annotation)
	}
	if restriction.SimpleType != nil {
		stage.UnstageBranch(restriction.SimpleType)
	}
	if restriction.MinInclusive != nil {
		stage.UnstageBranch(restriction.MinInclusive)
	}
	if restriction.MaxInclusive != nil {
		stage.UnstageBranch(restriction.MaxInclusive)
	}
	if restriction.MinExclusive != nil {
		stage.UnstageBranch(restriction.MinExclusive)
	}
	if restriction.MaxExclusive != nil {
		stage.UnstageBranch(restriction.MaxExclusive)
	}
	if restriction.Pattern != nil {
		stage.UnstageBranch(restriction.Pattern)
	}
	if restriction.WhiteSpace != nil {
		stage.UnstageBranch(restriction.WhiteSpace)
	}
	if restriction.MinLength != nil {
		stage.UnstageBranch(restriction.MinLength)
	}
	if restriction.MaxLength != nil {
		stage.UnstageBranch(restriction.MaxLength)
	}
	if restriction.Length != nil {
		stage.UnstageBranch(restriction.Length)
	}
	if restriction.TotalDigit != nil {
		stage.UnstageBranch(restriction.TotalDigit)
	}
	if restriction.FractionDigit != nil {
		stage.UnstageBranch(restriction.FractionDigit)
	}
	if __inst__, ok := GongUnwrapInterface(restriction.Parent); ok {
		stage.UnstageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _enumeration := range restriction.Enumerations {
		stage.UnstageBranch(_enumeration)
	}
	for _, _sequence := range restriction.Sequences {
		stage.UnstageBranch(_sequence)
	}
	for _, _all := range restriction.Alls {
		stage.UnstageBranch(_all)
	}
	for _, _choice := range restriction.Choices {
		stage.UnstageBranch(_choice)
	}
	for _, _group := range restriction.Groups {
		stage.UnstageBranch(_group)
	}
	for _, _element := range restriction.Elements {
		stage.UnstageBranch(_element)
	}
	for _, __raw__ := range restriction.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.UnstageBranch(__inst__)
		}
	}
	for _, _attribute := range restriction.Attributes {
		stage.UnstageBranch(_attribute)
	}
	for _, _attributegroup := range restriction.AttributeGroups {
		stage.UnstageBranch(_attributegroup)
	}

}

func (schema *Schema) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(schema) {
		return
	}

	schema.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if schema.Annotation != nil {
		stage.UnstageBranch(schema.Annotation)
	}
	if __inst__, ok := GongUnwrapInterface(schema.Parent); ok {
		stage.UnstageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _xsdimport := range schema.Imports {
		stage.UnstageBranch(_xsdimport)
	}
	for _, _xsdinclude := range schema.Includes {
		stage.UnstageBranch(_xsdinclude)
	}
	for _, _element := range schema.Elements {
		stage.UnstageBranch(_element)
	}
	for _, _attribute := range schema.Attributes {
		stage.UnstageBranch(_attribute)
	}
	for _, _simpletype := range schema.SimpleTypes {
		stage.UnstageBranch(_simpletype)
	}
	for _, _complextype := range schema.ComplexTypes {
		stage.UnstageBranch(_complextype)
	}
	for _, _attributegroup := range schema.AttributeGroups {
		stage.UnstageBranch(_attributegroup)
	}
	for _, _group := range schema.Groups {
		stage.UnstageBranch(_group)
	}
	for _, _key := range schema.Keys {
		stage.UnstageBranch(_key)
	}
	for _, _unique := range schema.Uniques {
		stage.UnstageBranch(_unique)
	}
	for _, _keyref := range schema.KeyRefs {
		stage.UnstageBranch(_keyref)
	}
	for _, __raw__ := range schema.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.UnstageBranch(__inst__)
		}
	}

}

func (selector *Selector) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(selector) {
		return
	}

	selector.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (sequence *Sequence) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(sequence) {
		return
	}

	sequence.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if sequence.Annotation != nil {
		stage.UnstageBranch(sequence.Annotation)
	}
	if __inst__, ok := GongUnwrapInterface(sequence.Parent); ok {
		stage.UnstageBranch(__inst__)
	}
	if __inst__, ok := GongUnwrapInterface(sequence.OuterParticle); ok {
		stage.UnstageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _sequence := range sequence.Sequences {
		stage.UnstageBranch(_sequence)
	}
	for _, _all := range sequence.Alls {
		stage.UnstageBranch(_all)
	}
	for _, _choice := range sequence.Choices {
		stage.UnstageBranch(_choice)
	}
	for _, _group := range sequence.Groups {
		stage.UnstageBranch(_group)
	}
	for _, _element := range sequence.Elements {
		stage.UnstageBranch(_element)
	}
	for _, __raw__ := range sequence.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.UnstageBranch(__inst__)
		}
	}

}

func (simplecontent *SimpleContent) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(simplecontent) {
		return
	}

	simplecontent.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if simplecontent.Extension != nil {
		stage.UnstageBranch(simplecontent.Extension)
	}
	if simplecontent.Restriction != nil {
		stage.UnstageBranch(simplecontent.Restriction)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (simpletype *SimpleType) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(simpletype) {
		return
	}

	simpletype.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if simpletype.Annotation != nil {
		stage.UnstageBranch(simpletype.Annotation)
	}
	if simpletype.Restriction != nil {
		stage.UnstageBranch(simpletype.Restriction)
	}
	if simpletype.Union != nil {
		stage.UnstageBranch(simpletype.Union)
	}
	if simpletype.List != nil {
		stage.UnstageBranch(simpletype.List)
	}
	if __inst__, ok := GongUnwrapInterface(simpletype.Parent); ok {
		stage.UnstageBranch(__inst__)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, __raw__ := range simpletype.Children {
		if __inst__, ok := GongUnwrapInterface(__raw__); ok {
			stage.UnstageBranch(__inst__)
		}
	}

}

func (totaldigit *TotalDigit) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(totaldigit) {
		return
	}

	totaldigit.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if totaldigit.Annotation != nil {
		stage.UnstageBranch(totaldigit.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (union *Union) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(union) {
		return
	}

	union.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if union.Annotation != nil {
		stage.UnstageBranch(union.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _simpletype := range union.SimpleTypes {
		stage.UnstageBranch(_simpletype)
	}

}

func (unique *Unique) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(unique) {
		return
	}

	unique.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if unique.Annotation != nil {
		stage.UnstageBranch(unique.Annotation)
	}
	if unique.Selector != nil {
		stage.UnstageBranch(unique.Selector)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _fieldxpath := range unique.Fields {
		stage.UnstageBranch(_fieldxpath)
	}

}

func (whitespace *WhiteSpace) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(whitespace) {
		return
	}

	whitespace.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if whitespace.Annotation != nil {
		stage.UnstageBranch(whitespace.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (xsdimport *XSDImport) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(xsdimport) {
		return
	}

	xsdimport.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if xsdimport.Annotation != nil {
		stage.UnstageBranch(xsdimport.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (xsdinclude *XSDInclude) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(xsdinclude) {
		return
	}

	xsdinclude.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if xsdinclude.Annotation != nil {
		stage.UnstageBranch(xsdinclude.Annotation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

// insertion point for pointer reconstruction from references
func (reference *All) GongReconstructPointersFromReferences(stage *Stage, instance *All) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructInterfaceFromReferences(stage, &reference.Parent, instance.Parent)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Sequences, stage.Sequences_reference, instance.Sequences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Alls, stage.Alls_reference, instance.Alls)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Choices, stage.Choices_reference, instance.Choices)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Groups, stage.Groups_reference, instance.Groups)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Elements, stage.Elements_reference, instance.Elements)
	__gong__reconstructSliceOfInterfacesFromReferences(stage, &reference.Children, instance.Children)
}

func (reference *Annotation) GongReconstructPointersFromReferences(stage *Stage, instance *Annotation) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Documentations, stage.Documentations_reference, instance.Documentations)
}

func (reference *Attribute) GongReconstructPointersFromReferences(stage *Stage, instance *Attribute) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructPointer(&reference.InnerSimpleType, stage.SimpleTypes_reference, instance.InnerSimpleType)
	__gong__reconstructInterfaceFromReferences(stage, &reference.Parent, instance.Parent)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfInterfacesFromReferences(stage, &reference.Children, instance.Children)
}

func (reference *AttributeGroup) GongReconstructPointersFromReferences(stage *Stage, instance *AttributeGroup) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructInterfaceFromReferences(stage, &reference.Parent, instance.Parent)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.AttributeGroups, stage.AttributeGroups_reference, instance.AttributeGroups)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Attributes, stage.Attributes_reference, instance.Attributes)
	__gong__reconstructSliceOfInterfacesFromReferences(stage, &reference.Children, instance.Children)
}

func (reference *Choice) GongReconstructPointersFromReferences(stage *Stage, instance *Choice) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructInterfaceFromReferences(stage, &reference.Parent, instance.Parent)
	__gong__reconstructInterfaceFromReferences(stage, &reference.OuterParticle, instance.OuterParticle)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Sequences, stage.Sequences_reference, instance.Sequences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Alls, stage.Alls_reference, instance.Alls)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Choices, stage.Choices_reference, instance.Choices)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Groups, stage.Groups_reference, instance.Groups)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Elements, stage.Elements_reference, instance.Elements)
	__gong__reconstructSliceOfInterfacesFromReferences(stage, &reference.Children, instance.Children)
}

func (reference *ComplexContent) GongReconstructPointersFromReferences(stage *Stage, instance *ComplexContent) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructPointer(&reference.Extension, stage.Extensions_reference, instance.Extension)
	__gong__reconstructPointer(&reference.Restriction, stage.Restrictions_reference, instance.Restriction)
	// insertion point for slice of pointers field
}

func (reference *ComplexType) GongReconstructPointersFromReferences(stage *Stage, instance *ComplexType) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.OuterElement, stage.Elements_reference, instance.OuterElement)
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructInterfaceFromReferences(stage, &reference.Parent, instance.Parent)
	__gong__reconstructPointer(&reference.Extension, stage.Extensions_reference, instance.Extension)
	__gong__reconstructPointer(&reference.SimpleContent, stage.SimpleContents_reference, instance.SimpleContent)
	__gong__reconstructPointer(&reference.ComplexContent, stage.ComplexContents_reference, instance.ComplexContent)
	__gong__reconstructInterfaceFromReferences(stage, &reference.OuterParticle, instance.OuterParticle)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Sequences, stage.Sequences_reference, instance.Sequences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Alls, stage.Alls_reference, instance.Alls)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Choices, stage.Choices_reference, instance.Choices)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Groups, stage.Groups_reference, instance.Groups)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Elements, stage.Elements_reference, instance.Elements)
	__gong__reconstructSliceOfInterfacesFromReferences(stage, &reference.Children, instance.Children)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Attributes, stage.Attributes_reference, instance.Attributes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.AttributeGroups, stage.AttributeGroups_reference, instance.AttributeGroups)
}

func (reference *Documentation) GongReconstructPointersFromReferences(stage *Stage, instance *Documentation) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *Element) GongReconstructPointersFromReferences(stage *Stage, instance *Element) {
	// insertion point for pointers field
	__gong__reconstructInterfaceFromReferences(stage, &reference.Parent, instance.Parent)
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructPointer(&reference.SimpleType, stage.SimpleTypes_reference, instance.SimpleType)
	__gong__reconstructPointer(&reference.ComplexType, stage.ComplexTypes_reference, instance.ComplexType)
	__gong__reconstructInterfaceFromReferences(stage, &reference.OuterParticle, instance.OuterParticle)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfInterfacesFromReferences(stage, &reference.Children, instance.Children)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Groups, stage.Groups_reference, instance.Groups)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Keys, stage.Keys_reference, instance.Keys)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Uniques, stage.Uniques_reference, instance.Uniques)
	__gong__reconstructSliceOfPointersFromReferences(&reference.KeyRefs, stage.KeyRefs_reference, instance.KeyRefs)
}

func (reference *Enumeration) GongReconstructPointersFromReferences(stage *Stage, instance *Enumeration) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *Extension) GongReconstructPointersFromReferences(stage *Stage, instance *Extension) {
	// insertion point for pointers field
	__gong__reconstructInterfaceFromReferences(stage, &reference.Parent, instance.Parent)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Sequences, stage.Sequences_reference, instance.Sequences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Alls, stage.Alls_reference, instance.Alls)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Choices, stage.Choices_reference, instance.Choices)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Groups, stage.Groups_reference, instance.Groups)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Elements, stage.Elements_reference, instance.Elements)
	__gong__reconstructSliceOfInterfacesFromReferences(stage, &reference.Children, instance.Children)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Attributes, stage.Attributes_reference, instance.Attributes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.AttributeGroups, stage.AttributeGroups_reference, instance.AttributeGroups)
}

func (reference *FieldXPath) GongReconstructPointersFromReferences(stage *Stage, instance *FieldXPath) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *FractionDigit) GongReconstructPointersFromReferences(stage *Stage, instance *FractionDigit) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *Group) GongReconstructPointersFromReferences(stage *Stage, instance *Group) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructPointer(&reference.OuterElement, stage.Elements_reference, instance.OuterElement)
	__gong__reconstructInterfaceFromReferences(stage, &reference.Parent, instance.Parent)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Sequences, stage.Sequences_reference, instance.Sequences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Alls, stage.Alls_reference, instance.Alls)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Choices, stage.Choices_reference, instance.Choices)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Groups, stage.Groups_reference, instance.Groups)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Elements, stage.Elements_reference, instance.Elements)
	__gong__reconstructSliceOfInterfacesFromReferences(stage, &reference.Children, instance.Children)
}

func (reference *Key) GongReconstructPointersFromReferences(stage *Stage, instance *Key) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructPointer(&reference.Selector, stage.Selectors_reference, instance.Selector)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Fields, stage.FieldXPaths_reference, instance.Fields)
}

func (reference *KeyRef) GongReconstructPointersFromReferences(stage *Stage, instance *KeyRef) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructPointer(&reference.Selector, stage.Selectors_reference, instance.Selector)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Fields, stage.FieldXPaths_reference, instance.Fields)
}

func (reference *Length) GongReconstructPointersFromReferences(stage *Stage, instance *Length) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *List) GongReconstructPointersFromReferences(stage *Stage, instance *List) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructPointer(&reference.SimpleType, stage.SimpleTypes_reference, instance.SimpleType)
	// insertion point for slice of pointers field
}

func (reference *MaxExclusive) GongReconstructPointersFromReferences(stage *Stage, instance *MaxExclusive) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *MaxInclusive) GongReconstructPointersFromReferences(stage *Stage, instance *MaxInclusive) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *MaxLength) GongReconstructPointersFromReferences(stage *Stage, instance *MaxLength) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *MinExclusive) GongReconstructPointersFromReferences(stage *Stage, instance *MinExclusive) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *MinInclusive) GongReconstructPointersFromReferences(stage *Stage, instance *MinInclusive) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *MinLength) GongReconstructPointersFromReferences(stage *Stage, instance *MinLength) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *Pattern) GongReconstructPointersFromReferences(stage *Stage, instance *Pattern) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *Restriction) GongReconstructPointersFromReferences(stage *Stage, instance *Restriction) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructPointer(&reference.SimpleType, stage.SimpleTypes_reference, instance.SimpleType)
	__gong__reconstructPointer(&reference.MinInclusive, stage.MinInclusives_reference, instance.MinInclusive)
	__gong__reconstructPointer(&reference.MaxInclusive, stage.MaxInclusives_reference, instance.MaxInclusive)
	__gong__reconstructPointer(&reference.MinExclusive, stage.MinExclusives_reference, instance.MinExclusive)
	__gong__reconstructPointer(&reference.MaxExclusive, stage.MaxExclusives_reference, instance.MaxExclusive)
	__gong__reconstructPointer(&reference.Pattern, stage.Patterns_reference, instance.Pattern)
	__gong__reconstructPointer(&reference.WhiteSpace, stage.WhiteSpaces_reference, instance.WhiteSpace)
	__gong__reconstructPointer(&reference.MinLength, stage.MinLengths_reference, instance.MinLength)
	__gong__reconstructPointer(&reference.MaxLength, stage.MaxLengths_reference, instance.MaxLength)
	__gong__reconstructPointer(&reference.Length, stage.Lengths_reference, instance.Length)
	__gong__reconstructPointer(&reference.TotalDigit, stage.TotalDigits_reference, instance.TotalDigit)
	__gong__reconstructPointer(&reference.FractionDigit, stage.FractionDigits_reference, instance.FractionDigit)
	__gong__reconstructInterfaceFromReferences(stage, &reference.Parent, instance.Parent)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Enumerations, stage.Enumerations_reference, instance.Enumerations)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Sequences, stage.Sequences_reference, instance.Sequences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Alls, stage.Alls_reference, instance.Alls)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Choices, stage.Choices_reference, instance.Choices)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Groups, stage.Groups_reference, instance.Groups)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Elements, stage.Elements_reference, instance.Elements)
	__gong__reconstructSliceOfInterfacesFromReferences(stage, &reference.Children, instance.Children)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Attributes, stage.Attributes_reference, instance.Attributes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.AttributeGroups, stage.AttributeGroups_reference, instance.AttributeGroups)
}

func (reference *Schema) GongReconstructPointersFromReferences(stage *Stage, instance *Schema) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructInterfaceFromReferences(stage, &reference.Parent, instance.Parent)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Imports, stage.XSDImports_reference, instance.Imports)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Includes, stage.XSDIncludes_reference, instance.Includes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Elements, stage.Elements_reference, instance.Elements)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Attributes, stage.Attributes_reference, instance.Attributes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SimpleTypes, stage.SimpleTypes_reference, instance.SimpleTypes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ComplexTypes, stage.ComplexTypes_reference, instance.ComplexTypes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.AttributeGroups, stage.AttributeGroups_reference, instance.AttributeGroups)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Groups, stage.Groups_reference, instance.Groups)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Keys, stage.Keys_reference, instance.Keys)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Uniques, stage.Uniques_reference, instance.Uniques)
	__gong__reconstructSliceOfPointersFromReferences(&reference.KeyRefs, stage.KeyRefs_reference, instance.KeyRefs)
	__gong__reconstructSliceOfInterfacesFromReferences(stage, &reference.Children, instance.Children)
}

func (reference *Selector) GongReconstructPointersFromReferences(stage *Stage, instance *Selector) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *Sequence) GongReconstructPointersFromReferences(stage *Stage, instance *Sequence) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructInterfaceFromReferences(stage, &reference.Parent, instance.Parent)
	__gong__reconstructInterfaceFromReferences(stage, &reference.OuterParticle, instance.OuterParticle)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Sequences, stage.Sequences_reference, instance.Sequences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Alls, stage.Alls_reference, instance.Alls)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Choices, stage.Choices_reference, instance.Choices)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Groups, stage.Groups_reference, instance.Groups)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Elements, stage.Elements_reference, instance.Elements)
	__gong__reconstructSliceOfInterfacesFromReferences(stage, &reference.Children, instance.Children)
}

func (reference *SimpleContent) GongReconstructPointersFromReferences(stage *Stage, instance *SimpleContent) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Extension, stage.Extensions_reference, instance.Extension)
	__gong__reconstructPointer(&reference.Restriction, stage.Restrictions_reference, instance.Restriction)
	// insertion point for slice of pointers field
}

func (reference *SimpleType) GongReconstructPointersFromReferences(stage *Stage, instance *SimpleType) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructPointer(&reference.Restriction, stage.Restrictions_reference, instance.Restriction)
	__gong__reconstructPointer(&reference.Union, stage.Unions_reference, instance.Union)
	__gong__reconstructPointer(&reference.List, stage.Lists_reference, instance.List)
	__gong__reconstructInterfaceFromReferences(stage, &reference.Parent, instance.Parent)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfInterfacesFromReferences(stage, &reference.Children, instance.Children)
}

func (reference *TotalDigit) GongReconstructPointersFromReferences(stage *Stage, instance *TotalDigit) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *Union) GongReconstructPointersFromReferences(stage *Stage, instance *Union) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SimpleTypes, stage.SimpleTypes_reference, instance.SimpleTypes)
}

func (reference *Unique) GongReconstructPointersFromReferences(stage *Stage, instance *Unique) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	__gong__reconstructPointer(&reference.Selector, stage.Selectors_reference, instance.Selector)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Fields, stage.FieldXPaths_reference, instance.Fields)
}

func (reference *WhiteSpace) GongReconstructPointersFromReferences(stage *Stage, instance *WhiteSpace) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *XSDImport) GongReconstructPointersFromReferences(stage *Stage, instance *XSDImport) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

func (reference *XSDInclude) GongReconstructPointersFromReferences(stage *Stage, instance *XSDInclude) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Annotation, stage.Annotations_reference, instance.Annotation)
	// insertion point for slice of pointers field
}

// insertion point for pointer reconstruction from instances
func (reference *All) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructInterfaceFromInstances(stage, &reference.Parent)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Sequences, stage.Sequences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Alls, stage.Alls_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Choices, stage.Choices_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Groups, stage.Groups_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Elements, stage.Elements_instance)
	__gong__reconstructSliceOfInterfacesFromInstances(stage, &reference.Children)
}

func (reference *Annotation) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Documentations, stage.Documentations_instance)
}

func (reference *Attribute) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructPointerFromInstance(&reference.InnerSimpleType, stage.SimpleTypes_instance)
	__gong__reconstructInterfaceFromInstances(stage, &reference.Parent)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfInterfacesFromInstances(stage, &reference.Children)
}

func (reference *AttributeGroup) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructInterfaceFromInstances(stage, &reference.Parent)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.AttributeGroups, stage.AttributeGroups_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Attributes, stage.Attributes_instance)
	__gong__reconstructSliceOfInterfacesFromInstances(stage, &reference.Children)
}

func (reference *Choice) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructInterfaceFromInstances(stage, &reference.Parent)
	__gong__reconstructInterfaceFromInstances(stage, &reference.OuterParticle)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Sequences, stage.Sequences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Alls, stage.Alls_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Choices, stage.Choices_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Groups, stage.Groups_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Elements, stage.Elements_instance)
	__gong__reconstructSliceOfInterfacesFromInstances(stage, &reference.Children)
}

func (reference *ComplexContent) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructPointerFromInstance(&reference.Extension, stage.Extensions_instance)
	__gong__reconstructPointerFromInstance(&reference.Restriction, stage.Restrictions_instance)
	// insertion point for slice of pointers fields
}

func (reference *ComplexType) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.OuterElement, stage.Elements_instance)
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructInterfaceFromInstances(stage, &reference.Parent)
	__gong__reconstructPointerFromInstance(&reference.Extension, stage.Extensions_instance)
	__gong__reconstructPointerFromInstance(&reference.SimpleContent, stage.SimpleContents_instance)
	__gong__reconstructPointerFromInstance(&reference.ComplexContent, stage.ComplexContents_instance)
	__gong__reconstructInterfaceFromInstances(stage, &reference.OuterParticle)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Sequences, stage.Sequences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Alls, stage.Alls_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Choices, stage.Choices_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Groups, stage.Groups_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Elements, stage.Elements_instance)
	__gong__reconstructSliceOfInterfacesFromInstances(stage, &reference.Children)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Attributes, stage.Attributes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.AttributeGroups, stage.AttributeGroups_instance)
}

func (reference *Documentation) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *Element) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructInterfaceFromInstances(stage, &reference.Parent)
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructPointerFromInstance(&reference.SimpleType, stage.SimpleTypes_instance)
	__gong__reconstructPointerFromInstance(&reference.ComplexType, stage.ComplexTypes_instance)
	__gong__reconstructInterfaceFromInstances(stage, &reference.OuterParticle)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfInterfacesFromInstances(stage, &reference.Children)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Groups, stage.Groups_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Keys, stage.Keys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Uniques, stage.Uniques_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.KeyRefs, stage.KeyRefs_instance)
}

func (reference *Enumeration) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *Extension) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructInterfaceFromInstances(stage, &reference.Parent)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Sequences, stage.Sequences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Alls, stage.Alls_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Choices, stage.Choices_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Groups, stage.Groups_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Elements, stage.Elements_instance)
	__gong__reconstructSliceOfInterfacesFromInstances(stage, &reference.Children)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Attributes, stage.Attributes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.AttributeGroups, stage.AttributeGroups_instance)
}

func (reference *FieldXPath) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *FractionDigit) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *Group) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructPointerFromInstance(&reference.OuterElement, stage.Elements_instance)
	__gong__reconstructInterfaceFromInstances(stage, &reference.Parent)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Sequences, stage.Sequences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Alls, stage.Alls_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Choices, stage.Choices_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Groups, stage.Groups_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Elements, stage.Elements_instance)
	__gong__reconstructSliceOfInterfacesFromInstances(stage, &reference.Children)
}

func (reference *Key) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructPointerFromInstance(&reference.Selector, stage.Selectors_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Fields, stage.FieldXPaths_instance)
}

func (reference *KeyRef) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructPointerFromInstance(&reference.Selector, stage.Selectors_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Fields, stage.FieldXPaths_instance)
}

func (reference *Length) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *List) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructPointerFromInstance(&reference.SimpleType, stage.SimpleTypes_instance)
	// insertion point for slice of pointers fields
}

func (reference *MaxExclusive) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *MaxInclusive) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *MaxLength) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *MinExclusive) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *MinInclusive) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *MinLength) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *Pattern) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *Restriction) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructPointerFromInstance(&reference.SimpleType, stage.SimpleTypes_instance)
	__gong__reconstructPointerFromInstance(&reference.MinInclusive, stage.MinInclusives_instance)
	__gong__reconstructPointerFromInstance(&reference.MaxInclusive, stage.MaxInclusives_instance)
	__gong__reconstructPointerFromInstance(&reference.MinExclusive, stage.MinExclusives_instance)
	__gong__reconstructPointerFromInstance(&reference.MaxExclusive, stage.MaxExclusives_instance)
	__gong__reconstructPointerFromInstance(&reference.Pattern, stage.Patterns_instance)
	__gong__reconstructPointerFromInstance(&reference.WhiteSpace, stage.WhiteSpaces_instance)
	__gong__reconstructPointerFromInstance(&reference.MinLength, stage.MinLengths_instance)
	__gong__reconstructPointerFromInstance(&reference.MaxLength, stage.MaxLengths_instance)
	__gong__reconstructPointerFromInstance(&reference.Length, stage.Lengths_instance)
	__gong__reconstructPointerFromInstance(&reference.TotalDigit, stage.TotalDigits_instance)
	__gong__reconstructPointerFromInstance(&reference.FractionDigit, stage.FractionDigits_instance)
	__gong__reconstructInterfaceFromInstances(stage, &reference.Parent)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Enumerations, stage.Enumerations_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Sequences, stage.Sequences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Alls, stage.Alls_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Choices, stage.Choices_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Groups, stage.Groups_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Elements, stage.Elements_instance)
	__gong__reconstructSliceOfInterfacesFromInstances(stage, &reference.Children)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Attributes, stage.Attributes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.AttributeGroups, stage.AttributeGroups_instance)
}

func (reference *Schema) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructInterfaceFromInstances(stage, &reference.Parent)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Imports, stage.XSDImports_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Includes, stage.XSDIncludes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Elements, stage.Elements_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Attributes, stage.Attributes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SimpleTypes, stage.SimpleTypes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ComplexTypes, stage.ComplexTypes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.AttributeGroups, stage.AttributeGroups_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Groups, stage.Groups_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Keys, stage.Keys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Uniques, stage.Uniques_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.KeyRefs, stage.KeyRefs_instance)
	__gong__reconstructSliceOfInterfacesFromInstances(stage, &reference.Children)
}

func (reference *Selector) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *Sequence) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructInterfaceFromInstances(stage, &reference.Parent)
	__gong__reconstructInterfaceFromInstances(stage, &reference.OuterParticle)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Sequences, stage.Sequences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Alls, stage.Alls_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Choices, stage.Choices_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Groups, stage.Groups_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Elements, stage.Elements_instance)
	__gong__reconstructSliceOfInterfacesFromInstances(stage, &reference.Children)
}

func (reference *SimpleContent) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Extension, stage.Extensions_instance)
	__gong__reconstructPointerFromInstance(&reference.Restriction, stage.Restrictions_instance)
	// insertion point for slice of pointers fields
}

func (reference *SimpleType) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructPointerFromInstance(&reference.Restriction, stage.Restrictions_instance)
	__gong__reconstructPointerFromInstance(&reference.Union, stage.Unions_instance)
	__gong__reconstructPointerFromInstance(&reference.List, stage.Lists_instance)
	__gong__reconstructInterfaceFromInstances(stage, &reference.Parent)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfInterfacesFromInstances(stage, &reference.Children)
}

func (reference *TotalDigit) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *Union) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SimpleTypes, stage.SimpleTypes_instance)
}

func (reference *Unique) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	__gong__reconstructPointerFromInstance(&reference.Selector, stage.Selectors_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Fields, stage.FieldXPaths_instance)
}

func (reference *WhiteSpace) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *XSDImport) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

func (reference *XSDInclude) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Annotation, stage.Annotations_instance)
	// insertion point for slice of pointers fields
}

// insertion point for diff per struct
// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (all *All) GongDiff(stage *Stage, allOther *All) (diffs []string) {
	// insertion point for field diffs
	if all.Name != allOther.Name {
		diffs = append(diffs, all.GongMarshallField(stage, "Name"))
	}
	if all.Annotation != allOther.Annotation {
		diffs = append(diffs, all.GongMarshallField(stage, "Annotation"))
	}
	if all.OuterElementName != allOther.OuterElementName {
		diffs = append(diffs, all.GongMarshallField(stage, "OuterElementName"))
	}
	if ops := __gong__diffSliceOfPointers(stage, all, "Sequences", allOther.Sequences, all.Sequences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, all, "Alls", allOther.Alls, all.Alls); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, all, "Choices", allOther.Choices, all.Choices); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, all, "Groups", allOther.Groups, all.Groups); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, all, "Elements", allOther.Elements, all.Elements); ops != "" {
		diffs = append(diffs, ops)
	}
	if all.Order != allOther.Order {
		diffs = append(diffs, all.GongMarshallField(stage, "Order"))
	}
	if all.Depth != allOther.Depth {
		diffs = append(diffs, all.GongMarshallField(stage, "Depth"))
	}
	if !GongEqualInterface(all.Parent, allOther.Parent) {
		diffs = append(diffs, all.GongMarshallField(stage, "Parent"))
	}
	if ops := __gong__diffSliceOfInterfaces(stage, all, "Children", allOther.Children, all.Children); ops != "" {
		diffs = append(diffs, ops)
	}
	if all.MinOccurs != allOther.MinOccurs {
		diffs = append(diffs, all.GongMarshallField(stage, "MinOccurs"))
	}
	if all.MaxOccurs != allOther.MaxOccurs {
		diffs = append(diffs, all.GongMarshallField(stage, "MaxOccurs"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (annotation *Annotation) GongDiff(stage *Stage, annotationOther *Annotation) (diffs []string) {
	// insertion point for field diffs
	if annotation.Name != annotationOther.Name {
		diffs = append(diffs, annotation.GongMarshallField(stage, "Name"))
	}
	if ops := __gong__diffSliceOfPointers(stage, annotation, "Documentations", annotationOther.Documentations, annotation.Documentations); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (attribute *Attribute) GongDiff(stage *Stage, attributeOther *Attribute) (diffs []string) {
	// insertion point for field diffs
	if attribute.Name != attributeOther.Name {
		diffs = append(diffs, attribute.GongMarshallField(stage, "Name"))
	}
	if attribute.NameXSD != attributeOther.NameXSD {
		diffs = append(diffs, attribute.GongMarshallField(stage, "NameXSD"))
	}
	if attribute.Type != attributeOther.Type {
		diffs = append(diffs, attribute.GongMarshallField(stage, "Type"))
	}
	if attribute.Annotation != attributeOther.Annotation {
		diffs = append(diffs, attribute.GongMarshallField(stage, "Annotation"))
	}
	if attribute.HasNameConflict != attributeOther.HasNameConflict {
		diffs = append(diffs, attribute.GongMarshallField(stage, "HasNameConflict"))
	}
	if attribute.GoIdentifier != attributeOther.GoIdentifier {
		diffs = append(diffs, attribute.GongMarshallField(stage, "GoIdentifier"))
	}
	if attribute.Default != attributeOther.Default {
		diffs = append(diffs, attribute.GongMarshallField(stage, "Default"))
	}
	if attribute.Use != attributeOther.Use {
		diffs = append(diffs, attribute.GongMarshallField(stage, "Use"))
	}
	if attribute.Form != attributeOther.Form {
		diffs = append(diffs, attribute.GongMarshallField(stage, "Form"))
	}
	if attribute.Fixed != attributeOther.Fixed {
		diffs = append(diffs, attribute.GongMarshallField(stage, "Fixed"))
	}
	if attribute.Ref != attributeOther.Ref {
		diffs = append(diffs, attribute.GongMarshallField(stage, "Ref"))
	}
	if attribute.TargetNamespace != attributeOther.TargetNamespace {
		diffs = append(diffs, attribute.GongMarshallField(stage, "TargetNamespace"))
	}
	if attribute.SimpleType != attributeOther.SimpleType {
		diffs = append(diffs, attribute.GongMarshallField(stage, "SimpleType"))
	}
	if attribute.InnerSimpleType != attributeOther.InnerSimpleType {
		diffs = append(diffs, attribute.GongMarshallField(stage, "InnerSimpleType"))
	}
	if attribute.IDXSD != attributeOther.IDXSD {
		diffs = append(diffs, attribute.GongMarshallField(stage, "IDXSD"))
	}
	if attribute.Order != attributeOther.Order {
		diffs = append(diffs, attribute.GongMarshallField(stage, "Order"))
	}
	if attribute.Depth != attributeOther.Depth {
		diffs = append(diffs, attribute.GongMarshallField(stage, "Depth"))
	}
	if !GongEqualInterface(attribute.Parent, attributeOther.Parent) {
		diffs = append(diffs, attribute.GongMarshallField(stage, "Parent"))
	}
	if ops := __gong__diffSliceOfInterfaces(stage, attribute, "Children", attributeOther.Children, attribute.Children); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (attributegroup *AttributeGroup) GongDiff(stage *Stage, attributegroupOther *AttributeGroup) (diffs []string) {
	// insertion point for field diffs
	if attributegroup.Name != attributegroupOther.Name {
		diffs = append(diffs, attributegroup.GongMarshallField(stage, "Name"))
	}
	if attributegroup.NameXSD != attributegroupOther.NameXSD {
		diffs = append(diffs, attributegroup.GongMarshallField(stage, "NameXSD"))
	}
	if attributegroup.Annotation != attributegroupOther.Annotation {
		diffs = append(diffs, attributegroup.GongMarshallField(stage, "Annotation"))
	}
	if attributegroup.HasNameConflict != attributegroupOther.HasNameConflict {
		diffs = append(diffs, attributegroup.GongMarshallField(stage, "HasNameConflict"))
	}
	if attributegroup.GoIdentifier != attributegroupOther.GoIdentifier {
		diffs = append(diffs, attributegroup.GongMarshallField(stage, "GoIdentifier"))
	}
	if ops := __gong__diffSliceOfPointers(stage, attributegroup, "AttributeGroups", attributegroupOther.AttributeGroups, attributegroup.AttributeGroups); ops != "" {
		diffs = append(diffs, ops)
	}
	if attributegroup.Ref != attributegroupOther.Ref {
		diffs = append(diffs, attributegroup.GongMarshallField(stage, "Ref"))
	}
	if ops := __gong__diffSliceOfPointers(stage, attributegroup, "Attributes", attributegroupOther.Attributes, attributegroup.Attributes); ops != "" {
		diffs = append(diffs, ops)
	}
	if attributegroup.Order != attributegroupOther.Order {
		diffs = append(diffs, attributegroup.GongMarshallField(stage, "Order"))
	}
	if attributegroup.Depth != attributegroupOther.Depth {
		diffs = append(diffs, attributegroup.GongMarshallField(stage, "Depth"))
	}
	if !GongEqualInterface(attributegroup.Parent, attributegroupOther.Parent) {
		diffs = append(diffs, attributegroup.GongMarshallField(stage, "Parent"))
	}
	if ops := __gong__diffSliceOfInterfaces(stage, attributegroup, "Children", attributegroupOther.Children, attributegroup.Children); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (choice *Choice) GongDiff(stage *Stage, choiceOther *Choice) (diffs []string) {
	// insertion point for field diffs
	if choice.Name != choiceOther.Name {
		diffs = append(diffs, choice.GongMarshallField(stage, "Name"))
	}
	if choice.Annotation != choiceOther.Annotation {
		diffs = append(diffs, choice.GongMarshallField(stage, "Annotation"))
	}
	if choice.OuterElementName != choiceOther.OuterElementName {
		diffs = append(diffs, choice.GongMarshallField(stage, "OuterElementName"))
	}
	if ops := __gong__diffSliceOfPointers(stage, choice, "Sequences", choiceOther.Sequences, choice.Sequences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, choice, "Alls", choiceOther.Alls, choice.Alls); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, choice, "Choices", choiceOther.Choices, choice.Choices); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, choice, "Groups", choiceOther.Groups, choice.Groups); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, choice, "Elements", choiceOther.Elements, choice.Elements); ops != "" {
		diffs = append(diffs, ops)
	}
	if choice.Order != choiceOther.Order {
		diffs = append(diffs, choice.GongMarshallField(stage, "Order"))
	}
	if choice.Depth != choiceOther.Depth {
		diffs = append(diffs, choice.GongMarshallField(stage, "Depth"))
	}
	if !GongEqualInterface(choice.Parent, choiceOther.Parent) {
		diffs = append(diffs, choice.GongMarshallField(stage, "Parent"))
	}
	if ops := __gong__diffSliceOfInterfaces(stage, choice, "Children", choiceOther.Children, choice.Children); ops != "" {
		diffs = append(diffs, ops)
	}
	if choice.MinOccurs != choiceOther.MinOccurs {
		diffs = append(diffs, choice.GongMarshallField(stage, "MinOccurs"))
	}
	if choice.MaxOccurs != choiceOther.MaxOccurs {
		diffs = append(diffs, choice.GongMarshallField(stage, "MaxOccurs"))
	}
	if choice.IsDuplicatedInXSD != choiceOther.IsDuplicatedInXSD {
		diffs = append(diffs, choice.GongMarshallField(stage, "IsDuplicatedInXSD"))
	}
	if !GongEqualInterface(choice.OuterParticle, choiceOther.OuterParticle) {
		diffs = append(diffs, choice.GongMarshallField(stage, "OuterParticle"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (complexcontent *ComplexContent) GongDiff(stage *Stage, complexcontentOther *ComplexContent) (diffs []string) {
	// insertion point for field diffs
	if complexcontent.Name != complexcontentOther.Name {
		diffs = append(diffs, complexcontent.GongMarshallField(stage, "Name"))
	}
	if complexcontent.Annotation != complexcontentOther.Annotation {
		diffs = append(diffs, complexcontent.GongMarshallField(stage, "Annotation"))
	}
	if complexcontent.Mixed != complexcontentOther.Mixed {
		diffs = append(diffs, complexcontent.GongMarshallField(stage, "Mixed"))
	}
	if complexcontent.Extension != complexcontentOther.Extension {
		diffs = append(diffs, complexcontent.GongMarshallField(stage, "Extension"))
	}
	if complexcontent.Restriction != complexcontentOther.Restriction {
		diffs = append(diffs, complexcontent.GongMarshallField(stage, "Restriction"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (complextype *ComplexType) GongDiff(stage *Stage, complextypeOther *ComplexType) (diffs []string) {
	// insertion point for field diffs
	if complextype.Name != complextypeOther.Name {
		diffs = append(diffs, complextype.GongMarshallField(stage, "Name"))
	}
	if complextype.HasNameConflict != complextypeOther.HasNameConflict {
		diffs = append(diffs, complextype.GongMarshallField(stage, "HasNameConflict"))
	}
	if complextype.GoIdentifier != complextypeOther.GoIdentifier {
		diffs = append(diffs, complextype.GongMarshallField(stage, "GoIdentifier"))
	}
	if complextype.IsAnonymous != complextypeOther.IsAnonymous {
		diffs = append(diffs, complextype.GongMarshallField(stage, "IsAnonymous"))
	}
	if complextype.OuterElement != complextypeOther.OuterElement {
		diffs = append(diffs, complextype.GongMarshallField(stage, "OuterElement"))
	}
	if complextype.Annotation != complextypeOther.Annotation {
		diffs = append(diffs, complextype.GongMarshallField(stage, "Annotation"))
	}
	if complextype.NameXSD != complextypeOther.NameXSD {
		diffs = append(diffs, complextype.GongMarshallField(stage, "NameXSD"))
	}
	if complextype.OuterElementName != complextypeOther.OuterElementName {
		diffs = append(diffs, complextype.GongMarshallField(stage, "OuterElementName"))
	}
	if ops := __gong__diffSliceOfPointers(stage, complextype, "Sequences", complextypeOther.Sequences, complextype.Sequences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, complextype, "Alls", complextypeOther.Alls, complextype.Alls); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, complextype, "Choices", complextypeOther.Choices, complextype.Choices); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, complextype, "Groups", complextypeOther.Groups, complextype.Groups); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, complextype, "Elements", complextypeOther.Elements, complextype.Elements); ops != "" {
		diffs = append(diffs, ops)
	}
	if complextype.Order != complextypeOther.Order {
		diffs = append(diffs, complextype.GongMarshallField(stage, "Order"))
	}
	if complextype.Depth != complextypeOther.Depth {
		diffs = append(diffs, complextype.GongMarshallField(stage, "Depth"))
	}
	if !GongEqualInterface(complextype.Parent, complextypeOther.Parent) {
		diffs = append(diffs, complextype.GongMarshallField(stage, "Parent"))
	}
	if ops := __gong__diffSliceOfInterfaces(stage, complextype, "Children", complextypeOther.Children, complextype.Children); ops != "" {
		diffs = append(diffs, ops)
	}
	if complextype.MinOccurs != complextypeOther.MinOccurs {
		diffs = append(diffs, complextype.GongMarshallField(stage, "MinOccurs"))
	}
	if complextype.MaxOccurs != complextypeOther.MaxOccurs {
		diffs = append(diffs, complextype.GongMarshallField(stage, "MaxOccurs"))
	}
	if complextype.Extension != complextypeOther.Extension {
		diffs = append(diffs, complextype.GongMarshallField(stage, "Extension"))
	}
	if complextype.SimpleContent != complextypeOther.SimpleContent {
		diffs = append(diffs, complextype.GongMarshallField(stage, "SimpleContent"))
	}
	if complextype.ComplexContent != complextypeOther.ComplexContent {
		diffs = append(diffs, complextype.GongMarshallField(stage, "ComplexContent"))
	}
	if ops := __gong__diffSliceOfPointers(stage, complextype, "Attributes", complextypeOther.Attributes, complextype.Attributes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, complextype, "AttributeGroups", complextypeOther.AttributeGroups, complextype.AttributeGroups); ops != "" {
		diffs = append(diffs, ops)
	}
	if complextype.IsDuplicatedInXSD != complextypeOther.IsDuplicatedInXSD {
		diffs = append(diffs, complextype.GongMarshallField(stage, "IsDuplicatedInXSD"))
	}
	if !GongEqualInterface(complextype.OuterParticle, complextypeOther.OuterParticle) {
		diffs = append(diffs, complextype.GongMarshallField(stage, "OuterParticle"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (documentation *Documentation) GongDiff(stage *Stage, documentationOther *Documentation) (diffs []string) {
	// insertion point for field diffs
	if documentation.Name != documentationOther.Name {
		diffs = append(diffs, documentation.GongMarshallField(stage, "Name"))
	}
	if documentation.Text != documentationOther.Text {
		diffs = append(diffs, documentation.GongMarshallField(stage, "Text"))
	}
	if documentation.Source != documentationOther.Source {
		diffs = append(diffs, documentation.GongMarshallField(stage, "Source"))
	}
	if documentation.Lang != documentationOther.Lang {
		diffs = append(diffs, documentation.GongMarshallField(stage, "Lang"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (element *Element) GongDiff(stage *Stage, elementOther *Element) (diffs []string) {
	// insertion point for field diffs
	if element.Name != elementOther.Name {
		diffs = append(diffs, element.GongMarshallField(stage, "Name"))
	}
	if element.Order != elementOther.Order {
		diffs = append(diffs, element.GongMarshallField(stage, "Order"))
	}
	if element.Depth != elementOther.Depth {
		diffs = append(diffs, element.GongMarshallField(stage, "Depth"))
	}
	if !GongEqualInterface(element.Parent, elementOther.Parent) {
		diffs = append(diffs, element.GongMarshallField(stage, "Parent"))
	}
	if ops := __gong__diffSliceOfInterfaces(stage, element, "Children", elementOther.Children, element.Children); ops != "" {
		diffs = append(diffs, ops)
	}
	if element.HasNameConflict != elementOther.HasNameConflict {
		diffs = append(diffs, element.GongMarshallField(stage, "HasNameConflict"))
	}
	if element.GoIdentifier != elementOther.GoIdentifier {
		diffs = append(diffs, element.GongMarshallField(stage, "GoIdentifier"))
	}
	if element.Annotation != elementOther.Annotation {
		diffs = append(diffs, element.GongMarshallField(stage, "Annotation"))
	}
	if element.NameXSD != elementOther.NameXSD {
		diffs = append(diffs, element.GongMarshallField(stage, "NameXSD"))
	}
	if element.Type != elementOther.Type {
		diffs = append(diffs, element.GongMarshallField(stage, "Type"))
	}
	if element.MinOccurs != elementOther.MinOccurs {
		diffs = append(diffs, element.GongMarshallField(stage, "MinOccurs"))
	}
	if element.MaxOccurs != elementOther.MaxOccurs {
		diffs = append(diffs, element.GongMarshallField(stage, "MaxOccurs"))
	}
	if element.Default != elementOther.Default {
		diffs = append(diffs, element.GongMarshallField(stage, "Default"))
	}
	if element.Fixed != elementOther.Fixed {
		diffs = append(diffs, element.GongMarshallField(stage, "Fixed"))
	}
	if element.Nillable != elementOther.Nillable {
		diffs = append(diffs, element.GongMarshallField(stage, "Nillable"))
	}
	if element.Ref != elementOther.Ref {
		diffs = append(diffs, element.GongMarshallField(stage, "Ref"))
	}
	if element.Abstract != elementOther.Abstract {
		diffs = append(diffs, element.GongMarshallField(stage, "Abstract"))
	}
	if element.Form != elementOther.Form {
		diffs = append(diffs, element.GongMarshallField(stage, "Form"))
	}
	if element.Block != elementOther.Block {
		diffs = append(diffs, element.GongMarshallField(stage, "Block"))
	}
	if element.Final != elementOther.Final {
		diffs = append(diffs, element.GongMarshallField(stage, "Final"))
	}
	if element.SubstitutionGroup != elementOther.SubstitutionGroup {
		diffs = append(diffs, element.GongMarshallField(stage, "SubstitutionGroup"))
	}
	if element.SimpleType != elementOther.SimpleType {
		diffs = append(diffs, element.GongMarshallField(stage, "SimpleType"))
	}
	if element.ComplexType != elementOther.ComplexType {
		diffs = append(diffs, element.GongMarshallField(stage, "ComplexType"))
	}
	if ops := __gong__diffSliceOfPointers(stage, element, "Groups", elementOther.Groups, element.Groups); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, element, "Keys", elementOther.Keys, element.Keys); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, element, "Uniques", elementOther.Uniques, element.Uniques); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, element, "KeyRefs", elementOther.KeyRefs, element.KeyRefs); ops != "" {
		diffs = append(diffs, ops)
	}
	if !GongEqualInterface(element.OuterParticle, elementOther.OuterParticle) {
		diffs = append(diffs, element.GongMarshallField(stage, "OuterParticle"))
	}
	if element.IsDuplicatedInXSD != elementOther.IsDuplicatedInXSD {
		diffs = append(diffs, element.GongMarshallField(stage, "IsDuplicatedInXSD"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (enumeration *Enumeration) GongDiff(stage *Stage, enumerationOther *Enumeration) (diffs []string) {
	// insertion point for field diffs
	if enumeration.Name != enumerationOther.Name {
		diffs = append(diffs, enumeration.GongMarshallField(stage, "Name"))
	}
	if enumeration.Annotation != enumerationOther.Annotation {
		diffs = append(diffs, enumeration.GongMarshallField(stage, "Annotation"))
	}
	if enumeration.Value != enumerationOther.Value {
		diffs = append(diffs, enumeration.GongMarshallField(stage, "Value"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (extension *Extension) GongDiff(stage *Stage, extensionOther *Extension) (diffs []string) {
	// insertion point for field diffs
	if extension.Name != extensionOther.Name {
		diffs = append(diffs, extension.GongMarshallField(stage, "Name"))
	}
	if extension.OuterElementName != extensionOther.OuterElementName {
		diffs = append(diffs, extension.GongMarshallField(stage, "OuterElementName"))
	}
	if ops := __gong__diffSliceOfPointers(stage, extension, "Sequences", extensionOther.Sequences, extension.Sequences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, extension, "Alls", extensionOther.Alls, extension.Alls); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, extension, "Choices", extensionOther.Choices, extension.Choices); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, extension, "Groups", extensionOther.Groups, extension.Groups); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, extension, "Elements", extensionOther.Elements, extension.Elements); ops != "" {
		diffs = append(diffs, ops)
	}
	if extension.Order != extensionOther.Order {
		diffs = append(diffs, extension.GongMarshallField(stage, "Order"))
	}
	if extension.Depth != extensionOther.Depth {
		diffs = append(diffs, extension.GongMarshallField(stage, "Depth"))
	}
	if !GongEqualInterface(extension.Parent, extensionOther.Parent) {
		diffs = append(diffs, extension.GongMarshallField(stage, "Parent"))
	}
	if ops := __gong__diffSliceOfInterfaces(stage, extension, "Children", extensionOther.Children, extension.Children); ops != "" {
		diffs = append(diffs, ops)
	}
	if extension.MinOccurs != extensionOther.MinOccurs {
		diffs = append(diffs, extension.GongMarshallField(stage, "MinOccurs"))
	}
	if extension.MaxOccurs != extensionOther.MaxOccurs {
		diffs = append(diffs, extension.GongMarshallField(stage, "MaxOccurs"))
	}
	if extension.Base != extensionOther.Base {
		diffs = append(diffs, extension.GongMarshallField(stage, "Base"))
	}
	if extension.Ref != extensionOther.Ref {
		diffs = append(diffs, extension.GongMarshallField(stage, "Ref"))
	}
	if ops := __gong__diffSliceOfPointers(stage, extension, "Attributes", extensionOther.Attributes, extension.Attributes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, extension, "AttributeGroups", extensionOther.AttributeGroups, extension.AttributeGroups); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (fieldxpath *FieldXPath) GongDiff(stage *Stage, fieldxpathOther *FieldXPath) (diffs []string) {
	// insertion point for field diffs
	if fieldxpath.Name != fieldxpathOther.Name {
		diffs = append(diffs, fieldxpath.GongMarshallField(stage, "Name"))
	}
	if fieldxpath.XPath != fieldxpathOther.XPath {
		diffs = append(diffs, fieldxpath.GongMarshallField(stage, "XPath"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (fractiondigit *FractionDigit) GongDiff(stage *Stage, fractiondigitOther *FractionDigit) (diffs []string) {
	// insertion point for field diffs
	if fractiondigit.Name != fractiondigitOther.Name {
		diffs = append(diffs, fractiondigit.GongMarshallField(stage, "Name"))
	}
	if fractiondigit.Annotation != fractiondigitOther.Annotation {
		diffs = append(diffs, fractiondigit.GongMarshallField(stage, "Annotation"))
	}
	if fractiondigit.Value != fractiondigitOther.Value {
		diffs = append(diffs, fractiondigit.GongMarshallField(stage, "Value"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (group *Group) GongDiff(stage *Stage, groupOther *Group) (diffs []string) {
	// insertion point for field diffs
	if group.Name != groupOther.Name {
		diffs = append(diffs, group.GongMarshallField(stage, "Name"))
	}
	if group.Annotation != groupOther.Annotation {
		diffs = append(diffs, group.GongMarshallField(stage, "Annotation"))
	}
	if group.NameXSD != groupOther.NameXSD {
		diffs = append(diffs, group.GongMarshallField(stage, "NameXSD"))
	}
	if group.Ref != groupOther.Ref {
		diffs = append(diffs, group.GongMarshallField(stage, "Ref"))
	}
	if group.IsAnonymous != groupOther.IsAnonymous {
		diffs = append(diffs, group.GongMarshallField(stage, "IsAnonymous"))
	}
	if group.OuterElement != groupOther.OuterElement {
		diffs = append(diffs, group.GongMarshallField(stage, "OuterElement"))
	}
	if group.HasNameConflict != groupOther.HasNameConflict {
		diffs = append(diffs, group.GongMarshallField(stage, "HasNameConflict"))
	}
	if group.GoIdentifier != groupOther.GoIdentifier {
		diffs = append(diffs, group.GongMarshallField(stage, "GoIdentifier"))
	}
	if group.OuterElementName != groupOther.OuterElementName {
		diffs = append(diffs, group.GongMarshallField(stage, "OuterElementName"))
	}
	if ops := __gong__diffSliceOfPointers(stage, group, "Sequences", groupOther.Sequences, group.Sequences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, group, "Alls", groupOther.Alls, group.Alls); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, group, "Choices", groupOther.Choices, group.Choices); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, group, "Groups", groupOther.Groups, group.Groups); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, group, "Elements", groupOther.Elements, group.Elements); ops != "" {
		diffs = append(diffs, ops)
	}
	if group.Order != groupOther.Order {
		diffs = append(diffs, group.GongMarshallField(stage, "Order"))
	}
	if group.Depth != groupOther.Depth {
		diffs = append(diffs, group.GongMarshallField(stage, "Depth"))
	}
	if !GongEqualInterface(group.Parent, groupOther.Parent) {
		diffs = append(diffs, group.GongMarshallField(stage, "Parent"))
	}
	if ops := __gong__diffSliceOfInterfaces(stage, group, "Children", groupOther.Children, group.Children); ops != "" {
		diffs = append(diffs, ops)
	}
	if group.MinOccurs != groupOther.MinOccurs {
		diffs = append(diffs, group.GongMarshallField(stage, "MinOccurs"))
	}
	if group.MaxOccurs != groupOther.MaxOccurs {
		diffs = append(diffs, group.GongMarshallField(stage, "MaxOccurs"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (key *Key) GongDiff(stage *Stage, keyOther *Key) (diffs []string) {
	// insertion point for field diffs
	if key.Name != keyOther.Name {
		diffs = append(diffs, key.GongMarshallField(stage, "Name"))
	}
	if key.Annotation != keyOther.Annotation {
		diffs = append(diffs, key.GongMarshallField(stage, "Annotation"))
	}
	if key.NameXSD != keyOther.NameXSD {
		diffs = append(diffs, key.GongMarshallField(stage, "NameXSD"))
	}
	if key.Selector != keyOther.Selector {
		diffs = append(diffs, key.GongMarshallField(stage, "Selector"))
	}
	if ops := __gong__diffSliceOfPointers(stage, key, "Fields", keyOther.Fields, key.Fields); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (keyref *KeyRef) GongDiff(stage *Stage, keyrefOther *KeyRef) (diffs []string) {
	// insertion point for field diffs
	if keyref.Name != keyrefOther.Name {
		diffs = append(diffs, keyref.GongMarshallField(stage, "Name"))
	}
	if keyref.Annotation != keyrefOther.Annotation {
		diffs = append(diffs, keyref.GongMarshallField(stage, "Annotation"))
	}
	if keyref.NameXSD != keyrefOther.NameXSD {
		diffs = append(diffs, keyref.GongMarshallField(stage, "NameXSD"))
	}
	if keyref.Refer != keyrefOther.Refer {
		diffs = append(diffs, keyref.GongMarshallField(stage, "Refer"))
	}
	if keyref.Selector != keyrefOther.Selector {
		diffs = append(diffs, keyref.GongMarshallField(stage, "Selector"))
	}
	if ops := __gong__diffSliceOfPointers(stage, keyref, "Fields", keyrefOther.Fields, keyref.Fields); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (length *Length) GongDiff(stage *Stage, lengthOther *Length) (diffs []string) {
	// insertion point for field diffs
	if length.Name != lengthOther.Name {
		diffs = append(diffs, length.GongMarshallField(stage, "Name"))
	}
	if length.Annotation != lengthOther.Annotation {
		diffs = append(diffs, length.GongMarshallField(stage, "Annotation"))
	}
	if length.Value != lengthOther.Value {
		diffs = append(diffs, length.GongMarshallField(stage, "Value"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (list *List) GongDiff(stage *Stage, listOther *List) (diffs []string) {
	// insertion point for field diffs
	if list.Name != listOther.Name {
		diffs = append(diffs, list.GongMarshallField(stage, "Name"))
	}
	if list.Annotation != listOther.Annotation {
		diffs = append(diffs, list.GongMarshallField(stage, "Annotation"))
	}
	if list.ItemType != listOther.ItemType {
		diffs = append(diffs, list.GongMarshallField(stage, "ItemType"))
	}
	if list.SimpleType != listOther.SimpleType {
		diffs = append(diffs, list.GongMarshallField(stage, "SimpleType"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (maxexclusive *MaxExclusive) GongDiff(stage *Stage, maxexclusiveOther *MaxExclusive) (diffs []string) {
	// insertion point for field diffs
	if maxexclusive.Name != maxexclusiveOther.Name {
		diffs = append(diffs, maxexclusive.GongMarshallField(stage, "Name"))
	}
	if maxexclusive.Annotation != maxexclusiveOther.Annotation {
		diffs = append(diffs, maxexclusive.GongMarshallField(stage, "Annotation"))
	}
	if maxexclusive.Value != maxexclusiveOther.Value {
		diffs = append(diffs, maxexclusive.GongMarshallField(stage, "Value"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (maxinclusive *MaxInclusive) GongDiff(stage *Stage, maxinclusiveOther *MaxInclusive) (diffs []string) {
	// insertion point for field diffs
	if maxinclusive.Name != maxinclusiveOther.Name {
		diffs = append(diffs, maxinclusive.GongMarshallField(stage, "Name"))
	}
	if maxinclusive.Annotation != maxinclusiveOther.Annotation {
		diffs = append(diffs, maxinclusive.GongMarshallField(stage, "Annotation"))
	}
	if maxinclusive.Value != maxinclusiveOther.Value {
		diffs = append(diffs, maxinclusive.GongMarshallField(stage, "Value"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (maxlength *MaxLength) GongDiff(stage *Stage, maxlengthOther *MaxLength) (diffs []string) {
	// insertion point for field diffs
	if maxlength.Name != maxlengthOther.Name {
		diffs = append(diffs, maxlength.GongMarshallField(stage, "Name"))
	}
	if maxlength.Annotation != maxlengthOther.Annotation {
		diffs = append(diffs, maxlength.GongMarshallField(stage, "Annotation"))
	}
	if maxlength.Value != maxlengthOther.Value {
		diffs = append(diffs, maxlength.GongMarshallField(stage, "Value"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (minexclusive *MinExclusive) GongDiff(stage *Stage, minexclusiveOther *MinExclusive) (diffs []string) {
	// insertion point for field diffs
	if minexclusive.Name != minexclusiveOther.Name {
		diffs = append(diffs, minexclusive.GongMarshallField(stage, "Name"))
	}
	if minexclusive.Annotation != minexclusiveOther.Annotation {
		diffs = append(diffs, minexclusive.GongMarshallField(stage, "Annotation"))
	}
	if minexclusive.Value != minexclusiveOther.Value {
		diffs = append(diffs, minexclusive.GongMarshallField(stage, "Value"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (mininclusive *MinInclusive) GongDiff(stage *Stage, mininclusiveOther *MinInclusive) (diffs []string) {
	// insertion point for field diffs
	if mininclusive.Name != mininclusiveOther.Name {
		diffs = append(diffs, mininclusive.GongMarshallField(stage, "Name"))
	}
	if mininclusive.Annotation != mininclusiveOther.Annotation {
		diffs = append(diffs, mininclusive.GongMarshallField(stage, "Annotation"))
	}
	if mininclusive.Value != mininclusiveOther.Value {
		diffs = append(diffs, mininclusive.GongMarshallField(stage, "Value"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (minlength *MinLength) GongDiff(stage *Stage, minlengthOther *MinLength) (diffs []string) {
	// insertion point for field diffs
	if minlength.Name != minlengthOther.Name {
		diffs = append(diffs, minlength.GongMarshallField(stage, "Name"))
	}
	if minlength.Annotation != minlengthOther.Annotation {
		diffs = append(diffs, minlength.GongMarshallField(stage, "Annotation"))
	}
	if minlength.Value != minlengthOther.Value {
		diffs = append(diffs, minlength.GongMarshallField(stage, "Value"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (pattern *Pattern) GongDiff(stage *Stage, patternOther *Pattern) (diffs []string) {
	// insertion point for field diffs
	if pattern.Name != patternOther.Name {
		diffs = append(diffs, pattern.GongMarshallField(stage, "Name"))
	}
	if pattern.Annotation != patternOther.Annotation {
		diffs = append(diffs, pattern.GongMarshallField(stage, "Annotation"))
	}
	if pattern.Value != patternOther.Value {
		diffs = append(diffs, pattern.GongMarshallField(stage, "Value"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (restriction *Restriction) GongDiff(stage *Stage, restrictionOther *Restriction) (diffs []string) {
	// insertion point for field diffs
	if restriction.Name != restrictionOther.Name {
		diffs = append(diffs, restriction.GongMarshallField(stage, "Name"))
	}
	if restriction.Annotation != restrictionOther.Annotation {
		diffs = append(diffs, restriction.GongMarshallField(stage, "Annotation"))
	}
	if restriction.Base != restrictionOther.Base {
		diffs = append(diffs, restriction.GongMarshallField(stage, "Base"))
	}
	if restriction.SimpleType != restrictionOther.SimpleType {
		diffs = append(diffs, restriction.GongMarshallField(stage, "SimpleType"))
	}
	if ops := __gong__diffSliceOfPointers(stage, restriction, "Enumerations", restrictionOther.Enumerations, restriction.Enumerations); ops != "" {
		diffs = append(diffs, ops)
	}
	if restriction.MinInclusive != restrictionOther.MinInclusive {
		diffs = append(diffs, restriction.GongMarshallField(stage, "MinInclusive"))
	}
	if restriction.MaxInclusive != restrictionOther.MaxInclusive {
		diffs = append(diffs, restriction.GongMarshallField(stage, "MaxInclusive"))
	}
	if restriction.MinExclusive != restrictionOther.MinExclusive {
		diffs = append(diffs, restriction.GongMarshallField(stage, "MinExclusive"))
	}
	if restriction.MaxExclusive != restrictionOther.MaxExclusive {
		diffs = append(diffs, restriction.GongMarshallField(stage, "MaxExclusive"))
	}
	if restriction.Pattern != restrictionOther.Pattern {
		diffs = append(diffs, restriction.GongMarshallField(stage, "Pattern"))
	}
	if restriction.WhiteSpace != restrictionOther.WhiteSpace {
		diffs = append(diffs, restriction.GongMarshallField(stage, "WhiteSpace"))
	}
	if restriction.MinLength != restrictionOther.MinLength {
		diffs = append(diffs, restriction.GongMarshallField(stage, "MinLength"))
	}
	if restriction.MaxLength != restrictionOther.MaxLength {
		diffs = append(diffs, restriction.GongMarshallField(stage, "MaxLength"))
	}
	if restriction.Length != restrictionOther.Length {
		diffs = append(diffs, restriction.GongMarshallField(stage, "Length"))
	}
	if restriction.TotalDigit != restrictionOther.TotalDigit {
		diffs = append(diffs, restriction.GongMarshallField(stage, "TotalDigit"))
	}
	if restriction.FractionDigit != restrictionOther.FractionDigit {
		diffs = append(diffs, restriction.GongMarshallField(stage, "FractionDigit"))
	}
	if restriction.OuterElementName != restrictionOther.OuterElementName {
		diffs = append(diffs, restriction.GongMarshallField(stage, "OuterElementName"))
	}
	if ops := __gong__diffSliceOfPointers(stage, restriction, "Sequences", restrictionOther.Sequences, restriction.Sequences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, restriction, "Alls", restrictionOther.Alls, restriction.Alls); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, restriction, "Choices", restrictionOther.Choices, restriction.Choices); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, restriction, "Groups", restrictionOther.Groups, restriction.Groups); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, restriction, "Elements", restrictionOther.Elements, restriction.Elements); ops != "" {
		diffs = append(diffs, ops)
	}
	if restriction.Order != restrictionOther.Order {
		diffs = append(diffs, restriction.GongMarshallField(stage, "Order"))
	}
	if restriction.Depth != restrictionOther.Depth {
		diffs = append(diffs, restriction.GongMarshallField(stage, "Depth"))
	}
	if !GongEqualInterface(restriction.Parent, restrictionOther.Parent) {
		diffs = append(diffs, restriction.GongMarshallField(stage, "Parent"))
	}
	if ops := __gong__diffSliceOfInterfaces(stage, restriction, "Children", restrictionOther.Children, restriction.Children); ops != "" {
		diffs = append(diffs, ops)
	}
	if restriction.MinOccurs != restrictionOther.MinOccurs {
		diffs = append(diffs, restriction.GongMarshallField(stage, "MinOccurs"))
	}
	if restriction.MaxOccurs != restrictionOther.MaxOccurs {
		diffs = append(diffs, restriction.GongMarshallField(stage, "MaxOccurs"))
	}
	if ops := __gong__diffSliceOfPointers(stage, restriction, "Attributes", restrictionOther.Attributes, restriction.Attributes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, restriction, "AttributeGroups", restrictionOther.AttributeGroups, restriction.AttributeGroups); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (schema *Schema) GongDiff(stage *Stage, schemaOther *Schema) (diffs []string) {
	// insertion point for field diffs
	if schema.Name != schemaOther.Name {
		diffs = append(diffs, schema.GongMarshallField(stage, "Name"))
	}
	if schema.Xs != schemaOther.Xs {
		diffs = append(diffs, schema.GongMarshallField(stage, "Xs"))
	}
	if schema.TargetNamespace != schemaOther.TargetNamespace {
		diffs = append(diffs, schema.GongMarshallField(stage, "TargetNamespace"))
	}
	if schema.ElementFormDefault != schemaOther.ElementFormDefault {
		diffs = append(diffs, schema.GongMarshallField(stage, "ElementFormDefault"))
	}
	if schema.AttributeFormDefault != schemaOther.AttributeFormDefault {
		diffs = append(diffs, schema.GongMarshallField(stage, "AttributeFormDefault"))
	}
	if schema.Version != schemaOther.Version {
		diffs = append(diffs, schema.GongMarshallField(stage, "Version"))
	}
	if schema.FilePath != schemaOther.FilePath {
		diffs = append(diffs, schema.GongMarshallField(stage, "FilePath"))
	}
	if schema.PackageName != schemaOther.PackageName {
		diffs = append(diffs, schema.GongMarshallField(stage, "PackageName"))
	}
	if schema.PackageRelDir != schemaOther.PackageRelDir {
		diffs = append(diffs, schema.GongMarshallField(stage, "PackageRelDir"))
	}
	if schema.IsRootSchema != schemaOther.IsRootSchema {
		diffs = append(diffs, schema.GongMarshallField(stage, "IsRootSchema"))
	}
	if schema.Annotation != schemaOther.Annotation {
		diffs = append(diffs, schema.GongMarshallField(stage, "Annotation"))
	}
	if ops := __gong__diffSliceOfPointers(stage, schema, "Imports", schemaOther.Imports, schema.Imports); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, schema, "Includes", schemaOther.Includes, schema.Includes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, schema, "Elements", schemaOther.Elements, schema.Elements); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, schema, "Attributes", schemaOther.Attributes, schema.Attributes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, schema, "SimpleTypes", schemaOther.SimpleTypes, schema.SimpleTypes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, schema, "ComplexTypes", schemaOther.ComplexTypes, schema.ComplexTypes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, schema, "AttributeGroups", schemaOther.AttributeGroups, schema.AttributeGroups); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, schema, "Groups", schemaOther.Groups, schema.Groups); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, schema, "Keys", schemaOther.Keys, schema.Keys); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, schema, "Uniques", schemaOther.Uniques, schema.Uniques); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, schema, "KeyRefs", schemaOther.KeyRefs, schema.KeyRefs); ops != "" {
		diffs = append(diffs, ops)
	}
	if schema.Order != schemaOther.Order {
		diffs = append(diffs, schema.GongMarshallField(stage, "Order"))
	}
	if schema.Depth != schemaOther.Depth {
		diffs = append(diffs, schema.GongMarshallField(stage, "Depth"))
	}
	if !GongEqualInterface(schema.Parent, schemaOther.Parent) {
		diffs = append(diffs, schema.GongMarshallField(stage, "Parent"))
	}
	if ops := __gong__diffSliceOfInterfaces(stage, schema, "Children", schemaOther.Children, schema.Children); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (selector *Selector) GongDiff(stage *Stage, selectorOther *Selector) (diffs []string) {
	// insertion point for field diffs
	if selector.Name != selectorOther.Name {
		diffs = append(diffs, selector.GongMarshallField(stage, "Name"))
	}
	if selector.XPath != selectorOther.XPath {
		diffs = append(diffs, selector.GongMarshallField(stage, "XPath"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (sequence *Sequence) GongDiff(stage *Stage, sequenceOther *Sequence) (diffs []string) {
	// insertion point for field diffs
	if sequence.Name != sequenceOther.Name {
		diffs = append(diffs, sequence.GongMarshallField(stage, "Name"))
	}
	if sequence.Annotation != sequenceOther.Annotation {
		diffs = append(diffs, sequence.GongMarshallField(stage, "Annotation"))
	}
	if sequence.OuterElementName != sequenceOther.OuterElementName {
		diffs = append(diffs, sequence.GongMarshallField(stage, "OuterElementName"))
	}
	if ops := __gong__diffSliceOfPointers(stage, sequence, "Sequences", sequenceOther.Sequences, sequence.Sequences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, sequence, "Alls", sequenceOther.Alls, sequence.Alls); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, sequence, "Choices", sequenceOther.Choices, sequence.Choices); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, sequence, "Groups", sequenceOther.Groups, sequence.Groups); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, sequence, "Elements", sequenceOther.Elements, sequence.Elements); ops != "" {
		diffs = append(diffs, ops)
	}
	if sequence.Order != sequenceOther.Order {
		diffs = append(diffs, sequence.GongMarshallField(stage, "Order"))
	}
	if sequence.Depth != sequenceOther.Depth {
		diffs = append(diffs, sequence.GongMarshallField(stage, "Depth"))
	}
	if !GongEqualInterface(sequence.Parent, sequenceOther.Parent) {
		diffs = append(diffs, sequence.GongMarshallField(stage, "Parent"))
	}
	if ops := __gong__diffSliceOfInterfaces(stage, sequence, "Children", sequenceOther.Children, sequence.Children); ops != "" {
		diffs = append(diffs, ops)
	}
	if sequence.MinOccurs != sequenceOther.MinOccurs {
		diffs = append(diffs, sequence.GongMarshallField(stage, "MinOccurs"))
	}
	if sequence.MaxOccurs != sequenceOther.MaxOccurs {
		diffs = append(diffs, sequence.GongMarshallField(stage, "MaxOccurs"))
	}
	if !GongEqualInterface(sequence.OuterParticle, sequenceOther.OuterParticle) {
		diffs = append(diffs, sequence.GongMarshallField(stage, "OuterParticle"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (simplecontent *SimpleContent) GongDiff(stage *Stage, simplecontentOther *SimpleContent) (diffs []string) {
	// insertion point for field diffs
	if simplecontent.Name != simplecontentOther.Name {
		diffs = append(diffs, simplecontent.GongMarshallField(stage, "Name"))
	}
	if simplecontent.Extension != simplecontentOther.Extension {
		diffs = append(diffs, simplecontent.GongMarshallField(stage, "Extension"))
	}
	if simplecontent.Restriction != simplecontentOther.Restriction {
		diffs = append(diffs, simplecontent.GongMarshallField(stage, "Restriction"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (simpletype *SimpleType) GongDiff(stage *Stage, simpletypeOther *SimpleType) (diffs []string) {
	// insertion point for field diffs
	if simpletype.Name != simpletypeOther.Name {
		diffs = append(diffs, simpletype.GongMarshallField(stage, "Name"))
	}
	if simpletype.Annotation != simpletypeOther.Annotation {
		diffs = append(diffs, simpletype.GongMarshallField(stage, "Annotation"))
	}
	if simpletype.NameXSD != simpletypeOther.NameXSD {
		diffs = append(diffs, simpletype.GongMarshallField(stage, "NameXSD"))
	}
	if simpletype.Restriction != simpletypeOther.Restriction {
		diffs = append(diffs, simpletype.GongMarshallField(stage, "Restriction"))
	}
	if simpletype.Union != simpletypeOther.Union {
		diffs = append(diffs, simpletype.GongMarshallField(stage, "Union"))
	}
	if simpletype.List != simpletypeOther.List {
		diffs = append(diffs, simpletype.GongMarshallField(stage, "List"))
	}
	if simpletype.HasNameConflict != simpletypeOther.HasNameConflict {
		diffs = append(diffs, simpletype.GongMarshallField(stage, "HasNameConflict"))
	}
	if simpletype.GoIdentifier != simpletypeOther.GoIdentifier {
		diffs = append(diffs, simpletype.GongMarshallField(stage, "GoIdentifier"))
	}
	if simpletype.Order != simpletypeOther.Order {
		diffs = append(diffs, simpletype.GongMarshallField(stage, "Order"))
	}
	if simpletype.Depth != simpletypeOther.Depth {
		diffs = append(diffs, simpletype.GongMarshallField(stage, "Depth"))
	}
	if !GongEqualInterface(simpletype.Parent, simpletypeOther.Parent) {
		diffs = append(diffs, simpletype.GongMarshallField(stage, "Parent"))
	}
	if ops := __gong__diffSliceOfInterfaces(stage, simpletype, "Children", simpletypeOther.Children, simpletype.Children); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (totaldigit *TotalDigit) GongDiff(stage *Stage, totaldigitOther *TotalDigit) (diffs []string) {
	// insertion point for field diffs
	if totaldigit.Name != totaldigitOther.Name {
		diffs = append(diffs, totaldigit.GongMarshallField(stage, "Name"))
	}
	if totaldigit.Annotation != totaldigitOther.Annotation {
		diffs = append(diffs, totaldigit.GongMarshallField(stage, "Annotation"))
	}
	if totaldigit.Value != totaldigitOther.Value {
		diffs = append(diffs, totaldigit.GongMarshallField(stage, "Value"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (union *Union) GongDiff(stage *Stage, unionOther *Union) (diffs []string) {
	// insertion point for field diffs
	if union.Name != unionOther.Name {
		diffs = append(diffs, union.GongMarshallField(stage, "Name"))
	}
	if union.Annotation != unionOther.Annotation {
		diffs = append(diffs, union.GongMarshallField(stage, "Annotation"))
	}
	if union.MemberTypes != unionOther.MemberTypes {
		diffs = append(diffs, union.GongMarshallField(stage, "MemberTypes"))
	}
	if ops := __gong__diffSliceOfPointers(stage, union, "SimpleTypes", unionOther.SimpleTypes, union.SimpleTypes); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (unique *Unique) GongDiff(stage *Stage, uniqueOther *Unique) (diffs []string) {
	// insertion point for field diffs
	if unique.Name != uniqueOther.Name {
		diffs = append(diffs, unique.GongMarshallField(stage, "Name"))
	}
	if unique.Annotation != uniqueOther.Annotation {
		diffs = append(diffs, unique.GongMarshallField(stage, "Annotation"))
	}
	if unique.NameXSD != uniqueOther.NameXSD {
		diffs = append(diffs, unique.GongMarshallField(stage, "NameXSD"))
	}
	if unique.Selector != uniqueOther.Selector {
		diffs = append(diffs, unique.GongMarshallField(stage, "Selector"))
	}
	if ops := __gong__diffSliceOfPointers(stage, unique, "Fields", uniqueOther.Fields, unique.Fields); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (whitespace *WhiteSpace) GongDiff(stage *Stage, whitespaceOther *WhiteSpace) (diffs []string) {
	// insertion point for field diffs
	if whitespace.Name != whitespaceOther.Name {
		diffs = append(diffs, whitespace.GongMarshallField(stage, "Name"))
	}
	if whitespace.Annotation != whitespaceOther.Annotation {
		diffs = append(diffs, whitespace.GongMarshallField(stage, "Annotation"))
	}
	if whitespace.Value != whitespaceOther.Value {
		diffs = append(diffs, whitespace.GongMarshallField(stage, "Value"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (xsdimport *XSDImport) GongDiff(stage *Stage, xsdimportOther *XSDImport) (diffs []string) {
	// insertion point for field diffs
	if xsdimport.Name != xsdimportOther.Name {
		diffs = append(diffs, xsdimport.GongMarshallField(stage, "Name"))
	}
	if xsdimport.Annotation != xsdimportOther.Annotation {
		diffs = append(diffs, xsdimport.GongMarshallField(stage, "Annotation"))
	}
	if xsdimport.Namespace != xsdimportOther.Namespace {
		diffs = append(diffs, xsdimport.GongMarshallField(stage, "Namespace"))
	}
	if xsdimport.SchemaLocation != xsdimportOther.SchemaLocation {
		diffs = append(diffs, xsdimport.GongMarshallField(stage, "SchemaLocation"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (xsdinclude *XSDInclude) GongDiff(stage *Stage, xsdincludeOther *XSDInclude) (diffs []string) {
	// insertion point for field diffs
	if xsdinclude.Name != xsdincludeOther.Name {
		diffs = append(diffs, xsdinclude.GongMarshallField(stage, "Name"))
	}
	if xsdinclude.Annotation != xsdincludeOther.Annotation {
		diffs = append(diffs, xsdinclude.GongMarshallField(stage, "Annotation"))
	}
	if xsdinclude.SchemaLocation != xsdincludeOther.SchemaLocation {
		diffs = append(diffs, xsdinclude.GongMarshallField(stage, "SchemaLocation"))
	}

	return
}

// Diff is the Stage method that returns the sequence of operations to transform oldSlice into newSlice.
func (stage *Stage) Diff(
	a GongstructIF,
	fieldName string,
	lenOld, lenNew int,
	equal func(i, j int) bool,
	getNewIdentifier func(j int) string,
) (ops string) {
	m, n := lenOld, lenNew

	// 1. Build the LCS (Longest Common Subsequence) Matrix
	// This helps us find the "anchor" elements that shouldn't move.
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	for i := range m {
		for j := range n {
			if equal(i, j) {
				dp[i+1][j+1] = dp[i][j] + 1
			} else {
				// Take the maximum of previous options
				dp[i+1][j+1] = max(dp[i][j+1], dp[i+1][j])
			}
		}
	}

	// 2. Backtrack to find which indices in oldSlice are part of the LCS
	// We use a map for O(1) lookups.
	keptIndices := make(map[int]bool)
	i, j := m, n
	for i > 0 && j > 0 {
		if equal(i-1, j-1) {
			keptIndices[i-1] = true
			i--
			j--
		} else if dp[i-1][j] > dp[i][j-1] {
			i--
		} else {
			j--
		}
	}

	// 3. PHASE 1: Generate Deletions
	// MUST go from High Index -> Low Index to preserve validity of lower indices.
	for k := m - 1; k >= 0; k-- {
		if !keptIndices[k] {
			ops += fmt.Sprintf("\n\t%s.%s = slices.Delete( %s.%s, %d, %d)", a.GongGetReferenceIdentifier(stage), fieldName, a.GongGetReferenceIdentifier(stage), fieldName, k, k+1)
		}
	}

	// 4. PHASE 2: Generate Insertions
	// We simulate the state of the slice after deletions to determine insertion points.
	// The 'current' slice essentially consists of only the kept LCS items.

	// Track kept indices in old slice
	keptOldIndices := make([]int, 0, len(keptIndices))
	for k := range m {
		if keptIndices[k] {
			keptOldIndices = append(keptOldIndices, k)
		}
	}

	lcsIdx := 0
	// Iterate through the NEW slice. If it matches the current LCS head, we keep it.
	// If it doesn't match, it must be inserted here.
	for k := range n {
		if lcsIdx < len(keptOldIndices) && equal(keptOldIndices[lcsIdx], k) {
			lcsIdx++
		} else {
			ops += fmt.Sprintf("\n\t%s.%s = slices.Insert( %s.%s, %d, %s)", a.GongGetIdentifier(stage), fieldName, a.GongGetIdentifier(stage), fieldName, k, getNewIdentifier(k))
		}
	}

	return ops
}

func __gong__copyBranchCheck[T any](mapOrigCopy map[any]any, from *T) (*T, bool) {
	if to, ok := mapOrigCopy[from]; ok {
		return to.(*T), true
	}
	to := new(T)
	mapOrigCopy[from] = to
	return to, false
}

func __gong__reconstructPointer[T comparable](field *T, refMap map[T]T, instanceField T) {
	var zero T
	if instanceField != zero {
		*field = refMap[instanceField]
	}
}

func __gong__reconstructPointerFromInstance[T comparable](field *T, instMap map[T]T) {
	ref := *field
	var zero T
	if ref != zero {
		*field = zero
		if inst, ok := instMap[ref]; ok {
			*field = inst
		}
	}
}

func __gong__reconstructSliceOfPointersFromReferences[T comparable](field *[]T, refMap map[T]T, instanceSlice []T) {
	*field = (*field)[:0]
	for _, b := range instanceSlice {
		*field = append(*field, refMap[b])
	}
}

func __gong__reconstructSliceOfPointersFromInstances[T comparable](field *[]T, instMap map[T]T) {
	var res []T
	for _, ref := range *field {
		if inst, ok := instMap[ref]; ok {
			res = append(res, inst)
		}
	}
	*field = res
}

func __gong__diffSliceOfPointers[T interface {
	comparable
	GongstructIF
}](
	stage *Stage,
	instance GongstructIF,
	fieldName string,
	oldSlice, newSlice []T,
) string {
	if slices.Equal(oldSlice, newSlice) {
		return ""
	}
	return stage.Diff(
		instance,
		fieldName,
		len(oldSlice),
		len(newSlice),
		func(i, j int) bool {
			return oldSlice[i] == newSlice[j]
		},
		func(j int) string {
			return newSlice[j].GongGetIdentifier(stage)
		},
	)
}

func (stage *Stage) __gong__lookupReference(v any) any {
	switch inst := v.(type) { // insertion point for reference lookup
	case *All:
		if inst != nil {
			return stage.Alls_reference[inst]
		}
	case *Annotation:
		if inst != nil {
			return stage.Annotations_reference[inst]
		}
	case *Attribute:
		if inst != nil {
			return stage.Attributes_reference[inst]
		}
	case *AttributeGroup:
		if inst != nil {
			return stage.AttributeGroups_reference[inst]
		}
	case *Choice:
		if inst != nil {
			return stage.Choices_reference[inst]
		}
	case *ComplexContent:
		if inst != nil {
			return stage.ComplexContents_reference[inst]
		}
	case *ComplexType:
		if inst != nil {
			return stage.ComplexTypes_reference[inst]
		}
	case *Documentation:
		if inst != nil {
			return stage.Documentations_reference[inst]
		}
	case *Element:
		if inst != nil {
			return stage.Elements_reference[inst]
		}
	case *Enumeration:
		if inst != nil {
			return stage.Enumerations_reference[inst]
		}
	case *Extension:
		if inst != nil {
			return stage.Extensions_reference[inst]
		}
	case *FieldXPath:
		if inst != nil {
			return stage.FieldXPaths_reference[inst]
		}
	case *FractionDigit:
		if inst != nil {
			return stage.FractionDigits_reference[inst]
		}
	case *Group:
		if inst != nil {
			return stage.Groups_reference[inst]
		}
	case *Key:
		if inst != nil {
			return stage.Keys_reference[inst]
		}
	case *KeyRef:
		if inst != nil {
			return stage.KeyRefs_reference[inst]
		}
	case *Length:
		if inst != nil {
			return stage.Lengths_reference[inst]
		}
	case *List:
		if inst != nil {
			return stage.Lists_reference[inst]
		}
	case *MaxExclusive:
		if inst != nil {
			return stage.MaxExclusives_reference[inst]
		}
	case *MaxInclusive:
		if inst != nil {
			return stage.MaxInclusives_reference[inst]
		}
	case *MaxLength:
		if inst != nil {
			return stage.MaxLengths_reference[inst]
		}
	case *MinExclusive:
		if inst != nil {
			return stage.MinExclusives_reference[inst]
		}
	case *MinInclusive:
		if inst != nil {
			return stage.MinInclusives_reference[inst]
		}
	case *MinLength:
		if inst != nil {
			return stage.MinLengths_reference[inst]
		}
	case *Pattern:
		if inst != nil {
			return stage.Patterns_reference[inst]
		}
	case *Restriction:
		if inst != nil {
			return stage.Restrictions_reference[inst]
		}
	case *Schema:
		if inst != nil {
			return stage.Schemas_reference[inst]
		}
	case *Selector:
		if inst != nil {
			return stage.Selectors_reference[inst]
		}
	case *Sequence:
		if inst != nil {
			return stage.Sequences_reference[inst]
		}
	case *SimpleContent:
		if inst != nil {
			return stage.SimpleContents_reference[inst]
		}
	case *SimpleType:
		if inst != nil {
			return stage.SimpleTypes_reference[inst]
		}
	case *TotalDigit:
		if inst != nil {
			return stage.TotalDigits_reference[inst]
		}
	case *Union:
		if inst != nil {
			return stage.Unions_reference[inst]
		}
	case *Unique:
		if inst != nil {
			return stage.Uniques_reference[inst]
		}
	case *WhiteSpace:
		if inst != nil {
			return stage.WhiteSpaces_reference[inst]
		}
	case *XSDImport:
		if inst != nil {
			return stage.XSDImports_reference[inst]
		}
	case *XSDInclude:
		if inst != nil {
			return stage.XSDIncludes_reference[inst]
		}
	default:
		_ = inst
	}
	return nil
}

func (stage *Stage) __gong__lookupInstance(v any) any {
	switch ref := v.(type) { // insertion point for instance lookup
	case *All:
		if ref != nil {
			if inst, ok := stage.Alls_instance[ref]; ok {
				return inst
			}
		}
	case *Annotation:
		if ref != nil {
			if inst, ok := stage.Annotations_instance[ref]; ok {
				return inst
			}
		}
	case *Attribute:
		if ref != nil {
			if inst, ok := stage.Attributes_instance[ref]; ok {
				return inst
			}
		}
	case *AttributeGroup:
		if ref != nil {
			if inst, ok := stage.AttributeGroups_instance[ref]; ok {
				return inst
			}
		}
	case *Choice:
		if ref != nil {
			if inst, ok := stage.Choices_instance[ref]; ok {
				return inst
			}
		}
	case *ComplexContent:
		if ref != nil {
			if inst, ok := stage.ComplexContents_instance[ref]; ok {
				return inst
			}
		}
	case *ComplexType:
		if ref != nil {
			if inst, ok := stage.ComplexTypes_instance[ref]; ok {
				return inst
			}
		}
	case *Documentation:
		if ref != nil {
			if inst, ok := stage.Documentations_instance[ref]; ok {
				return inst
			}
		}
	case *Element:
		if ref != nil {
			if inst, ok := stage.Elements_instance[ref]; ok {
				return inst
			}
		}
	case *Enumeration:
		if ref != nil {
			if inst, ok := stage.Enumerations_instance[ref]; ok {
				return inst
			}
		}
	case *Extension:
		if ref != nil {
			if inst, ok := stage.Extensions_instance[ref]; ok {
				return inst
			}
		}
	case *FieldXPath:
		if ref != nil {
			if inst, ok := stage.FieldXPaths_instance[ref]; ok {
				return inst
			}
		}
	case *FractionDigit:
		if ref != nil {
			if inst, ok := stage.FractionDigits_instance[ref]; ok {
				return inst
			}
		}
	case *Group:
		if ref != nil {
			if inst, ok := stage.Groups_instance[ref]; ok {
				return inst
			}
		}
	case *Key:
		if ref != nil {
			if inst, ok := stage.Keys_instance[ref]; ok {
				return inst
			}
		}
	case *KeyRef:
		if ref != nil {
			if inst, ok := stage.KeyRefs_instance[ref]; ok {
				return inst
			}
		}
	case *Length:
		if ref != nil {
			if inst, ok := stage.Lengths_instance[ref]; ok {
				return inst
			}
		}
	case *List:
		if ref != nil {
			if inst, ok := stage.Lists_instance[ref]; ok {
				return inst
			}
		}
	case *MaxExclusive:
		if ref != nil {
			if inst, ok := stage.MaxExclusives_instance[ref]; ok {
				return inst
			}
		}
	case *MaxInclusive:
		if ref != nil {
			if inst, ok := stage.MaxInclusives_instance[ref]; ok {
				return inst
			}
		}
	case *MaxLength:
		if ref != nil {
			if inst, ok := stage.MaxLengths_instance[ref]; ok {
				return inst
			}
		}
	case *MinExclusive:
		if ref != nil {
			if inst, ok := stage.MinExclusives_instance[ref]; ok {
				return inst
			}
		}
	case *MinInclusive:
		if ref != nil {
			if inst, ok := stage.MinInclusives_instance[ref]; ok {
				return inst
			}
		}
	case *MinLength:
		if ref != nil {
			if inst, ok := stage.MinLengths_instance[ref]; ok {
				return inst
			}
		}
	case *Pattern:
		if ref != nil {
			if inst, ok := stage.Patterns_instance[ref]; ok {
				return inst
			}
		}
	case *Restriction:
		if ref != nil {
			if inst, ok := stage.Restrictions_instance[ref]; ok {
				return inst
			}
		}
	case *Schema:
		if ref != nil {
			if inst, ok := stage.Schemas_instance[ref]; ok {
				return inst
			}
		}
	case *Selector:
		if ref != nil {
			if inst, ok := stage.Selectors_instance[ref]; ok {
				return inst
			}
		}
	case *Sequence:
		if ref != nil {
			if inst, ok := stage.Sequences_instance[ref]; ok {
				return inst
			}
		}
	case *SimpleContent:
		if ref != nil {
			if inst, ok := stage.SimpleContents_instance[ref]; ok {
				return inst
			}
		}
	case *SimpleType:
		if ref != nil {
			if inst, ok := stage.SimpleTypes_instance[ref]; ok {
				return inst
			}
		}
	case *TotalDigit:
		if ref != nil {
			if inst, ok := stage.TotalDigits_instance[ref]; ok {
				return inst
			}
		}
	case *Union:
		if ref != nil {
			if inst, ok := stage.Unions_instance[ref]; ok {
				return inst
			}
		}
	case *Unique:
		if ref != nil {
			if inst, ok := stage.Uniques_instance[ref]; ok {
				return inst
			}
		}
	case *WhiteSpace:
		if ref != nil {
			if inst, ok := stage.WhiteSpaces_instance[ref]; ok {
				return inst
			}
		}
	case *XSDImport:
		if ref != nil {
			if inst, ok := stage.XSDImports_instance[ref]; ok {
				return inst
			}
		}
	case *XSDInclude:
		if ref != nil {
			if inst, ok := stage.XSDIncludes_instance[ref]; ok {
				return inst
			}
		}
	default:
		_ = ref
	}
	return nil
}

func __gong__reconstructInterfaceFromReferences[T any](stage *Stage, field *T, instanceField T) {
	if r := stage.__gong__lookupReference(instanceField); r != nil {
		if typed, ok := r.(T); ok {
			*field = typed
			return
		}
	}
	var zero T
	*field = zero
}

func __gong__reconstructInterfaceFromInstances[T any](stage *Stage, field *T) {
	if inst := stage.__gong__lookupInstance(*field); inst != nil {
		if typed, ok := inst.(T); ok {
			*field = typed
			return
		}
	}
	var zero T
	*field = zero
}

func __gong__reconstructSliceOfInterfacesFromReferences[T any](stage *Stage, field *[]T, instanceSlice []T) {
	*field = (*field)[:0]
	for _, elem := range instanceSlice {
		if r := stage.__gong__lookupReference(elem); r != nil {
			if typed, ok := r.(T); ok {
				*field = append(*field, typed)
			}
		}
	}
}

func __gong__reconstructSliceOfInterfacesFromInstances[T any](stage *Stage, field *[]T) {
	var res []T
	for _, ref := range *field {
		if inst := stage.__gong__lookupInstance(ref); inst != nil {
			if typed, ok := inst.(T); ok {
				res = append(res, typed)
			}
		}
	}
	*field = res
}

func __gong__diffSliceOfInterfaces[T any](
	stage *Stage,
	instance GongstructIF,
	fieldName string,
	oldSlice, newSlice []T,
) string {
	var oldInsts, newInsts []GongstructIF
	for _, e := range oldSlice {
		if inst, ok := GongUnwrapInterface(e); ok {
			oldInsts = append(oldInsts, inst)
		}
	}
	for _, e := range newSlice {
		if inst, ok := GongUnwrapInterface(e); ok {
			newInsts = append(newInsts, inst)
		}
	}
	if len(oldInsts) == len(newInsts) {
		same := true
		for i := range oldInsts {
			if any(oldInsts[i]) != any(newInsts[i]) {
				same = false
				break
			}
		}
		if same {
			return ""
		}
	}
	return stage.Diff(
		instance,
		fieldName,
		len(oldInsts),
		len(newInsts),
		func(i, j int) bool {
			return any(oldInsts[i]) == any(newInsts[j])
		},
		func(j int) string {
			return newInsts[j].GongGetIdentifier(stage)
		},
	)
}
