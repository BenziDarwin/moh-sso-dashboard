import {
  DataTable,
  Table,
  TableBatchAction,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  TableSelectAll,
  TableSelectRow,
} from "@carbon/react";

import { TableBulkActions } from "./TableBulkActions";

export default {
  title: "Data Display/TableBulkActions",
};

const headers = [
  { key: "name", header: "Name" },
  { key: "email", header: "Email" },
];

const rows = [
  { id: "1", name: "Amina Nakato", email: "amina@example.org" },
  { id: "2", name: "Brian Okello", email: "brian@example.org" },
  { id: "3", name: "Grace Atim", email: "grace@example.org" },
];

/** Select rows to show the bar; Cancel clears the selection. */
export const SelectableTable = () => (
  <DataTable rows={rows} headers={headers}>
    {({
      rows,
      headers,
      getHeaderProps,
      getRowProps,
      getSelectionProps,
      getBatchActionProps,
      selectedRows,
    }) => (
      <>
        <TableBulkActions
          label="Example bulk actions"
          totalSelected={selectedRows.length}
          onCancel={getBatchActionProps().onCancel}
          notice={selectedRows.length > 2 ? "Example warning shown under the bar." : undefined}
        >
          <TableBatchAction>Enable</TableBatchAction>
          <TableBatchAction>Disable</TableBatchAction>
        </TableBulkActions>
        <Table>
          <TableHead>
            <TableRow>
              <TableSelectAll {...getSelectionProps()} />
              {headers.map((header) => {
                const { key, ...props } = getHeaderProps({ header });
                return (
                  <TableHeader key={key} {...props}>
                    {header.header}
                  </TableHeader>
                );
              })}
            </TableRow>
          </TableHead>
          <TableBody>
            {rows.map((row) => {
              const { key, ...props } = getRowProps({ row });
              return (
                <TableRow key={key} {...props}>
                  <TableSelectRow {...getSelectionProps({ row })} />
                  {row.cells.map((cell) => (
                    <TableCell key={cell.id}>{cell.value}</TableCell>
                  ))}
                </TableRow>
              );
            })}
          </TableBody>
        </Table>
      </>
    )}
  </DataTable>
);
