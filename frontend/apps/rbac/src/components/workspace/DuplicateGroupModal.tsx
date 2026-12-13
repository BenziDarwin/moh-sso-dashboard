import { useState } from "react";
import { InlineNotification, Modal, TextInput } from "@carbon/react";

import { useDuplicateRbacGroupMutation } from "../../api";
import type { RbacGroup } from "../../types";
import { getApiErrorMessage } from "./workspace-helpers";

type DuplicateGroupModalProps = {
  group: RbacGroup | null;
  onClose: () => void;
  onDuplicated: (group: RbacGroup) => void;
};

/** Registers a copy of a group with the same grants and no members. */
export function DuplicateGroupModal({ group, onClose, onDuplicated }: DuplicateGroupModalProps) {
  const [duplicate, { isLoading }] = useDuplicateRbacGroupMutation();
  const [path, setPath] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [openedFor, setOpenedFor] = useState<string | null>(null);

  if (group && openedFor !== group.id) {
    setOpenedFor(group.id);
    setPath(`${group.path}-copy`);
    setDisplayName(`${group.displayName || group.name} (copy)`);
    setError(null);
  }

  const normalizedPath = path.trim().startsWith("/") ? path.trim() : `/${path.trim()}`;
  const samePath = Boolean(group) && normalizedPath === group?.path;
  const ready = Boolean(group) && path.trim().replace(/\//g, "") !== "" && !samePath && !isLoading;

  const close = () => {
    if (isLoading) return;
    setOpenedFor(null);
    onClose();
  };

  const submit = async () => {
    if (!group || !ready) return;
    try {
      setError(null);
      const copy = await duplicate({
        groupId: group.id,
        path: normalizedPath,
        displayName: displayName.trim(),
      }).unwrap();
      setOpenedFor(null);
      onDuplicated(copy);
    } catch (failure) {
      setError(getApiErrorMessage(failure, "The group could not be duplicated."));
    }
  };

  return (
    <Modal
      open={Boolean(group)}
      modalHeading={group ? `Duplicate ${group.displayName || group.name}` : ""}
      primaryButtonText={isLoading ? "Duplicating…" : "Duplicate"}
      secondaryButtonText="Cancel"
      primaryButtonDisabled={!ready}
      onRequestClose={close}
      onRequestSubmit={() => void submit()}
      preventCloseOnClickOutside
    >
      {group && (
        <div className="rbac-confirm">
          <p>
            The copy gets the same realm roles, application roles and direct permissions, and no
            members. Create a Keycloak group at the same path before you add members.
          </p>
          <TextInput
            id="rbac-duplicate-group-path"
            labelText="Path of the copy"
            helperText="For example /district-health-officers or /regions/acholi"
            value={path}
            autoComplete="off"
            disabled={isLoading}
            invalid={samePath}
            invalidText="The copy needs a new path."
            onChange={(event) => setPath(event.target.value)}
          />
          <TextInput
            id="rbac-duplicate-group-name"
            labelText="Display name"
            value={displayName}
            disabled={isLoading}
            onChange={(event) => setDisplayName(event.target.value)}
          />
          {error && (
            <InlineNotification
              kind="error"
              lowContrast
              title="Not duplicated"
              subtitle={error}
              onCloseButtonClick={() => setError(null)}
            />
          )}
        </div>
      )}
    </Modal>
  );
}
