<!-- BLOCK: Script -->
<script lang="ts">
  import TextField from "../../component/field/TextField.svelte";
  import AriadneView from "../../component/structure/AriadneView.svelte";

  // SECTION: Props
  interface Props {
    workspacePath: string;
  }

  let { workspacePath }: Props = $props();
</script>

<!-- BLOCK: Markup -->
<AriadneView>
  <!-- SECTION: Workspace -->
  <section class="config-section">
    <h3>Workspace</h3>

    <TextField variant="reference" label="Workspace Path" value={workspacePath} />
  </section>
</AriadneView>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Config Section */
  .config-section {
    display: flex;
    flex-direction: column;

    gap: var(--spacing-16);
  }

  .config-section h3 {
    margin: 0;

    color: var(--color-text);

    border-bottom: 1px solid var(--color-border);

    color: var(--color-text);

    font-size: var(--font-size-16);
    font-weight: var(--font-weight-semibold);
  }
</style>
