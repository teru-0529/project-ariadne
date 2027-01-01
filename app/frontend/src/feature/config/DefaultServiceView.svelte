<!-- BLOCK: Script -->
<script lang="ts">
  import TriangleAlert from "@lucide/svelte/icons/triangle-alert";

  import AriadneSelect from "../../component/common/AriadneSelect.svelte";
  import type { Service } from "../../lib/model/service";

  // SECTION: Props
  type Props = {
    defaultServiceID: string;
    services: Service[];
    onSetDefaultService: (serviceID: string) => void;
  };

  let { defaultServiceID, services, onSetDefaultService }: Props = $props();

  // SECTION: Default Service
  const isDefaultServiceInvalid = $derived(
    defaultServiceID !== "" && !services.some((service) => service.id === defaultServiceID),
  );
</script>

<!-- BLOCK: Markup -->
<p>DB・API画面を開いたときに初期選択するサービスを設定します。</p>

<div class="default-service-select">
  <AriadneSelect
    value={defaultServiceID}
    options={[
      { value: "", label: "未設定" },
      ...(isDefaultServiceInvalid
        ? [
            {
              value: defaultServiceID,
              label: `無効なサービス (${defaultServiceID})`,
            },
          ]
        : []),
      ...services.map((service) => ({
        value: service.id,
        label: `${service.name} (${service.id})`,
      })),
    ]}
    onChange={onSetDefaultService}
  />
</div>

{#if isDefaultServiceInvalid}
  <p class="default-service-warning">
    <TriangleAlert size="1em" />
    設定されているサービスが存在しません。
  </p>
{/if}

<p>未設定または無効の場合、サービス一覧の先頭のサービスが選択されます。</p>

<!-- BLOCK: Style -->
<style>
  p {
    margin: 0;

    color: var(--color-text-muted);

    font-size: var(--font-size-10);
  }

  /* SECTION: Default Service */
  .default-service-select {
    width: 350px;
  }

  .default-service-warning {
    display: flex;
    align-items: center;
    gap: var(--spacing-4);

    color: var(--color-warning);
  }
</style>
