package models

import (
	"fmt"
	"go/token"
	"go/types"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/fullstack-lang/gong/go/models"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func sanitizeDirPkgAlias(raw string, used map[string]bool) string {
	var b strings.Builder
	for i, r := range raw {
		if unicode.IsLetter(r) || r == '_' || (i > 0 && unicode.IsDigit(r)) {
			b.WriteRune(unicode.ToLower(r))
		} else if unicode.IsDigit(r) && i == 0 {
			b.WriteString("m_")
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	alias := strings.Trim(b.String(), "_")
	if alias == "" {
		alias = "models"
	}
	if token.Lookup(alias).IsKeyword() || used[alias] {
		alias = alias + "_models"
	}
	k := 1
	base := alias
	for used[alias] {
		alias = fmt.Sprintf("%s_%d", base, k)
		k++
	}
	return alias
}

func pascalCaseIdent(raw string) string {
	caser := cases.Title(language.English)
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(caser.String(strings.ToLower(p)))
	}
	res := b.String()
	if res == "" {
		return "Models"
	}
	return res
}

func deriveDirModelName(mPkg *models.ModelPkg) string {
	if mPkg == nil {
		return "models"
	}
	if mPkg.PkgPath != "" {
		if inferred := models.InferLogicalModelName("", mPkg.PkgPath); inferred != "" && inferred != "models" {
			return inferred
		}
	}
	if mPkg.Name != "" {
		return mPkg.Name
	}
	if mPkg.PkgGoName != "" {
		return mPkg.PkgGoName
	}
	return "models"
}

type StageSetStructField struct {
	Name               string
	IsPointer          bool
	IsSliceOfPointer   bool
	IsInterface        bool
	IsSliceInterface   bool
	IsReverseInterface bool
	InterfaceName      string
	LegacyFieldNames   []string
	TargetPackagePath  string
	TargetStructName   string
	BasicKind          types.BasicKind
	IsEnum             bool
	IsGongEnum         bool
	EnumTypeQual       string
	EnumPkgAlias       string
	IsDuration         bool
	IsTime             bool
	IsAny              bool
	IsTextArea         bool
	IsBespokeWidth     bool
	BespokeWidth       int
	IsBespokeHeight    bool
	BespokeHeight      int
	IsTimeFormOnly     bool
	IsAccordionStart   bool
	AccordionName      string
	IsAccordionEnd     bool
}

func ExtractStructFields(mPkg *models.ModelPkg, structName string, pkgPathToField ...map[string]*models.StageSetField) []StageSetStructField {
	var p2f map[string]*models.StageSetField
	if len(pkgPathToField) > 0 {
		p2f = pkgPathToField[0]
	}
	return ExtractStructFieldsWithPkgs(mPkg, structName, p2f, nil)
}

func ExtractStructFieldsWithPkgs(
	mPkg *models.ModelPkg,
	structName string,
	p2f map[string]*models.StageSetField,
	p2m map[string]*models.ModelPkg,
) []StageSetStructField {
	ignoredByName := make(map[string]bool)
	metaAnyByName := make(map[string]bool)
	gifByName := make(map[string]*models.GongInterfaceField)
	if gs, ok := mPkg.GongStructs[mPkg.PkgPath+"."+structName]; ok {
		for _, ig := range gs.IgnoredFieldNames {
			ignoredByName[ig] = true
		}
		for _, field := range gs.Fields {
			switch f := field.(type) {
			case *models.GongInterfaceField:
				gifByName[f.Name] = f
			case *models.GongBasicField:
				if f.GetBasicKind() == types.UntypedNil {
					metaAnyByName[f.Name] = true
				}
			}
		}
	}

	isValidTargetGongStruct := func(targetPkgPath string, targetName string) bool {
		if targetPkgPath == mPkg.PkgPath {
			targetGS, ok := mPkg.GongStructs[mPkg.PkgPath+"."+targetName]
			return ok && targetGS.HasNameField() && !targetGS.IsOmittedForMarshalling
		}
		if p2f == nil || p2f[targetPkgPath] == nil {
			return false
		}
		if p2m != nil {
			if targetMPkg := p2m[targetPkgPath]; targetMPkg != nil {
				targetGS, ok := targetMPkg.GongStructs[targetMPkg.PkgPath+"."+targetName]
				return ok && targetGS.HasNameField() && !targetGS.IsOmittedForMarshalling
			}
		}
		return true
	}

	var result []StageSetStructField
	if mPkg.TypesPkg != nil {
		if obj := mPkg.TypesPkg.Scope().Lookup(structName); obj != nil {
			if named, ok := obj.Type().(*types.Named); ok {
				if st, ok := named.Underlying().(*types.Struct); ok {
					var inspectFields func(st *types.Struct)
					inspectFields = func(st *types.Struct) {
						for i := 0; i < st.NumFields(); i++ {
							fld := st.Field(i)
							if fld.Anonymous() {
								embType := fld.Type()
								if ptr, ok := embType.(*types.Pointer); ok {
									embType = ptr.Elem()
								}
								if embNamed, ok := embType.(*types.Named); ok {
									if embSt, ok := embNamed.Underlying().(*types.Struct); ok {
										inspectFields(embSt)
									}
								}
								continue
							}
							if !fld.Exported() || ignoredByName[fld.Name()] {
								continue
							}
							// check GongInterfaceField (scalar or slice) from parsed GongStruct metadata (honors //gong:ignore & //gong:legacy)
							if gif, ok := gifByName[fld.Name()]; ok {
								result = append(result, StageSetStructField{
									Name:               gif.Name,
									IsInterface:        !gif.IsSlice,
									IsSliceInterface:   gif.IsSlice,
									IsReverseInterface: len(gif.ImplementingGongStructs) == 0,
									InterfaceName:      gif.InterfaceName,
									LegacyFieldNames:   gif.LegacyFieldNames,
									TargetPackagePath:  mPkg.PkgPath,
								})
								continue
							}
							// check pointer
							if ptr, ok := fld.Type().(*types.Pointer); ok {
								if targetNamed, ok := ptr.Elem().(*types.Named); ok {
									if targetPkg := targetNamed.Obj().Pkg(); targetPkg != nil {
										targetName := targetNamed.Obj().Name()
										if !isValidTargetGongStruct(targetPkg.Path(), targetName) {
											continue
										}
										result = append(result, StageSetStructField{
											Name:              fld.Name(),
											IsPointer:         true,
											TargetPackagePath: targetPkg.Path(),
											TargetStructName:  targetName,
										})
										continue
									}
								}
							}
							// check slice of pointer
							if sl, ok := fld.Type().(*types.Slice); ok {
								if ptr, ok := sl.Elem().(*types.Pointer); ok {
									if targetNamed, ok := ptr.Elem().(*types.Named); ok {
										if targetPkg := targetNamed.Obj().Pkg(); targetPkg != nil {
											targetName := targetNamed.Obj().Name()
											if !isValidTargetGongStruct(targetPkg.Path(), targetName) {
												continue
											}
											result = append(result, StageSetStructField{
												Name:              fld.Name(),
												IsSliceOfPointer:  true,
												TargetPackagePath: targetPkg.Path(),
												TargetStructName:  targetName,
											})
											continue
										}
									}
								}
							}
							// check empty interface (any) — only when annotated with //gong:meta
							if iface, ok := fld.Type().Underlying().(*types.Interface); ok && iface.Empty() {
								if metaAnyByName[fld.Name()] {
									result = append(result, StageSetStructField{
										Name:  fld.Name(),
										IsAny: true,
									})
								}
								continue
							}
							// check basic type
							if basic, ok := fld.Type().(*types.Basic); ok {
								if basic.Kind() == types.Invalid {
									continue
								}
								result = append(result, StageSetStructField{
									Name:      fld.Name(),
									BasicKind: basic.Kind(),
								})
								continue
							}
							// check named basic (enum or time.Duration / time.Time)
							if namedType, ok := fld.Type().(*types.Named); ok {
								if namedType.Obj().Pkg() != nil && namedType.Obj().Pkg().Path() == "time" && namedType.Obj().Name() == "Duration" {
									result = append(result, StageSetStructField{
										Name:       fld.Name(),
										IsDuration: true,
									})
									continue
								}
								if namedType.Obj().Pkg() != nil && namedType.Obj().Pkg().Path() == "time" && namedType.Obj().Name() == "Time" {
									result = append(result, StageSetStructField{
										Name:   fld.Name(),
										IsTime: true,
									})
									continue
								}
								if basic, ok := namedType.Underlying().(*types.Basic); ok && basic.Kind() != types.Invalid {
									qual := namedType.Obj().Name()
									enumPkgAlias := mPkg.PkgGoName
									if enumPkgAlias == "" {
										enumPkgAlias = "models"
									}
									pkgPath := mPkg.PkgPath
									if namedType.Obj().Pkg() != nil {
										pkgPath = namedType.Obj().Pkg().Path()
										if p2f != nil {
											ssf := p2f[pkgPath]
											if ssf == nil {
												continue
											}
											enumPkgAlias = ssf.ImportAlias
											if !ssf.IsLocal {
												qual = enumPkgAlias + "." + qual
											}
										} else {
											enumPkgAlias = namedType.Obj().Pkg().Name()
											if pkgPath != mPkg.PkgPath {
												qual = enumPkgAlias + "." + qual
											}
										}
									} else if p2f != nil && p2f[mPkg.PkgPath] != nil {
										ssf := p2f[mPkg.PkgPath]
										enumPkgAlias = ssf.ImportAlias
										if !ssf.IsLocal {
											qual = enumPkgAlias + "." + qual
										}
									}
									_, isGongEnum := mPkg.GongEnums[pkgPath+"."+namedType.Obj().Name()]
									if !isGongEnum {
										_, isGongEnum = mPkg.GongEnums[mPkg.PkgPath+"."+namedType.Obj().Name()]
									}
									if !isGongEnum && p2m != nil {
										if targetMPkg := p2m[pkgPath]; targetMPkg != nil {
											_, isGongEnum = targetMPkg.GongEnums[targetMPkg.PkgPath+"."+namedType.Obj().Name()]
										}
									}
									if !isGongEnum {
										if types.NewMethodSet(types.NewPointer(namedType)).Lookup(nil, "FromCodeString") != nil {
											isGongEnum = true
										}
									}
									result = append(result, StageSetStructField{
										Name:         fld.Name(),
										IsEnum:       true,
										IsGongEnum:   isGongEnum,
										BasicKind:    basic.Kind(),
										EnumTypeQual: qual,
										EnumPkgAlias: enumPkgAlias,
									})
									continue
								}
							}
						}
					}

					inspectFields(st)
				}
			}
		}
	}

	if len(result) == 0 {
		if gs, ok := mPkg.GongStructs[mPkg.PkgPath+"."+structName]; ok {
			enumPkgAlias := mPkg.PkgGoName
			if enumPkgAlias == "" {
				enumPkgAlias = "models"
			}
			isNonLocal := false
			if p2f != nil && p2f[mPkg.PkgPath] != nil {
				enumPkgAlias = p2f[mPkg.PkgPath].ImportAlias
				isNonLocal = !p2f[mPkg.PkgPath].IsLocal
			}
			for _, field := range gs.Fields {
				if slices.Contains(gs.IgnoredFieldNames, field.GetName()) {
					continue
				}
				switch f := field.(type) {
				case *models.GongBasicField:
					if f.GetBasicKind() == types.UntypedNil {
						result = append(result, StageSetStructField{
							Name:  f.Name,
							IsAny: true,
						})
					} else if f.DeclaredType == "time.Duration" {
						result = append(result, StageSetStructField{
							Name:       f.Name,
							IsDuration: true,
						})
					} else if f.GongEnum != nil {
						qual := f.GongEnum.Name
						if isNonLocal {
							qual = enumPkgAlias + "." + qual
						}
						result = append(result, StageSetStructField{
							Name:         f.Name,
							IsEnum:       true,
							IsGongEnum:   true,
							BasicKind:    f.GetBasicKind(),
							EnumTypeQual: qual,
							EnumPkgAlias: enumPkgAlias,
						})
					} else {
						result = append(result, StageSetStructField{
							Name:      f.Name,
							BasicKind: f.GetBasicKind(),
						})
					}
				case *models.GongTimeField:
					result = append(result, StageSetStructField{
						Name:   f.Name,
						IsTime: true,
					})
				case *models.PointerToGongStructField:
					if f.GongStruct != nil && !f.GongStruct.IsOmittedForMarshalling {
						result = append(result, StageSetStructField{
							Name:              f.Name,
							IsPointer:         true,
							TargetPackagePath: mPkg.PkgPath,
							TargetStructName:  f.GongStruct.Name,
						})
					}
				case *models.SliceOfPointerToGongStructField:
					if f.GongStruct != nil && !f.GongStruct.IsOmittedForMarshalling {
						result = append(result, StageSetStructField{
							Name:              f.Name,
							IsSliceOfPointer:  true,
							TargetPackagePath: mPkg.PkgPath,
							TargetStructName:  f.GongStruct.Name,
						})
					}
				case *models.GongInterfaceField:
					result = append(result, StageSetStructField{
						Name:               f.Name,
						IsInterface:        !f.IsSlice,
						IsSliceInterface:   f.IsSlice,
						IsReverseInterface: len(f.ImplementingGongStructs) == 0,
						InterfaceName:      f.InterfaceName,
						LegacyFieldNames:   f.LegacyFieldNames,
						TargetPackagePath:  mPkg.PkgPath,
					})
				}
			}
		}
	}

	if gs, ok := mPkg.GongStructs[mPkg.PkgPath+"."+structName]; ok {
		for i := range result {
			fldName := result[i].Name
			for _, field := range gs.Fields {
				if field.GetName() != fldName {
					continue
				}
				switch f := field.(type) {
				case *models.GongBasicField:
					result[i].IsTextArea = f.IsTextArea
					result[i].IsBespokeWidth = f.IsBespokeWidth
					result[i].BespokeWidth = f.BespokeWidth
					result[i].IsBespokeHeight = f.IsBespokeHeight
					result[i].BespokeHeight = f.BespokeHeight
					result[i].IsAccordionStart = f.IsAccordionStart
					result[i].AccordionName = f.AccordionName
					result[i].IsAccordionEnd = f.IsAccordionEnd
				case *models.GongTimeField:
					result[i].IsTimeFormOnly = f.TimeFormOnly
					result[i].IsAccordionStart = f.IsAccordionStart
					result[i].AccordionName = f.AccordionName
					result[i].IsAccordionEnd = f.IsAccordionEnd
				case *models.PointerToGongStructField:
					result[i].IsAccordionStart = f.IsAccordionStart
					result[i].AccordionName = f.AccordionName
					result[i].IsAccordionEnd = f.IsAccordionEnd
				case *models.SliceOfPointerToGongStructField:
					result[i].IsAccordionStart = f.IsAccordionStart
					result[i].AccordionName = f.AccordionName
					result[i].IsAccordionEnd = f.IsAccordionEnd
				case *models.GongInterfaceField:
					result[i].IsAccordionStart = f.IsAccordionStart
					result[i].AccordionName = f.AccordionName
					result[i].IsAccordionEnd = f.IsAccordionEnd
				}
				break
			}
		}
	}

	return result
}

type reverseIFMatch struct {
	FieldName     string
	InterfaceName string
	IsSlice       bool
}

func isGenericGongNameOnlyInterface(gif *models.GongInterfaceField) bool {
	if gif == nil || gif.GongInterface == nil {
		return false
	}
	if len(gif.GongInterface.GongInterfaceMethods) == 0 {
		return false
	}
	for _, m := range gif.GongInterface.GongInterfaceMethods {
		switch m.Name {
		case "GetName", "SetName", "Stage", "Unstage", "StageVoid", "UnstageVoid":
		default:
			return false
		}
	}
	return true
}

func structPointsToTarget(
	sourcePkg *models.ModelPkg,
	structName string,
	targetPkgPath string,
	targetStructName string,
	p2f map[string]*models.StageSetField,
	p2m map[string]*models.ModelPkg,
) bool {
	for _, fld := range ExtractStructFieldsWithPkgs(sourcePkg, structName, p2f, p2m) {
		if (fld.IsPointer || fld.IsSliceOfPointer) && fld.TargetPackagePath == targetPkgPath && fld.TargetStructName == targetStructName {
			return true
		}
	}
	return false
}

func findMatchingReverseInterfaces(
	sourcePkg *models.ModelPkg,
	sourceStructName string,
	targetSSF *models.StageSetField,
	targetPkg *models.ModelPkg,
	targetStructName string,
	p2f map[string]*models.StageSetField,
	p2m map[string]*models.ModelPkg,
) []reverseIFMatch {
	if sourcePkg == nil || targetSSF == nil || targetPkg == nil || targetSSF.IsLocal {
		return nil
	}
	targetGS, ok := targetPkg.GongStructs[targetPkg.PkgPath+"."+targetStructName]
	if !ok || targetGS == nil {
		return nil
	}

	// Check if sourceStructName implements at least one domain-specific reverse interface on targetGS
	implementsDomainSpecific := false
	for _, gif := range targetGS.GongInterfaceFields {
		if len(gif.ImplementingGongStructs) > 0 || isGenericGongNameOnlyInterface(gif) {
			continue
		}
		if sourcePkg.Implements(sourceStructName, targetSSF.ImportAlias+"."+gif.InterfaceName) {
			implementsDomainSpecific = true
			break
		}
	}

	var candidateStructs []string
	for sKey, gs := range sourcePkg.GongStructs {
		if gs.ModelPkg != nil && gs.ModelPkg.PkgPath == sourcePkg.PkgPath && gs.HasNameField() && !gs.IsOmittedForMarshalling {
			cName := sKey[len(sourcePkg.PkgPath)+1:]
			if structPointsToTarget(sourcePkg, cName, targetPkg.PkgPath, targetStructName, p2f, p2m) {
				candidateStructs = append(candidateStructs, cName)
			}
		}
	}

	var matches []reverseIFMatch
	for _, gif := range targetGS.GongInterfaceFields {
		if len(gif.ImplementingGongStructs) > 0 {
			continue
		}
		if !sourcePkg.Implements(sourceStructName, targetSSF.ImportAlias+"."+gif.InterfaceName) {
			continue
		}
		if isGenericGongNameOnlyInterface(gif) {
			if implementsDomainSpecific {
				continue
			}
			lowerIF := strings.ToLower(gif.InterfaceName)
			trimmedIF := strings.TrimPrefix(strings.TrimPrefix(lowerIF, "if_to_"), "if_")
			hasExactMatch := false
			for _, cName := range candidateStructs {
				if strings.ToLower(cName) == trimmedIF {
					hasExactMatch = true
					break
				}
			}
			if hasExactMatch {
				if strings.ToLower(sourceStructName) != trimmedIF {
					continue
				}
			} else {
				hasSubstrMatch := false
				for _, cName := range candidateStructs {
					if strings.Contains(lowerIF, strings.ToLower(cName)) {
						hasSubstrMatch = true
						break
					}
				}
				if hasSubstrMatch && !strings.Contains(lowerIF, strings.ToLower(sourceStructName)) {
					continue
				}
			}
		}
		matches = append(matches, reverseIFMatch{
			FieldName:     gif.Name,
			InterfaceName: gif.InterfaceName,
			IsSlice:       gif.IsSlice,
		})
	}
	return matches
}

type ResolvedSubStages struct {
	ExternalImports                     string
	SubStageFields                      string
	NewSubStageStatements               string
	CommitStatements                    string
	AfterCommitStatements               string
	CheckoutStatements                  string
	ResetStatements                     string
	CleanStatements                     string
	SquashStatements                    string
	CompactStatements                   string
	SyncReverseInterfacesStatements     string
	ComputeReverseMapsStatements        string
	ComputeInstancesNbStatements        string
	ComputeReferenceAndOrdersStatements string
	SyntheticImports                    string
	DummyDeclarations                   string
	MainPkgImportAlias                  string
	ProbePackageName                    string
	MarshallBody                        string
	ModPath                             string
	DirAllModPathsSlice                 string
	DirMainPkgAlias                     string
	DirStageFuncSuffix                  string
	DirStageFileName                    string
	DirSyntheticImports                 string
	DirDummyDeclarations                string
	DirMarshallBody                     string
	DirPrepareForcedExports             string
	DirSubStageMarshallStatements       string
	DirSubStageFilesStatements          string
	DirManagedFilesStatements           string
	DirSuppressTombstonesStatements     string
	DirParseSubStagesStatements         string
	DirParseSubStageFilesStatements     string
	DirKnownModelPathsStatements        string
	DirLoadExternalTransferStatements   string
	ImportPathCases                     string
	PrepopulateIdentifierMapStatements  string
	TopLevelExportVarCases              string
	StagePreAllocatedCases              string
	DefineCases                         string
	AssignCases                         string
	UnstageCases                        string
	ResetMapStringsSubStagesStatements  string
}

func ResolveSubStages(
	modelPkg *models.ModelPkg,
	pkgPath string,
) *ResolvedSubStages {
	stageSet := modelPkg.StageSet
	rootPkgGoName := modelPkg.PkgGoName
	if rootPkgGoName == "" {
		rootPkgGoName = "models"
	}
	if stageSet == nil || len(stageSet.Fields) == 0 {
		stageSet = &models.StageSetModel{
			Name: "StageSet",
			Fields: []*models.StageSetField{
				{
					Name:        "Stage",
					PackageName: rootPkgGoName,
					PackagePath: modelPkg.PkgPath,
					IsLocal:     true,
					ImportAlias: rootPkgGoName,
				},
			},
		}
	}

	resolver := models.NewModuleResolver(pkgPath)
	_, modPath := resolver.RootGoMod()
	discoveredDeps, _ := models.DiscoverModelDependenciesWithInfo(pkgPath)

	depOrderByImportPath := make(map[string]int, len(discoveredDeps))
	for idx, d := range discoveredDeps {
		depOrderByImportPath[d.ImportPath] = idx
	}

	fieldToModelPkg := make(map[*models.StageSetField]*models.ModelPkg)
	pkgPathToField := make(map[string]*models.StageSetField)
	pkgPathToModelPkg := make(map[string]*models.ModelPkg)
	allModPathsSet := make(map[string]bool)
	var allModPaths []string
	if modPath != "" {
		allModPathsSet[modPath] = true
		allModPaths = append(allModPaths, modPath)
	}

	for _, f := range stageSet.Fields {
		pkgPathToField[f.PackagePath] = f
		if f.IsLocal {
			fieldToModelPkg[f] = modelPkg
			pkgPathToModelPkg[f.PackagePath] = modelPkg
		} else {
			if depDir, _, ok := resolver.ResolvePackageDir(f.PackagePath, pkgPath); ok {
				if _, depModPath := models.FindGoMod(depDir); depModPath != "" && !allModPathsSet[depModPath] {
					allModPathsSet[depModPath] = true
					allModPaths = append(allModPaths, depModPath)
				}
				depStage := models.NewStage("")
				depPkg, err := models.LoadDependencyModelPkg(depStage, depDir, f.PackagePath)
				if err == nil {
					fieldToModelPkg[f] = depPkg
					pkgPathToModelPkg[f.PackagePath] = depPkg
				}
			}
		}
	}

	var modPathLits []string
	for _, mp := range allModPaths {
		modPathLits = append(modPathLits, fmt.Sprintf("%q", mp))
	}
	dirAllModPathsSlice := "[]string{" + strings.Join(modPathLits, ", ") + "}"

	// Sort fields in topological order: dependencies (leaves first), then local package
	orderedFields := make([]*models.StageSetField, len(stageSet.Fields))
	copy(orderedFields, stageSet.Fields)
	sort.SliceStable(orderedFields, func(i, j int) bool {
		fi, fj := orderedFields[i], orderedFields[j]
		if fi.IsLocal != fj.IsLocal {
			return !fi.IsLocal
		}
		idxI, okI := depOrderByImportPath[fi.PackagePath]
		if !okI {
			idxI = -1
		}
		idxJ, okJ := depOrderByImportPath[fj.PackagePath]
		if !okJ {
			idxJ = -1
		}
		return idxI < idxJ
	})

	var externalImports strings.Builder
	var subStageFields strings.Builder
	for _, f := range stageSet.Fields {
		if !f.IsLocal {
			if f.ImportAlias != f.PackageName {
				externalImports.WriteString(fmt.Sprintf("\n\t%s \"%s\"", f.ImportAlias, f.PackagePath))
			} else {
				externalImports.WriteString(fmt.Sprintf("\n\t\"%s\"", f.PackagePath))
			}
			subStageFields.WriteString(fmt.Sprintf("\t%s *%s.Stage\n", f.Name, f.ImportAlias))
		}
	}

	// Instantiate sub-stages in topological order (leaves first) and wire shared upstream
	// DAG sub-stages so diamond/multi-layer DSM graphs share a single Stage instance per DSM.
	var newSubStageStatements strings.Builder
	for _, f := range orderedFields {
		if !f.IsLocal {
			newSubStageStatements.WriteString(fmt.Sprintf("\tsubPath_%s := \"%s\"\n\tif name != \"\" {\n\t\tsubPath_%s = name + \"_%s\"\n\t}\n\tstage.%s = %s.NewStage(subPath_%s)\n", f.Name, f.ImportAlias, f.Name, f.ImportAlias, f.Name, f.ImportAlias, f.Name))
			if depMPkg := fieldToModelPkg[f]; depMPkg != nil && depMPkg.StageSet != nil {
				for _, subF := range depMPkg.StageSet.Fields {
					if subF.IsLocal {
						continue
					}
					if sharedRootField := pkgPathToField[subF.PackagePath]; sharedRootField != nil && !sharedRootField.IsLocal {
						newSubStageStatements.WriteString(fmt.Sprintf("\tstage.%s.%s = stage.%s\n", f.Name, subF.Name, sharedRootField.Name))
					}
				}
			}
		}
	}

	var commitStatements strings.Builder
	var afterCommitStatements strings.Builder
	var checkoutStatements strings.Builder
	var resetStatements strings.Builder
	var cleanStatements strings.Builder
	var squashStatements strings.Builder
	var compactStatements strings.Builder
	var syncReverseInterfacesStatements strings.Builder
	var computeReverseMapsStatements strings.Builder
	var computeInstancesNbStatements strings.Builder
	var computeReferenceAndOrdersStatements strings.Builder
	var resetMapStringsSubStagesStatements strings.Builder

	for _, f := range orderedFields {
		if !f.IsLocal {
			commitStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif cs, ok := any(stage.%s).(interface{ GongCommitOnce(map[any]bool) }); ok {\n\t\t\tcs.GongCommitOnce(visited)\n\t\t} else {\n\t\t\tstage.%s.Commit()\n\t\t}\n\t}\n", f.Name, f.Name, f.Name))
			afterCommitStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif cs, ok := any(stage.%s).(interface{ GongAfterCommitOnce(map[any]bool) }); ok {\n\t\t\tcs.GongAfterCommitOnce(visited)\n\t\t}\n\t}\n", f.Name, f.Name))
			checkoutStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif cs, ok := any(stage.%s).(interface{ GongCheckoutOnce(map[any]bool) }); ok {\n\t\t\tcs.GongCheckoutOnce(visited)\n\t\t} else {\n\t\t\tstage.%s.Checkout()\n\t\t}\n\t}\n", f.Name, f.Name, f.Name))
			resetStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif cs, ok := any(stage.%s).(interface{ GongResetOnce(map[any]bool) }); ok {\n\t\t\tcs.GongResetOnce(visited)\n\t\t} else {\n\t\t\tstage.%s.Reset()\n\t\t}\n\t}\n", f.Name, f.Name, f.Name))
			cleanStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif cs, ok := any(stage.%s).(interface{ GongCleanOnce(map[any]bool) bool }); ok {\n\t\t\tmodified = cs.GongCleanOnce(visited) || modified\n\t\t} else {\n\t\t\tmodified = stage.%s.Clean() || modified\n\t\t}\n\t}\n", f.Name, f.Name, f.Name))
			squashStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif cs, ok := any(stage.%s).(interface{ GongSquashSubStage(map[any]bool) }); ok {\n\t\t\tcs.GongSquashSubStage(visited)\n\t\t}\n\t}\n", f.Name, f.Name))
			compactStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif cs, ok := any(stage.%s).(interface{ GongCompactForSquash(map[any]bool, map[string]bool) }); ok {\n\t\t\tcs.GongCompactForSquash(visited, keepExportIdents)\n\t\t}\n\t}\n", f.Name, f.Name))
			syncReverseInterfacesStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif cs, ok := any(stage.%s).(interface{ GongSyncReverseInterfacesOnce(map[any]bool) }); ok {\n\t\t\tcs.GongSyncReverseInterfacesOnce(visited)\n\t\t}\n\t}\n", f.Name, f.Name))
			computeReverseMapsStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tstage.%s.ComputeReverseMaps()\n\t}\n", f.Name, f.Name))
			computeInstancesNbStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tstage.%s.ComputeInstancesNb()\n\t}\n", f.Name, f.Name))
			computeReferenceAndOrdersStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tstage.%s.ComputeReferenceAndOrders()\n\t}\n", f.Name, f.Name))
			resetMapStringsSubStagesStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tstage.%s.ResetMapStrings()\n\t}\n", f.Name, f.Name))
		}
	}

	// Clean cross-stage pointer & slice-of-pointer references on local structs,
	// and collect reverse-interface wiring rules for SyncReverseInterfacesStatements.
	var localStructNames []string
	for sName, gs := range modelPkg.GongStructs {
		if gs.ModelPkg != nil && gs.ModelPkg.PkgPath == modelPkg.PkgPath && gs.HasNameField() {
			localStructNames = append(localStructNames, sName[len(modelPkg.PkgPath)+1:])
		}
	}
	sort.Strings(localStructNames)

	type revWireSource struct {
		srcStructName string
		srcFieldName  string
		srcIsSlice    bool
	}
	type revWireTargetKey struct {
		targetStageField string
		targetAlias      string
		targetStructName string
		revFieldName     string
		revInterfaceName string
		revIsSlice       bool
	}
	revWireMap := make(map[revWireTargetKey][]revWireSource)
	var revWireKeys []revWireTargetKey

	for _, sName := range localStructNames {
		flds := ExtractStructFieldsWithPkgs(modelPkg, sName, pkgPathToField, pkgPathToModelPkg)
		var crossCleans strings.Builder
		for _, fld := range flds {
			if fld.IsPointer {
				if targetSSF := pkgPathToField[fld.TargetPackagePath]; targetSSF != nil && !targetSSF.IsLocal {
					crossCleans.WriteString(fmt.Sprintf("\t\tif stage.%s != nil {\n\t\t\tmodified = stage.%s.CleanPointer(&inst.%s) || modified\n\t\t}\n", targetSSF.Name, targetSSF.Name, fld.Name))
					for _, rm := range findMatchingReverseInterfaces(modelPkg, sName, targetSSF, fieldToModelPkg[targetSSF], fld.TargetStructName, pkgPathToField, pkgPathToModelPkg) {
						key := revWireTargetKey{
							targetStageField: targetSSF.Name,
							targetAlias:      targetSSF.ImportAlias,
							targetStructName: fld.TargetStructName,
							revFieldName:     rm.FieldName,
							revInterfaceName: rm.InterfaceName,
							revIsSlice:       rm.IsSlice,
						}
						if _, exists := revWireMap[key]; !exists {
							revWireKeys = append(revWireKeys, key)
						}
						revWireMap[key] = append(revWireMap[key], revWireSource{
							srcStructName: sName,
							srcFieldName:  fld.Name,
							srcIsSlice:    false,
						})
					}
				}
			} else if fld.IsSliceOfPointer {
				if targetSSF := pkgPathToField[fld.TargetPackagePath]; targetSSF != nil && !targetSSF.IsLocal {
					crossCleans.WriteString(fmt.Sprintf("\t\tif stage.%s != nil {\n\t\t\tmodified = stage.%s.CleanSlice(&inst.%s) || modified\n\t\t}\n", targetSSF.Name, targetSSF.Name, fld.Name))
					for _, rm := range findMatchingReverseInterfaces(modelPkg, sName, targetSSF, fieldToModelPkg[targetSSF], fld.TargetStructName, pkgPathToField, pkgPathToModelPkg) {
						key := revWireTargetKey{
							targetStageField: targetSSF.Name,
							targetAlias:      targetSSF.ImportAlias,
							targetStructName: fld.TargetStructName,
							revFieldName:     rm.FieldName,
							revInterfaceName: rm.InterfaceName,
							revIsSlice:       rm.IsSlice,
						}
						if _, exists := revWireMap[key]; !exists {
							revWireKeys = append(revWireKeys, key)
						}
						revWireMap[key] = append(revWireMap[key], revWireSource{
							srcStructName: sName,
							srcFieldName:  fld.Name,
							srcIsSlice:    true,
						})
					}
				}
			}
		}
		if crossCleans.Len() > 0 {
			cleanStatements.WriteString(fmt.Sprintf("\tfor inst := range stage.%ss {\n%s\t}\n", sName, crossCleans.String()))
		}
	}

	sort.Slice(revWireKeys, func(i, j int) bool {
		a, b := revWireKeys[i], revWireKeys[j]
		if a.targetStageField != b.targetStageField {
			return a.targetStageField < b.targetStageField
		}
		if a.targetStructName != b.targetStructName {
			return a.targetStructName < b.targetStructName
		}
		return a.revFieldName < b.revFieldName
	})

	for _, rk := range revWireKeys {
		syncReverseInterfacesStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n", rk.targetStageField))
		syncReverseInterfacesStatements.WriteString(fmt.Sprintf("\t\tfor targetInst := range stage.%s.%ss {\n\t\t\ttargetInst.%s = nil\n\t\t}\n", rk.targetStageField, rk.targetStructName, rk.revFieldName))
		for _, src := range revWireMap[rk] {
			syncReverseInterfacesStatements.WriteString(fmt.Sprintf("\t\tfor _, srcInst := range stage.GetInstancesByOrder[*%s]() {\n", src.srcStructName))
			if !src.srcIsSlice {
				syncReverseInterfacesStatements.WriteString(fmt.Sprintf("\t\t\tif t := srcInst.%s; t != nil && stage.%s.IsStaged(t) {\n", src.srcFieldName, rk.targetStageField))
				if !rk.revIsSlice {
					syncReverseInterfacesStatements.WriteString(fmt.Sprintf("\t\t\t\tt.%s = srcInst\n", rk.revFieldName))
				} else {
					syncReverseInterfacesStatements.WriteString(fmt.Sprintf("\t\t\t\tif !slices.ContainsFunc(t.%s, func(v %s.%s) bool { return any(v) == any(srcInst) }) {\n\t\t\t\t\tt.%s = append(t.%s, srcInst)\n\t\t\t\t}\n", rk.revFieldName, rk.targetAlias, rk.revInterfaceName, rk.revFieldName, rk.revFieldName))
				}
				syncReverseInterfacesStatements.WriteString("\t\t\t}\n")
			} else {
				syncReverseInterfacesStatements.WriteString(fmt.Sprintf("\t\t\tfor _, t := range srcInst.%s {\n\t\t\t\tif t != nil && stage.%s.IsStaged(t) {\n", src.srcFieldName, rk.targetStageField))
				if !rk.revIsSlice {
					syncReverseInterfacesStatements.WriteString(fmt.Sprintf("\t\t\t\t\tt.%s = srcInst\n", rk.revFieldName))
				} else {
					syncReverseInterfacesStatements.WriteString(fmt.Sprintf("\t\t\t\t\tif !slices.ContainsFunc(t.%s, func(v %s.%s) bool { return any(v) == any(srcInst) }) {\n\t\t\t\t\t\tt.%s = append(t.%s, srcInst)\n\t\t\t\t\t}\n", rk.revFieldName, rk.targetAlias, rk.revInterfaceName, rk.revFieldName, rk.revFieldName))
				}
				syncReverseInterfacesStatements.WriteString("\t\t\t\t}\n\t\t\t}\n")
			}
			syncReverseInterfacesStatements.WriteString("\t\t}\n")
		}
		syncReverseInterfacesStatements.WriteString("\t}\n")
	}

	var syntheticImports strings.Builder
	var dummyDeclarations strings.Builder
	for _, f := range stageSet.Fields {
		if f.ImportAlias != f.PackageName {
			syntheticImports.WriteString(fmt.Sprintf("\n\t%s \"%s\"", f.ImportAlias, f.PackagePath))
		} else {
			syntheticImports.WriteString(fmt.Sprintf("\n\t\"%s\"", f.PackagePath))
		}
		dummyDeclarations.WriteString(fmt.Sprintf("\n\t_ *%s.Stage", f.ImportAlias))
	}

	var mainPkgImportAlias string
	for _, f := range stageSet.Fields {
		if f.IsLocal {
			mainPkgImportAlias = f.ImportAlias
			break
		}
	}
	if mainPkgImportAlias == "" && len(stageSet.Fields) > 0 {
		mainPkgImportAlias = stageSet.Fields[0].ImportAlias
	}
	if mainPkgImportAlias == "" {
		mainPkgImportAlias = rootPkgGoName
	}

	var mainPkgPath string
	for _, f := range stageSet.Fields {
		if f.IsLocal {
			mainPkgPath = f.PackagePath
			break
		}
	}
	if mainPkgPath == "" && len(stageSet.Fields) > 0 {
		mainPkgPath = stageSet.Fields[0].PackagePath
	}
	if mainPkgPath == "" {
		mainPkgPath = modelPkg.PkgPath
	}
	probePackageName := mainPkgPath + "/probe/cmd/probe"

	// Directory persistence metadata (single deterministic derivation per modelPkg)
	dirUsedAliases := map[string]bool{
		"time":   true,
		"slices": true,
	}
	for _, f := range stageSet.Fields {
		if !f.IsLocal {
			dirUsedAliases[f.ImportAlias] = true
		}
	}
	rawDirName := deriveDirModelName(modelPkg)
	dirMainPkgAlias := sanitizeDirPkgAlias(rawDirName, dirUsedAliases)
	dirStageFuncSuffix := pascalCaseIdent(rawDirName)
	dirStageFileName := "stage_" + dirMainPkgAlias + ".go"

	var dirSyntheticImports strings.Builder
	var dirDummyDeclarations strings.Builder
	for _, f := range stageSet.Fields {
		alias := f.ImportAlias
		if f.IsLocal {
			alias = dirMainPkgAlias
		}
		if alias != f.PackageName {
			dirSyntheticImports.WriteString(fmt.Sprintf("\n\t%s \"%s\"", alias, f.PackagePath))
		} else {
			dirSyntheticImports.WriteString(fmt.Sprintf("\n\t\"%s\"", f.PackagePath))
		}
		dirDummyDeclarations.WriteString(fmt.Sprintf("\n\t_ *%s.Stage", alias))
	}

	// Single-file MarshallToString body (persists all stages in StageSet inside one func _(stage *...Stage))
	buildSingleFileMarshallBody := func() string {
		var marshallBody strings.Builder
		marshallBody.WriteString("\tvar declarations strings.Builder\n")
		marshallBody.WriteString("\tvar values strings.Builder\n")
		marshallBody.WriteString("\tvar pointers strings.Builder\n")
		marshallBody.WriteString("\tvar lastStageDecl string\n")
		marshallBody.WriteString("\tvar lastStageVal string\n")
		marshallBody.WriteString("\tvar lastStagePtr string\n")
		marshallBody.WriteString("\t_ = lastStageDecl\n")
		marshallBody.WriteString("\t_ = lastStageVal\n")
		marshallBody.WriteString("\t_ = lastStagePtr\n\n")

		for _, f := range orderedFields {
			mPkg := fieldToModelPkg[f]
			if mPkg == nil {
				continue
			}

			var structNames []string
			for sName, gs := range mPkg.GongStructs {
				if gs.ModelPkg.PkgPath == mPkg.PkgPath && gs.HasNameField() && !gs.IsOmittedForMarshalling {
					structNames = append(structNames, sName[len(mPkg.PkgPath)+1:])
				}
			}
			sort.Strings(structNames)

			stageExpr := "stage"
			if !f.IsLocal {
				stageExpr = "stage." + f.Name
			}

			stageImportAlias := f.ImportAlias
			rewriteStageIdent := stageImportAlias != f.PackageName && f.PackageName != ""

			for _, sName := range structNames {
				sVar := strings.ToLower(sName)
				sPlural := sName + "s"

				fields := ExtractStructFieldsWithPkgs(mPkg, sName, pkgPathToField, pkgPathToModelPkg)

				marshallBody.WriteString(fmt.Sprintf("\tif %s != nil {\n", stageExpr))
				marshallBody.WriteString(fmt.Sprintf("\t\tfor _, %s := range __gong__sortStageSetInstances(%s.%s, %s.%s_stagedOrder) {\n", sVar, stageExpr, sPlural, stageExpr, sName))
				marshallBody.WriteString(fmt.Sprintf("\t\t\tif lastStageDecl != %q {\n", f.Name))
				marshallBody.WriteString("\t\t\t\tif declarations.Len() > 0 {\n")
				marshallBody.WriteString("\t\t\t\t\tdeclarations.WriteString(\"\\n\")\n")
				marshallBody.WriteString("\t\t\t\t}\n")
				marshallBody.WriteString(fmt.Sprintf("\t\t\t\tlastStageDecl = %q\n", f.Name))
				marshallBody.WriteString("\t\t\t}\n")
				if rewriteStageIdent {
					marshallBody.WriteString(fmt.Sprintf("\t\t\t%sIdent := strings.Replace(%s.GongGetIdentifier(%s), \"__%s__\", \"__%s__\", 1)\n", sVar, sVar, stageExpr, f.PackageName, stageImportAlias))
				} else {
					marshallBody.WriteString(fmt.Sprintf("\t\t\t%sIdent := %s.GongGetIdentifier(%s)\n", sVar, sVar, stageExpr))
				}
				// Phase 1 declaration
				marshallBody.WriteString(fmt.Sprintf("\t\t\tdeclarations.WriteString(fmt.Sprintf(\"\\n\\t%%s := (&%s.%s{Name: %%s}).Stage(%s)\", %sIdent, __gong__toRawStringLiteral(%s.Name)))\n", stageImportAlias, sName, stageExpr, sVar, sVar))

				// Phase 2 values
				marshallBody.WriteString(fmt.Sprintf("\t\t\tif lastStageVal != %q {\n", f.Name))
				marshallBody.WriteString("\t\t\t\tif values.Len() > 0 {\n")
				marshallBody.WriteString("\t\t\t\t\tvalues.WriteString(\"\\n\")\n")
				marshallBody.WriteString("\t\t\t\t}\n")
				marshallBody.WriteString(fmt.Sprintf("\t\t\t\tlastStageVal = %q\n", f.Name))
				marshallBody.WriteString("\t\t\t}\n")
				writeValueFieldInitializers(&marshallBody, fields, sVar, mainPkgImportAlias, "")

				// Phase 3 pointers
				for _, fld := range fields {
					if fld.IsPointer {
						targetSSF := pkgPathToField[fld.TargetPackagePath]
						if targetSSF != nil {
							targetPkg := fieldToModelPkg[targetSSF]
							if targetPkg != nil {
								targetGS, isGS := targetPkg.GongStructs[targetPkg.PkgPath+"."+fld.TargetStructName]
								if !isGS || targetGS.IsOmittedForMarshalling {
									continue
								}
							}
							targetStageExpr := "stage"
							if !targetSSF.IsLocal {
								targetStageExpr = "stage." + targetSSF.Name
							}
							targetAlias := targetSSF.ImportAlias
							rewriteTargetIdent := targetAlias != targetSSF.PackageName && targetSSF.PackageName != ""
							marshallBody.WriteString(fmt.Sprintf("\t\t\tif %s.%s != nil {\n", sVar, fld.Name))
							marshallBody.WriteString(fmt.Sprintf("\t\t\t\tif lastStagePtr != %q {\n", f.Name))
							marshallBody.WriteString("\t\t\t\t\tif pointers.Len() > 0 {\n")
							marshallBody.WriteString("\t\t\t\t\t\tpointers.WriteString(\"\\n\")\n")
							marshallBody.WriteString("\t\t\t\t\t}\n")
							marshallBody.WriteString(fmt.Sprintf("\t\t\t\t\tlastStagePtr = %q\n", f.Name))
							marshallBody.WriteString("\t\t\t\t}\n")
							if rewriteTargetIdent {
								marshallBody.WriteString(fmt.Sprintf("\t\t\t\ttargetIdent := strings.Replace(%s.%s.GongGetIdentifier(%s), \"__%s__\", \"__%s__\", 1)\n", sVar, fld.Name, targetStageExpr, targetSSF.PackageName, targetAlias))
							} else {
								marshallBody.WriteString(fmt.Sprintf("\t\t\t\ttargetIdent := %s.%s.GongGetIdentifier(%s)\n", sVar, fld.Name, targetStageExpr))
							}
							marshallBody.WriteString(fmt.Sprintf("\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, targetIdent))\n", fld.Name, sVar))
							for _, rm := range findMatchingReverseInterfaces(mPkg, sName, targetSSF, targetPkg, fld.TargetStructName, pkgPathToField, pkgPathToModelPkg) {
								if !rm.IsSlice {
									marshallBody.WriteString(fmt.Sprintf("\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", targetIdent, %sIdent))\n", rm.FieldName, sVar))
								} else {
									marshallBody.WriteString(fmt.Sprintf("\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = append(%%s.%s, %%s)\", targetIdent, targetIdent, %sIdent))\n", rm.FieldName, rm.FieldName, sVar))
								}
							}
							marshallBody.WriteString("\t\t\t}\n")
						}
					} else if fld.IsSliceOfPointer {
						targetSSF := pkgPathToField[fld.TargetPackagePath]
						if targetSSF != nil {
							targetPkg := fieldToModelPkg[targetSSF]
							if targetPkg != nil {
								targetGS, isGS := targetPkg.GongStructs[targetPkg.PkgPath+"."+fld.TargetStructName]
								if !isGS || targetGS.IsOmittedForMarshalling {
									continue
								}
							}
							targetStageExpr := "stage"
							if !targetSSF.IsLocal {
								targetStageExpr = "stage." + targetSSF.Name
							}
							targetAlias := targetSSF.ImportAlias
							rewriteTargetIdent := targetAlias != targetSSF.PackageName && targetSSF.PackageName != ""
							marshallBody.WriteString(fmt.Sprintf("\t\t\tfor _, elem := range %s.%s {\n", sVar, fld.Name))
							marshallBody.WriteString(fmt.Sprintf("\t\t\t\tif lastStagePtr != %q {\n", f.Name))
							marshallBody.WriteString("\t\t\t\t\tif pointers.Len() > 0 {\n")
							marshallBody.WriteString("\t\t\t\t\t\tpointers.WriteString(\"\\n\")\n")
							marshallBody.WriteString("\t\t\t\t\t}\n")
							marshallBody.WriteString(fmt.Sprintf("\t\t\t\t\tlastStagePtr = %q\n", f.Name))
							marshallBody.WriteString("\t\t\t\t}\n")
							if rewriteTargetIdent {
								marshallBody.WriteString(fmt.Sprintf("\t\t\t\ttargetIdent := strings.Replace(elem.GongGetIdentifier(%s), \"__%s__\", \"__%s__\", 1)\n", targetStageExpr, targetSSF.PackageName, targetAlias))
							} else {
								marshallBody.WriteString(fmt.Sprintf("\t\t\t\ttargetIdent := elem.GongGetIdentifier(%s)\n", targetStageExpr))
							}
							marshallBody.WriteString(fmt.Sprintf("\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = append(%%s.%s, %%s)\", %sIdent, %sIdent, targetIdent))\n", fld.Name, fld.Name, sVar, sVar))
							for _, rm := range findMatchingReverseInterfaces(mPkg, sName, targetSSF, targetPkg, fld.TargetStructName, pkgPathToField, pkgPathToModelPkg) {
								if !rm.IsSlice {
									marshallBody.WriteString(fmt.Sprintf("\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", targetIdent, %sIdent))\n", rm.FieldName, sVar))
								} else {
									marshallBody.WriteString(fmt.Sprintf("\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = append(%%s.%s, %%s)\", targetIdent, targetIdent, %sIdent))\n", rm.FieldName, rm.FieldName, sVar))
								}
							}
							marshallBody.WriteString("\t\t\t}\n")
						}
					} else if fld.IsInterface && !fld.IsReverseInterface {
						unwrapFn := "GongUnwrapInterface"
						if !f.IsLocal {
							unwrapFn = f.ImportAlias + ".GongUnwrapInterface"
						}
						marshallBody.WriteString(fmt.Sprintf("\t\t\tif targetInst, ok := %s(%s.%s); ok {\n", unwrapFn, sVar, fld.Name))
						marshallBody.WriteString(fmt.Sprintf("\t\t\t\tif lastStagePtr != %q {\n", f.Name))
						marshallBody.WriteString("\t\t\t\t\tif pointers.Len() > 0 {\n")
						marshallBody.WriteString("\t\t\t\t\t\tpointers.WriteString(\"\\n\")\n")
						marshallBody.WriteString("\t\t\t\t\t}\n")
						marshallBody.WriteString(fmt.Sprintf("\t\t\t\t\tlastStagePtr = %q\n", f.Name))
						marshallBody.WriteString("\t\t\t\t}\n")
						if rewriteStageIdent {
							marshallBody.WriteString(fmt.Sprintf("\t\t\t\ttargetIdent := strings.Replace(targetInst.GongGetIdentifier(%s), \"__%s__\", \"__%s__\", 1)\n", stageExpr, f.PackageName, stageImportAlias))
						} else {
							marshallBody.WriteString(fmt.Sprintf("\t\t\t\ttargetIdent := targetInst.GongGetIdentifier(%s)\n", stageExpr))
						}
						marshallBody.WriteString(fmt.Sprintf("\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, targetIdent))\n", fld.Name, sVar))
						marshallBody.WriteString("\t\t\t}\n")
					} else if fld.IsSliceInterface && !fld.IsReverseInterface {
						unwrapFn := "GongUnwrapInterface"
						if !f.IsLocal {
							unwrapFn = f.ImportAlias + ".GongUnwrapInterface"
						}
						marshallBody.WriteString(fmt.Sprintf("\t\t\tfor _, rawElem := range %s.%s {\n", sVar, fld.Name))
						marshallBody.WriteString(fmt.Sprintf("\t\t\t\tif elem, ok := %s(rawElem); ok {\n", unwrapFn))
						marshallBody.WriteString(fmt.Sprintf("\t\t\t\t\tif lastStagePtr != %q {\n", f.Name))
						marshallBody.WriteString("\t\t\t\t\t\tif pointers.Len() > 0 {\n")
						marshallBody.WriteString("\t\t\t\t\t\t\tpointers.WriteString(\"\\n\")\n")
						marshallBody.WriteString("\t\t\t\t\t\t}\n")
						marshallBody.WriteString(fmt.Sprintf("\t\t\t\t\t\tlastStagePtr = %q\n", f.Name))
						marshallBody.WriteString("\t\t\t\t\t}\n")
						if rewriteStageIdent {
							marshallBody.WriteString(fmt.Sprintf("\t\t\t\t\ttargetIdent := strings.Replace(elem.GongGetIdentifier(%s), \"__%s__\", \"__%s__\", 1)\n", stageExpr, f.PackageName, stageImportAlias))
						} else {
							marshallBody.WriteString(fmt.Sprintf("\t\t\t\t\ttargetIdent := elem.GongGetIdentifier(%s)\n", stageExpr))
						}
						marshallBody.WriteString(fmt.Sprintf("\t\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = append(%%s.%s, %%s)\", %sIdent, %sIdent, targetIdent))\n", fld.Name, fld.Name, sVar, sVar))
						marshallBody.WriteString("\t\t\t\t}\n")
						marshallBody.WriteString("\t\t\t}\n")
					}
				}

				marshallBody.WriteString("\t\t}\n")
				marshallBody.WriteString("\t}\n")
			}
		}
		return marshallBody.String()
	}

	// Directory MarshallToDirectoryString body: emits ONLY this local stage's instances into stage_<dirMainPkgAlias>.go,
	// using package-level E__ hooks for // gong:export structs, nil tombstones for standalone deletes,
	// cross-stage E__ references, static reverse-interface wiring, and cross-module data imports.
	buildOwnDirMarshallBody := func() string {
		var body strings.Builder
		body.WriteString("\tvar exportedVars strings.Builder\n")
		body.WriteString("\tvar declarations strings.Builder\n")
		body.WriteString("\tvar values strings.Builder\n")
		body.WriteString("\tvar pointers strings.Builder\n")
		body.WriteString("\tvar epilogue strings.Builder\n")
		body.WriteString("\tactiveExportIdents := make(map[string]bool)\n")
		body.WriteString("\textDataImports := make(map[string]string)\n")
		body.WriteString("\textDataImportDirs := make(map[string]string)\n")
		body.WriteString("\thasExportedStaged := false\n")
		body.WriteString("\t_ = activeExportIdents\n")
		body.WriteString("\t_ = extDataImports\n")
		body.WriteString("\t_ = extDataImportDirs\n")
		body.WriteString("\t_ = hasExportedStaged\n\n")

		var localField *models.StageSetField
		for _, f := range orderedFields {
			if f.IsLocal {
				localField = f
				break
			}
		}
		if localField != nil {
			var structNames []string
			for sName, gs := range modelPkg.GongStructs {
				if gs.ModelPkg.PkgPath == modelPkg.PkgPath && gs.HasNameField() && !gs.IsOmittedForMarshalling {
					structNames = append(structNames, sName[len(modelPkg.PkgPath)+1:])
				}
			}
			sort.Strings(structNames)

			rewriteLocalIdent := dirMainPkgAlias != localField.PackageName && localField.PackageName != ""

			for _, sName := range structNames {
				gs := modelPkg.GongStructs[modelPkg.PkgPath+"."+sName]
				sVar := strings.ToLower(sName)
				sPlural := sName + "s"
				fields := ExtractStructFieldsWithPkgs(modelPkg, sName, pkgPathToField, pkgPathToModelPkg)

				body.WriteString("\tif stage != nil {\n")
				body.WriteString(fmt.Sprintf("\t\tfor _, %s := range __gong__sortStageSetInstances(stage.%s, stage.%s_stagedOrder) {\n", sVar, sPlural, sName))
				body.WriteString(fmt.Sprintf("\t\t\tif stage.IsExternalInstance(%s) {\n\t\t\t\tcontinue\n\t\t\t}\n", sVar))
				if rewriteLocalIdent {
					body.WriteString(fmt.Sprintf("\t\t\t%sIdent := strings.Replace(%s.GongGetIdentifier(stage), \"__%s__\", \"__%s__\", 1)\n", sVar, sVar, localField.PackageName, dirMainPkgAlias))
				} else {
					body.WriteString(fmt.Sprintf("\t\t\t%sIdent := %s.GongGetIdentifier(stage)\n", sVar, sVar))
				}

				if gs.IsExported {
					body.WriteString("\t\t\tisInstExported := true\n")
				} else {
					body.WriteString(fmt.Sprintf("\t\t\tisInstExported := stage.IsForcedExportInstance(%s)\n", sVar))
				}
				body.WriteString("\t\t\tif isInstExported {\n")
				body.WriteString(fmt.Sprintf("\t\t\t\texpIdent := stage.GongGetExportIdentifier(%s)\n", sVar))
				body.WriteString(fmt.Sprintf("\t\t\t\tstage.RecordKnownExport(expIdent, %q, %s.GongGetOrder(stage))\n", sName, sVar))
				body.WriteString("\t\t\t\tactiveExportIdents[expIdent] = true\n")
				body.WriteString("\t\t\t\thasExportedStaged = true\n")
				body.WriteString(fmt.Sprintf("\t\t\t\texportedVars.WriteString(fmt.Sprintf(\"\\nvar %%s = &%s.%s{Name: %%s}\", expIdent, __gong__toRawStringLiteral(%s.Name)))\n", dirMainPkgAlias, sName, sVar))
				body.WriteString(fmt.Sprintf("\t\t\t\tdeclarations.WriteString(fmt.Sprintf(\"\\n\\t%%s := %%s.Stage(stage)\", %sIdent, expIdent))\n", sVar))
				body.WriteString("\t\t\t} else {\n")
				body.WriteString(fmt.Sprintf("\t\t\t\tdeclarations.WriteString(fmt.Sprintf(\"\\n\\t%%s := (&%s.%s{Name: %%s}).Stage(stage)\", %sIdent, __gong__toRawStringLiteral(%s.Name)))\n", dirMainPkgAlias, sName, sVar, sVar))
				body.WriteString("\t\t\t}\n")

				// Phase 2 values
				writeValueFieldInitializers(&body, fields, sVar, mainPkgImportAlias, dirMainPkgAlias)

				// Phase 3 pointers & reverse interfaces
				for _, fld := range fields {
					if fld.IsPointer {
						targetSSF := pkgPathToField[fld.TargetPackagePath]
						if targetSSF == nil {
							continue
						}
						targetPkg := fieldToModelPkg[targetSSF]
						if targetPkg != nil {
							targetGS, isGS := targetPkg.GongStructs[targetPkg.PkgPath+"."+fld.TargetStructName]
							if !isGS || targetGS.IsOmittedForMarshalling {
								continue
							}
						}
						body.WriteString(fmt.Sprintf("\t\t\tif %s.%s != nil {\n", sVar, fld.Name))
						if targetSSF.IsLocal {
							body.WriteString(fmt.Sprintf("\t\t\t\tvar targetIdent string\n\t\t\t\tif extRef, isExt := stage.GetExternalExport(%s.%s); isExt {\n\t\t\t\t\textDataImports[extRef.ImportPath] = extRef.Alias\n\t\t\t\t\textDataImportDirs[extRef.ImportPath] = extRef.SourceDir\n\t\t\t\t\ttargetIdent = stage.GongGetExportIdentifier(%s.%s)\n\t\t\t\t} else {\n", sVar, fld.Name, sVar, fld.Name))
							if rewriteLocalIdent {
								body.WriteString(fmt.Sprintf("\t\t\t\t\ttargetIdent = strings.Replace(%s.%s.GongGetIdentifier(stage), \"__%s__\", \"__%s__\", 1)\n", sVar, fld.Name, localField.PackageName, dirMainPkgAlias))
							} else {
								body.WriteString(fmt.Sprintf("\t\t\t\t\ttargetIdent = %s.%s.GongGetIdentifier(stage)\n", sVar, fld.Name))
							}
							body.WriteString("\t\t\t\t}\n")
							body.WriteString(fmt.Sprintf("\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, targetIdent))\n", fld.Name, sVar))
						} else {
							targetStageExpr := "stage." + targetSSF.Name
							body.WriteString(fmt.Sprintf("\t\t\t\tif %s != nil {\n", targetStageExpr))
							body.WriteString(fmt.Sprintf("\t\t\t\t\tif extRef, isExt := %s.GetExternalExport(%s.%s); isExt {\n\t\t\t\t\t\textDataImports[extRef.ImportPath] = extRef.Alias\n\t\t\t\t\textDataImportDirs[extRef.ImportPath] = extRef.SourceDir\n\t\t\t\t\t}\n", targetStageExpr, sVar, fld.Name))
							body.WriteString(fmt.Sprintf("\t\t\t\t\ttargetIdent := %s.GongGetExportIdentifier(%s.%s)\n", targetStageExpr, sVar, fld.Name))
							body.WriteString(fmt.Sprintf("\t\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, targetIdent))\n", fld.Name, sVar))
							for _, rm := range findMatchingReverseInterfaces(modelPkg, sName, targetSSF, targetPkg, fld.TargetStructName, pkgPathToField, pkgPathToModelPkg) {
								if !rm.IsSlice {
									body.WriteString(fmt.Sprintf("\t\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\tif %%s != nil {\\n\\t\\t%%s.%s = %%s\\n\\t}\", targetIdent, targetIdent, %sIdent))\n", rm.FieldName, sVar))
								} else {
									body.WriteString(fmt.Sprintf("\t\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\tif %%s != nil {\\n\\t\\t%%s.%s = append(%%s.%s, %%s)\\n\\t}\", targetIdent, targetIdent, targetIdent, %sIdent))\n", rm.FieldName, rm.FieldName, sVar))
								}
							}
							body.WriteString("\t\t\t\t}\n")
						}
						body.WriteString("\t\t\t}\n")
					} else if fld.IsSliceOfPointer {
						targetSSF := pkgPathToField[fld.TargetPackagePath]
						if targetSSF == nil {
							continue
						}
						targetPkg := fieldToModelPkg[targetSSF]
						if targetPkg != nil {
							targetGS, isGS := targetPkg.GongStructs[targetPkg.PkgPath+"."+fld.TargetStructName]
							if !isGS || targetGS.IsOmittedForMarshalling {
								continue
							}
						}
						body.WriteString(fmt.Sprintf("\t\t\tfor _, elem := range %s.%s {\n\t\t\t\tif elem == nil {\n\t\t\t\t\tcontinue\n\t\t\t\t}\n", sVar, fld.Name))
						if targetSSF.IsLocal {
							body.WriteString("\t\t\t\tvar targetIdent string\n\t\t\t\tif extRef, isExt := stage.GetExternalExport(elem); isExt {\n\t\t\t\t\textDataImports[extRef.ImportPath] = extRef.Alias\n\t\t\t\t\textDataImportDirs[extRef.ImportPath] = extRef.SourceDir\n\t\t\t\t\ttargetIdent = stage.GongGetExportIdentifier(elem)\n\t\t\t\t} else {\n")
							if rewriteLocalIdent {
								body.WriteString(fmt.Sprintf("\t\t\t\t\ttargetIdent = strings.Replace(elem.GongGetIdentifier(stage), \"__%s__\", \"__%s__\", 1)\n", localField.PackageName, dirMainPkgAlias))
							} else {
								body.WriteString("\t\t\t\t\ttargetIdent = elem.GongGetIdentifier(stage)\n")
							}
							body.WriteString("\t\t\t\t}\n")
							body.WriteString(fmt.Sprintf("\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = append(%%s.%s, %%s)\", %sIdent, %sIdent, targetIdent))\n", fld.Name, fld.Name, sVar, sVar))
						} else {
							targetStageExpr := "stage." + targetSSF.Name
							body.WriteString(fmt.Sprintf("\t\t\t\tif %s != nil {\n", targetStageExpr))
							body.WriteString(fmt.Sprintf("\t\t\t\t\tif extRef, isExt := %s.GetExternalExport(elem); isExt {\n\t\t\t\t\t\textDataImports[extRef.ImportPath] = extRef.Alias\n\t\t\t\t\textDataImportDirs[extRef.ImportPath] = extRef.SourceDir\n\t\t\t\t\t}\n", targetStageExpr))
							body.WriteString(fmt.Sprintf("\t\t\t\t\ttargetIdent := %s.GongGetExportIdentifier(elem)\n", targetStageExpr))
							body.WriteString(fmt.Sprintf("\t\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = append(%%s.%s, %%s)\", %sIdent, %sIdent, targetIdent))\n", fld.Name, fld.Name, sVar, sVar))
							for _, rm := range findMatchingReverseInterfaces(modelPkg, sName, targetSSF, targetPkg, fld.TargetStructName, pkgPathToField, pkgPathToModelPkg) {
								if !rm.IsSlice {
									body.WriteString(fmt.Sprintf("\t\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\tif %%s != nil {\\n\\t\\t%%s.%s = %%s\\n\\t}\", targetIdent, targetIdent, %sIdent))\n", rm.FieldName, sVar))
								} else {
									body.WriteString(fmt.Sprintf("\t\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\tif %%s != nil {\\n\\t\\t%%s.%s = append(%%s.%s, %%s)\\n\\t}\", targetIdent, targetIdent, targetIdent, %sIdent))\n", rm.FieldName, rm.FieldName, sVar))
								}
							}
							body.WriteString("\t\t\t\t}\n")
						}
						body.WriteString("\t\t\t}\n")
					} else if fld.IsInterface && !fld.IsReverseInterface {
						body.WriteString(fmt.Sprintf("\t\t\tif targetInst, ok := GongUnwrapInterface(%s.%s); ok {\n", sVar, fld.Name))
						body.WriteString("\t\t\t\tvar targetIdent string\n\t\t\t\tif extRef, isExt := stage.GetExternalExport(targetInst); isExt {\n\t\t\t\t\textDataImports[extRef.ImportPath] = extRef.Alias\n\t\t\t\t\textDataImportDirs[extRef.ImportPath] = extRef.SourceDir\n\t\t\t\t\ttargetIdent = stage.GongGetExportIdentifier(targetInst)\n\t\t\t\t} else {\n")
						if rewriteLocalIdent {
							body.WriteString(fmt.Sprintf("\t\t\t\t\ttargetIdent = strings.Replace(targetInst.GongGetIdentifier(stage), \"__%s__\", \"__%s__\", 1)\n", localField.PackageName, dirMainPkgAlias))
						} else {
							body.WriteString("\t\t\t\t\ttargetIdent = targetInst.GongGetIdentifier(stage)\n")
						}
						body.WriteString("\t\t\t\t}\n")
						body.WriteString(fmt.Sprintf("\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, targetIdent))\n", fld.Name, sVar))
						body.WriteString("\t\t\t}\n")
					} else if fld.IsSliceInterface && !fld.IsReverseInterface {
						body.WriteString(fmt.Sprintf("\t\t\tfor _, rawElem := range %s.%s {\n\t\t\t\tif elem, ok := GongUnwrapInterface(rawElem); ok {\n", sVar, fld.Name))
						body.WriteString("\t\t\t\t\tvar targetIdent string\n\t\t\t\t\tif extRef, isExt := stage.GetExternalExport(elem); isExt {\n\t\t\t\t\t\textDataImports[extRef.ImportPath] = extRef.Alias\n\t\t\t\t\textDataImportDirs[extRef.ImportPath] = extRef.SourceDir\n\t\t\t\t\t\ttargetIdent = stage.GongGetExportIdentifier(elem)\n\t\t\t\t\t} else {\n")
						if rewriteLocalIdent {
							body.WriteString(fmt.Sprintf("\t\t\t\t\t\ttargetIdent = strings.Replace(elem.GongGetIdentifier(stage), \"__%s__\", \"__%s__\", 1)\n", localField.PackageName, dirMainPkgAlias))
						} else {
							body.WriteString("\t\t\t\t\t\ttargetIdent = elem.GongGetIdentifier(stage)\n")
						}
						body.WriteString("\t\t\t\t\t}\n")
						body.WriteString(fmt.Sprintf("\t\t\t\t\tpointers.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = append(%%s.%s, %%s)\", %sIdent, %sIdent, targetIdent))\n", fld.Name, fld.Name, sVar, sVar))
						body.WriteString("\t\t\t\t}\n\t\t\t}\n")
					}
				}

				body.WriteString("\t\t}\n")
				body.WriteString("\t}\n")
			}

			// Emit nil tombstones for unstaged known exports (in deterministic order)
			var structLits []string
			for _, sName := range structNames {
				structLits = append(structLits, fmt.Sprintf("%q: true", sName))
			}
			body.WriteString(fmt.Sprintf("\tvalidLocalStructs := map[string]bool{%s}\n", strings.Join(structLits, ", ")))
			body.WriteString("\tif stage != nil {\n")
			body.WriteString("\t\tvar tombstones []gong_runtime.KnownExportInfo\n")
			body.WriteString("\t\tfor _, ke := range stage.GetKnownExportsMap() {\n")
			body.WriteString("\t\t\tif !activeExportIdents[ke.ExportIdent] && validLocalStructs[ke.StructName] && stage.ShouldEmitTombstone(ke.ExportIdent) {\n")
			body.WriteString("\t\t\t\ttombstones = append(tombstones, ke)\n")
			body.WriteString("\t\t\t}\n")
			body.WriteString("\t\t}\n")
			body.WriteString("\t\tsort.Slice(tombstones, func(i, j int) bool {\n")
			body.WriteString("\t\t\tif tombstones[i].StructName != tombstones[j].StructName {\n")
			body.WriteString("\t\t\t\treturn tombstones[i].StructName < tombstones[j].StructName\n")
			body.WriteString("\t\t\t}\n")
			body.WriteString("\t\t\tif tombstones[i].Order != tombstones[j].Order {\n")
			body.WriteString("\t\t\t\treturn tombstones[i].Order < tombstones[j].Order\n")
			body.WriteString("\t\t\t}\n")
			body.WriteString("\t\t\treturn tombstones[i].ExportIdent < tombstones[j].ExportIdent\n")
			body.WriteString("\t\t})\n")
			body.WriteString("\t\tfor _, ke := range tombstones {\n")
			body.WriteString(fmt.Sprintf("\t\t\texportedVars.WriteString(fmt.Sprintf(\"\\n// Deprecated: unstaged\\nvar %%s *%s.%%s = nil\", ke.ExportIdent, ke.StructName))\n", dirMainPkgAlias))
			body.WriteString("\t\t}\n")
			body.WriteString("\t}\n")
			body.WriteString("\tif hasExportedStaged {\n")
			body.WriteString("\t\tepilogue.WriteString(\"\\n\\n\\tstage.ResetMapStrings()\")\n")
			body.WriteString("\t}\n")
		}

		body.WriteString("\tvar extImportsBlock strings.Builder\n")
		body.WriteString("\tif len(extDataImports) > 0 {\n")
		body.WriteString("\t\tvar impPaths []string\n")
		body.WriteString("\t\tfor p := range extDataImports {\n\t\t\timpPaths = append(impPaths, p)\n\t\t}\n")
		body.WriteString("\t\tsort.Strings(impPaths)\n")
		body.WriteString("\t\tfor _, p := range impPaths {\n")
		body.WriteString("\t\t\ta := extDataImports[p]\n")
		body.WriteString("\t\t\tif a != \"\" {\n\t\t\t\textImportsBlock.WriteString(fmt.Sprintf(\"\\n\\t%s %q\", a, p))\n\t\t\t} else {\n\t\t\t\textImportsBlock.WriteString(fmt.Sprintf(\"\\n\\t%q\", p))\n\t\t\t}\n")
		body.WriteString("\t\t}\n")
		body.WriteString("\t}\n")
		body.WriteString("\texportedVarsSection := \"\"\n")
		body.WriteString("\tif exportedVars.Len() > 0 {\n")
		body.WriteString("\t\texportedVarsSection = \"\\n\" + exportedVars.String()\n")
		body.WriteString("\t}\n")
		return body.String()
	}

	marshallBodyStr := buildSingleFileMarshallBody()
	dirMarshallBodyStr := buildOwnDirMarshallBody()

	// Build sub-stage directory marshalling, forced-export detection, squash helpers, and AST directory loaders
	var dirPrepareForcedExports strings.Builder
	var dirSubStageMarshallStatements strings.Builder
	var dirSubStageFilesStatements strings.Builder
	var dirManagedFilesStatements strings.Builder
	var dirSuppressTombstonesStatements strings.Builder
	var dirParseSubStagesStatements strings.Builder
	var dirParseSubStageFilesStatements strings.Builder
	var dirKnownModelPathsStatements strings.Builder
	var dirLoadExternalTransferStatements strings.Builder

	dirManagedFilesStatements.WriteString(fmt.Sprintf("\tmanagedFiles[%q] = true\n", dirStageFileName))
	dirSuppressTombstonesStatements.WriteString("\tstage.SetSuppressTombstones(true, keepRefs)\n\tdefer stage.SetSuppressTombstones(false, nil)\n")

	for _, f := range orderedFields {
		if f.PackagePath != "" {
			dirKnownModelPathsStatements.WriteString(fmt.Sprintf("\t\t%q: true,\n", f.PackagePath))
		}
		if f.IsLocal {
			continue
		}
		dirPrepareForcedExports.WriteString(fmt.Sprintf("\tforced_%s := make(map[any]bool)\n", f.Name))
	}

	// Scan all stages in StageSet for cross-stage pointers to non-IsExported target structs
	for _, srcF := range orderedFields {
		srcPkg := fieldToModelPkg[srcF]
		if srcPkg == nil {
			continue
		}
		srcStageExpr := "stage"
		if !srcF.IsLocal {
			srcStageExpr = "stage." + srcF.Name
		}
		var srcStructs []string
		for sName, gs := range srcPkg.GongStructs {
			if gs.ModelPkg.PkgPath == srcPkg.PkgPath && gs.HasNameField() && !gs.IsOmittedForMarshalling {
				srcStructs = append(srcStructs, sName[len(srcPkg.PkgPath)+1:])
			}
		}
		sort.Strings(srcStructs)
		for _, sName := range srcStructs {
			flds := ExtractStructFieldsWithPkgs(srcPkg, sName, pkgPathToField, pkgPathToModelPkg)
			for _, fld := range flds {
				if !fld.IsPointer && !fld.IsSliceOfPointer {
					continue
				}
				targetSSF := pkgPathToField[fld.TargetPackagePath]
				if targetSSF == nil || targetSSF.IsLocal || targetSSF.PackagePath == srcF.PackagePath {
					continue
				}
				targetPkg := fieldToModelPkg[targetSSF]
				if targetPkg != nil {
					if targetGS, ok := targetPkg.GongStructs[targetPkg.PkgPath+"."+fld.TargetStructName]; ok && targetGS.IsExported {
						continue
					}
				}
				if fld.IsPointer {
					dirPrepareForcedExports.WriteString(fmt.Sprintf("\tif %s != nil && stage.%s != nil {\n\t\tfor inst := range %s.%ss {\n\t\t\tif inst.%s != nil && !stage.%s.IsExternalInstance(inst.%s) {\n\t\t\t\tforced_%s[inst.%s] = true\n\t\t\t}\n\t\t}\n\t}\n", srcStageExpr, targetSSF.Name, srcStageExpr, sName, fld.Name, targetSSF.Name, fld.Name, targetSSF.Name, fld.Name))
				} else {
					dirPrepareForcedExports.WriteString(fmt.Sprintf("\tif %s != nil && stage.%s != nil {\n\t\tfor inst := range %s.%ss {\n\t\t\tfor _, elem := range inst.%s {\n\t\t\t\tif elem != nil && !stage.%s.IsExternalInstance(elem) {\n\t\t\t\t\tforced_%s[elem] = true\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n", srcStageExpr, targetSSF.Name, srcStageExpr, sName, fld.Name, targetSSF.Name, targetSSF.Name))
				}
			}
		}
	}

	for _, f := range orderedFields {
		if f.IsLocal {
			continue
		}
		dirPrepareForcedExports.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tstage.%s.SetForcedExportInstances(forced_%s)\n\t\tdefer stage.%s.SetForcedExportInstances(nil)\n\t}\n", f.Name, f.Name, f.Name, f.Name))

		dirSubStageMarshallStatements.WriteString(fmt.Sprintf(`	if stage.%s != nil {
		subFile := filepath.Join(dirPath, stage.%s.GetDirStageFileName())
		_, statErr := os.Stat(subFile)
		if stage.%s.HasLocalInstances() || len(stage.%s.GetKnownExportsMap()) > 0 || statErr == nil {
			subImports, errSub := stage.%s.MarshallOwnDirectory(dirPath)
			if errSub != nil {
				return errSub
			}
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
`, f.Name, f.Name, f.Name, f.Name, f.Name))

		dirSubStageFilesStatements.WriteString(fmt.Sprintf(`	if stage.%s != nil {
		if stage.%s.HasLocalInstances() || len(stage.%s.GetKnownExportsMap()) > 0 {
			subCode, subImports, errSub := stage.%s.MarshallOwnDirectoryCode("data", nil)
			if errSub != nil {
				return nil, errSub
			}
			files[stage.%s.GetDirStageFileName()] = []byte(subCode)
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
`, f.Name, f.Name, f.Name, f.Name, f.Name))

		dirManagedFilesStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tmanagedFiles[stage.%s.GetDirStageFileName()] = true\n\t}\n", f.Name, f.Name))
		dirSuppressTombstonesStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tstage.%s.SetSuppressTombstones(true, keepRefs)\n\t\tdefer stage.%s.SetSuppressTombstones(false, nil)\n\t}\n", f.Name, f.Name, f.Name))

		dirParseSubStagesStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif err := stage.%s.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {\n\t\t\treturn err\n\t\t}\n\t}\n", f.Name, f.Name))
		dirParseSubStageFilesStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif err := stage.%s.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {\n\t\t\treturn err\n\t\t}\n\t}\n", f.Name, f.Name))
	}

	// Transfer exported instances from tmpStage into stage for LoadExternalDataDirectory
	for _, f := range orderedFields {
		srcStage := "tmpStage"
		dstStage := "stage"
		if !f.IsLocal {
			srcStage = "tmpStage." + f.Name
			dstStage = "stage." + f.Name
		}
		mPkg := fieldToModelPkg[f]
		if mPkg == nil {
			continue
		}
		var structNames []string
		for sName, gs := range mPkg.GongStructs {
			if gs.ModelPkg.PkgPath == mPkg.PkgPath && gs.HasNameField() && !gs.IsOmittedForMarshalling {
				structNames = append(structNames, sName[len(mPkg.PkgPath)+1:])
			}
		}
		sort.Strings(structNames)
		if len(structNames) == 0 {
			continue
		}
		dirLoadExternalTransferStatements.WriteString(fmt.Sprintf("\tif %s != nil && %s != nil {\n", srcStage, dstStage))
		for _, sName := range structNames {
			typeQual := sName
			if !f.IsLocal {
				typeQual = f.ImportAlias + "." + sName
			}
			dirLoadExternalTransferStatements.WriteString(fmt.Sprintf("\t\tfor _, inst := range %s.GetInstancesByOrder[*%s]() {\n\t\t\tif exp := %s.GetInstanceExportIdent(inst); exp != \"\" && !%s.IsExternalInstance(inst) {\n\t\t\t\tord := %s.GetOrder(inst)\n\t\t\t\tinst.StagePreserveOrder(%s, 1000000+ord)\n\t\t\t\t%s.RegisterExternalExport(inst, alias, importPath, exp, dirPath)\n\t\t\t}\n\t\t}\n", srcStage, typeQual, srcStage, srcStage, srcStage, dstStage, dstStage))
		}
		dirLoadExternalTransferStatements.WriteString(fmt.Sprintf("\t\t%s.RecomputeOrders()\n\t\t%s.ResetMapStrings()\n", dstStage, dstStage))
		dirLoadExternalTransferStatements.WriteString("\t}\n")
	}

	// Build AST Parsing (ParseAstFileFromAst)
	var prepopulateIdentifierMap strings.Builder
	var topLevelExportVarCases strings.Builder
	var stagePreAllocatedCases strings.Builder
	var defineCases strings.Builder
	var assignCases strings.Builder
	var unstageCases strings.Builder

	for _, f := range orderedFields {
		mPkg := fieldToModelPkg[f]
		if mPkg == nil {
			continue
		}
		var structNames []string
		for sName, gs := range mPkg.GongStructs {
			if gs.ModelPkg.PkgPath == mPkg.PkgPath && gs.HasNameField() && !gs.IsOmittedForMarshalling {
				structNames = append(structNames, sName[len(mPkg.PkgPath)+1:])
			}
		}
		sort.Strings(structNames)

		stageExpr := "stage"
		if !f.IsLocal {
			stageExpr = "stage." + f.Name
		}

		if len(structNames) > 0 {
			prepopulateIdentifierMap.WriteString(fmt.Sprintf("\tif %s != nil {\n", stageExpr))
			prepopulateIdentifierMap.WriteString(fmt.Sprintf("\t\tfor _, instance := range %s.GetInstances() {\n", stageExpr))
			if f.ImportAlias != f.PackageName && f.PackageName != "" {
				prepopulateIdentifierMap.WriteString(fmt.Sprintf("\t\t\tidentifierMap[strings.Replace(instance.GongGetIdentifier(%s), \"__%s__\", \"__%s__\", 1)] = instance\n", stageExpr, f.PackageName, f.ImportAlias))
			} else {
				prepopulateIdentifierMap.WriteString(fmt.Sprintf("\t\t\tidentifierMap[instance.GongGetIdentifier(%s)] = instance\n", stageExpr))
			}
			if f.IsLocal && dirMainPkgAlias != f.ImportAlias && f.PackageName != "" {
				prepopulateIdentifierMap.WriteString(fmt.Sprintf("\t\t\tidentifierMap[strings.Replace(instance.GongGetIdentifier(%s), \"__%s__\", \"__%s__\", 1)] = instance\n", stageExpr, f.PackageName, dirMainPkgAlias))
			}
			prepopulateIdentifierMap.WriteString(fmt.Sprintf("\t\t\tif expIdent := %s.GetInstanceExportIdent(instance); expIdent != \"\" {\n\t\t\t\tidentifierMap[expIdent] = instance\n\t\t\t}\n", stageExpr))
			prepopulateIdentifierMap.WriteString(fmt.Sprintf("\t\t\tif extRef, isExt := %s.GetExternalExport(instance); isExt {\n\t\t\t\tif extRef.Alias != \"\" {\n\t\t\t\t\tidentifierMap[extRef.Alias+\".\"+extRef.ExportIdent] = instance\n\t\t\t\t}\n\t\t\t\tif fileAlias, okAlias := importPathToFileAlias[extRef.ImportPath]; okAlias && fileAlias != \"\" {\n\t\t\t\t\tidentifierMap[fileAlias+\".\"+extRef.ExportIdent] = instance\n\t\t\t\t}\n\t\t\t}\n", stageExpr))
			prepopulateIdentifierMap.WriteString("\t\t}\n")
			prepopulateIdentifierMap.WriteString("\t}\n")

			if f.IsLocal {
				unstageCases.WriteString("\t\t\t\t\t\t\t\tif inst, ok := instance.(GongstructIF); ok {\n")
				unstageCases.WriteString("\t\t\t\t\t\t\t\t\tinst.UnstageVoid(stage)\n")
				unstageCases.WriteString("\t\t\t\t\t\t\t\t}\n")
			} else {
				unstageCases.WriteString(fmt.Sprintf("\t\t\t\t\t\t\t\tif inst, ok := instance.(%s.GongstructIF); ok && stage.%s != nil {\n", f.ImportAlias, f.Name))
				unstageCases.WriteString(fmt.Sprintf("\t\t\t\t\t\t\t\t\tinst.UnstageVoid(stage.%s)\n", f.Name))
				unstageCases.WriteString("\t\t\t\t\t\t\t\t}\n")
			}
		}

		topLevelExportVarCases.WriteString(fmt.Sprintf("\t\tcase %q:\n\t\t\tswitch ev.StructName {\n", f.ImportAlias))
		for _, sName := range structNames {
			typeQual := sName
			if !f.IsLocal {
				typeQual = f.ImportAlias + "." + sName
			}
			topLevelExportVarCases.WriteString(fmt.Sprintf("\t\t\tcase %q:\n", sName))
			topLevelExportVarCases.WriteString(fmt.Sprintf("\t\t\t\tif ev.IsTombstone {\n\t\t\t\t\tif %s != nil {\n\t\t\t\t\t\t%s.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)\n\t\t\t\t\t\tif ev.HasOrder && ev.Order >= %s.%sOrder {\n\t\t\t\t\t\t\t%s.%sOrder = ev.Order + 1\n\t\t\t\t\t\t}\n\t\t\t\t\t}\n\t\t\t\t} else {\n\t\t\t\t\tptr := new(%s)\n\t\t\t\t\tif ev.InstanceName != \"\" {\n\t\t\t\t\t\tptr.SetName(ev.InstanceName)\n\t\t\t\t\t}\n\t\t\t\t\tidentifierMap[ev.Ident] = ptr\n\t\t\t\t\tif %s != nil {\n\t\t\t\t\t\t%s.SetInstanceExportIdent(ptr, ev.Ident)\n\t\t\t\t\t\t%s.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)\n\t\t\t\t\t}\n\t\t\t\t}\n", stageExpr, stageExpr, stageExpr, sName, stageExpr, sName, typeQual, stageExpr, stageExpr, stageExpr))

			stagePreAllocatedCases.WriteString(fmt.Sprintf("\t\tcase *%s:\n\t\t\tif %s != nil {\n\t\t\t\t__gong__stageExportedInit(preInst, %s, localIdent, expIdent, preserveOrder)\n\t\t\t}\n", typeQual, stageExpr, stageExpr))
		}
		topLevelExportVarCases.WriteString("\t\t\t}\n")

		defineCases.WriteString(fmt.Sprintf("\t\t\tcase \"%s\":\n", f.ImportAlias))
		defineCases.WriteString("\t\t\t\tswitch typeName {\n")
		for _, sName := range structNames {
			typeQual := sName
			if !f.IsLocal {
				typeQual = f.ImportAlias + "." + sName
			}
			defineCases.WriteString(fmt.Sprintf("\t\t\t\tcase \"%s\":\n", sName))
			defineCases.WriteString(fmt.Sprintf("\t\t\t\t\tidentifierMap[ident.Name] = __gong__stageSetInit(new(%s), %s, ident.Name, instanceName, preserveOrder)\n", typeQual, stageExpr))
		}
		defineCases.WriteString("\t\t\t\t}\n")

		for _, sName := range structNames {
			typeQual := sName
			if !f.IsLocal {
				typeQual = f.ImportAlias + "." + sName
			}
			fields := ExtractStructFieldsWithPkgs(mPkg, sName, pkgPathToField, pkgPathToModelPkg)

			assignCases.WriteString(fmt.Sprintf("\t\t\t\tcase *%s:\n", typeQual))
			assignCases.WriteString("\t\t\t\t\tswitch fieldName {\n")
			for _, fld := range fields {
				if fld.IsPointer {
					targetSSF := pkgPathToField[fld.TargetPackagePath]
					if targetSSF != nil {
						if targetPkg := fieldToModelPkg[targetSSF]; targetPkg != nil {
							targetGS, isGS := targetPkg.GongStructs[targetPkg.PkgPath+"."+fld.TargetStructName]
							if !isGS || targetGS.IsOmittedForMarshalling {
								continue
							}
						}
						assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\t__gong__assignPointer(&inst.%s, rhs, identifierMap)\n", fld.Name, fld.Name))
					}
				} else if fld.IsSliceOfPointer {
					targetSSF := pkgPathToField[fld.TargetPackagePath]
					if targetSSF != nil {
						if targetPkg := fieldToModelPkg[targetSSF]; targetPkg != nil {
							targetGS, isGS := targetPkg.GongStructs[targetPkg.PkgPath+"."+fld.TargetStructName]
							if !isGS || targetGS.IsOmittedForMarshalling {
								continue
							}
						}
						assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\t__gong__assignSliceOfPointers(&inst.%s, rhs, identifierMap)\n", fld.Name, fld.Name))
					}
				} else if fld.IsInterface {
					assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tGongUnmarshallInterface(&inst.%s, rhs, identifierMap)\n", fld.Name, fld.Name))
					for _, legacyName := range fld.LegacyFieldNames {
						assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tif __id, ok := rhs.(*ast.Ident); !ok || __id.Name != \"nil\" {\n\t\t\t\t\t\t\tGongUnmarshallInterface(&inst.%s, rhs, identifierMap)\n\t\t\t\t\t\t}\n", legacyName, fld.Name))
					}
				} else if fld.IsSliceInterface {
					assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tGongUnmarshallSliceOfInterfaces(&inst.%s, rhs, identifierMap)\n", fld.Name, fld.Name))
					for _, legacyName := range fld.LegacyFieldNames {
						assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tGongUnmarshallSliceOfInterfaces(&inst.%s, rhs, identifierMap)\n", legacyName, fld.Name))
					}
				} else if fld.IsAny {
					assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = GongExtractExpr(rhs)\n", fld.Name, fld.Name))
				} else if fld.IsGongEnum {
					assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tGongUnmarshallEnum(&inst.%s, rhs)\n", fld.Name, fld.Name))
				} else {
					switch fld.BasicKind {
					case types.String:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractString(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = GongExtractString(rhs)\n", fld.Name, fld.Name))
						}
					case types.Int:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractInt(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = GongExtractInt(rhs)\n", fld.Name, fld.Name))
						}
					case types.Int8:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractInt(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = int8(GongExtractInt(rhs))\n", fld.Name, fld.Name))
						}
					case types.Int16:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractInt(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = int16(GongExtractInt(rhs))\n", fld.Name, fld.Name))
						}
					case types.Int32:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractInt(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = int32(GongExtractInt(rhs))\n", fld.Name, fld.Name))
						}
					case types.Int64:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractInt(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = int64(GongExtractInt(rhs))\n", fld.Name, fld.Name))
						}
					case types.Uint:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractInt(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = uint(GongExtractInt(rhs))\n", fld.Name, fld.Name))
						}
					case types.Uint8:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractInt(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = uint8(GongExtractInt(rhs))\n", fld.Name, fld.Name))
						}
					case types.Uint16:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractInt(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = uint16(GongExtractInt(rhs))\n", fld.Name, fld.Name))
						}
					case types.Uint32:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractInt(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = uint32(GongExtractInt(rhs))\n", fld.Name, fld.Name))
						}
					case types.Uint64:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractInt(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = uint64(GongExtractInt(rhs))\n", fld.Name, fld.Name))
						}
					case types.Float32:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractFloat(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = float32(GongExtractFloat(rhs))\n", fld.Name, fld.Name))
						}
					case types.Float64:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractFloat(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = GongExtractFloat(rhs)\n", fld.Name, fld.Name))
						}
					case types.Bool:
						if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractBool(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						} else {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = GongExtractBool(rhs)\n", fld.Name, fld.Name))
						}
					default:
						if fld.IsTime {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = GongExtractDate(rhs)\n", fld.Name, fld.Name))
						} else if fld.IsDuration {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = time.Duration(GongExtractInt(rhs))\n", fld.Name, fld.Name))
						} else if fld.IsEnum {
							assignCases.WriteString(fmt.Sprintf("\t\t\t\t\tcase \"%s\":\n\t\t\t\t\t\tinst.%s = %s(GongExtractString(rhs))\n", fld.Name, fld.Name, fld.EnumTypeQual))
						}
					}
				}
			}
			assignCases.WriteString("\t\t\t\t\t}\n")
		}
	}

	var importPathCases strings.Builder
	for _, f := range orderedFields {
		if f.PackagePath != "" {
			importPathCases.WriteString(fmt.Sprintf("\t\tcase \"%s\":\n\t\t\taliasToCanonical[alias] = \"%s\"\n", f.PackagePath, f.ImportAlias))
		}
	}

	return &ResolvedSubStages{
		ExternalImports:                     externalImports.String(),
		SubStageFields:                      subStageFields.String(),
		NewSubStageStatements:               newSubStageStatements.String(),
		CommitStatements:                    commitStatements.String(),
		AfterCommitStatements:               afterCommitStatements.String(),
		CheckoutStatements:                  checkoutStatements.String(),
		ResetStatements:                     resetStatements.String(),
		CleanStatements:                     cleanStatements.String(),
		SquashStatements:                    squashStatements.String(),
		CompactStatements:                   compactStatements.String(),
		SyncReverseInterfacesStatements:     syncReverseInterfacesStatements.String(),
		ComputeReverseMapsStatements:        computeReverseMapsStatements.String(),
		ComputeInstancesNbStatements:        computeInstancesNbStatements.String(),
		ComputeReferenceAndOrdersStatements: computeReferenceAndOrdersStatements.String(),
		SyntheticImports:                    syntheticImports.String(),
		DummyDeclarations:                   dummyDeclarations.String(),
		MainPkgImportAlias:                  mainPkgImportAlias,
		ProbePackageName:                    probePackageName,
		MarshallBody:                        marshallBodyStr,
		ModPath:                             modPath,
		DirAllModPathsSlice:                 dirAllModPathsSlice,
		DirMainPkgAlias:                     dirMainPkgAlias,
		DirStageFuncSuffix:                  dirStageFuncSuffix,
		DirStageFileName:                    dirStageFileName,
		DirSyntheticImports:                 dirSyntheticImports.String(),
		DirDummyDeclarations:                dirDummyDeclarations.String(),
		DirMarshallBody:                     dirMarshallBodyStr,
		DirPrepareForcedExports:             dirPrepareForcedExports.String(),
		DirSubStageMarshallStatements:       dirSubStageMarshallStatements.String(),
		DirSubStageFilesStatements:          dirSubStageFilesStatements.String(),
		DirManagedFilesStatements:           dirManagedFilesStatements.String(),
		DirSuppressTombstonesStatements:     dirSuppressTombstonesStatements.String(),
		DirParseSubStagesStatements:         dirParseSubStagesStatements.String(),
		DirParseSubStageFilesStatements:     dirParseSubStageFilesStatements.String(),
		DirKnownModelPathsStatements:        dirKnownModelPathsStatements.String(),
		DirLoadExternalTransferStatements:   dirLoadExternalTransferStatements.String(),
		ImportPathCases:                     importPathCases.String(),
		PrepopulateIdentifierMapStatements:  prepopulateIdentifierMap.String(),
		TopLevelExportVarCases:              topLevelExportVarCases.String(),
		StagePreAllocatedCases:              stagePreAllocatedCases.String(),
		DefineCases:                         defineCases.String(),
		AssignCases:                         assignCases.String(),
		UnstageCases:                        unstageCases.String(),
		ResetMapStringsSubStagesStatements:  resetMapStringsSubStagesStatements.String(),
	}
}

