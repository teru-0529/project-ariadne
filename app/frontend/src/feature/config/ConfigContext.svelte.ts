import type { WorkspaceConfiguration } from "../../lib/model/workspaceConfiguration";
import { WorkspaceConfigurationStore } from "../../lib/store/workspaceConfigurationStore";

// SECTION: Types

export const ConfigPageId = {
  Welcome: "WELCOME",
  Config: "CONFIG",
} as const;

export type ConfigPageId = (typeof ConfigPageId)[keyof typeof ConfigPageId];

export type ConfigScreen = { page: typeof ConfigPageId.Welcome } | { page: typeof ConfigPageId.Config };
type ConfigStores = {
  workspaceConfiguration?: WorkspaceConfigurationStore;
};

type ConfigState = {
  screen: ConfigScreen;
  stores: ConfigStores;
};

// SECTION: Context

// TYPE:
export class ConfigContext {
  private active = $state.raw<ConfigState>({
    screen: { page: ConfigPageId.Welcome },
    stores: {},
  });

  private prepared: ConfigState | null = null;

  // FUNCTION: Public Method
  async prepare(request: ConfigScreen): Promise<void> {
    this.prepared = null;

    const stores: ConfigStores = {};

    switch (request.page) {
      case ConfigPageId.Welcome:
        break;

      case ConfigPageId.Config:
        stores.workspaceConfiguration = await WorkspaceConfigurationStore.create();
        break;
    }

    this.prepared = {
      screen: request,
      stores,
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
  getScreen(): ConfigScreen {
    return this.active.screen;
  }

  // FUNCTION: Public Method
  getData(key: "workspaceConfiguration"): WorkspaceConfiguration {
    const store = this.active.stores[key];

    if (store === undefined) {
      throw new Error(`Store is not available: ${key}`);
    }

    return store.getData();
  }
}
