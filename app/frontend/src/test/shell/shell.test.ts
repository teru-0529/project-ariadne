import { fireEvent, render, screen, within } from "@testing-library/svelte";
import { describe, expect, test, vi } from "vitest";

import App from "../../App.svelte";
import { mockGetApplicationInfo, mockInitializeWorkspace } from "../helper/mock";
import { givenB001Normal } from "../helper/precondition";

vi.mock("../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/configure");

// SECTION: Shell Test
describe("Welcome画面を表示する", () => {
  // TEST: Normal
  test("Normal", async () => {
    // STEP: Arrange
    mockGetApplicationInfo();
    mockInitializeWorkspace();

    // STEP: Act
    render(App);

    // STEP: Assert
    // NOTE: Welcome screen
    const main = screen.getByRole("main");
    expect(await within(main).findByRole("heading", { name: "Welcome to ARIADNE" })).toBeVisible();

    // NOTE: Primary navigation
    const navigation = screen.getByRole("navigation", { name: "Primary Navigation" });
    const expectedItems = ["Elements", "DB", "API", "Config"];
    expect(within(navigation).getAllByRole("button")).toHaveLength(expectedItems.length);
    for (const item of expectedItems) {
      const button = within(navigation).getByRole("button", { name: item });
      expect(button).toBeVisible();
      expect(button).not.toHaveAttribute("aria-current");
    }

    // NOTE: App version
    const footer = screen.getByRole("contentinfo");
    const expectedAppVersion = "v1.2.3";
    expect(await within(footer).findByRole("button", { name: expectedAppVersion })).toBeVisible();

    // NOTE: Copyright
    const expectedCopyright = "© 2026-2027 PROJECT ARIADNE";
    expect(await within(footer).findByText(expectedCopyright)).toBeVisible();
  });
});

describe("Version詳細情報を表示する", () => {
  // TEST: Normal
  test("Normal", async () => {
    // STEP: Arrange
    await givenB001Normal();

    // STEP: Act
    await fireEvent.click(await within(screen.getByRole("contentinfo")).findByRole("button", { name: "v1.2.3" }));

    // STEP: Assert
    // NOTE: Version information popup
    const footer = screen.getByRole("contentinfo");
    expect(within(footer).getByRole("heading", { name: "Version Information" })).toBeVisible();

    // NOTE: App version
    const expectedAppVersion = "1.2.3";
    expect(within(footer).getByText(expectedAppVersion, { exact: true })).toBeVisible();

    // NOTE: Release date
    const expectedReleaseDate = "2027-01-01";
    expect(within(footer).getByText(expectedReleaseDate, { exact: true })).toBeVisible();

    // NOTE: Schema version
    const expectedSchemaVersion = "1.0";
    expect(within(footer).getByText(expectedSchemaVersion, { exact: true })).toBeVisible();
  });
});
