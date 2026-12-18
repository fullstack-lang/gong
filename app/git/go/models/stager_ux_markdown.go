package models

import (
	"fmt"
	"html"
	"strings"

	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
)

func (stager *Stager) uxMarkdown() {
	stager.markdownStage.Reset()

	repos := stager.stage.GetInstancesSorted[*Repository]()
	var mdText string
	var title string
	if len(repos) == 0 {
		title = "Git Explorer"
		mdText = "# Git WASM Explorer\n\nClick **Open Folder** to inspect or initialize a local Git directory."
	} else {
		repo := repos[0]
		title = repo.Name
		mdText = stager.buildMarkdownForRepo(repo)
	}

	(&markdown.Content{
		Name:    title,
		Content: mdText,
	}).Stage(stager.markdownStage)
	stager.markdownStage.Commit()
}

func (stager *Stager) buildMarkdownForRepo(repo *Repository) string {
	var sb strings.Builder

	if stager.isEmbedded && repo.RepoState != RepoStateNoDirectory &&
		stager.embeddedCfg.HasUnsyncedHost != nil && stager.embeddedCfg.HasUnsyncedHost() {
		sb.WriteString("> 💡 **Unsaved DSM model changes in memory**: Click **\\* Sync Model** in the top-left toolbar to write your latest edits to disk before staging or committing.\n\n")
	}

	if repo.StatusBanner != "" {
		sb.WriteString(fmt.Sprintf("> %s\n\n", repo.StatusBanner))
	}

	switch repo.RepoState {
	case RepoStateNoDirectory:
		sb.WriteString("# Browser Git Explorer\n\n")
		sb.WriteString("Manage a local `.git` repository directly from your browser using WebAssembly + pure-Go `go-git`.\n\n")
		sb.WriteString("### Quick Start\n")
		sb.WriteString("1. Click **Open Folder** in the top-left toolbar (or pick one of your **Recent Folders** in the left tree) and grant read/write access to a local directory.\n")
		sb.WriteString("2. If the directory has no `.git` folder yet, click **Create `'git'` Folder**, rename `git` to `.git` in your file manager, and click **Refresh**.\n")
		sb.WriteString("3. Click **Auto Commit** in the left toolbar to automatically generate a descriptive commit message from pending changes and commit in one click — or inspect diffs, stage individual files, and commit from the right-hand panel.\n")
		sb.WriteString("4. Use **Refresh** anytime after saving changes from another browser tab (e.g., a portable Gong DSM).\n")
		return sb.String()

	case RepoStateUninitialized:
		sb.WriteString(fmt.Sprintf("# 📁 `%s/` — Not a Git Repository\n\n", repo.Name))
		sb.WriteString(fmt.Sprintf("Scanned **%d** file(s) in `%s/`, and no `.git` repository was found.\n\n", repo.TotalFilesCount, repo.Name))
		if stager.provider != nil && stager.provider.SupportsInteractivePicker() {
			if stager.hasPreparedGitDir {
				sb.WriteString("### Almost ready — rename `git` to `.git`\n")
				sb.WriteString(fmt.Sprintf("An initialized `git/` folder (`HEAD`, `config`, `objects/`, `refs/`) has been created inside `%s/`.\n\n", repo.Name))
				sb.WriteString("1. In your file manager, rename **`git`** to **`.git`**.\n")
				sb.WriteString("2. Click **Refresh** — staging, committing, and history will activate immediately.\n")
				return sb.String()
			}
			sb.WriteString("### How to initialize (no Git CLI required)\n")
			sb.WriteString("Browsers (Chrome/Edge) do not allow a web page to create the `.git` folder directly (File System Access security policy).\n\n")
			sb.WriteString("1. Click **Create `'git'` Folder** in the top-left toolbar to create an initialized `git/` folder right inside this directory.\n")
			sb.WriteString("2. In your file manager, rename **`git`** to **`.git`** (or run `git init` in a terminal if available).\n")
			sb.WriteString("3. Click **Refresh**: staging, committing, and history then work directly from the browser.\n")
			return sb.String()
		}
		sb.WriteString("### Propose Initialization\n")
		sb.WriteString("- Click **Initialize Git Repository (`git init`)** in the left toolbar (or submit the **Initialize Git Repository** form on the right) to create `.git/` in-place on branch `main`.\n")
		return sb.String()
	}

	// RepoStateReady
	switch repo.SelectionKind {
	case SelectionFile:
		if f := findSelectedFile(repo); f != nil {
			areaLabel := "Working Tree (Unstaged)"
			if f.Area == FileAreaStaged {
				areaLabel = "Staged in Index"
			}
			sb.WriteString(fmt.Sprintf("## `%s` — %s `[%s]`\n\n", f.FilePath, areaLabel, f.StatusCode))
			if f.IsBinary {
				sb.WriteString("_Binary file changed._\n\n")
			} else {
				sb.WriteString(fmt.Sprintf("**+%d** additions, **-%d** deletions\n\n", f.Additions, f.Deletions))
			}
			sb.WriteString(renderColoredUnifiedDiffHTML(f.UnifiedDiff))
			return sb.String()
		}

	case SelectionStagedAll:
		sb.WriteString(fmt.Sprintf("## Staged Changes (%d file(s))\n\n", len(repo.StagedFiles)))
		if len(repo.StagedFiles) == 0 {
			sb.WriteString("_No files are currently staged in the Git index._\n")
			return sb.String()
		}
		var combined strings.Builder
		totalAdd, totalDel := 0, 0
		for _, f := range repo.StagedFiles {
			totalAdd += f.Additions
			totalDel += f.Deletions
			combined.WriteString(f.UnifiedDiff)
		}
		sb.WriteString(fmt.Sprintf("Total staged delta: **+%d** / **-%d**\n\n", totalAdd, totalDel))
		sb.WriteString(renderColoredUnifiedDiffHTML(combined.String()))
		return sb.String()

	case SelectionUnstagedAll:
		sb.WriteString(fmt.Sprintf("## Working Tree Changes (%d file(s))\n\n", len(repo.UnstagedFiles)))
		if len(repo.UnstagedFiles) == 0 {
			sb.WriteString("_Working tree is clean relative to the index._\n")
			return sb.String()
		}
		var combined strings.Builder
		totalAdd, totalDel := 0, 0
		for _, f := range repo.UnstagedFiles {
			totalAdd += f.Additions
			totalDel += f.Deletions
			combined.WriteString(f.UnifiedDiff)
		}
		sb.WriteString(fmt.Sprintf("Total unstaged delta: **+%d** / **-%d**\n\n", totalAdd, totalDel))
		sb.WriteString(renderColoredUnifiedDiffHTML(combined.String()))
		return sb.String()

	case SelectionCommit:
		if c := findSelectedCommit(repo); c != nil {
			sb.WriteString(fmt.Sprintf("## Commit `%s` — %s\n\n", c.ShortHash, html.EscapeString(c.Subject)))
			sb.WriteString(fmt.Sprintf("- **Hash**: `%s`\n", c.Hash))
			sb.WriteString(fmt.Sprintf("- **Author**: %s `<%s>`\n", html.EscapeString(c.AuthorName), html.EscapeString(c.AuthorEmail)))
			if !c.CommittedAt.IsZero() {
				sb.WriteString(fmt.Sprintf("- **Date**: %s\n", c.CommittedAt.Format("2006-01-02 15:04:05 -0700")))
			}
			sb.WriteString(fmt.Sprintf("- **Stats**: %d file(s) changed, **+%d** additions, **-%d** deletions\n\n", c.FilesChanged, c.Additions, c.Deletions))
			if strings.Contains(c.Message, "\n") {
				sb.WriteString("```text\n" + c.Message + "\n```\n\n")
			}
			if c.UnifiedPatch != "" {
				sb.WriteString(renderColoredUnifiedDiffHTML(c.UnifiedPatch))
			} else {
				sb.WriteString("_Empty commit patch._\n")
			}
			return sb.String()
		}
	}

	// Default SelectionOverview
	branchInfo := repo.BranchName
	if branchInfo == "" {
		branchInfo = "HEAD"
	}
	sb.WriteString(fmt.Sprintf("# 📁 `%s/`  (`%s`)\n\n", repo.Name, branchInfo))
	sb.WriteString(fmt.Sprintf("- **Tracked / Working Files**: %d\n", repo.TotalFilesCount))
	sb.WriteString(fmt.Sprintf("- **Staged Changes**: %d\n", len(repo.StagedFiles)))
	sb.WriteString(fmt.Sprintf("- **Working Tree Changes**: %d\n", len(repo.UnstagedFiles)))
	sb.WriteString(fmt.Sprintf("- **Commits on Branch**: %d\n\n", len(repo.Commits)))

	if len(repo.StagedFiles) == 0 && len(repo.UnstagedFiles) == 0 {
		sb.WriteString("✅ **Working tree clean** — nothing to commit.\n")
		if len(repo.Commits) > 0 {
			latest := repo.Commits[0]
			sb.WriteString(fmt.Sprintf("\nLatest commit: **`%s`** — %s _(%s)_\n",
				latest.ShortHash, html.EscapeString(latest.Subject), latest.CommittedAt.Format("2006-01-02 15:04")))
		}
		return sb.String()
	}

	var allDiff strings.Builder
	for _, f := range repo.StagedFiles {
		allDiff.WriteString(f.UnifiedDiff)
	}
	for _, f := range repo.UnstagedFiles {
		allDiff.WriteString(f.UnifiedDiff)
	}
	sb.WriteString("### Pending Changes Preview\n\n")
	sb.WriteString(renderColoredUnifiedDiffHTML(allDiff.String()))
	return sb.String()
}

