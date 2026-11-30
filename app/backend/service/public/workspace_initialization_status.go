package public

// SECTION: Public Model

// TYPE:
type WorkspaceInitializationStatus string

const (
	Ready                WorkspaceInitializationStatus = "Ready"
	NotConfigured        WorkspaceInitializationStatus = "NotConfigured"
	InvalidConfiguration WorkspaceInitializationStatus = "InvalidConfiguration"
)
