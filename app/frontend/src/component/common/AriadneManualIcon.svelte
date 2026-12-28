<!-- BLOCK: Markup -->
<script lang="ts">
  import { CircleQuestionMark } from "@lucide/svelte";

  import { OpenManual } from "../../../bindings/github.com/teru-0529/project-ariadne/app/backend/adapter/wails/manual";

  // SECTION: Props
  interface Props {
    pageId: string;
  }

  let { pageId }: Props = $props();
</script>

<!-- BLOCK: Markup -->
<button
  type="button"
  class="manual-icon"
  title="マニュアルを開く"
  aria-label="マニュアルを開く"
  onclick={() => OpenManual(pageId)}
>
  <CircleQuestionMark size={16} />
</button>

<!-- BLOCK: Style -->
<style>
  .manual-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 2px;
    border: none;
    background: transparent;
    color: #7cb5d6;
    cursor: pointer;
  }

  .manual-icon:hover {
    color: #468db8;
  }

  .manual-icon:focus-visible {
    outline: none;
    border-radius: 50%;
    background-color: #c4dfef;
    color: #468db8;
  }
</style>
