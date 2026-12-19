import "./style/global.css";

import { mount } from "svelte";

import ManualApp from "./manual/ManualApp.svelte";

// SECTION: Frontend entry point
mount(ManualApp, {
  target: document.getElementById("app")!,
});
