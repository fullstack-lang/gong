package angular

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type orderedJSONField struct {
	key string
	val json.RawMessage
}

func parseOrderedJSONObject(data []byte) ([]orderedJSONField, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return nil, fmt.Errorf("expected JSON object opening '{', got %v", tok)
	}

	var fields []orderedJSONField
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil, fmt.Errorf("expected string key, got %v", keyTok)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		fields = append(fields, orderedJSONField{key: key, val: raw})
	}

	endTok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if endDelim, ok := endTok.(json.Delim); !ok || endDelim != '}' {
		return nil, fmt.Errorf("expected JSON object closing '}', got %v", endTok)
	}

	return fields, nil
}

func marshalOrderedJSONObject(fields []orderedJSONField, indent string) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("{\n")
	for i, f := range fields {
		keyBytes, err := json.Marshal(f.key)
		if err != nil {
			return nil, err
		}
		buf.WriteString(indent)
		buf.Write(keyBytes)
		buf.WriteString(": ")

		var valBuf bytes.Buffer
		if err := json.Indent(&valBuf, f.val, indent, indent); err != nil {
			return nil, err
		}
		buf.Write(valBuf.Bytes())
		if i < len(fields)-1 {
			buf.WriteString(",")
		}
		buf.WriteString("\n")
	}
	buf.WriteString("}\n")
	return buf.Bytes(), nil
}

func detectJSONIndent(data []byte) string {
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if len(trimmed) > 0 && trimmed[0] == '"' && len(trimmed) < len(line) {
			return line[:len(line)-len(trimmed)]
		}
	}
	return "  "
}

// EnsurePackageJsonAngularThreeOverrides ensures that package.json at packageJsonPath
// declares peer-dependency overrides for angular-three and angular-three-soba targeting
// the current AngularMajorVersion, preserving top-level and nested key ordering.
// If the required overrides are already set, the file is left untouched.
func EnsurePackageJsonAngularThreeOverrides(packageJsonPath string) error {
	data, err := os.ReadFile(packageJsonPath)
	if err != nil {
		return err
	}

	fields, err := parseOrderedJSONObject(data)
	if err != nil {
		return fmt.Errorf("parsing %s: %w", packageJsonPath, err)
	}

	targetRange := "^" + AngularMajorVersion + ".0.0"
	requiredPackages := []string{"angular-three", "angular-three-soba"}
	requiredPeers := []string{"@angular/common", "@angular/core"}

	overridesIdx := -1
	for i, f := range fields {
		if f.key == "overrides" {
			overridesIdx = i
			break
		}
	}

	var overrideFields []orderedJSONField
	if overridesIdx >= 0 {
		overrideFields, err = parseOrderedJSONObject(fields[overridesIdx].val)
		if err != nil {
			return fmt.Errorf("parsing overrides in %s: %w", packageJsonPath, err)
		}
	}

	changed := false
	for _, pkgName := range requiredPackages {
		pkgIdx := -1
		for i, f := range overrideFields {
			if f.key == pkgName {
				pkgIdx = i
				break
			}
		}

		var peerFields []orderedJSONField
		if pkgIdx >= 0 {
			peerFields, err = parseOrderedJSONObject(overrideFields[pkgIdx].val)
			if err != nil {
				return fmt.Errorf("parsing overrides.%s in %s: %w", pkgName, packageJsonPath, err)
			}
		} else {
			changed = true
		}

		pkgChanged := false
		for _, peerName := range requiredPeers {
			peerIdx := -1
			for i, pf := range peerFields {
				if pf.key == peerName {
					peerIdx = i
					break
				}
			}
			wantRaw, _ := json.Marshal(targetRange)
			if peerIdx >= 0 {
				var existingVal string
				if err := json.Unmarshal(peerFields[peerIdx].val, &existingVal); err != nil || existingVal != targetRange {
					peerFields[peerIdx].val = wantRaw
					pkgChanged = true
				}
			} else {
				peerFields = append(peerFields, orderedJSONField{key: peerName, val: wantRaw})
				pkgChanged = true
			}
		}

		if pkgChanged || pkgIdx < 0 {
			changed = true
			pkgRaw, err := marshalOrderedJSONObject(peerFields, "  ")
			if err != nil {
				return err
			}
			pkgRaw = bytes.TrimSpace(pkgRaw)
			if pkgIdx >= 0 {
				overrideFields[pkgIdx].val = pkgRaw
			} else {
				overrideFields = append(overrideFields, orderedJSONField{key: pkgName, val: pkgRaw})
			}
		}
	}

	if !changed {
		return nil
	}

	indent := detectJSONIndent(data)
	overridesRaw, err := marshalOrderedJSONObject(overrideFields, indent)
	if err != nil {
		return err
	}
	overridesRaw = bytes.TrimSpace(overridesRaw)

	if overridesIdx >= 0 {
		fields[overridesIdx].val = overridesRaw
	} else {
		fields = append(fields, orderedJSONField{key: "overrides", val: overridesRaw})
	}

	out, err := marshalOrderedJSONObject(fields, indent)
	if err != nil {
		return err
	}

	return os.WriteFile(packageJsonPath, out, 0o644)
}

