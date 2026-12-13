import { OverflowMenu, OverflowMenuItem } from "@carbon/react";
import type { MouseEvent } from "react";

import type { Client } from "@moh-sso/framework";

type Props = {
  client: Client;
  onEdit: () => void;
  onToggleStatus: () => void;
  /** Shown only to administrators who may delete clients. */
  onDelete?: () => void;
  onViewSessions?: () => void;
  /** Offered for confidential clients, to administrators with clients:write. */
  onRotateSecret?: () => void;
};

export function ClientActionsMenu({
  client,
  onEdit,
  onToggleStatus,
  onViewSessions,
  onRotateSecret,
  onDelete,
}: Props) {
  const handleEdit = (event: MouseEvent<HTMLElement>) => {
    event.stopPropagation();
    onEdit();
  };

  const handleToggleStatus = (event: MouseEvent<HTMLElement>) => {
    event.stopPropagation();
    onToggleStatus();
  };

  return (
    <OverflowMenu
      size="sm"
      flipped
      onClick={(event) => {
        event.stopPropagation();
      }}
    >
      <OverflowMenuItem itemText="Edit client" hasDivider onClick={handleEdit} />

      {onViewSessions && (
        <OverflowMenuItem
          itemText="Sessions"
          onClick={(event: MouseEvent<HTMLElement>) => {
            event.stopPropagation();
            onViewSessions();
          }}
        />
      )}

      <OverflowMenuItem
        itemText={client.enabled ? "Disable client" : "Enable client"}
        isDelete={client.enabled}
        onClick={handleToggleStatus}
      />

      {onRotateSecret && !client.publicClient && (
        <OverflowMenuItem
          itemText="Rotate secret"
          hasDivider
          onClick={(event: MouseEvent<HTMLElement>) => {
            event.stopPropagation();
            onRotateSecret();
          }}
        />
      )}

      {onDelete && (
        <OverflowMenuItem
          itemText="Delete client"
          hasDivider
          isDelete
          onClick={(event: MouseEvent<HTMLElement>) => {
            event.stopPropagation();
            onDelete();
          }}
        />
      )}
    </OverflowMenu>
  );
}
