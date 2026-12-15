import { Stack, TextInput, Button, InlineLoading, Form } from "@carbon/react";
import { useState } from "react";

import { useCreateClientRoleMutation } from "../../api";
import { FormInlineAlert, PanelActions, useToast } from "@moh-sso/framework";

type Props = {
  clientUuid: string;
  onSuccess?: () => void;
  onCancel?: () => void;
  actionsActive?: boolean;
};

export function CreateClientRoleForm({
  clientUuid,
  onSuccess,
  onCancel,
  actionsActive = true,
}: Props) {
  const toast = useToast();
  const formId = `create-client-role-${clientUuid}`;
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  const [description, setDescription] = useState("");

  const [createRole, { isLoading }] = useCreateClientRoleMutation();

  const isValid = Boolean(name.trim());

  const handleSubmit = async () => {
    if (!isValid || isLoading) return;
    setError("");

    try {
      await createRole({
        clientUuid,
        payload: {
          role: name.trim(),
          description: description.trim() || undefined,
        },
      }).unwrap();

      toast.success("Role created", `Role "${name}" added`);
      setName("");
      setDescription("");
      onSuccess?.();
    } catch {
      setError("The role could not be created. Your entries are preserved; try again.");
      toast.error("Failed to create role", `Please try again`);
    }
  };

  return (
    <Form
      id={formId}
      onSubmit={(event) => {
        event.preventDefault();
        void handleSubmit();
      }}
    >
      <Stack gap={3}>
        <TextInput
          id={`role-name-${clientUuid}`}
          disabled={isLoading}
          required
          labelText="Role name"
          helperText="Use a stable name, such as viewer or records:edit."
          value={name}
          onChange={(e) => {
            setName(e.target.value);
          }}
        />

        <TextInput
          id={`role-description-${clientUuid}`}
          disabled={isLoading}
          labelText="Description (optional)"
          value={description}
          onChange={(e) => {
            setDescription(e.target.value);
          }}
        />

        <PanelActions active={actionsActive}>
          {error && <FormInlineAlert title="Unable to add role" subtitle={error} />}
          <div className="moh-panel-actions__buttons">
            {onCancel && (
              <Button type="button" kind="secondary" disabled={isLoading} onClick={onCancel}>
                Cancel
              </Button>
            )}
            <Button kind="primary" type="submit" form={formId} disabled={!isValid || isLoading}>
              {isLoading ? <InlineLoading description="Creating…" /> : "Add role"}
            </Button>
          </div>
        </PanelActions>
      </Stack>
    </Form>
  );
}
