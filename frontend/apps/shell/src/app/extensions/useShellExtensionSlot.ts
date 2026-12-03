import { useEffect, useMemo, useRef, useState } from "react";
import { useSelector } from "react-redux";
import { useNavigate } from "react-router-dom";

import { API } from "@moh-sso/config";
import {
  hasAllPermissions,
  hasAnyPermission,
  hasSystem,
  hasSystemRole,
  type Permission,
  selectUser,
} from "@moh-sso/auth";

import { APP_CONFIG } from "../../config";
import {
  type ExtensionAccess,
  type ExtensionConfigurationLayer,
  type ExtensionHost,
  loadExtensionHost,
} from "./extension-host";

const CONFIGURATION: ExtensionConfigurationLayer[] = [
  { source: "deployment", slots: APP_CONFIG.extensionSlots ?? {} },
];

/**
 * What a shell slot needs: the extension host, who is looking, the runtime services
 * and the deployment's configuration. Null while the host loads, when this build has
 * no extension API, or when the deployment has not turned extension slots on
 * (`dashboardExtensions` in config.js).
 *
 * `onNavigate` runs before an extension navigates, e.g. to close the panel it is in.
 */
export function useShellExtensionSlot({ onNavigate }: { onNavigate?: () => void } = {}) {
  const enabled = APP_CONFIG.dashboardExtensions === true;
  const user = useSelector(selectUser);
  const navigate = useNavigate();
  const [host, setHost] = useState<ExtensionHost | null>(null);

  useEffect(() => {
    if (!enabled) return undefined;
    let active = true;
    void loadExtensionHost().then((loaded) => {
      if (active) setHost(loaded);
    });
    return () => {
      active = false;
    };
  }, [enabled]);

  // The same checks as the route guards (PermissionRoute).
  const access = useMemo<ExtensionAccess>(
    () => ({
      hasAllPermissions: (permissions) => hasAllPermissions(user, permissions as Permission[]),
      hasAnyPermission: (permissions) => hasAnyPermission(user, permissions as Permission[]),
      hasSystem: (system) => hasSystem(user, system),
      hasSystemRole: (system, role) => hasSystemRole(user, system, role),
    }),
    [user],
  );
  // Read through a ref, so a new callback each render does not update every instance.
  const onNavigateRef = useRef(onNavigate);
  onNavigateRef.current = onNavigate;
  const services = useMemo(
    () => ({
      navigate: (to: string) => {
        onNavigateRef.current?.();
        navigate(to);
      },
      apiBaseUrl: API.base,
    }),
    [navigate],
  );

  return useMemo(
    () =>
      enabled && host
        ? {
            ExtensionSlot: host.ExtensionSlot,
            registry: host.registry,
            access,
            services,
            configuration: CONFIGURATION,
          }
        : null,
    [enabled, host, access, services],
  );
}

export type ShellExtensionSlot = NonNullable<ReturnType<typeof useShellExtensionSlot>>;

/**
 * Whether the slot has anything to show this user, for a host that renders a
 * heading or section around it only when it does.
 */
export function useSlotHasInstances(slot: ShellExtensionSlot | null, name: string) {
  const [revision, setRevision] = useState(0);
  const registry = slot?.registry;
  useEffect(() => {
    if (!registry) return undefined;
    const bump = () => setRevision((current) => current + 1);
    const unsubscribe = registry.subscribe(bump);
    // Pick up a registration made before this subscription.
    bump();
    return unsubscribe;
  }, [registry]);
  return useMemo(
    () =>
      slot
        ? slot.registry.resolveSlot(name, slot.access, slot.configuration).instances.length > 0
        : false,
    // The revision re-resolves after registrations change.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [slot, name, revision],
  );
}
