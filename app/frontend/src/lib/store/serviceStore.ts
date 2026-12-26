import { GetServices } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/servicemanagement";

import { Service } from "../model/service";
import { requireValue } from "../requireValue";

// SECTION: Store

// TYPE:
export class ServiceStore {
  private readonly data: Service[];

  // FUNCTION: Constructor
  private constructor(data: Service[]) {
    this.data = data;
  }

  // FUNCTION: Factory
  static async create(): Promise<ServiceStore> {
    const result = requireValue(await GetServices());
    const data = result.map((service) => new Service(service.ID, service.Name));

    return new ServiceStore(data);
  }

  // FUNCTION: Public Method
  getData(): Service[] {
    return this.data;
  }
}
