export type AppEvent = {
  type: string;
  source: string;
  payload?: unknown;
};

export type EventBus = {
  publish: (event: AppEvent) => void;
  subscribe: (type: string, handler: (event: AppEvent) => void) => () => void;
};

/** A parcel mounted by single-spa's mountParcel. */
export type SingleSpaParcel = {
  mountPromise: Promise<unknown>;
  unmount: () => Promise<unknown>;
  update?: (props: Record<string, unknown>) => Promise<unknown>;
};

/**
 * single-spa's application-bound mountParcel. In orchestrated mode single-spa
 * passes it to every application, and the parcels it mounts are unmounted with
 * that application.
 */
export type MountParcel = (
  config: object,
  props: Record<string, unknown> & { domElement: HTMLElement },
) => SingleSpaParcel;

export type MicrofrontendRuntimeProps = {
  basename: string;
  /** Set in orchestrated mode; extension slots inside the app mount through it. */
  mountParcel?: MountParcel;
  auth?: {
    isAuthenticated: boolean;
    user?: unknown;
  };
  apiBaseUrl?: string;
  eventBus?: EventBus;
  healthContext?: {
    activeContext?: {
      id: string;
      code: string;
      name: string;
      contextType: string;
    };
    contexts: Array<{
      id: string;
      code: string;
      name: string;
      contextType: string;
      scopeMode: string;
      assignmentType: string;
    }>;
    selectContext?: (contextId: string) => Promise<void>;
  };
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
