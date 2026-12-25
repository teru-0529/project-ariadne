import { RefreshAriadneStatus } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";

// SECTION: Public Functions

// FUNCTION: Refresh Ariadne status
export async function refreshAriadneStatus(): Promise<void> {
  await RefreshAriadneStatus();
}
