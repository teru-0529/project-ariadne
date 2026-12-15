// SECTION: Frontend Domain Model

// TYPE:
export class WorkspaceConfiguration {
  readonly workspacePath: string;

  // FUNCTION: Constructor
  constructor(workspacePath: string) {
    this.workspacePath = workspacePath;
  }
}
