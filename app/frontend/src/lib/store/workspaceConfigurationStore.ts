import { GetWorkspaceConfiguration } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";

import { WorkspaceConfiguration } from "../model/workspaceConfiguration";
import { requireValue } from "../requireValue";

// SECTION: Store

// TYPE:
export class WorkspaceConfigurationStore {
  private readonly data: WorkspaceConfiguration;

  // FUNCTION: Constructor
  private constructor(data: WorkspaceConfiguration) {
    this.data = data;
  }

  // FUNCTION: Factory
  static async create(): Promise<WorkspaceConfigurationStore> {
    const result = requireValue(await GetWorkspaceConfiguration());
    const data = new WorkspaceConfiguration(result.WorkspacePath);

    return new WorkspaceConfigurationStore(data);
  }

  // FUNCTION: Public Method
  getData(): WorkspaceConfiguration {
    return this.data;
  }
}
