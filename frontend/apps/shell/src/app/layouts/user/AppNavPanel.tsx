import { type CSSProperties, type MouseEvent, useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";

import type { SystemNavigationItem } from "@moh-sso/types";

import { type RailApp, isActiveRailPath } from "./railApps";

type AppNavPanelProps = {
  /** The application that owns the current page. */
  app: RailApp;
  pathname: string;
  hrefPrefix: string;
  onNavigate?: () => void;
};

/** Whether the panel has pages to show for an application: a portal application with pages. */
export function hasPanelPages(app: RailApp): boolean {
  return app.launchMode === "internal" && app.navigation.length > 0;
}

/** The folders that lead to the current page, outermost first. */
function foldersToCurrent(items: SystemNavigationItem[], pathname: string): string[] {
  for (const item of items) {
    if (item.children?.length) {
      const below = foldersToCurrent(item.children, pathname);
      if (below.length > 0 || item.children.some((child) => isCurrent(child, pathname)))
        return [item.id, ...below];
    }
  }
  return [];
}

function isCurrent(item: SystemNavigationItem, pathname: string): boolean {
  return (
    !item.children?.length && Boolean(item.path) && isActiveRailPath(pathname, item.path ?? "")
  );
}

const FolderIcon = ({ open }: { open: boolean }) => (
  <svg
    className="app-nav-tree__icon app-nav-tree__icon--folder"
    viewBox="0 0 20 20"
    aria-hidden="true"
  >
    {open ? (
      <path d="M2.5 5.5V15.5h12.2l2.8-6.5H6.2L3.8 15M2.5 5.5V4.5h5l1.5 1.5h6v3" />
    ) : (
      <path d="M2.5 4.5h5l1.5 1.5h8.5v9.5h-15z" />
    )}
  </svg>
);

const PageIcon = () => (
  <svg
    className="app-nav-tree__icon app-nav-tree__icon--page"
    viewBox="0 0 20 20"
    aria-hidden="true"
  >
    <path d="M5 2.5h7l3.5 3.5v11.5H5zM12 2.5V6h3.5M7.5 9.5h5M7.5 12h5M7.5 14.5h5" />
  </svg>
);

/**
 * The open application's pages beside the rail, as a tree under the
 * application's name: groups are folders with a +/− toggle, pages are leaves,
 * and dotted guides join each item to its folder. Top-level folders and the
 * folders that lead to the current page start open. Other applications stay in the rail.
 */
export function AppNavPanel({ app, pathname, hrefPrefix, onNavigate }: AppNavPanelProps) {
  const navigate = useNavigate();
  const withPrefix = (path: string) => `${hrefPrefix.replace(/\/$/, "")}${path}`;

  // A folder is open when it is at the top level or leads to the current page,
  // unless the person has opened or closed it. Defaults follow the navigation, so
  // a menu a hosted module sets after the panel first draws opens the same way.
  const [toggled, setToggled] = useState<ReadonlyMap<string, boolean>>(() => new Map());
  const onPath = useMemo(
    () => new Set(foldersToCurrent(app.navigation, pathname)),
    [app.navigation, pathname],
  );
  // Moving to a page inside a folder the person closed opens it again.
  useEffect(() => {
    setToggled((current) => {
      if (![...onPath].some((id) => current.get(id) === false)) return current;
      const next = new Map(current);
      for (const id of onPath) next.delete(id);
      return next;
    });
  }, [onPath]);

  const isOpen = (id: string, depth: number) => toggled.get(id) ?? (depth === 0 || onPath.has(id));
  const toggle = (id: string, depth: number) =>
    setToggled((current) => new Map(current).set(id, !isOpen(id, depth)));

  const go = (event: MouseEvent<HTMLAnchorElement>, path: string) => {
    if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    if (pathname !== path) navigate(path);
    onNavigate?.();
  };

  const renderItems = (items: SystemNavigationItem[], depth: number) =>
    items.map((item) => {
      const style = { "--depth": depth } as CSSProperties;
      if (item.children?.length) {
        const expanded = isOpen(item.id, depth);
        return (
          <li key={item.id} className="app-nav-tree__item" style={style}>
            <button
              type="button"
              className="app-nav-tree__row app-nav-tree__folder"
              aria-expanded={expanded}
              onClick={() => toggle(item.id, depth)}
            >
              <span className="app-nav-tree__toggle" aria-hidden="true" />
              <FolderIcon open={expanded} />
              <span className="app-nav-tree__label">{item.label}</span>
            </button>
            {expanded ? (
              <ul className="app-nav-tree__children">{renderItems(item.children, depth + 1)}</ul>
            ) : null}
          </li>
        );
      }
      const path = item.path ?? "";
      const current = isActiveRailPath(pathname, path);
      return (
        <li key={item.id} className="app-nav-tree__item" style={style}>
          <a
            className={`app-nav-tree__row app-nav-tree__page${current ? " app-nav-tree__page--current" : ""}`}
            href={withPrefix(path)}
            aria-current={current ? "page" : undefined}
            onClick={(event) => go(event, path)}
          >
            <span className="app-nav-tree__connector" aria-hidden="true" />
            <PageIcon />
            <span className="app-nav-tree__label">{item.label}</span>
          </a>
        </li>
      );
    });

  return (
    <nav className="app-nav-panel" aria-label="Application navigation">
      <div className="app-nav-panel__header">
        <span className="app-nav-panel__kicker">Application</span>
        <span className="app-nav-panel__title">{app.name}</span>
      </div>
      <ul className="app-nav-panel__list app-nav-tree">{renderItems(app.navigation, 0)}</ul>
    </nav>
  );
}
