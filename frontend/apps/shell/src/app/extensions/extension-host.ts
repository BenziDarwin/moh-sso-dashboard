import type { ComponentType, ReactNode } from "react";
import * as microfrontend from "@moh-sso/microfrontend";

/** The Admin Overview's widget slot (docs/portal-extension-system.md). */
export const ADMIN_HOME_WIDGETS = "admin.home.widgets";

/**
 * Modules whose `extensions` export contributes to the portal's slots. They load
 * through the import map at run time, so the shell does not bundle them, and a
 * deployment whose pinned packages predate extensions simply shows none.
 */
const EXTENSION_MODULES = ["@moh-sso/report-scheduler/extensions"];

type ExtensionDefinition = { id: string };

type ExtensionRegistry = {
  registerSlot(definition: { name: string; owner: string; description?: string }): boolean;
  registerExtension(definition: ExtensionDefinition): boolean;
  getSlot(name: string): unknown;
  getExtension(id: string): unknown;
};

export type ExtensionAccess = {
  hasAllPermissions(permissions: readonly string[]): boolean;
  hasAnyPermission(permissions: readonly string[]): boolean;
  hasSystem(system: string): boolean;
  hasSystemRole(system: string, role: string): boolean;
  isFeatureEnabled?(flag: string): boolean;
};

export type ExtensionConfigurationLayer = {
  source: string;
  slots: Record<string, unknown>;
};

export type ExtensionSlotComponent = ComponentType<{
  name: string;
  label: string;
  access: ExtensionAccess;
  configuration?: readonly ExtensionConfigurationLayer[];
  services?: { navigate?: (to: string) => void; apiBaseUrl?: string };
  fallback?: ReactNode;
  className?: string;
}>;

export type ExtensionHost = {
  ExtensionSlot: ExtensionSlotComponent;
};

type ExtensionApi = {
  ExtensionSlot?: ExtensionSlotComponent;
  getExtensionRegistry?: () => ExtensionRegistry;
};

// The shell builds against the production-pinned @moh-sso/microfrontend, which may
// predate the extension API: look it up instead of importing it by name.
const api = microfrontend as unknown as ExtensionApi;

function runtimeImport(specifier: string): Promise<{ extensions?: unknown }> {
  // The Vite dev server has no import map; /@id/ resolves the module through its aliases.
  const url = import.meta.env.DEV ? `/@id/${specifier}` : specifier;
  const load = new Function("specifier", "return import(specifier)") as (
    specifier: string,
  ) => Promise<{ extensions?: unknown }>;
  return load(url);
}

async function registerModule(registry: ExtensionRegistry, specifier: string) {
  try {
    const { extensions } = await runtimeImport(specifier);
    if (!Array.isArray(extensions)) return;
    for (const definition of extensions as ExtensionDefinition[]) {
      if (!registry.getExtension(definition.id)) registry.registerExtension(definition);
    }
  } catch (error) {
    // One contributor that cannot load must not take the others, or the page, down.
    console.warn(`[extensions] ${specifier} could not be loaded`, error);
  }
}

let hostPromise: Promise<ExtensionHost | null> | null = null;

/**
 * Registers the shell's slots and the contributed extensions once per page, and
 * resolves to the slot component, or null when this build has no extension API.
 */
export function loadExtensionHost(): Promise<ExtensionHost | null> {
  hostPromise ??= (async () => {
    const { ExtensionSlot, getExtensionRegistry } = api;
    if (!ExtensionSlot || !getExtensionRegistry) return null;
    const registry = getExtensionRegistry();
    if (!registry.getSlot(ADMIN_HOME_WIDGETS)) {
      registry.registerSlot({
        name: ADMIN_HOME_WIDGETS,
        owner: "@moh-sso/shell",
        description: "Read-only summary widgets on the Admin Overview.",
      });
    }
    await Promise.all(EXTENSION_MODULES.map((specifier) => registerModule(registry, specifier)));
    return { ExtensionSlot };
  })();
  return hostPromise;
}
