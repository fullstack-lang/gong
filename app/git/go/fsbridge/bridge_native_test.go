package fsbridge

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestNativeProviderRecentDirectoriesAndPersistence(t *testing.T) {
	base := t.TempDir()
	prefsPath := filepath.Join(base, "prefs", "git_prefs.json")

	dirs := make([]string, 6)
	for i := 0; i < 6; i++ {
		d := filepath.Join(base, fmt.Sprintf("repo_%d", i+1))
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "stage.go"), []byte("package data\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		dirs[i] = d
	}

	p := NewNativeProviderWithPrefsFile("", prefsPath)

	// Open 6 distinct directories -> capped at MaxRecentDirectories (5), most recent first
	for _, d := range dirs {
		p.SetNativePath(d, func(res DirectoryReadResult) {
			if res.Err != nil {
				t.Fatalf("SetNativePath(%s) failed: %v", d, res.Err)
			}
		})
	}

	recent := p.RecentDirectories()
	if len(recent) != MaxRecentDirectories {
		t.Fatalf("len(recent) = %d, want %d", len(recent), MaxRecentDirectories)
	}
	if recent[0].Name != "repo_6" || recent[4].Name != "repo_2" {
		t.Fatalf("unexpected MRU ordering: first=%s last=%s", recent[0].Name, recent[4].Name)
	}

	// Re-open repo_3 via OpenRecentDirectory -> deduplicated and moved to index 0
	p.OpenRecentDirectory(dirs[2], func(res DirectoryReadResult) {
		if res.Err != nil || res.DirName != "repo_3" {
			t.Fatalf("OpenRecentDirectory(repo_3) failed: %+v", res)
		}
	})
	recent = p.RecentDirectories()
	if len(recent) != MaxRecentDirectories || recent[0].Name != "repo_3" {
		t.Fatalf("expected repo_3 moved to top of recent list, got %+v", recent)
	}
	if p.ActiveDirectoryID() != dirs[2] {
		t.Fatalf("ActiveDirectoryID() = %q, want %q", p.ActiveDirectoryID(), dirs[2])
	}

	// Save author prefs and reload in a brand-new provider instance to verify disk persistence
	p.SaveAuthorPrefs("Thomas", "thomas@example.com")

	p2 := NewNativeProviderWithPrefsFile("", prefsPath)
	name, email := p2.LoadAuthorPrefs()
	if name != "Thomas" || email != "thomas@example.com" {
		t.Errorf("reloaded author prefs = (%q, %q), want (Thomas, thomas@example.com)", name, email)
	}
	recent2 := p2.RecentDirectories()
	if len(recent2) != MaxRecentDirectories || recent2[0].Name != "repo_3" {
		t.Fatalf("reloaded recent dirs = %+v, want 5 entries starting with repo_3", recent2)
	}

	// Delete repo_5 on disk -> OpenRecentDirectory must auto-remove it from recent list
	if err := os.RemoveAll(dirs[4]); err != nil {
		t.Fatal(err)
	}
	p2.OpenRecentDirectory(dirs[4], func(res DirectoryReadResult) {
		if res.Err == nil {
			t.Fatalf("expected error opening deleted recent directory")
		}
	})
	if len(p2.RecentDirectories()) != MaxRecentDirectories-1 {
		t.Fatalf("expected deleted directory pruned from recent list, got %d entries", len(p2.RecentDirectories()))
	}

	// Forget one entry & clear all
	p2.ForgetRecentDirectory(dirs[2])
	if len(p2.RecentDirectories()) != MaxRecentDirectories-2 {
		t.Fatalf("expected %d entries after ForgetRecentDirectory, got %d", MaxRecentDirectories-2, len(p2.RecentDirectories()))
	}
	p2.ClearRecentDirectories()
	if len(p2.RecentDirectories()) != 0 {
		t.Fatalf("expected 0 entries after ClearRecentDirectories, got %d", len(p2.RecentDirectories()))
	}
}
