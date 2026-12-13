package port

// SECTION: Repository Interface

// TYPE:
type WorkspaceRepository interface {
	GetSchemaVersion() int
	CreateAriadne() error
	LoadAriadne() error
	ResetAriadne() error
}
