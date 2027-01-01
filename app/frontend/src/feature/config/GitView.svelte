<!-- BLOCK: Script -->
<script lang="ts">
  import CircleAlert from "@lucide/svelte/icons/circle-alert";

  import TextField from "../../component/field/TextField.svelte";
  import type { AriadneContext } from "../../lib/model/ariadneContext";

  // SECTION: Props
  type Props = {
    ariadneContext: AriadneContext;
  };

  let { ariadneContext }: Props = $props();
</script>

<!-- BLOCK: Markup -->
{#if ariadneContext.ariadneStatus === "Managed"}
  {@const repositoryInfo = ariadneContext.getRepositoryInfo()}

  <TextField variant="reference" label="Repository" value={repositoryInfo.repositoryPath} />

  <div class="git-details">
    <TextField
      variant="reference"
      label="Reference"
      value={repositoryInfo.getReference()}
      unavailable={!repositoryInfo.hasReference()}
    />
    <TextField
      variant="reference"
      label="Status"
      value={repositoryInfo.getChangeStatus()}
      unavailable={!repositoryInfo.hasChangeStatus()}
    />
  </div>
{:else if ariadneContext.ariadneStatus === "Unmanaged"}
  <p>設計データはGitで管理されていません。</p>
{:else if ariadneContext.ariadneStatus === "Unknown"}
  <p class="git-message">
    <CircleAlert size="1em" />
    Git管理情報の取得に失敗しました。
  </p>
{/if}

<!-- BLOCK: Style -->
<style>
  p {
    margin: 0;

    color: var(--color-text-muted);

    font-size: var(--font-size-10);
  }

  .git-details {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));

    gap: var(--spacing-16);
  }

  .git-message {
    display: flex;
    align-items: center;

    gap: var(--spacing-4);
  }
</style>
