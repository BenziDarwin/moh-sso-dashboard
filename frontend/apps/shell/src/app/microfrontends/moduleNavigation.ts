import { useSyncExternalStore } from "react";

import type { SystemNavigationItem } from "@moh-sso/types";

/**
 * Side panel pages a hosted module sets at run time, for menus that depend on
 * who is signed in to it. The manifest's navigation stays the fallback until the
 * module sets its own, and again after it clears it.
 */
export type ModuleNavigationItem = {
  id: string;
  label: string;
  /** Under the module's route; omitted for a group. */
  path?: string;
  /** A folder of pages and further folders, up to four levels of folders. */
  children?: ModuleNavigationItem[];
};

/** What the shell passes a hosted module as `navigation`. */
export type ModuleNavigation = {
  /** Replaces the module's pages in the side panel. Invalid items are dropped. */
  set: (items: readonly ModuleNavigationItem[]) => void;
  /** Goes back to the manifest's navigation. */
  clear: () => void;
};

const MAX_ITEMS = 200;
const MAX_TEXT = 100;
/** Folders nest at most this deep; deeper folders are dropped. */
const MAX_FOLDER_DEPTH = 4;

const menus = new Map<string, SystemNavigationItem[]>();
const listeners = new Set<() => void>();
let snapshot: ReadonlyMap<string, SystemNavigationItem[]> = new Map();

function publish() {
  snapshot = new Map(menus);
  for (const listener of listeners) listener();
}

function text(value: unknown): value is string {
  return typeof value === "string" && value.trim() !== "" && value.length <= MAX_TEXT;
}

function underRoute(path: unknown, route: string): path is string {
  return (
    typeof path === "string" &&
    !path.includes("..") &&
    !/[\s?#]/.test(path) &&
    (path === route || path.startsWith(`${route}/`))
  );
}

/** Keeps the items the panel can show safely: in-route paths, folders up to four levels deep. */
export function sanitizeModuleNavigation(
  items: readonly ModuleNavigationItem[],
  route: string,
): SystemNavigationItem[] {
  let count = 0;
  const visit = (list: unknown, depth: number): SystemNavigationItem[] => {
    if (!Array.isArray(list)) return [];
    const result: SystemNavigationItem[] = [];
    for (const raw of list as ModuleNavigationItem[]) {
      if (count >= MAX_ITEMS || !raw || !text(raw.id) || !text(raw.label)) continue;
      if (Array.isArray(raw.children) && raw.children.length > 0) {
        if (depth >= MAX_FOLDER_DEPTH) continue;
        count += 1;
        const children = visit(raw.children, depth + 1);
        if (children.length > 0) result.push({ id: raw.id, label: raw.label, children });
      } else if (underRoute(raw.path, route)) {
        count += 1;
        result.push({ id: raw.id, label: raw.label, path: raw.path });
      }
    }
    return result;
  };
  return visit(items, 0);
}

/** The `navigation` prop for one hosted module. */
export function moduleNavigationFor(clientId: string, route: string): ModuleNavigation {
  return {
    set(items) {
      const sanitized = sanitizeModuleNavigation(items, route);
      if (sanitized.length === 0) menus.delete(clientId);
      else menus.set(clientId, sanitized);
      publish();
    },
    clear() {
      if (menus.delete(clientId)) publish();
    },
  };
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

/** The menus hosted modules have set, keyed by client ID. */
export function useModuleNavigation(): ReadonlyMap<string, SystemNavigationItem[]> {
  return useSyncExternalStore(subscribe, () => snapshot);
}
