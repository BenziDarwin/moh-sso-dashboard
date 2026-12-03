import { createContext, useContext } from "react";

import type { MountParcel } from "../props";

/** What an application tells the extension slots rendered inside it. */
export type ExtensionHostContextValue = {
  /** single-spa's mountParcel in orchestrated mode; undefined in hybrid mode. */
  mountParcel?: MountParcel;
};

export const ExtensionHostContext = createContext<ExtensionHostContextValue>({});

/**
 * The enclosing application's mountParcel, if single-spa orchestrates it.
 * createReactMicrofrontendLifecycle provides it from the application's props.
 */
export function useMountParcel() {
  return useContext(ExtensionHostContext).mountParcel;
}
