package appbase

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/format/index"
	"github.com/go-git/go-git/v5/plumbing/object"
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
func inspectAriadneStatus(ctx *AppContext, ariadneFilePath string) (AriadneStatus, *RepositoryInfo) {
	repository, err := git.PlainOpenWithOptions(
		filepath.Dir(ariadneFilePath),
		&git.PlainOpenOptions{DetectDotGit: true},
	)
	if errors.Is(err, git.ErrRepositoryNotExists) {
		return Unmanaged, nil
	}
	if err != nil {
		Warn(ctx, "Failed to open Git repository: "+err.Error())
		return StatusUnknown, nil
	}

	worktree, err := repository.Worktree()
	if err != nil {
		Warn(ctx, "Failed to get Git worktree: "+err.Error())
		return StatusUnknown, nil
	}

	repositoryPath := worktree.Filesystem.Root()

	relativePath, err := filepath.Rel(repositoryPath, ariadneFilePath)
	if err != nil {
		Warn(ctx, "Failed to resolve relative file path: "+err.Error())
		return StatusUnknown, nil
	}

	repositoryIndex, err := repository.Storer.Index()
	if err != nil {
		Warn(ctx, "Failed to read Git index: "+err.Error())
		return StatusUnknown, nil
	}

	_, err = repositoryIndex.Entry(filepath.ToSlash(relativePath))
	if errors.Is(err, index.ErrEntryNotFound) {
		return Unmanaged, nil
	}
	if err != nil {
		Warn(ctx, "Failed to inspect Git index entry: "+err.Error())
		return StatusUnknown, nil
	}

	return Managed, &RepositoryInfo{
		RepositoryPath: repositoryPath,
		Reference:      inspectReference(ctx, repository),
		ChangeStatus:   inspectChangeStatus(ctx, repository, relativePath),
	}
}

// FUNCTION: private Function
func inspectReference(ctx *AppContext, repository *git.Repository) *Reference {
	head, err := repository.Reference(plumbing.HEAD, false)
	if err != nil {
		Warn(ctx, "Failed to read Git HEAD reference: "+err.Error())
		return nil
	}

	if head.Type() == plumbing.SymbolicReference {
		return &Reference{
			Type:  Branch,
			Names: []string{head.Target().Short()},
		}
	}

	tags, err := repository.Tags()
	if err != nil {
		Warn(ctx, "Failed to get Git tags: "+err.Error())
		return nil
	}
	defer tags.Close()

	var tagNames []string

	err = tags.ForEach(func(tag *plumbing.Reference) error {
		hash, err := repository.ResolveRevision(
			plumbing.Revision(tag.Name().String()),
		)
		if err != nil {
			return err
		}

		if *hash == head.Hash() {
			tagNames = append(tagNames, tag.Name().Short())
		}

		return nil
	})
	if err != nil {
		Warn(ctx, "Failed to inspect Git tags: "+err.Error())
		return nil
	}

	if len(tagNames) > 0 {
		return &Reference{
			Type:  Tag,
			Names: tagNames,
		}
	}

	return &Reference{
		Type:  Commit,
		Names: []string{head.Hash().String()[:7]},
	}
}

// FUNCTION: private Function
func inspectChangeStatus(ctx *AppContext, repository *git.Repository, relativePath string) ChangeStatus {
	head, err := repository.Head()
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return Changed
	}
	if err != nil {
		Warn(ctx, "Failed to resolve Git HEAD: "+err.Error())
		return ChangeUnknown
	}

	commit, err := repository.CommitObject(head.Hash())
	if err != nil {
		Warn(ctx, "Failed to get HEAD commit: "+err.Error())
		return ChangeUnknown
	}

	file, err := commit.File(filepath.ToSlash(relativePath))
	if errors.Is(err, object.ErrFileNotFound) {
		return Changed
	}
	if err != nil {
		Warn(ctx, "Failed to get committed design data: "+err.Error())
		return ChangeUnknown
	}

	committedContent, err := file.Contents()
	if err != nil {
		Warn(ctx, "Failed to read committed design data: "+err.Error())
		return ChangeUnknown
	}

	worktree, err := repository.Worktree()
	if err != nil {
		Warn(ctx, "Failed to get Git worktree: "+err.Error())
		return ChangeUnknown
	}

	currentContent, err := os.ReadFile(
		filepath.Join(worktree.Filesystem.Root(), relativePath),
	)
	if err != nil {
		Warn(ctx, "Failed to read current design data: "+err.Error())
		return ChangeUnknown
	}

	if string(currentContent) == committedContent {
		return Unchanged
	}

	return Changed
}
