package public

// SECTION: Public Model

// TYPE:
type WorkspaceInitializationStatus string

const (
	Ready         WorkspaceInitializationStatus = "Ready"
	SetupRequired WorkspaceInitializationStatus = "SetupRequired"
)

// TYPE:
type WorkspaceInitializationResult struct {
	Status  WorkspaceInitializationStatus
	Message string
}
