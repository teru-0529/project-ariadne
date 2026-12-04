package public

// SECTION: Public Model

// TYPE:
type WorkspaceInitializationStatus string

const (
	Ready                WorkspaceInitializationStatus = "Ready"
	NotConfigured        WorkspaceInitializationStatus = "NotConfigured"
	InvalidConfiguration WorkspaceInitializationStatus = "InvalidConfiguration"
)

// TYPE:
type WorkspaceInitializationResult struct {
	Status  WorkspaceInitializationStatus
	Message string
}
