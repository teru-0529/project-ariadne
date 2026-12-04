import type { WorkspaceConfiguration as PublicWorkspaceConfiguration } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/service/public/models";

// SECTION: Frontend Domain Model

// TYPE:
export class WorkspaceConfiguration {
  readonly workspacePath: string;

  // FUNCTION: Constructor
  constructor(configuration: PublicWorkspaceConfiguration) {
    this.workspacePath = configuration.WorkspacePath;
  }
}
