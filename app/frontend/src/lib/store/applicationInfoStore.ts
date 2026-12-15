import { GetApplicationInfo } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";

import { ApplicationInfo } from "../model/applicationInfo";
import { requireValue } from "../requireValue";

// SECTION: Store

// TYPE:
export class ApplicationInfoStore {
  private readonly data: ApplicationInfo;

  // FUNCTION: Constructor
  private constructor(data: ApplicationInfo) {
    this.data = data;
  }

  // FUNCTION: Factory
  static async create(): Promise<ApplicationInfoStore> {
    const result = requireValue(await GetApplicationInfo());
    const data = new ApplicationInfo(result.AppVersion, result.ReleaseDate, result.SchemaVersion, result.Environment);

    return new ApplicationInfoStore(data);
  }

  // FUNCTION: Public Method
  getData(): ApplicationInfo {
    return this.data;
  }
}
