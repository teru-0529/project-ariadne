<script lang="ts">
  import { CircleQuestionMark } from "@lucide/svelte";

  interface Props {
    pageId: string;
  }

  let { pageId }: Props = $props();
</script>

<!-- TODO: Connect the click handler to OpenManual and remove the temporary data-page-id attribute. -->
<button type="button" class="manual-icon" title="マニュアルを開く" aria-label="マニュアルを開く" data-page-id={pageId}>
  <CircleQuestionMark size={16} />
</button>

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
