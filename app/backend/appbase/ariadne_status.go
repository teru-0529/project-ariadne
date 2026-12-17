package appbase

import "path/filepath"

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
	// TODO: Inspect actual Git status.
	return Managed, &RepositoryInfo{
		RepositoryPath: filepath.Dir(ariadneFilePath),
		Reference: &Reference{
			Type:  Branch,
			Names: []string{"main"},
		},
		ChangeStatus: Unchanged,
	}
}
