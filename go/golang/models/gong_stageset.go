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

type StageSetStructField struct {
	Name              string
	IsPointer         bool
	IsSliceOfPointer  bool
	IsInterface       bool
	IsSliceInterface  bool
	InterfaceName     string
	LegacyFieldNames  []string
	TargetPackagePath string
	TargetStructName  string
	BasicKind         types.BasicKind
	IsEnum            bool
	IsGongEnum        bool
	EnumTypeQual      string
	EnumPkgAlias      string
	IsDuration        bool
	IsTime            bool
	IsAny             bool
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
									Name:              gif.Name,
									IsInterface:       !gif.IsSlice,
									IsSliceInterface:  gif.IsSlice,
									InterfaceName:     gif.InterfaceName,
									LegacyFieldNames:  gif.LegacyFieldNames,
									TargetPackagePath: mPkg.PkgPath,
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
						Name:              f.Name,
						IsInterface:       !f.IsSlice,
						IsSliceInterface:  f.IsSlice,
						InterfaceName:     f.InterfaceName,
						LegacyFieldNames:  f.LegacyFieldNames,
						TargetPackagePath: mPkg.PkgPath,
					})
				}
			}
		}
	}

	return result
}

type ResolvedSubStages struct {
	ExternalImports                     string
	SubStageFields                      string
	NewSubStageStatements               string
	CommitStatements                    string
	CheckoutStatements                  string
	ResetStatements                     string
	CleanStatements                     string
	ComputeReverseMapsStatements        string
	ComputeInstancesNbStatements        string
	ComputeReferenceAndOrdersStatements string
	SyntheticImports                    string
	DummyDeclarations                   string
	MainPkgImportAlias                  string
	ProbePackageName                    string
	MarshallBody                        string
	ModPath                             string
	DirMainPkgAlias                     string
	DirStageFuncSuffix                  string
	DirStageFileName                    string
	DirSyntheticImports                 string
	DirDummyDeclarations                string
	DirMarshallBody                     string
	ImportPathCases                     string
	PrepopulateIdentifierMapStatements  string
	DefineCases                         string
	AssignCases                         string
	UnstageCases                        string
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

	for _, f := range stageSet.Fields {
		pkgPathToField[f.PackagePath] = f
		if f.IsLocal {
			fieldToModelPkg[f] = modelPkg
			pkgPathToModelPkg[f.PackagePath] = modelPkg
		} else {
			if depDir, _, ok := resolver.ResolvePackageDir(f.PackagePath, pkgPath); ok {
				depStage := models.NewStage("")
				depPkg, err := models.LoadDependencyModelPkg(depStage, depDir, f.PackagePath)
				if err == nil {
					fieldToModelPkg[f] = depPkg
					pkgPathToModelPkg[f.PackagePath] = depPkg
				}
			}
		}
	}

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
	var checkoutStatements strings.Builder
	var resetStatements strings.Builder
	var cleanStatements strings.Builder
	var computeReverseMapsStatements strings.Builder
	var computeInstancesNbStatements strings.Builder
	var computeReferenceAndOrdersStatements strings.Builder
	for _, f := range orderedFields {
		if !f.IsLocal {
			commitStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif cs, ok := any(stage.%s).(interface{ GongCommitOnce(map[any]bool) }); ok {\n\t\t\tcs.GongCommitOnce(visited)\n\t\t} else {\n\t\t\tstage.%s.Commit()\n\t\t}\n\t}\n", f.Name, f.Name, f.Name))
			checkoutStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif cs, ok := any(stage.%s).(interface{ GongCheckoutOnce(map[any]bool) }); ok {\n\t\t\tcs.GongCheckoutOnce(visited)\n\t\t} else {\n\t\t\tstage.%s.Checkout()\n\t\t}\n\t}\n", f.Name, f.Name, f.Name))
			resetStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif cs, ok := any(stage.%s).(interface{ GongResetOnce(map[any]bool) }); ok {\n\t\t\tcs.GongResetOnce(visited)\n\t\t} else {\n\t\t\tstage.%s.Reset()\n\t\t}\n\t}\n", f.Name, f.Name, f.Name))
			cleanStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tif cs, ok := any(stage.%s).(interface{ GongCleanOnce(map[any]bool) bool }); ok {\n\t\t\tmodified = cs.GongCleanOnce(visited) || modified\n\t\t} else {\n\t\t\tmodified = stage.%s.Clean() || modified\n\t\t}\n\t}\n", f.Name, f.Name, f.Name))
			computeReverseMapsStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tstage.%s.ComputeReverseMaps()\n\t}\n", f.Name, f.Name))
			computeInstancesNbStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tstage.%s.ComputeInstancesNb()\n\t}\n", f.Name, f.Name))
			computeReferenceAndOrdersStatements.WriteString(fmt.Sprintf("\tif stage.%s != nil {\n\t\tstage.%s.ComputeReferenceAndOrders()\n\t}\n", f.Name, f.Name))
		}
	}

	// Clean cross-stage pointer & slice-of-pointer references on local structs
	var localStructNames []string
	for sName, gs := range modelPkg.GongStructs {
		if gs.ModelPkg != nil && gs.ModelPkg.PkgPath == modelPkg.PkgPath && gs.HasNameField() {
			localStructNames = append(localStructNames, sName[len(modelPkg.PkgPath)+1:])
		}
	}
	sort.Strings(localStructNames)
	for _, sName := range localStructNames {
		flds := ExtractStructFieldsWithPkgs(modelPkg, sName, pkgPathToField, pkgPathToModelPkg)
		var crossCleans strings.Builder
		for _, fld := range flds {
			if fld.IsPointer {
				if targetSSF := pkgPathToField[fld.TargetPackagePath]; targetSSF != nil && !targetSSF.IsLocal {
					crossCleans.WriteString(fmt.Sprintf("\t\tif stage.%s != nil {\n\t\t\tmodified = stage.%s.CleanPointer(&inst.%s) || modified\n\t\t}\n", targetSSF.Name, targetSSF.Name, fld.Name))
				}
			} else if fld.IsSliceOfPointer {
				if targetSSF := pkgPathToField[fld.TargetPackagePath]; targetSSF != nil && !targetSSF.IsLocal {
					crossCleans.WriteString(fmt.Sprintf("\t\tif stage.%s != nil {\n\t\t\tmodified = stage.%s.CleanSlice(&inst.%s) || modified\n\t\t}\n", targetSSF.Name, targetSSF.Name, fld.Name))
				}
			}
		}
		if crossCleans.Len() > 0 {
			cleanStatements.WriteString(fmt.Sprintf("\tfor inst := range stage.%ss {\n%s\t}\n", sName, crossCleans.String()))
		}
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

	// Directory persistence metadata
	dirUsedAliases := map[string]bool{
		"time":   true,
		"slices": true,
	}
	for _, f := range stageSet.Fields {
		if !f.IsLocal {
			dirUsedAliases[f.ImportAlias] = true
		}
	}
	rawDirName := modelPkg.Name
	if rawDirName == "" {
		rawDirName = rootPkgGoName
	}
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

	buildMarshallBody := func(localAliasOverride string) string {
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
			if f.IsLocal && localAliasOverride != "" {
				stageImportAlias = localAliasOverride
			}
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
				for _, fld := range fields {
					if fld.IsPointer || fld.IsSliceOfPointer || fld.IsInterface || fld.IsSliceInterface {
						continue
					}
					if fld.IsAny {
						marshallBody.WriteString(fmt.Sprintf("\t\t\tif str, ok := %s.%s.(string); ok {\n\t\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, str))\n\t\t\t}\n", sVar, fld.Name, fld.Name, sVar))
						continue
					}
					if fld.IsGongEnum {
						enumPkgAlias := fld.EnumPkgAlias
						if localAliasOverride != "" && enumPkgAlias == mainPkgImportAlias {
							enumPkgAlias = localAliasOverride
						}
						switch fld.BasicKind {
						case types.Int, types.Int64, types.Int32, types.Int16, types.Int8, types.Uint, types.Uint64, types.Uint32, types.Uint16, types.Uint8:
							marshallBody.WriteString(fmt.Sprintf("\t\t\tif %s.%s.ToCodeString() != \"\" {\n\t\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %s.%%s\", %sIdent, %s.%s.ToCodeString()))\n\t\t\t} else {\n\t\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = 0\", %sIdent))\n\t\t\t}\n", sVar, fld.Name, fld.Name, enumPkgAlias, sVar, sVar, fld.Name, fld.Name, sVar))
						default:
							marshallBody.WriteString(fmt.Sprintf("\t\t\tif %s.%s.ToCodeString() != \"\" {\n\t\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %s.%%s\", %sIdent, %s.%s.ToCodeString()))\n\t\t\t} else {\n\t\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = \\\"\\\"\", %sIdent))\n\t\t\t}\n", sVar, fld.Name, fld.Name, enumPkgAlias, sVar, sVar, fld.Name, fld.Name, sVar))
						}
						continue
					}
					switch fld.BasicKind {
					case types.String:
						if fld.IsEnum {
							marshallBody.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, __gong__toRawStringLiteral(string(%s.%s))))\n", fld.Name, sVar, sVar, fld.Name))
						} else {
							marshallBody.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, __gong__toRawStringLiteral(%s.%s)))\n", fld.Name, sVar, sVar, fld.Name))
						}
					case types.Int, types.Int64, types.Int32, types.Int16, types.Int8, types.Uint, types.Uint64, types.Uint32, types.Uint16, types.Uint8:
						if fld.IsEnum {
							marshallBody.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%d\", %sIdent, int(%s.%s)))\n", fld.Name, sVar, sVar, fld.Name))
						} else {
							marshallBody.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%d\", %sIdent, %s.%s))\n", fld.Name, sVar, sVar, fld.Name))
						}
					case types.Float64, types.Float32:
						if fld.IsEnum {
							marshallBody.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%f\", %sIdent, float64(%s.%s)))\n", fld.Name, sVar, sVar, fld.Name))
						} else {
							marshallBody.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%f\", %sIdent, %s.%s))\n", fld.Name, sVar, sVar, fld.Name))
						}
					case types.Bool:
						if fld.IsEnum {
							marshallBody.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%t\", %sIdent, bool(%s.%s)))\n", fld.Name, sVar, sVar, fld.Name))
						} else {
							marshallBody.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%t\", %sIdent, %s.%s))\n", fld.Name, sVar, sVar, fld.Name))
						}
					default:
						if fld.IsTime {
							marshallBody.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s, _ = time.Parse(\\\"2006-01-02 15:04:05.999999999 -0700 MST\\\", \\\"%%s\\\")\", %sIdent, %s.%s.String()))\n", fld.Name, sVar, sVar, fld.Name))
						} else if fld.IsDuration {
							marshallBody.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = time.Duration(%%d)\", %sIdent, int64(%s.%s)))\n", fld.Name, sVar, sVar, fld.Name))
						} else if fld.IsEnum {
							marshallBody.WriteString(fmt.Sprintf("\t\t\tvalues.WriteString(fmt.Sprintf(\"\\n\\t%%s.%s = %%s\", %sIdent, __gong__toRawStringLiteral(string(%s.%s))))\n", fld.Name, sVar, sVar, fld.Name))
						}
					}
				}

				// Phase 3 pointers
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
							targetStageExpr := "stage"
							if !targetSSF.IsLocal {
								targetStageExpr = "stage." + targetSSF.Name
							}
							targetAlias := targetSSF.ImportAlias
							if targetSSF.IsLocal && localAliasOverride != "" {
								targetAlias = localAliasOverride
							}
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
							marshallBody.WriteString("\t\t\t}\n")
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
							targetStageExpr := "stage"
							if !targetSSF.IsLocal {
								targetStageExpr = "stage." + targetSSF.Name
							}
							targetAlias := targetSSF.ImportAlias
							if targetSSF.IsLocal && localAliasOverride != "" {
								targetAlias = localAliasOverride
							}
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
							marshallBody.WriteString("\t\t\t}\n")
						}
					} else if fld.IsInterface {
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
					} else if fld.IsSliceInterface {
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

	marshallBodyStr := buildMarshallBody("")
	dirMarshallBodyStr := buildMarshallBody(dirMainPkgAlias)

	// Build AST Parsing (ParseAstFileFromAst)
	var prepopulateIdentifierMap strings.Builder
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
		CheckoutStatements:                  checkoutStatements.String(),
		ResetStatements:                     resetStatements.String(),
		CleanStatements:                     cleanStatements.String(),
		ComputeReverseMapsStatements:        computeReverseMapsStatements.String(),
		ComputeInstancesNbStatements:        computeInstancesNbStatements.String(),
		ComputeReferenceAndOrdersStatements: computeReferenceAndOrdersStatements.String(),
		SyntheticImports:                    syntheticImports.String(),
		DummyDeclarations:                   dummyDeclarations.String(),
		MainPkgImportAlias:                  mainPkgImportAlias,
		ProbePackageName:                    probePackageName,
		MarshallBody:                        marshallBodyStr,
		ModPath:                             modPath,
		DirMainPkgAlias:                     dirMainPkgAlias,
		DirStageFuncSuffix:                  dirStageFuncSuffix,
		DirStageFileName:                    dirStageFileName,
		DirSyntheticImports:                 dirSyntheticImports.String(),
		DirDummyDeclarations:                dirDummyDeclarations.String(),
		DirMarshallBody:                     dirMarshallBodyStr,
		ImportPathCases:                     importPathCases.String(),
		PrepopulateIdentifierMapStatements:  prepopulateIdentifierMap.String(),
		DefineCases:                         defineCases.String(),
		AssignCases:                         assignCases.String(),
		UnstageCases:                        unstageCases.String(),
	}
}
