package port

// SECTION: Repository Interface

// TYPE:
type WorkspaceRepository interface {
	GetSchemaVersion() int
	CreateAriadne(workspacePath string) error
	ValidateAriadne() error
}
