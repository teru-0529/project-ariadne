import {
  CreateWorkspace,
  InitializeWorkspace,
  OpenWorkspace,
  RefreshAriadneStatus,
} from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";
import {
  type WorkspaceInitializationResult,
  WorkspaceInitializationStatus,
} from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/service/public/models";

import { requireValue } from "../../lib/requireValue";

// SECTION: Result

// TYPE:
export type InitializationResult = { status: "Ready" } | { status: "SetupRequired"; message: string };

// FUNCTION: Convert initialization result
function convertResult(result: WorkspaceInitializationResult): InitializationResult {
  switch (result.Status) {
    case WorkspaceInitializationStatus.Ready:
      return { status: "Ready" };

    case WorkspaceInitializationStatus.SetupRequired:
      return {
        status: "SetupRequired",
        message: result.Message,
      };

    default:
      throw new Error("Invalid workspace initialization status.");
  }
}

// SECTION: Bindings

// FUNCTION: Initialize workspace
export async function initializeWorkspace(): Promise<InitializationResult> {
  return convertResult(requireValue(await InitializeWorkspace()));
}

// FUNCTION: Create workspace
export async function createWorkspace(path: string): Promise<InitializationResult> {
  return convertResult(requireValue(await CreateWorkspace(path)));
}

// FUNCTION: Open workspace
export async function openWorkspace(path: string): Promise<InitializationResult> {
  return convertResult(requireValue(await OpenWorkspace(path)));
}

// FUNCTION: Refresh Ariadne status
export async function refreshAriadneStatus(): Promise<void> {
  await RefreshAriadneStatus();
}
