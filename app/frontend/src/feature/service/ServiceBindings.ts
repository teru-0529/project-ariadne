import { DeleteService } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/servicemanagement";

// SECTION: Public Functions

// FUNCTION: Delete Service
export async function deleteService(serviceID: string): Promise<void> {
  await DeleteService({ ID: serviceID });
}
