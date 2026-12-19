<!-- BLOCK: Script -->
<script lang="ts">
  import { Wrench } from "@lucide/svelte";
  import type { Snippet } from "svelte";

  import type { ApplicationInfo } from "../../lib/model/applicationInfo";
  import AriadneManualIcon from "../common/AriadneManualIcon.svelte";
  import AriadnePopup from "../common/AriadnePopup.svelte";
  import AriadnePrimaryNavigation from "../common/AriadnePrimaryNavigation.svelte";
  import AriadneToast, { type ToastType } from "../common/AriadneToast.svelte";

  // SECTION: Props
  interface Props {
    children: Snippet;
    applicationInfo: ApplicationInfo;
    isReady: boolean;
    navigationItems: readonly { id: string; label: string }[];
    currentFeature: string;
    onFeatureSelect: (id: string) => void;
  }

  let { children, applicationInfo, isReady, navigationItems, currentFeature, onFeatureSelect }: Props = $props();

  // SECTION: Application Information
  let isDev = $derived(applicationInfo.isDev());
  let version = $derived(applicationInfo.getVersion());
  let copyright = $derived(applicationInfo.getCopyright());

  // SECTION: Notification
  type ToastState = {
    type: ToastType;
    message: string;
  };

  let toast: ToastState | null = $state(null);

  // FUNCTION: Notify error
  export function notifyError(message: string): void {
    toast = {
      type: "error",
      message,
    };
  }

  // FUNCTION: Notify success
  export function notifySuccess(message: string): void {
    toast = {
      type: "success",
      message,
    };
  }

  // FUNCTION: Dismiss toast
  function dismissToast(): void {
    toast = null;
  }
</script>

<!-- BLOCK: Markup -->
<div class="ariadne-shell">
  <!-- SECTION: Header -->
  <header>
    <div class="brand">
      <div class="brand-accent">
        <div class="brand-bar"></div>
      </div>

      <div class="brand-title">
        <h1>PROJECT ARIADNE</h1>
        <AriadneManualIcon pageId="shell" />
      </div>
    </div>

    {#if isReady}
      <AriadnePrimaryNavigation items={navigationItems} current={currentFeature} onSelect={onFeatureSelect} />
    {/if}
  </header>

  <!-- SECTION: Feature Area -->
  <main>
    {@render children()}
  </main>

  <!-- SECTION: Footer -->
  <footer>
    <div class="copyright">{copyright}</div>

    <div class="version">
      {#if isDev}
        <span class="dev-badge">
          <Wrench size={10} />
          DEV
        </span>
      {/if}

      {#if isReady}
        <AriadnePopup>
          {#snippet trigger(togglePopup)}
            <button type="button" class="version-badge" onclick={togglePopup}>v{version.appVersion}</button>
          {/snippet}

          {#snippet content()}
            <div class="version-information">
              <h2>Version Information</h2>

              <dl>
                <dt>App Version</dt>
                <dd>{version.appVersion}</dd>

                <dt>Release Date</dt>
                <dd>{version.releaseDate}</dd>

                <dt>Schema Version</dt>
                <dd>{version.schemaVersion}</dd>
              </dl>
            </div>
          {/snippet}
        </AriadnePopup>
      {:else}
        <span class="version-badge">v{version.appVersion}</span>
      {/if}
    </div>
  </footer>

  <!-- SECTION: Notification -->
  {#if toast !== null}
    {#key toast}
      <AriadneToast type={toast.type} message={toast.message} onDismiss={dismissToast} />
    {/key}
  {/if}
</div>

<!-- BLOCK: Style -->
<style>
  /* SECTION: Shell Layout */
  .ariadne-shell {
    width: 100%;
    height: 100%;

    display: grid;
    grid-template-rows: 48px minmax(0, 1fr) 24px;

    overflow: hidden;
  }

  /* SECTION: Header */
  header {
    min-width: 0;

    display: flex;
    align-items: stretch;
    justify-content: space-between;

    padding-right: var(--spacing-16);

    background: var(--color-background);
    border-bottom: 1px solid var(--color-border);

    overflow: hidden;
  }

  .brand {
    display: flex;
    align-items: stretch;

    flex-shrink: 0;
  }

  .brand-accent {
    position: relative;

    width: 36px;

    background: var(--color-accent-light);
  }

  .brand-bar {
    position: absolute;

    top: 0;
    right: 0;
    bottom: 0;

    width: 12px;

    background: var(--color-accent);
  }

  .brand-bar::after {
    position: absolute;

    bottom: 4px;
    left: 100%;

    width: 280px;
    height: 3px;

    content: "";
    background: linear-gradient(to right, var(--color-accent) 0%, var(--color-accent) 55%, transparent 100%);
  }

  .brand-title {
    display: flex;
    align-items: center;
    gap: var(--spacing-8);

    margin-left: var(--spacing-12);
  }

  .brand-title h1 {
    margin: 0;

    font-size: var(--font-size-20);
    font-weight: var(--font-weight-semibold);
    letter-spacing: 0.02em;
    white-space: nowrap;
  }

  /* SECTION: Feature Area */
  main {
    min-width: 0;
    min-height: 0;

    overflow: hidden;
  }

  /* SECTION: Footer */
  footer {
    min-width: 0;

    display: grid;
    grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
    align-items: center;

    padding: 0 var(--spacing-12);

    color: var(--color-text-inverse);
    background: var(--color-footer);

    font-size: var(--font-size-10);
  }

  .copyright {
    grid-column: 2;

    white-space: nowrap;
  }

  .version {
    grid-column: 3;
    justify-self: end;

    display: flex;
    align-items: center;
    gap: var(--spacing-8);
  }

  /* SECTION: Dev Badge */
  .dev-badge {
    height: 16px;

    display: inline-flex;
    align-items: center;
    gap: 4px;

    padding: 0 var(--spacing-8) 0 6px;

    color: var(--color-footer);
    background: #fbbf24;
    border-radius: 3px;

    font-size: var(--font-size-10);
    font-weight: var(--font-weight-medium);
  }

  /* SECTION: App Version Badge */
  .version-badge {
    height: 16px;

    display: inline-flex;
    align-items: center;

    padding: 0 var(--spacing-8);

    color: var(--color-text-inverse);
    background: rgb(255 255 255 / 12%);
    border: none;
    border-radius: 3px;

    font-size: var(--font-size-10);
    font-weight: var(--font-weight-medium);
  }

  button.version-badge {
    cursor: pointer;
  }

  button.version-badge:hover {
    background: rgb(255 255 255 / 20%);
  }

  button.version-badge:focus-visible {
    outline: 2px solid #4875c4;
    outline-offset: -1px;
  }

  /* SECTION: Version Information */
  .version-information {
    width: 180px;
  }

  .version-information h2 {
    margin: 0 0 var(--spacing-12);
    padding-bottom: var(--spacing-8);

    border-bottom: 1px solid var(--color-border);

    font-size: var(--font-size-14);
    font-weight: var(--font-weight-semibold);
  }

  .version-information dl {
    display: grid;
    grid-template-columns: 1fr auto;

    gap: var(--spacing-8) var(--spacing-16);

    margin: 0;

    font-size: var(--font-size-12);
  }

  .version-information dt {
    color: var(--color-text-muted);
  }

  .version-information dd {
    margin: 0;

    color: var(--color-text);

    font-weight: var(--font-weight-medium);
    text-align: right;
  }
</style>
