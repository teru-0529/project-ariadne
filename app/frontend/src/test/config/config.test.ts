import { fireEvent, screen, within } from "@testing-library/svelte";
import { describe, expect, test, vi } from "vitest";

import { mockGetWorkspaceConfiguration } from "../helper/mock";
import { givenB001Normal } from "../helper/precondition";

vi.mock("../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure");

// SECTION: Config Test
describe("Workspace情報を表示する", () => {
  // TEST: Normal
  test("Normal", async () => {
    // STEP: Arrange
    const expectedWorkspacePath = "C:\\workspace\\ariadne-data";
    mockGetWorkspaceConfiguration(expectedWorkspacePath);
    await givenB001Normal();

    // STEP: Act
    const navigation = screen.getByRole("navigation", { name: "Primary Navigation" });
    await fireEvent.click(within(navigation).getByRole("button", { name: "Config" }));

    // STEP: Assert
    // NOTE: Primary navigation
    const expectedItems = ["Elements", "DB", "API", "Config"];
    expect(within(navigation).getAllByRole("button")).toHaveLength(expectedItems.length);
    for (const item of expectedItems) {
      const button = within(navigation).getByRole("button", { name: item });
      expect(button).toBeVisible();
      if (item === "Config") {
        expect(button).toHaveAttribute("aria-current");
      } else {
        expect(button).not.toHaveAttribute("aria-current");
      }
    }

    // NOTE: Page title
    const main = screen.getByRole("main");
    expect(await within(main).findByRole("heading", { name: "Config" })).toBeVisible();

    // NOTE: Workspace configuration
    expect(await within(main).findByText(expectedWorkspacePath, { exact: true })).toBeVisible();
  });
});
