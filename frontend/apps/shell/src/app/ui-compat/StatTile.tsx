/*
 * Shell copy of a @moh-sso/ui helper that is newer than the @moh-sso/ui
 * release pinned for production. The shell is built against the pinned
 * release (see scripts/check-npm-shell.mjs), so it cannot import new
 * exports until the next shared package release is pinned. Once it is,
 * import from "@moh-sso/ui" instead and delete this folder.
 */
import { SkeletonText, Tile } from "@carbon/react";
import type { ReactNode } from "react";
import { Link } from "react-router-dom";

import "./StatTile.scss";

type StatTileProps = {
  label: string;
  /** `null`, `undefined` or `""` renders an em dash, e.g. when the data failed to load. */
  value?: number | string | null;
  /** Short line under the number, e.g. "3 disabled" or "Sent 45 · Failed 0". */
  helperText?: ReactNode;
  loading?: boolean;
  /** Optional route that opens the list behind this number. */
  href?: string;
};

/** One summary number on an admin page. Put several in a `StatTileGroup`. */
export function StatTile({ label, value, helperText, loading = false, href }: StatTileProps) {
  const displayValue =
    value === null || value === undefined || value === ""
      ? "—"
      : typeof value === "number"
        ? value.toLocaleString()
        : value;

  return (
    <Tile className="moh-stat-tile">
      {href ? (
        <Link className="moh-stat-tile__label moh-stat-tile__label--link" to={href}>
          {label}
        </Link>
      ) : (
        <span className="moh-stat-tile__label">{label}</span>
      )}

      {loading ? (
        <SkeletonText heading width="40%" className="moh-stat-tile__skeleton" />
      ) : (
        <div className="moh-stat-tile__value">{displayValue}</div>
      )}

      {!loading && helperText && <div className="moh-stat-tile__helper">{helperText}</div>}
    </Tile>
  );
}

type StatTileGroupProps = {
  /** Accessible name for the group, e.g. "System totals". */
  label: string;
  children: ReactNode;
};

/** Responsive row of `StatTile`s with the same spacing on every page. */
export function StatTileGroup({ label, children }: StatTileGroupProps) {
  return (
    <div className="moh-stat-tile-group" role="group" aria-label={label}>
      {children}
    </div>
  );
}
