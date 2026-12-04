import { render, screen, within } from "@testing-library/svelte";

import App from "../../App.svelte";
import { mockGetApplicationInfo, mockInitializeWorkspace } from "./mock";

// SECTION: Precondition Helpers

// FUNCTION: Precondition
// NOTE: B001 / Normal - Welcome画面を表示する
export async function givenB001Normal(): Promise<void> {
  mockGetApplicationInfo();
  mockInitializeWorkspace();

  render(App);

  const main = screen.getByRole("main");
  await within(main).findByRole("heading", { name: "Welcome to ARIADNE" });
}
