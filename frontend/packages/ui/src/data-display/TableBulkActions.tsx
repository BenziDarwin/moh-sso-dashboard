import { InlineLoading, InlineNotification, TableBatchActions, TableToolbar } from "@carbon/react";
import type { ReactNode } from "react";

import "./TableBulkActions.scss";

type TableBulkActionsProps = {
  /** Number of rows currently selected. The bar is hidden when this is 0. */
  totalSelected: number;
  /** Clears the selection. Pass `getBatchActionProps().onCancel` from Carbon's DataTable. */
  onCancel: () => void;
  /** Accessible name for the toolbar, e.g. "User bulk actions". */
  label?: string;
  /** Shows a spinner in the bar while a bulk action runs. */
  busy?: boolean;
  busyLabel?: string;
  /** Optional warning shown under the bar while rows are selected. */
  notice?: string;
  /** `TableBatchAction` buttons from `@carbon/react`. */
  children: ReactNode;
};

/**
 * Standard bulk-action bar for selectable admin tables: "N items selected",
 * the actions, and a Cancel button that clears the selection.
 */
export function TableBulkActions({
  totalSelected,
  onCancel,
  label = "Bulk actions",
  busy = false,
  busyLabel = "Working…",
  notice,
  children,
}: TableBulkActionsProps) {
  if (totalSelected === 0) return null;

  return (
    <div className="moh-table-bulk-actions">
      <TableToolbar aria-label={label}>
        <TableBatchActions shouldShowBatchActions totalSelected={totalSelected} onCancel={onCancel}>
          {busy && (
            <InlineLoading className="moh-table-bulk-actions__busy" description={busyLabel} />
          )}
          {children}
        </TableBatchActions>
      </TableToolbar>
      {notice && (
        <InlineNotification
          className="moh-table-bulk-actions__notice"
          kind="warning"
          lowContrast
          hideCloseButton
          title=""
          subtitle={notice}
        />
      )}
    </div>
  );
}
