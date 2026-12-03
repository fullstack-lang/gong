package angular

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsurePackageJsonAngularThreeOverrides(t *testing.T) {
	tmp := t.TempDir()
	pkgPath := filepath.Join(tmp, "package.json")

	initial := `{
  "name": "ng-test",
  "version": "0.0.0",
  "private": true,
  "dependencies": {
    "@angular/common": "^22.1.4",
    "@angular/core": "^22.1.4",
    "angular-three": "^4.2.2",
    "angular-three-soba": "^4.2.2"
  },
  "devDependencies": {
    "typescript": "~6.0.3"
  }
}
`
	if err := os.WriteFile(pkgPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := EnsurePackageJsonAngularThreeOverrides(pkgPath); err != nil {
		t.Fatalf("EnsurePackageJsonAngularThreeOverrides failed: %v", err)
	}

	gotBytes, err := os.ReadFile(pkgPath)
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)

	// Verify key order is preserved ("name" comes first, "overrides" comes after "devDependencies")
	nameIdx := strings.Index(got, `"name": "ng-test"`)
	devDepsIdx := strings.Index(got, `"devDependencies":`)
	overridesIdx := strings.Index(got, `"overrides":`)
	if nameIdx < 0 || devDepsIdx < 0 || overridesIdx < 0 || !(nameIdx < devDepsIdx && devDepsIdx < overridesIdx) {
		t.Fatalf("unexpected key order in package.json:\n%s", got)
	}
	if !strings.Contains(got, `"angular-three"`) || !strings.Contains(got, `"angular-three-soba"`) {
		t.Fatalf("missing angular-three or angular-three-soba overrides:\n%s", got)
	}
	wantRange := `"^` + AngularMajorVersion + `.0.0"`
	if strings.Count(got, wantRange) != 4 {
		t.Fatalf("expected 4 occurrences of %s, got:\n%s", wantRange, got)
	}

	// Verify idempotency (running a second time produces identical bytes)
	if err := EnsurePackageJsonAngularThreeOverrides(pkgPath); err != nil {
		t.Fatalf("second EnsurePackageJsonAngularThreeOverrides failed: %v", err)
	}
	gotBytes2, err := os.ReadFile(pkgPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotBytes2) != got {
		t.Fatalf("expected idempotent output, got diff:\nbefore:\n%s\nafter:\n%s", got, string(gotBytes2))
	}
}

func TestEnsurePackageJsonPreservesExistingOverridesAndFourSpaceIndent(t *testing.T) {
	tmp := t.TempDir()
	pkgPath := filepath.Join(tmp, "package.json")

	initial := `{
    "name": "gong",
    "overrides": {
        "some-other-pkg": {
            "foo": "^1.0.0"
        }
    }
}
`
	if err := os.WriteFile(pkgPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := EnsurePackageJsonAngularThreeOverrides(pkgPath); err != nil {
		t.Fatalf("EnsurePackageJsonAngularThreeOverrides failed: %v", err)
	}

	gotBytes, err := os.ReadFile(pkgPath)
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)

	if !strings.Contains(got, `"some-other-pkg"`) {
		t.Fatalf("lost existing override entry:\n%s", got)
	}
	if !strings.Contains(got, "\n    \"overrides\": {\n") {
		t.Fatalf("expected 4-space indentation to be preserved:\n%s", got)
	}
}

func TestEnsureNgWorkspaceDependencies(t *testing.T) {
	tmp := t.TempDir()
	pkgPath := filepath.Join(tmp, "package.json")

	initial := `{
  "name": "ng-test",
  "dependencies": {
    "@angular/core": "^22.1.4"
  }
}
`
	if err := os.WriteFile(pkgPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := EnsureNgWorkspaceDependencies(pkgPath); err != nil {
		t.Fatalf("EnsureNgWorkspaceDependencies failed: %v", err)
	}
	gotBytes, err := os.ReadFile(pkgPath)
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)
	if !strings.Contains(got, `"@cesium/engine": "^26.5.0"`) || !strings.Contains(got, `"maplibre-gl": "^6.17.0"`) {
		t.Fatalf("missing expected dependencies:\n%s", got)
	}
}

func TestResolveNpmWorkspaceInstallDir(t *testing.T) {
	tmp := t.TempDir()
	rootPkg := `{
  "name": "gong",
  "workspaces": [
    "lib/button/ng-button"
  ]
}
`
	if err := os.WriteFile(filepath.Join(tmp, "package.json"), []byte(rootPkg), 0o644); err != nil {
		t.Fatal(err)
	}
	wsDir := filepath.Join(tmp, "lib", "button", "ng-button")
	if err := os.MkdirAll(wsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	standaloneDir := filepath.Join(tmp, "standalone", "ng-standalone")
	if err := os.MkdirAll(standaloneDir, 0o755); err != nil {
		t.Fatal(err)
	}

	if got := ResolveNpmWorkspaceInstallDir(wsDir); got != tmp {
		t.Fatalf("ResolveNpmWorkspaceInstallDir(wsDir) = %q, want %q", got, tmp)
	}
	if got := ResolveNpmWorkspaceInstallDir(standaloneDir); got != standaloneDir {
		t.Fatalf("ResolveNpmWorkspaceInstallDir(standaloneDir) = %q, want %q", got, standaloneDir)
	}
}