// EnsureNgWorkspaceDependencies ensures that an Angular workspace package.json declares
// required shared Gong dependencies (@cesium/engine and maplibre-gl) in its dependencies block
// if missing, preserving key order and indentation.
func EnsureNgWorkspaceDependencies(packageJsonPath string) error {
	data, err := os.ReadFile(packageJsonPath)
	if err != nil {
		return err
	}

	fields, err := parseOrderedJSONObject(data)
	if err != nil {
		return fmt.Errorf("parsing %s: %w", packageJsonPath, err)
	}

	depsIdx := -1
	for i, f := range fields {
		if f.key == "dependencies" {
			depsIdx = i
			break
		}
	}
	if depsIdx < 0 {
		return nil
	}

	depFields, err := parseOrderedJSONObject(fields[depsIdx].val)
	if err != nil {
		return fmt.Errorf("parsing dependencies in %s: %w", packageJsonPath, err)
	}

	requiredDeps := []struct {
		name    string
		version string
	}{
		{name: "@cesium/engine", version: "^26.5.0"},
		{name: "maplibre-gl", version: "^6.17.0"},
	}

	changed := false
	for _, req := range requiredDeps {
		found := false
		for _, df := range depFields {
			if df.key == req.name {
				found = true
				break
			}
		}
		if !found {
			valRaw, _ := json.Marshal(req.version)
			depFields = append(depFields, orderedJSONField{key: req.name, val: valRaw})
			changed = true
		}
	}

	if !changed {
		return nil
	}

	indent := detectJSONIndent(data)
	depsRaw, err := marshalOrderedJSONObject(depFields, indent)
	if err != nil {
		return err
	}
	fields[depsIdx].val = bytes.TrimSpace(depsRaw)

	out, err := marshalOrderedJSONObject(fields, indent)
	if err != nil {
		return err
	}

	return os.WriteFile(packageJsonPath, out, 0o644)
}

func parseWorkspacesArray(data []byte) []string {
	fields, err := parseOrderedJSONObject(data)
	if err != nil {
		return nil
	}
	for _, f := range fields {
		if f.key == "workspaces" {
			var ws []string
			if err := json.Unmarshal(f.val, &ws); err == nil {
				return ws
			}
		}
	}
	return nil
}

// ResolveNpmWorkspaceInstallDir checks whether ngWorkspacePath is registered in an
// ancestor directory's package.json "workspaces" array. If so, it returns that owning
// workspace root directory so `npm install` installs the full workspace tree rather than
// pruning sibling workspaces and root dependencies. Otherwise it returns ngWorkspacePath.
func ResolveNpmWorkspaceInstallDir(ngWorkspacePath string) string {
	absWs, err := filepath.Abs(ngWorkspacePath)
	if err != nil {
		return ngWorkspacePath
	}

	cur := filepath.Dir(absWs)
	for {
		pkgJson := filepath.Join(cur, "package.json")
		if data, err := os.ReadFile(pkgJson); err == nil {
			workspaces := parseWorkspacesArray(data)
			if len(workspaces) > 0 {
				rel, errRel := filepath.Rel(cur, absWs)
				if errRel == nil {
					relSlash := filepath.ToSlash(rel)
					for _, pattern := range workspaces {
						normPattern := strings.TrimSuffix(strings.TrimPrefix(filepath.ToSlash(pattern), "./"), "/")
						if normPattern == relSlash {
							return cur
						}
						if matched, errMatch := filepath.Match(normPattern, relSlash); errMatch == nil && matched {
							return cur
						}
					}
				}
			}
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}

	return ngWorkspacePath
}
