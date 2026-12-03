import { ADMIN_HOME_WIDGETS } from "./extension-host";
import { useShellExtensionSlot } from "./useShellExtensionSlot";

/**
 * Extension widgets on the Admin Overview, when the deployment turns them on
 * (`dashboardExtensions` in config.js). Renders nothing while they load, when
 * none apply to the user, or when they are off.
 */
export function AdminHomeWidgets() {
  const slot = useShellExtensionSlot();
  if (!slot) return null;
  const { ExtensionSlot, access, configuration, services } = slot;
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
