package appbase

import (
	"errors"
	"path/filepath"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/format/index"
)

// SECTION: Ariadne Status

// TYPE:
type AriadneStatus string

const (
	Managed       AriadneStatus = "Managed"
	Unmanaged     AriadneStatus = "Unmanaged"
	StatusUnknown AriadneStatus = "Unknown"
)

// TYPE:
type RepositoryInfo struct {
	RepositoryPath string
	Reference      *Reference
	ChangeStatus   ChangeStatus
}

// TYPE:
type ReferenceType string

const (
	Branch ReferenceType = "Branch"
	Tag    ReferenceType = "Tag"
	Commit ReferenceType = "Commit"
)

// TYPE:
type Reference struct {
	Type  ReferenceType
	Names []string
}

// TYPE:
type ChangeStatus string

const (
	Unchanged     ChangeStatus = "Unchanged"
	Changed       ChangeStatus = "Changed"
	ChangeUnknown ChangeStatus = "Unknown"
)

// SECTION: Package Functions

// FUNCTION: private Function
func inspectAriadneStatus(ariadneFilePath string) (AriadneStatus, *RepositoryInfo) {
	repository, err := git.PlainOpenWithOptions(
		filepath.Dir(ariadneFilePath),
		&git.PlainOpenOptions{DetectDotGit: true},
	)
	if errors.Is(err, git.ErrRepositoryNotExists) {
		return Unmanaged, nil
	}
	if err != nil {
		// TODO: Warning Log
		return StatusUnknown, nil
	}

	worktree, err := repository.Worktree()
	if err != nil {
		// TODO: Warning Log
		return StatusUnknown, nil
	}

	repositoryPath := worktree.Filesystem.Root()

	relativePath, err := filepath.Rel(repositoryPath, ariadneFilePath)
	if err != nil {
		// TODO: Warning Log
		return StatusUnknown, nil
	}

	repositoryIndex, err := repository.Storer.Index()
	if err != nil {
		// TODO: Warning Log
		return StatusUnknown, nil
	}

	_, err = repositoryIndex.Entry(filepath.ToSlash(relativePath))
	if errors.Is(err, index.ErrEntryNotFound) {
		return Unmanaged, nil
	}
	if err != nil {
		// TODO: Warning Log
		return StatusUnknown, nil
	}

	return Managed, &RepositoryInfo{
		RepositoryPath: repositoryPath,
		// TODO: Inspect actual Git reference.
		Reference: &Reference{
			Type:  Branch,
			Names: []string{"main"},
		},
		// TODO: Inspect actual change status.
		ChangeStatus: Unchanged,
	}
}
