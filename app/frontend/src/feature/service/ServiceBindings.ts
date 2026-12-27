import {
  CreateService,
  DeleteService,
} from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/servicemanagement";

import type { Service } from "../../lib/model/service";

// SECTION: Public Functions

// FUNCTION: Create Service
export async function createService(service: Service): Promise<void> {
  await CreateService({
    ID: service.id,
    Name: service.name,
  });
}

// FUNCTION: Delete Service
export async function deleteService(serviceID: string): Promise<void> {
  await DeleteService({ ID: serviceID });
}
