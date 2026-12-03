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
  ADMIN_HOME_WIDGETS,
  type ExtensionAccess,
  type ExtensionConfigurationLayer,
  type ExtensionHost,
  loadExtensionHost,
} from "./extension-host";

/**
 * Extension widgets on the Admin Overview, when the deployment turns them on
 * (`dashboardExtensions` in config.js). Renders nothing while they load, when
 * none apply to the user, or when they are off.
 */
export function AdminHomeWidgets() {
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
  const configuration = useMemo<ExtensionConfigurationLayer[]>(
    () => [{ source: "deployment", slots: APP_CONFIG.extensionSlots ?? {} }],
    [],
  );

  if (!enabled || !host) return null;
  const { ExtensionSlot } = host;
  return (
    <ExtensionSlot
      name={ADMIN_HOME_WIDGETS}
      label="Dashboard widgets"
      access={access}
      configuration={configuration}
      services={services}
      className="home-widgets"
    />
  );
}
