import { GetContext } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";

import { AriadneContext } from "../model/ariadneContext";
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
    const data = new AriadneContext(result.WorkspacePath);

    return new AriadneContextStore(data);
  }

  // FUNCTION: Public Method
  getData(): AriadneContext {
    return this.data;
  }
}
