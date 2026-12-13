import { useState } from "react";
import { InlineNotification, Modal, TextInput } from "@carbon/react";

import { useDuplicateRbacSystemMutation } from "../../api";
import type { RbacSystem } from "../../types";
import { getApiErrorMessage } from "./workspace-helpers";

type DuplicateSystemModalProps = {
  system: RbacSystem | null;
  onClose: () => void;
  onDuplicated: (clientId: string, displayName: string) => void;
};

/**
 * Registers a copy of an application under a new client ID: its settings,
 * system roles with their permissions, and access roles.
 */
export function DuplicateSystemModal({ system, onClose, onDuplicated }: DuplicateSystemModalProps) {
  const [duplicate, { isLoading }] = useDuplicateRbacSystemMutation();
  const [clientId, setClientId] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [openedFor, setOpenedFor] = useState<string | null>(null);

  // Suggest names each time the dialog opens for an application.
  if (system && openedFor !== system.clientId) {
    setOpenedFor(system.clientId);
    setClientId(`${system.clientId}-copy`);
    setDisplayName(`${system.displayName} (copy)`);
    setError(null);
  }

  const ready =
    Boolean(system) &&
    clientId.trim() !== "" &&
    clientId.trim() !== system?.clientId &&
    displayName.trim() !== "" &&
    !isLoading;

  const close = () => {
    if (isLoading) return;
    setOpenedFor(null);
    onClose();
  };

  const submit = async () => {
    if (!system || !ready) return;
    try {
      setError(null);
      const copy = await duplicate({
        sourceClientId: system.clientId,
        clientId: clientId.trim(),
        displayName: displayName.trim(),
      }).unwrap();
      setOpenedFor(null);
      onDuplicated(copy.clientId, copy.displayName);
    } catch (failure) {
      setError(getApiErrorMessage(failure, "The application could not be duplicated."));
    }
  };

  return (
    <Modal
      open={Boolean(system)}
      modalHeading={system ? `Duplicate ${system.displayName}` : ""}
      primaryButtonText={isLoading ? "Duplicating…" : "Duplicate"}
      secondaryButtonText="Cancel"
      primaryButtonDisabled={!ready}
      onRequestClose={close}
      onRequestSubmit={() => void submit()}
      preventCloseOnClickOutside
    >
      {system && (
        <div className="rbac-confirm">
          <p>
            The copy gets the same settings, system roles with their permissions, and access roles.
            It starts as a registered, disabled application that goes through review like any new
            one. Groups, machine clients, identity sync and the manifest are not copied, and it
            needs its own Keycloak client.
          </p>
          <TextInput
            id="rbac-duplicate-client-id"
            labelText="Client ID of the copy"
            helperText="Letters, digits, '.', '_', ':' or '-'. Usually the Keycloak client ID."
            value={clientId}
            autoComplete="off"
            disabled={isLoading}
            invalid={clientId.trim() === system.clientId}
            invalidText="The copy needs a new client ID."
            onChange={(event) => setClientId(event.target.value)}
          />
          <TextInput
            id="rbac-duplicate-display-name"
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
