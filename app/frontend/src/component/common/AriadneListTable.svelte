<!-- BLOCK: Script -->
<script lang="ts" generics="T">
  import type { Snippet } from "svelte";

  // SECTION: Props
  type Column<T> = {
    key: string;
    header: string;
    cell: Snippet<[T]>;
    width: `${number}px`;
    align?: "left" | "center" | "right";
  };

  // FUTURE: Support row activation and row variants.
  type Props<T> = {
    data: T[];
    getKey: (item: T) => string | number;
    columns: Column<T>[];
  };

  let { data, getKey, columns }: Props<T> = $props();

  // SECTION: Derived State
  let tableWidth = $derived(`${columns.reduce((total, column) => total + Number.parseFloat(column.width), 0)}px`);
</script>

<!-- BLOCK: Markup -->
<div class="list-table">
  <div class="table-count">全 {data.length} 件</div>
  <div class="table-scroll">
    <table style:width={tableWidth}>
      <colgroup>
        {#each columns as column (column.key)}
          <col style:width={column.width} />
        {/each}
      </colgroup>

      <thead>
        <tr>
          {#each columns as column (column.key)}
            <th>{column.header}</th>
          {/each}
        </tr>
      </thead>

      <tbody>
        {#each data as item (getKey(item))}
          <tr>
            {#each columns as column (column.key)}
              <td style:text-align={column.align ?? "left"}>
                {@render column.cell(item)}
              </td>
            {/each}
          </tr>
        {:else}
          <tr>
            <td class="empty-cell" colspan={columns.length}>データがありません</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
</div>

<!-- BLOCK: Style -->
<style>
  .list-table {
    display: flex;
    flex-direction: column;

    width: fit-content;
    max-width: 100%;
    height: fit-content;
    max-height: 100%;

    min-width: 0;
    min-height: 0;
  }

  .table-count {
    flex-shrink: 0;

    margin-bottom: var(--spacing-4);

    color: var(--color-text-muted);
    font-size: var(--font-size-12);
    text-align: right;
  }

  .table-scroll {
    width: fit-content;
    max-width: 100%;

    min-width: 0;
    min-height: 0;
    overflow: auto;
    flex-shrink: 1;
  }

  table {
    table-layout: fixed;
    border-collapse: separate;
    border-spacing: 0;
    border-left: 1px solid #d8dde5;
    border-right: 1px solid #d8dde5;
  }

  th,
  td {
    padding: 4px 10px;
    border-bottom: 1px solid #d8dde5;
    font-size: 12px;
    vertical-align: middle;
  }

  th:not(:last-child),
  td:not(:last-child) {
    border-right: 1px solid #d8dde5;
  }

  th {
    position: sticky;
    top: 0;
    z-index: 1;
    background: #e9edf3;
    text-align: center;

    box-shadow: inset 0 1px 0 #e3e5ea;
  }

  .empty-cell {
    height: 120px;

    color: var(--color-text-muted);
    text-align: center;
  }
</style>
