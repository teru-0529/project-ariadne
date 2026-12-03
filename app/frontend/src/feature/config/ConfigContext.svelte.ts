import type { WorkspaceConfiguration } from "../../lib/model/workspaceConfiguration";
import { WorkspaceConfigurationStore } from "../../lib/store/workspaceConfigurationStore";

// SECTION: Types

export type ConfigScreen = {
  page: "CONFIG";
};

type ConfigStores = {
  workspaceConfiguration: WorkspaceConfigurationStore;
};

type ConfigState = {
  screen: ConfigScreen;
  stores: ConfigStores;
};

// SECTION: Context

// TYPE:
export class ConfigContext {
  private active = $state.raw<ConfigState | null>(null);
  private prepared: ConfigState | null = null;

  // FUNCTION: Public Method
  async prepare(request: ConfigScreen): Promise<void> {
    this.prepared = null;

    const workspaceConfiguration = await WorkspaceConfigurationStore.create();

    this.prepared = {
      screen: request,
      stores: {
        workspaceConfiguration,
      },
    };
  }

  // FUNCTION: Public Method
  commit(): void {
    if (this.prepared === null) {
      throw new Error("Screen is not prepared.");
    }

    this.active = this.prepared;
    this.prepared = null;
  }

  // FUNCTION: Public Method
  getScreen(): ConfigScreen | null {
    return this.active?.screen ?? null;
  }

  // FUNCTION: Public Method
  getData(key: "workspaceConfiguration"): WorkspaceConfiguration {
    const store = this.active?.stores[key];

    if (store === undefined) {
      throw new Error(`Store is not available: ${key}`);
    }

    return store.getData();
  }
}
