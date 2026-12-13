import type { EventBus, HostAuthState, HostHealthContext, MountParcel } from "@moh-sso/extensions";

export type { AppEvent, EventBus, MountParcel, SingleSpaParcel } from "@moh-sso/extensions";

/** A page or a labelled group of pages in the portal's side panel. */
export type HostNavigationItem = {
  id: string;
  label: string;
  /** Under the module's `basename`; omitted for a group. */
  path?: string;
  /** A folder's pages and folders; folders nest up to four levels deep. */
  children?: HostNavigationItem[];
};

/**
 * Sets the module's pages in the portal's side panel, for menus that depend on
 * who is signed in to the module. The manifest's `navigation` is shown until the
 * module calls `set`, and again after `clear`. The shell drops items whose path is
 * outside `basename`.
 */
export type HostNavigation = {
  set: (items: readonly HostNavigationItem[]) => void;
  clear: () => void;
};

export type MicrofrontendRuntimeProps = {
  basename: string;
  /** Set in orchestrated mode; extension slots inside the app mount through it. */
  mountParcel?: MountParcel;
  auth?: HostAuthState;
  apiBaseUrl?: string;
  eventBus?: EventBus;
  healthContext?: HostHealthContext;
  /** Passed to hosted (manifest) applications: their side panel pages. */
  navigation?: HostNavigation;
  /**
   * Public runtime settings from a hosted application's manifest
   * (`spec.launch.config`). Values are strings; never secrets. The shell also
   * passes each entry as a top-level prop, as single-spa does with customProps,
   * unless it names one of the props above.
   */
  config?: Readonly<Record<string, string>>;
};

export type MicrofrontendMountProps = MicrofrontendRuntimeProps & {
  domElement: HTMLElement;
};

declare global {
  interface Window {
    __MOH_SSO_AUTH__?: MicrofrontendRuntimeProps["auth"];
    __MOH_SSO_HEALTH_CONTEXT__?: MicrofrontendRuntimeProps["healthContext"];
  }
}
