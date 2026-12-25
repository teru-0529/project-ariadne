import {
  GetContext,
  RefreshAriadneStatus,
  ResolveActiveService,
} from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";

import { requireValue } from "../../lib/requireValue";

// SECTION: Public Functions

// FUNCTION: Refresh Ariadne status
export async function refreshAriadneStatus(): Promise<void> {
  await RefreshAriadneStatus();
}

// FUNCTION: Resolve active service
export async function resolveActiveService(): Promise<void> {
  await ResolveActiveService();
}

// FUNCTION: Get active service ID
export async function getActiveServiceID(): Promise<string> {
  const result = requireValue(await GetContext());
  return result.ActiveServiceID;
}
