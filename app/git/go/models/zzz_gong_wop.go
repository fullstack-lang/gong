// generated code - do not edit
package models

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type CommitEntry_WOP struct {
	// insertion point

	Name string

	Hash string

	ShortHash string

	Subject string

	AuthorName string

	AuthorEmail string

	CommittedAt time.Time

	FilesChanged int

	Additions int

	Deletions int

	Message string

	UnifiedPatch string
}

func (from *CommitEntry) GongCopyBasicFields(to *CommitEntry) {
	// insertion point
	*to = *from
}

type FileStatus_WOP struct {
	// insertion point

	Name string

	FilePath string

	Area FileAreaEnum

	StatusCode string

	IsStaged bool

	IsBinary bool

	Additions int

	Deletions int

	UnifiedDiff string
}

func (from *FileStatus) GongCopyBasicFields(to *FileStatus) {
	// insertion point
	*to = *from
}

type Repository_WOP struct {
	// insertion point

	Name string

	RepoState RepoStateEnum

	BranchName string

	HeadShortHash string

	TotalFilesCount int

	AuthorName string

	AuthorEmail string

	CommitMessage string

	AutoStageAll bool

	StatusBanner string

	SelectionKind SelectionKindEnum

	SelectedKey string

	IsStagedNodeExpanded bool

	IsUnstagedNodeExpanded bool

	IsCommitsNodeExpanded bool
}

func (from *Repository) GongCopyBasicFields(to *Repository) {
	// insertion point
	to.Name = from.Name
	to.RepoState = from.RepoState
	to.BranchName = from.BranchName
	to.HeadShortHash = from.HeadShortHash
	to.TotalFilesCount = from.TotalFilesCount
	to.AuthorName = from.AuthorName
	to.AuthorEmail = from.AuthorEmail
	to.CommitMessage = from.CommitMessage
	to.AutoStageAll = from.AutoStageAll
	to.StatusBanner = from.StatusBanner
	to.SelectionKind = from.SelectionKind
	to.SelectedKey = from.SelectedKey
	to.IsStagedNodeExpanded = from.IsStagedNodeExpanded
	to.IsUnstagedNodeExpanded = from.IsUnstagedNodeExpanded
	to.IsCommitsNodeExpanded = from.IsCommitsNodeExpanded
}

// end of insertion point
