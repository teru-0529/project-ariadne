<!-- BLOCK: Script -->
<script lang="ts">
  import type { Snippet } from "svelte";

  import AriadneButton from "../../component/common/AriadneButton.svelte";
  import TextField from "../../component/field/TextField.svelte";
  import type { Service } from "../../lib/model/service";

  // SECTION: Props
  type Props = {
    onConfirm: () => void;
  };

  let { onConfirm }: Props = $props();

  // SECTION: State
  let description = $state("");
  let submitLabel = $state("");

  // TODO: Replace temporary display values with TextField initialization.
  let id = $state("");
  let name = $state("");

  // SECTION: Service Registration
  // FUNCTION: Initialize
  export function initialize(initialService: Service, initialDescription: string, initialSubmitLabel: string): void {
    description = initialDescription;
    submitLabel = initialSubmitLabel;

    // TODO: Retain the initial service in ServiceInput.
    id = initialService.id;
    name = initialService.name;
  }

  // FUNCTION: Confirm Registration
  function confirmRegistration(): void {
    // TODO: Validate registration fields.
    alert(submitLabel);
    onConfirm();
  }

  // FUNCTION: Get Contents
  export function getContents(): Snippet {
    return contents;
  }

  // FUNCTION: Get Action
  export function getAction(): Snippet {
    return action;
  }
</script>

<!-- BLOCK: Markup -->
<!-- SECTION: Contents -->
{#snippet contents()}
  <p>{description}</p>
  <TextField variant="reference" label="ID" value={id} />
  <TextField variant="reference" label="Name" value={name} />
{/snippet}

<!-- SECTION: Action -->
{#snippet action()}
  <AriadneButton label={submitLabel} onclick={confirmRegistration} />
{/snippet}