func findSelectedFile(repo *Repository) *FileStatus {
	for _, f := range repo.StagedFiles {
		if fileSelectionKey(FileAreaStaged, f.FilePath) == repo.SelectedKey {
			return f
		}
	}
	for _, f := range repo.UnstagedFiles {
		if fileSelectionKey(FileAreaUnstaged, f.FilePath) == repo.SelectedKey {
			return f
		}
	}
	return nil
}

func findSelectedCommit(repo *Repository) *CommitEntry {
	for _, c := range repo.Commits {
		if c.Hash == repo.SelectedKey {
			return c
		}
	}
	return nil
}

// renderColoredUnifiedDiffHTML renders a unified diff as a CommonMark-safe single HTML block
// (with zero blank lines inside so CommonMark never prematurely closes the HTML block)
// and escapes all '<', '>', '&' characters so code/generics/HTML inside diffs display verbatim.
func renderColoredUnifiedDiffHTML(diffText string) string {
	trimmed := strings.TrimRight(diffText, "\r\n")
	if trimmed == "" {
		return "_No textual diff lines._\n"
	}

	var sb strings.Builder
	sb.WriteString(`<div style="font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace; font-size: 12.5px; line-height: 1.45; border: 1px solid #d0d7de; border-radius: 6px; overflow-x: auto; background: #ffffff; margin-bottom: 16px;">`)

	lines := strings.Split(trimmed, "\n")
	for _, rawLine := range lines {
		line := strings.TrimRight(rawLine, "\r")
		escaped := html.EscapeString(line)
		if escaped == "" {
			escaped = "&nbsp;"
		}

		bg := "#ffffff"
		fg := "#24292f"
		weight := "normal"

		switch {
		case strings.HasPrefix(line, "diff --git "):
			bg = "#f6f8fa"
			fg = "#24292f"
			weight = "600"
		case strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ") ||
			strings.HasPrefix(line, "new file mode") || strings.HasPrefix(line, "deleted file mode") ||
			strings.HasPrefix(line, "Binary files "):
			bg = "#f6f8fa"
			fg = "#57606a"
		case strings.HasPrefix(line, "@@ "):
			bg = "#ddf4ff"
			fg = "#0969da"
		case strings.HasPrefix(line, "+"):
			bg = "#e6ffec"
			fg = "#116329"
		case strings.HasPrefix(line, "-"):
			bg = "#ffebe9"
			fg = "#cf222e"
		}

		sb.WriteString(fmt.Sprintf(
			`<div style="white-space: pre; padding: 1px 10px; background-color: %s; color: %s; font-weight: %s;">%s</div>`,
			bg, fg, weight, escaped,
		))
	}

	sb.WriteString("</div>\n")
	return sb.String()
}
