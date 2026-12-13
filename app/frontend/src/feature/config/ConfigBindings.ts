import {
  ResetAriadne,
  ResetWorkspace,
} from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";

// SECTION: Public Functions

// FUNCTION: Reset Ariadne
export async function resetAriadne(): Promise<void> {
  await ResetAriadne();
}

// FUNCTION: Reset Workspace
export async function resetWorkspace(): Promise<void> {
  await ResetWorkspace();
}
