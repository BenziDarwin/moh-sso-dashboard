import { OverflowMenu, OverflowMenuItem } from "@carbon/react";
import type { MouseEvent } from "react";

import type { User } from "../types";

/** An action another module adds to the menu (`users.user.actions`). */
export type UserExtensionAction = { instanceId: string; title: string };

type Props = {
  user: User;
  isCurrentUser?: boolean;
  onEdit: () => void;
  onManageRoles: () => void;
  onViewSessions: () => void;
  onToggleStatus: () => void;
  onResetPassword: () => void;
  /** Shown only to administrators who may delete users. */
  onDelete?: () => void;
  /** Sends an account email; offered only to administrators with users:write. */
  onSendEmail?: (kind: "onboarding" | "verification") => void;
  extensionActions?: readonly UserExtensionAction[];
  onExtensionAction?: (instanceId: string) => void;
};

export function UserActionsMenu({
  user,
  isCurrentUser = false,
  onEdit,
  onManageRoles,
  onViewSessions,
  onToggleStatus,
  onResetPassword,
  onDelete,
  onSendEmail,
  extensionActions = [],
  onExtensionAction,
}: Props) {
  const stopRowSelection = (event: MouseEvent) => {
    event.stopPropagation();
  };

  return (
    <OverflowMenu size="sm" flipped onClick={stopRowSelection}>
      <OverflowMenuItem itemText="Edit user" hasDivider onClick={onEdit} />

      <OverflowMenuItem itemText="Manage roles" hasDivider onClick={onManageRoles} />

      <OverflowMenuItem itemText="Sessions" onClick={onViewSessions} />

      <OverflowMenuItem
        itemText={
          isCurrentUser
            ? "Cannot disable your own account"
            : user.isActive
              ? "Disable user"
              : "Enable user"
        }
        disabled={isCurrentUser}
        isDelete={user.isActive}
        onClick={onToggleStatus}
      />

      <OverflowMenuItem itemText="Reset password" hasDivider onClick={onResetPassword} />

      {onSendEmail && user.email && (
        <OverflowMenuItem
          itemText="Resend onboarding email"
          onClick={() => onSendEmail("onboarding")}
        />
      )}
      {onSendEmail && user.email && !user.emailVerified && (
        <OverflowMenuItem
          itemText="Send verification email"
          onClick={() => onSendEmail("verification")}
        />
      )}

      {extensionActions.map((action, index) => (
        <OverflowMenuItem
          key={action.instanceId}
          itemText={action.title}
          hasDivider={index === 0}
          onClick={() => onExtensionAction?.(action.instanceId)}
        />
      ))}

      {/* Destructive, so last. */}
      {onDelete && (
        <OverflowMenuItem
          itemText={isCurrentUser ? "Cannot delete your own account" : "Delete user"}
          hasDivider
          isDelete={!isCurrentUser}
          disabled={isCurrentUser}
          onClick={onDelete}
        />
      )}
    </OverflowMenu>
  );
}
