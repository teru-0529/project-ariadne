import {
  CreateService,
  DeleteService,
  EditService,
} from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/servicemanagement";
import { ServiceChangeType } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/service/public/models";

import type { Service } from "../../lib/model/service";
import type { ServiceChange } from "../../lib/model/serviceInput";

// SECTION: Public Functions

// FUNCTION: Create Service
export async function createService(service: Service): Promise<void> {
  await CreateService({
    ID: service.id,
    Name: service.name,
  });
}

// FUNCTION: Edit Service
export async function editService(serviceID: string, changes: ServiceChange[]): Promise<void> {
  await EditService({
    ID: serviceID,
    Changes: changes.map((change) => {
      switch (change.type) {
        case "name":
          return {
            Type: ServiceChangeType.ServiceChangeName,
            Value: change.value,
          };
      }
    }),
  });
}

// FUNCTION: Delete Service
export async function deleteService(serviceID: string): Promise<void> {
  await DeleteService({ ID: serviceID });
}
