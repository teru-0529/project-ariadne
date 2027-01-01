import {
  RefreshAriadneStatus,
  ReloadAriadne,
  ResetAriadne,
  ResetWorkspace,
  ResolveActiveService,
  SetDefaultService,
} from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";

// SECTION: Public Functions

// FUNCTION: Reload Ariadne
export async function reloadAriadne(): Promise<void> {
  await ReloadAriadne();
}

// FUNCTION: Reset Ariadne
export async function resetAriadne(): Promise<void> {
  await ResetAriadne();
}

// FUNCTION: Reset Workspace
export async function resetWorkspace(): Promise<void> {
  await ResetWorkspace();
}

// FUNCTION: Refresh Ariadne status
export async function refreshAriadneStatus(): Promise<void> {
  await RefreshAriadneStatus();
}

// FUNCTION: Resolve active service
export async function resolveActiveService(): Promise<void> {
  await ResolveActiveService();
}

// FUNCTION: set default service
export async function setDefaultService(serviceID: string): Promise<void> {
  await SetDefaultService(serviceID);
}
