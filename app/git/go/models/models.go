package models

import "time"

// RepoStateEnum describes the Git initialization state of the currently opened directory.
type RepoStateEnum string

const (
	RepoStateNoDirectory   RepoStateEnum = "NO_DIRECTORY"
	RepoStateUninitialized RepoStateEnum = "UNINITIALIZED"
	RepoStateReady         RepoStateEnum = "READY"
)

// FileAreaEnum distinguishes staged index changes from unstaged working-tree changes.
type FileAreaEnum string

const (
	FileAreaStaged   FileAreaEnum = "STAGED"
	FileAreaUnstaged FileAreaEnum = "UNSTAGED"
)

// SelectionKindEnum tracks what is currently displayed in the Markdown center pane.
type SelectionKindEnum string

const (
	SelectionOverview    SelectionKindEnum = "OVERVIEW"
	SelectionStagedAll   SelectionKindEnum = "STAGED_ALL"
	SelectionUnstagedAll SelectionKindEnum = "UNSTAGED_ALL"
	SelectionFile        SelectionKindEnum = "FILE"
	SelectionCommit      SelectionKindEnum = "COMMIT"
)

// Repository represents the opened directory and its current Git state.
type Repository struct {
	Name string

	RepoState       RepoStateEnum
	BranchName      string
	HeadShortHash   string
	TotalFilesCount int

	AuthorName  string
	AuthorEmail string

	//gong:text
	//gong:width 500 gong:height 150
	CommitMessage string

	AutoStageAll bool

	StatusBanner string

	SelectionKind SelectionKindEnum
	SelectedKey   string

	IsStagedNodeExpanded   bool
	IsUnstagedNodeExpanded bool
	IsCommitsNodeExpanded  bool

	StagedFiles   []*FileStatus
	UnstagedFiles []*FileStatus
	Commits       []*CommitEntry
}

// FileStatus represents a single changed file in either the Staged (Index) or Unstaged (Worktree) area.
type FileStatus struct {
	Name string

	FilePath   string
	Area       FileAreaEnum
	StatusCode string
	IsStaged   bool
	IsBinary   bool
	Additions  int
	Deletions  int

	//gong:text
	//gong:width 600 gong:height 400
	UnifiedDiff string
}

// CommitEntry represents a single Git commit in the repository log history.
type CommitEntry struct {
	Name string

	Hash        string
	ShortHash   string
	Subject     string
	AuthorName  string
	AuthorEmail string
	CommittedAt time.Time

	FilesChanged int
	Additions    int
	Deletions    int

	//gong:text
	//gong:width 600 gong:height 200
	Message string

	//gong:text
	//gong:width 600 gong:height 400
	UnifiedPatch string
}
