import "./style/global.css";

import { mount } from "svelte";

import App from "./App.svelte";
import { ApplicationInfoStore } from "./lib/store/applicationInfoStore";

// SECTION: Frontend entry point
const store = await ApplicationInfoStore.create();

mount(App, {
  target: document.getElementById("app")!,
  props: { applicationInfo: store.getData() },
});
