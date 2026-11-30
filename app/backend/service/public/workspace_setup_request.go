package public

// SECTION: Public Model

// TYPE:
type WorkspaceSetupMode string

const (
	New      WorkspaceSetupMode = "New"
	Existing WorkspaceSetupMode = "Existing"
)

// TYPE:
type WorkspaceSetupRequest struct {
	Mode WorkspaceSetupMode
	Path string
}
