import { GetContext } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";

import { AriadneContext, RepositoryInfo } from "../model/ariadneContext";
import { requireValue } from "../requireValue";

// SECTION: Store

// TYPE:
export class AriadneContextStore {
  private readonly data: AriadneContext;

  // FUNCTION: Constructor
  private constructor(data: AriadneContext) {
    this.data = data;
  }

  // FUNCTION: Factory
  static async create(): Promise<AriadneContextStore> {
    const result = requireValue(await GetContext());

    switch (result.ManagementStatus) {
      case "Managed": {
        const referenceType = result.ReferenceType;
        const changeStatus = result.ChangeStatus;

        if (referenceType === "" || referenceType === "NotApplicable") {
          throw new Error("Invalid reference type.");
        }

        if (changeStatus === "" || changeStatus === "NotApplicable") {
          throw new Error("Invalid change status.");
        }

        const repositoryInfo = new RepositoryInfo(
          result.RepositoryPath,
          referenceType,
          result.ReferenceNames,
          changeStatus,
        );

        const data = new AriadneContext(result.WorkspacePath, result.DefaultServiceID, result.ActiveServiceID, {
          ariadneStatus: "Managed",

          repositoryInfo,
        });

        return new AriadneContextStore(data);
      }

      case "Unmanaged":
      case "Unknown": {
        const data = new AriadneContext(result.WorkspacePath, result.DefaultServiceID, result.ActiveServiceID, {
          ariadneStatus: result.ManagementStatus,
          repositoryInfo: null,
        });

        return new AriadneContextStore(data);
      }

      default:
        throw new Error("Invalid management status.");
    }
  }

  // FUNCTION: Public Method
  getData(): AriadneContext {
    return this.data;
  }
}
