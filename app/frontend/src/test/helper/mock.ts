import { vi } from "vitest";

import {
  GetApplicationInfo,
  GetWorkspaceConfiguration,
  InitializeWorkspace,
} from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure";
import { WorkspaceInitializationStatus } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/service/public/models";

// SECTION: Mock Helpers

// FUNCTION: Mock
export function mockGetApplicationInfo(): void {
  vi.mocked(GetApplicationInfo).mockImplementation(
    () =>
      Promise.resolve({
        AppVersion: "1.2.3",
        ReleaseDate: "2027-01-01",
        SchemaVersion: "1.0",
        Environment: "Production",
      }) as ReturnType<typeof GetApplicationInfo>,
  );
}

// FUNCTION: Mock
export function mockInitializeWorkspace(): void {
  vi.mocked(InitializeWorkspace).mockImplementation(
    () =>
      Promise.resolve({
        Status: WorkspaceInitializationStatus.Ready,
        Message: "",
      }) as ReturnType<typeof InitializeWorkspace>,
  );
}

// FUNCTION: Mock
export function mockGetWorkspaceConfiguration(workspacePath: string): void {
  vi.mocked(GetWorkspaceConfiguration).mockImplementation(
    () =>
      Promise.resolve({
        WorkspacePath: workspacePath,
      }) as ReturnType<typeof GetWorkspaceConfiguration>,
  );
}
