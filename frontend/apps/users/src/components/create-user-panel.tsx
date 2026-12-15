// components/users/panels/UserFormPanel.tsx
import {
  Stack,
  TextInput,
  Button,
  Checkbox,
  InlineLoading,
  FilterableMultiSelect,
  Form,
  FormGroup,
} from "@carbon/react";
import { useEffect, useMemo, useState } from "react";
import { useSelector } from "react-redux";
import { PanelActions, FormInlineAlert, selectUser, useToast } from "@moh-sso/framework";

import { useCreateUserMutation, useUpdateUserMutation } from "../api";
import { useGetAssignableUserAccessQuery } from "@moh-sso/rbac/api";
import type { User } from "../types";

export type UserFormMode = "create" | "edit";

/**
 * UI form state (NOT API payload)
 */
type UserFormState = {
  username: string;
  email: string;
  firstName: string;
  lastName: string;
  realmRoles: string[];
  enabled: boolean;
  emailVerified: boolean;
};

const createFormState = (initialUser?: User): UserFormState => ({
  username: initialUser?.username ?? "",
  email: initialUser?.email ?? "",
  firstName: initialUser?.firstName ?? "",
  lastName: initialUser?.lastName ?? "",
  realmRoles: initialUser?.realmRoles ?? [],
  enabled: initialUser?.enabled ?? initialUser?.isActive ?? true,
  emailVerified: initialUser?.emailVerified ?? true,
});

type Props = {
  mode: UserFormMode;
  initialUser?: User;
  onSuccess?: () => void;
};

