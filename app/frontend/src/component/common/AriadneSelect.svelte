<!-- BLOCK: Script -->
<script lang="ts">
  // SECTION: Props
  type Props = {
    value: string;
    options: { value: string; label: string }[];
    onChange: (value: string) => void;
  };

  let { value, options, onChange }: Props = $props();

  // SECTION: Operations

  // FUNCTION: Handle change
  function handleChange(event: Event & { currentTarget: HTMLSelectElement }): void {
    const selectedValue = event.currentTarget.value;

    // NOTE: Keep the displayed value synchronized with the value provided by the caller.
    event.currentTarget.value = value;

    onChange(selectedValue);
  }
</script>

<!-- BLOCK: Markup -->
<select {value} onchange={handleChange}>
  {#each options as option (option.value)}
    <option value={option.value}>{option.label}</option>
  {/each}
</select>

<!-- BLOCK: Style -->
<style>
  select,
  select::picker(select) {
    appearance: base-select;
  }

  select {
    display: flex;
    align-items: center;
    box-sizing: border-box;

    width: 100%;
    min-width: 0;

    padding: var(--spacing-4) var(--spacing-8);

    color: var(--color-text);
    background: var(--color-surface);

    border: 1px solid var(--color-border);
    border-radius: 4px;

    font-family: inherit;
    font-size: var(--font-size-12);
    line-height: 1.5;
  }

  select:focus {
    outline-color: var(--color-accent);
  }

  select::picker-icon {
    margin-left: auto;
  }

  select::picker(select) {
    margin-block: var(--spacing-4);
    padding: var(--spacing-4);

    color: var(--color-text);
    background: var(--color-surface);

    border: 1px solid var(--color-border);
    border-radius: 4px;

    box-shadow: 0 4px 12px rgb(0 0 0 / 10%);
  }

  option {
    padding: var(--spacing-4) var(--spacing-8);
    border-radius: 4px;
  }

  option + option {
    margin-top: var(--spacing-4);
  }

  option:checked {
    color: var(--color-accent);
    background: var(--color-selected);

    font-weight: var(--font-weight-semibold);
  }

  option:not(:checked):hover {
    background: var(--color-hover);
  }

  option:focus-visible {
    outline: 2px solid var(--color-accent);
    outline-offset: -1px;
  }
</style>
