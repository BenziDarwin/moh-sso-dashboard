type ShellRuntimeConfig = {
  singleSpaOrchestration?: boolean;
  microfrontendMode?: "local" | "remote";
  microfrontendMountMode?: "hybrid" | "orchestrated";
  /** Shows extension slots, such as the Admin Overview widgets. Off by default. */
  dashboardExtensions?: boolean;
  /** Deployment configuration for extension slots, keyed by slot name. */
  extensionSlots?: Record<string, unknown>;
};

const DEFAULT_DEV_CONFIG: Required<ShellRuntimeConfig> = {
  singleSpaOrchestration: false,
  microfrontendMode: "local",
  microfrontendMountMode: "hybrid",
  dashboardExtensions: false,
  extensionSlots: {},
};

const runtimeConfig = (
  window as Window & {
    __APP_CONFIG__?: ShellRuntimeConfig;
  }
).__APP_CONFIG__;

const isLocalDevelopmentHost =
  window.location.hostname === "localhost" ||
  window.location.hostname === "127.0.0.1" ||
  window.location.hostname === "::1";

export const APP_CONFIG: Required<ShellRuntimeConfig> = isLocalDevelopmentHost
  ? {
      ...DEFAULT_DEV_CONFIG,
      ...runtimeConfig,
      singleSpaOrchestration: false,
      microfrontendMode: "local",
      microfrontendMountMode: "hybrid",
    }
  : {
      ...DEFAULT_DEV_CONFIG,
      ...runtimeConfig,
    };
