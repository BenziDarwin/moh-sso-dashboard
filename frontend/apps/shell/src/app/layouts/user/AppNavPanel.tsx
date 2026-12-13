import type { MouseEvent } from "react";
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

/**
 * The open application's pages beside the rail, under its name. Other
 * applications stay in the rail. Items with sub-pages render as a labelled group.
 */
export function AppNavPanel({ app, pathname, hrefPrefix, onNavigate }: AppNavPanelProps) {
  const navigate = useNavigate();
  const withPrefix = (path: string) => `${hrefPrefix.replace(/\/$/, "")}${path}`;

  const go = (event: MouseEvent<HTMLAnchorElement>, path: string) => {
    if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    if (pathname !== path) navigate(path);
    onNavigate?.();
  };

  // `indent` is in rem; `level` counts groups above the items.
  const renderItems = (items: SystemNavigationItem[], indent: number, level: number) =>
    items.map((item) => {
      if (item.children?.length) {
        return (
          <li key={item.id} className="app-nav-panel__group">
            <span
              className="app-nav-panel__group-label"
              style={{ paddingLeft: `${indent + 1}rem` }}
            >
              {item.label}
            </span>
            {/* A top-level group's pages line up with its label; deeper ones indent. */}
            <ul>{renderItems(item.children, level === 0 ? indent : indent + 0.75, level + 1)}</ul>
          </li>
        );
      }
      const path = item.path ?? "";
      const current = isActiveRailPath(pathname, path);
      return (
        <li key={item.id}>
          <a
            className={`app-nav-panel__link${current ? " app-nav-panel__link--active" : ""}`}
            href={withPrefix(path)}
            aria-current={current ? "page" : undefined}
            style={{ paddingLeft: `${indent + 1}rem` }}
            onClick={(event) => go(event, path)}
          >
            {item.label}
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
      <ul className="app-nav-panel__list">{renderItems(app.navigation, 0, 0)}</ul>
    </nav>
  );
}