func writeValueFieldInitializers(
	out *strings.Builder,
	fields []StageSetStructField,
	sVar string,
	mainPkgImportAlias string,
	localAliasOverride string,
) {
	for _, fld := range fields {
		if fld.IsPointer || fld.IsSliceOfPointer || fld.IsInterface || fld.IsSliceInterface {
			continue
		}
		if fld.IsAny {
			out.WriteString(fmt.Sprintf("\t\t\tif str, ok := %s.%s.(string); ok {\n\t\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, str))\n\t\t\t}\n", sVar, fld.Name, fld.Name, sVar))
			continue
		}
		if fld.IsGongEnum {
			enumPkgAlias := fld.EnumPkgAlias
			if localAliasOverride != "" && enumPkgAlias == mainPkgImportAlias {
				enumPkgAlias = localAliasOverride
			}
			switch fld.BasicKind {
			case types.Int, types.Int64, types.Int32, types.Int16, types.Int8, types.Uint, types.Uint64, types.Uint32, types.Uint16, types.Uint8:
				out.WriteString(fmt.Sprintf("\t\t\tif %s.%s.ToCodeString() != \"\" {\n\t\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %s.%%s\", %sIdent, %s.%s.ToCodeString()))\n\t\t\t} else {\n\t\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = 0\", %sIdent))\n\t\t\t}\n", sVar, fld.Name, fld.Name, enumPkgAlias, sVar, sVar, fld.Name, fld.Name, sVar))
			default:
				out.WriteString(fmt.Sprintf("\t\t\tif %s.%s.ToCodeString() != \"\" {\n\t\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %s.%%s\", %sIdent, %s.%s.ToCodeString()))\n\t\t\t} else {\n\t\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = \\\"\\\"\", %sIdent))\n\t\t\t}\n", sVar, fld.Name, fld.Name, enumPkgAlias, sVar, sVar, fld.Name, fld.Name, sVar))
			}
			continue
		}
		switch fld.BasicKind {
		case types.String:
			if fld.IsEnum {
				out.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, __gong__toRawStringLiteral(string(%s.%s))))\n", fld.Name, sVar, sVar, fld.Name))
			} else {
				out.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, __gong__toRawStringLiteral(%s.%s)))\n", fld.Name, sVar, sVar, fld.Name))
			}
		case types.Int, types.Int64, types.Int32, types.Int16, types.Int8, types.Uint, types.Uint64, types.Uint32, types.Uint16, types.Uint8:
			if fld.IsEnum {
				out.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%d\", %sIdent, int(%s.%s)))\n", fld.Name, sVar, sVar, fld.Name))
			} else {
				out.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%d\", %sIdent, %s.%s))\n", fld.Name, sVar, sVar, fld.Name))
			}
		case types.Float64, types.Float32:
			if fld.IsEnum {
				out.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%f\", %sIdent, float64(%s.%s)))\n", fld.Name, sVar, sVar, fld.Name))
			} else {
				out.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%f\", %sIdent, %s.%s))\n", fld.Name, sVar, sVar, fld.Name))
			}
		case types.Bool:
			if fld.IsEnum {
				out.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%t\", %sIdent, bool(%s.%s)))\n", fld.Name, sVar, sVar, fld.Name))
			} else {
				out.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%t\", %sIdent, %s.%s))\n", fld.Name, sVar, sVar, fld.Name))
			}
		default:
			if fld.IsTime {
				out.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s, _ = time.Parse(\\\"2006-01-02 15:04:05.999999999 -0700 MST\\\", \\\"%%s\\\")\", %sIdent, %s.%s.String()))\n", fld.Name, sVar, sVar, fld.Name))
			} else if fld.IsDuration {
				out.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = time.Duration(%%d)\", %sIdent, int64(%s.%s)))\n", fld.Name, sVar, sVar, fld.Name))
			} else if fld.IsEnum {
				out.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, __gong__toRawStringLiteral(string(%s.%s))))\n", fld.Name, sVar, sVar, fld.Name))
			}
		}
	}
}
