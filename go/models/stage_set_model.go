package models

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// StageSetModel represents a StageSet struct in a models package coordinating
// multiple stages across packages for unified persistence.
type StageSetModel struct {
	Name     string
	Fields   []*StageSetField
	IsManual bool // true if defined manually by developer in a Go file
}

// StageSetField represents a field of the StageSet struct that points to a Stage.
type StageSetField struct {
	Name        string // Field name on StageSet, e.g. "Stage", "XStage", "StructureStage"
	PackageName string // Go package clause name, e.g. "models", "x", "y"
	PackagePath string // Full package import path, e.g. "github.com/fullstack-lang/gong/dsm/structure/go/models"
	IsLocal     bool   // true if this stage belongs to the current package being generated
	ImportAlias string // deterministic import alias, e.g. "structure", "x", "model"
}

func stripModuleVersionSuffix(seg string) string {
	if idx := strings.IndexByte(seg, '@'); idx >= 0 {
		return seg[:idx]
	}
	return seg
}

// InferLogicalModelName derives a clean logical model/DSM name from pkgDir and importPath
// without mutating disk or failing on underscores, uppercase temp dirs, or @version paths.
func InferLogicalModelName(pkgDir string, importPath string) string {
	p := strings.TrimSuffix(importPath, "/")
	if p != "" {
		if before, after, ok := strings.Cut(p, "/go/models"); ok {
			after = strings.TrimPrefix(after, "/")
			if after == "" && before != "" {
				return stripModuleVersionSuffix(path.Base(before))
			}
			if after != "" {
				if strings.HasSuffix(after, "/models") {
					return stripModuleVersionSuffix(strings.ReplaceAll(after, "/", "_"))
				}
				return stripModuleVersionSuffix(path.Base(after))
			}
		}
		if strings.HasSuffix(p, "/models") {
			trimmed := strings.TrimSuffix(p, "/models")
			if trimmed != "" {
				return stripModuleVersionSuffix(path.Base(trimmed))
			}
		}
		return stripModuleVersionSuffix(path.Base(p))
	}
	abs, err := filepath.Abs(pkgDir)
	if err != nil {
		return "models"
	}
	slash := filepath.ToSlash(abs)
	if before, after, ok := strings.Cut(slash, "/go/models"); ok {
		after = strings.TrimPrefix(after, "/")
		if after == "" && before != "" {
			return stripModuleVersionSuffix(path.Base(before))
		}
		if after != "" {
			if strings.HasSuffix(after, "/models") {
				return stripModuleVersionSuffix(strings.ReplaceAll(after, "/", "_"))
			}
			return stripModuleVersionSuffix(path.Base(after))
		}
	}
	return stripModuleVersionSuffix(filepath.Base(abs))
}

func sanitizeImportAliasIdent(raw string) string {
	raw = stripModuleVersionSuffix(raw)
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
	res := strings.Trim(b.String(), "_")
	if res == "" {
		return "model"
	}
	if token.Lookup(res).IsKeyword() {
		res = res + "_pkg"
	}
	return res
}

func pascalCaseStagePrefix(raw string) string {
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
		return "Model"
	}
	return res
}

// LoadDependencyModelPkg loads an imported Gong model package (subpackage, sibling DSM,
// or external Go module DSM) in read-only mode without running `go mod init` or failing
// on external module path conventions.
func LoadDependencyModelPkg(stage *Stage, pkgDir string, canonicalImportPath string) (*ModelPkg, error) {
	absDir, err := filepath.Abs(pkgDir)
	if err != nil {
		return nil, err
	}
	if _, statErr := os.Stat(absDir); statErr != nil {
		return nil, statErr
	}

	fullPkgPath := canonicalImportPath
	if fullPkgPath == "" {
		fullPkgPath = ComputeImportPathReadOnly(absDir)
	}
	pkgName := InferLogicalModelName(absDir, fullPkgPath)

	modelPkg := &ModelPkg{
		Name:    pkgName,
		PkgPath: fullPkgPath,
		Stage_:  stage,
	}

	Walk(absDir, modelPkg)

	if modelPkg.StageSet == nil {
		if err := modelPkg.SynthesizeStageSetFromDependencies(absDir); err != nil {
			return nil, err
		}
	}

	modelPkg.SerializeToStage()
	return modelPkg, nil
}

