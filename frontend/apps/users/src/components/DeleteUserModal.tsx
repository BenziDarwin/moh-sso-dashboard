import { useState } from "react";
import { InlineNotification, Modal, TextInput } from "@carbon/react";

import { useDeleteUserMutation } from "../api";
import type { User } from "../types";
import { getApiErrorMessage } from "./api-error";
import "./user-components.scss";

type DeleteUserModalProps = {
  user: User | null;
  onClose: () => void;
  onDeleted: (user: User) => void;
};

/** Deletes a Keycloak user after the administrator types the username. */
export function DeleteUserModal({ user, onClose, onDeleted }: DeleteUserModalProps) {
  const [deleteUser, { isLoading }] = useDeleteUserMutation();
  const [confirmation, setConfirmation] = useState("");
  const [error, setError] = useState<string | null>(null);

  const ready = Boolean(user) && confirmation.trim() === user?.username && !isLoading;

  const close = () => {
    if (isLoading) return;
    setConfirmation("");
    setError(null);
    onClose();
  };

  const submit = async () => {
    if (!user || !ready) return;
    try {
      setError(null);
      await deleteUser(user.id).unwrap();
      setConfirmation("");
      onDeleted(user);
    } catch (failure) {
      setError(getApiErrorMessage(failure, "The user could not be deleted."));
    }
  };

  return (
    <Modal
      open={Boolean(user)}
      danger
      modalHeading={user ? `Delete ${user.username}?` : ""}
      modalLabel="Delete user"
      primaryButtonText={isLoading ? "Deleting…" : "Delete user"}
      secondaryButtonText="Cancel"
      primaryButtonDisabled={!ready}
      onRequestClose={close}
      onRequestSubmit={() => void submit()}
      preventCloseOnClickOutside
    >
      {user && (
        <div className="user-confirm-dialog">
          <p>
            This deletes <strong>{user.username}</strong>
            {user.email ? ` (${user.email})` : ""} from Keycloak with their roles, group memberships
            and sessions. They can no longer sign in to any application. This cannot be undone; to
            keep their history, disable the account instead.
          </p>
          <TextInput
            id="user-delete-confirm"
            labelText={`Type ${user.username} to confirm`}
            value={confirmation}
            autoComplete="off"
            disabled={isLoading}
            onChange={(event) => setConfirmation(event.target.value)}
          />
          {error && (
            <InlineNotification
              kind="error"
              lowContrast
              title="Not deleted"
              subtitle={error}
              onCloseButtonClick={() => setError(null)}
            />
          )}
        </div>
      )}
    </Modal>
  );
}
