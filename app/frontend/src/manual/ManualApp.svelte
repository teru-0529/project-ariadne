<script lang="ts">
  import { Events } from "@wailsio/runtime";
  import { onMount } from "svelte";

  interface Props {
    pageId: string;
  }

  let { pageId }: Props = $props();

  onMount(() => {
    return Events.On("manual:open", (event) => {
      if (typeof event.data === "string") {
        pageId = event.data;
      }
    });
  });
</script>

<h1>ARIADNE Manual</h1>
<p>Page ID: {pageId}</p>
