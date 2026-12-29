import type { AriadneContext } from "../../lib/model/ariadneContext";
import type { Service } from "../../lib/model/service";
import { AriadneContextStore } from "../../lib/store/ariadneContextStore";
import { ServiceStore } from "../../lib/store/serviceStore";

// SECTION: Types

export const ConfigPageId = {
  Welcome: "WELCOME",
  Config: "CONFIG",
} as const;

export type ConfigPageId = (typeof ConfigPageId)[keyof typeof ConfigPageId];

export type ConfigScreen = { page: typeof ConfigPageId.Welcome } | { page: typeof ConfigPageId.Config };

type ConfigStores = {
  ariadneContext?: AriadneContextStore;
  services?: ServiceStore;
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
        stores.ariadneContext = await AriadneContextStore.create();
        stores.services = await ServiceStore.create();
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
  getData(key: "ariadneContext"): AriadneContext;
  getData(key: "services"): Service[];
  getData(key: keyof ConfigStores): AriadneContext | Service[] {
    const store = this.active.stores[key];

    if (store === undefined) {
      throw new Error(`Store is not available: ${key}`);
    }

    return store.getData();
  }
}
