package public

// SECTION: Public Model

// TYPE:
type ManagementStatus string

const (
	Managed           ManagementStatus = "Managed"
	Unmanaged         ManagementStatus = "Unmanaged"
	ManagementUnknown ManagementStatus = "Unknown"
)

// TYPE:
type ReferenceType string

const (
	Branch                 ReferenceType = "Branch"
	Tag                    ReferenceType = "Tag"
	Commit                 ReferenceType = "Commit"
	ReferenceUnknown       ReferenceType = "Unknown"
	ReferenceNotApplicable ReferenceType = "NotApplicable"
)

// TYPE:
type ChangeStatus string

const (
	Unchanged           ChangeStatus = "Unchanged"
	Changed             ChangeStatus = "Changed"
	ChangeUnknown       ChangeStatus = "Unknown"
	ChangeNotApplicable ChangeStatus = "NotApplicable"
)

// TYPE:
type Context struct {
	WorkspacePath    string
	DefaultServiceID string
	ManagementStatus ManagementStatus
	RepositoryPath   string
	ReferenceType    ReferenceType
	ReferenceNames   string
	ChangeStatus     ChangeStatus
	ActiveServiceID  string
}
