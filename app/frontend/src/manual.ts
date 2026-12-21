import "./style/global.css";

import { mount } from "svelte";

import App from "./manual/App.svelte";

// SECTION: Frontend entry point
const pageId = new URLSearchParams(window.location.search).get("pageId") ?? "";

mount(App, {
  target: document.getElementById("app")!,
  props: {
    pageId,
  },
});
