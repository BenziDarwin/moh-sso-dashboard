import { useEffect, useMemo, useState } from "react";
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
 */
export function useShellExtensionSlot() {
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
  const services = useMemo(
    () => ({ navigate: (to: string) => navigate(to), apiBaseUrl: API.base }),
    [navigate],
  );

  if (!enabled || !host) return null;
  return { ExtensionSlot: host.ExtensionSlot, access, services, configuration: CONFIGURATION };
}
