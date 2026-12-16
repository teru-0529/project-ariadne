// SECTION: Frontend Domain Model

// TYPE:
export class AriadneContext {
  readonly workspacePath: string;

  // FUNCTION: Constructor
  constructor(workspacePath: string) {
    this.workspacePath = workspacePath;
  }
}