export function UserFormPanel({ mode, initialUser, onSuccess }: Props) {
  const currentUser = useSelector(selectUser);
  const isCurrentUser = mode === "edit" && initialUser?.id === currentUser?.id;
  const toast = useToast();

  const [form, setForm] = useState<UserFormState>(() => createFormState(initialUser));

  const [error, setError] = useState<string | null>(null);

  const [createUser, { isLoading: creating }] = useCreateUserMutation();
  const [updateUser, { isLoading: updating }] = useUpdateUserMutation();
  const { data: assignableAccess, isLoading: loadingAssignableAccess } =
    useGetAssignableUserAccessQuery();

  const formId = `user-details-${initialUser?.id ?? "new"}`;
  const submitting = creating || updating;
  const dirty = JSON.stringify(form) !== JSON.stringify(createFormState(initialUser));

  const realmRoleItems = useMemo(
    () =>
      (assignableAccess?.realmRoles ?? []).map((role) => ({
        id: role.name,
        text: role.displayName || role.name,
      })),
    [assignableAccess?.realmRoles],
  );

  useEffect(() => {
    setForm(createFormState(initialUser));
    setError(null);
  }, [initialUser, mode]);

  /* -----------------------------
   * Helpers
   * ----------------------------- */
  const isValidEmail = (email: string) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email);

  const buildPayload = () => ({
    email: form.email.trim().toLowerCase(),
    firstName: form.firstName.trim(),
    lastName: form.lastName.trim(),
    realmRoles: form.realmRoles,
    enabled: form.enabled,
    emailVerified: form.emailVerified,
  });

  /* -----------------------------
   * Validation
   * ----------------------------- */
  const isValid = useMemo(() => {
    if (!form.username.trim()) return false;
    if (!form.firstName.trim()) return false;
    if (!form.lastName.trim()) return false;
    if (!isValidEmail(form.email)) return false;
    return true;
  }, [form]);

  const handleChange = <K extends keyof UserFormState>(field: K, value: UserFormState[K]) => {
    setError(null);
    setForm((prev) => ({ ...prev, [field]: value }));
  };

  /* -----------------------------
   * Submit
   * ----------------------------- */
  const handleSubmit = async () => {
    if (!isValid || submitting || (mode === "edit" && !dirty)) return;

    setError(null);

    try {
      if (mode === "create") {
        await createUser({
          username: form.username.trim().toLowerCase(),
          ...buildPayload(),
        }).unwrap();

        toast.success("User created", `User "${form.username}" was created successfully`);
      } else if (initialUser?.id) {
        await updateUser({
          id: initialUser.id,
          data: buildPayload(),
        }).unwrap();

        toast.success("User updated", `Changes to "${form.username}" were saved`);
      }

      onSuccess?.();
    } catch (err) {
      const message =
        getApiErrorMessage(err) ??
        (mode === "create" ? "Failed to create user" : "Failed to update user");

      setError(message);
      toast.error("Operation failed", "Please review the form and try again");
    }
  };

  return (
    <Form
      id={formId}
      className="moh-panel-form"
      onSubmit={(event) => {
        event.preventDefault();
        void handleSubmit();
      }}
    >
      <Stack gap={6}>
        <div className="moh-panel-intro">
          <strong>{mode === "edit" ? initialUser?.username : "Create a user account"}</strong>
          <p>
            {mode === "edit"
              ? "Update identity and account settings. Manage application access from Roles and access."
              : "Add identity details, then choose account settings. Required fields are marked with an asterisk."}
          </p>
        </div>

        {/* -----------------------------
         * User details
         * ----------------------------- */}
        <FormGroup legendText="User details">
          <Stack gap={4}>
            <TextInput
              id="username"
              labelText="Username *"
              required
              readOnly={mode === "edit"}
              disabled={submitting}
              helperText={mode === "edit" ? "Username cannot be changed" : undefined}
              value={form.username}
              onChange={(e) => {
                handleChange("username", e.target.value.toLowerCase());
              }}
            />

            <TextInput
              id="email"
              disabled={submitting}
              labelText="Email *"
              type="email"
              required
              value={form.email}
              invalid={Boolean(form.email) && !isValidEmail(form.email)}
              invalidText="Enter a valid email address"
              onChange={(e) => {
                handleChange("email", e.target.value);
              }}
            />

            <div className="moh-panel-field-pair">
              <TextInput
                id="firstName"
                disabled={submitting}
                labelText="First name *"
                required
                value={form.firstName}
                onChange={(e) => {
                  handleChange("firstName", e.target.value);
                }}
              />

              <TextInput
                id="lastName"
                disabled={submitting}
                labelText="Last name *"
                required
                value={form.lastName}
                onChange={(e) => {
                  handleChange("lastName", e.target.value);
                }}
              />
            </div>
          </Stack>
        </FormGroup>

        {/* -----------------------------
         * Access & Roles
         * ----------------------------- */}
        <FormGroup legendText="Access control">
          <Stack gap={4}>
            <FilterableMultiSelect
              id="realmRoles"
              titleText="Portal roles"
              autoAlign
              placeholder={loadingAssignableAccess ? "Loading roles…" : "Find portal roles"}
              items={realmRoleItems}
              itemToString={(item) => item?.text ?? ""}
              selectedItems={realmRoleItems.filter((r) => form.realmRoles.includes(r.id))}
              disabled={loadingAssignableAccess || submitting}
              onChange={({ selectedItems }) => {
                handleChange("realmRoles", [
                  ...form.realmRoles.filter(
                    (name) => !realmRoleItems.some((role) => role.id === name),
                  ),
                  ...(selectedItems ?? []).map((r) => r.id),
                ]);
              }}
            />

            <Checkbox
              id="enabled"
              labelText="User enabled"
              disabled={isCurrentUser || submitting}
              checked={form.enabled}
              onChange={(_, { checked }) => {
                handleChange("enabled", checked);
              }}
            />

            <Checkbox
              disabled={submitting}
              id="emailVerified"
              labelText="Email verified"
              checked={form.emailVerified}
              onChange={(_, { checked }) => {
                handleChange("emailVerified", checked);
              }}
            />
          </Stack>
        </FormGroup>

        {/* -----------------------------
         * Actions
         * ----------------------------- */}
        <PanelActions>
          {error && <FormInlineAlert title="Unable to save user" subtitle={error} />}
          <small role="status">
            {!isValid
              ? "Complete all required fields with a valid email address."
              : dirty
                ? "You have unsaved changes."
                : mode === "edit"
                  ? "No unsaved changes."
                  : "Ready for a new user."}
          </small>
          <div className="moh-panel-actions__buttons">
            <Button
              kind="secondary"
              type="button"
              disabled={!dirty || submitting}
              onClick={() => {
                setForm(createFormState(initialUser));
                setError(null);
              }}
            >
              Reset changes
            </Button>
            <Button
              kind="primary"
              form={formId}
              type="submit"
              disabled={!isValid || submitting || (mode === "edit" && !dirty)}
            >
              {submitting ? (
                <InlineLoading
                  description={mode === "create" ? "Creating user…" : "Saving changes…"}
                />
              ) : mode === "create" ? (
                "Create user"
              ) : (
                "Save changes"
              )}
            </Button>
          </div>
        </PanelActions>
      </Stack>
    </Form>
  );
}

function getApiErrorMessage(error: unknown): string | undefined {
  if (!error || typeof error !== "object") {
    return undefined;
  }

  const maybeError = error as {
    data?: {
      message?: unknown;
      error?: {
        message?: unknown;
      };
    };
    error?: unknown;
  };

  if (typeof maybeError.data?.message === "string") {
    return maybeError.data.message;
  }

  if (typeof maybeError.data?.error?.message === "string") {
    return maybeError.data.error.message;
  }

  if (typeof maybeError.error === "string") {
    return maybeError.error;
  }

  return undefined;
}
