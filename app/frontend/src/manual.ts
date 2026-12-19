import "./style/global.css";

import { mount } from "svelte";

import ManualApp from "./manual/ManualApp.svelte";

// SECTION: Frontend entry point
const pageId = new URLSearchParams(window.location.search).get("pageId") ?? "";

mount(ManualApp, {
  target: document.getElementById("app")!,
  props: {
    pageId,
  },
});