// SynthesizeStageSetFromDependencies automatically constructs a StageSetModel
// for modelPkg from its discovered DAG of model dependencies (internal subpackages,
// sibling DSMs, and external Go module DSMs).
func (modelPkg *ModelPkg) SynthesizeStageSetFromDependencies(pkgPath string) error {
	deps, err := DiscoverModelDependenciesWithInfo(pkgPath)
	if err != nil {
		return err
	}

	stageSet := &StageSetModel{
		Name:     "StageSet",
		IsManual: false,
	}

	rootPkgGoName := modelPkg.PkgGoName
	if rootPkgGoName == "" {
		rootPkgGoName = "models"
	}

	// Field 0: Local root package Stage
	localField := &StageSetField{
		Name:        "Stage",
		PackageName: rootPkgGoName,
		PackagePath: modelPkg.PkgPath,
		IsLocal:     true,
	}
	stageSet.Fields = append(stageSet.Fields, localField)

	type pendingDep struct {
		field        *StageSetField
		isSubpackage bool
		depDir       string
	}
	var pending []pendingDep

	// deps are in topological order (leaves first, e.g. [y, x]).
	// Reverse topological order gives [x, y] (dependents first).
	for i := len(deps) - 1; i >= 0; i-- {
		dep := deps[i]

		depStage := NewStage("")
		depModelPkg, errLoad := LoadDependencyModelPkg(depStage, dep.Dir, dep.ImportPath)
		if errLoad != nil {
			return errLoad
		}
		if len(depModelPkg.GongStructs) == 0 && len(depModelPkg.GongEnums) == 0 {
			continue
		}

		depPkgName := depModelPkg.PkgGoName
		if depPkgName == "" {
			fset := token.NewFileSet()
			pkgs, parseErr := parser.ParseDir(fset, dep.Dir, func(fi os.FileInfo) bool {
				return !strings.HasSuffix(fi.Name(), "_test.go")
			}, parser.PackageClauseOnly)
			if parseErr == nil {
				for name := range pkgs {
					depPkgName = name
					break
				}
			}
		}
		if depPkgName == "" {
			depPkgName = filepath.Base(dep.Dir)
		}

		depFullPkgPath := dep.ImportPath
		if depFullPkgPath == "" {
			depFullPkgPath = depModelPkg.PkgPath
		}

		depField := &StageSetField{
			PackageName: depPkgName,
			PackagePath: depFullPkgPath,
			IsLocal:     false,
		}
		stageSet.Fields = append(stageSet.Fields, depField)
		pending = append(pending, pendingDep{
			field:        depField,
			isSubpackage: dep.IsSubpackage,
			depDir:       dep.Dir,
		})
	}

	// Reserve standard & generated file-scope imports so sub-stage aliases never collide
	usedAliases := map[string]bool{
		"time":         true,
		"slices":       true,
		"cmp":          true,
		"embed":        true,
		"errors":       true,
		"fmt":          true,
		"ast":          true,
		"parser":       true,
		"token":        true,
		"log":          true,
		"math":         true,
		"os":           true,
		"filepath":     true,
		"sort":         true,
		"strings":      true,
		"gong_runtime": true,
		"gongprobe":    true,
		"form":         true,
		"table_models": true,
		"tree_models":  true,
		"tree_buttons": true,
		"maticons":     true,
		"stage":        true,
		"probe":        true,
	}
	usedFieldNames := map[string]bool{
		localField.Name: true,
	}

	localField.ImportAlias = rootPkgGoName
	usedAliases[rootPkgGoName] = true

	for _, pd := range pending {
		f := pd.field

		var baseAlias string
		if pd.isSubpackage {
			// Preserve exact subpackage naming (e.g. test/test2: x, y, models -> model)
			baseAlias = sanitizeImportAliasIdent(f.PackageName)
			if baseAlias == "models" && usedAliases["models"] && !usedAliases["model"] {
				baseAlias = "model"
			} else if f.PackageName == "models" && usedAliases[baseAlias] {
				parentSeg := sanitizeImportAliasIdent(filepath.Base(filepath.Dir(pd.depDir)))
				if parentSeg != "" && !usedAliases[parentSeg] {
					baseAlias = parentSeg
				}
			}
		} else {
			// Sibling DSM or external-module DSM: use package name unless it is generic "models",
			// in which case derive the logical DSM name from its import path (e.g. "structure", "process").
			if f.PackageName != "" && f.PackageName != "models" {
				baseAlias = sanitizeImportAliasIdent(f.PackageName)
			} else {
				baseAlias = sanitizeImportAliasIdent(InferLogicalModelName(pd.depDir, f.PackagePath))
			}
		}

		alias := baseAlias
		if usedAliases[alias] {
			k := 1
			for {
				candidate := fmt.Sprintf("%s_%d", baseAlias, k)
				if !usedAliases[candidate] && !token.Lookup(candidate).IsKeyword() {
					alias = candidate
					break
				}
				k++
			}
		}
		usedAliases[alias] = true
		f.ImportAlias = alias

		prefix := pascalCaseStagePrefix(alias)
		fieldName := prefix + "Stage"
		if usedFieldNames[fieldName] {
			k := 1
			for {
				candidate := fmt.Sprintf("%s%dStage", prefix, k)
				if !usedFieldNames[candidate] {
					fieldName = candidate
					break
				}
				k++
			}
		}
		usedFieldNames[fieldName] = true
		f.Name = fieldName
	}

	modelPkg.StageSet = stageSet
	return nil
}
