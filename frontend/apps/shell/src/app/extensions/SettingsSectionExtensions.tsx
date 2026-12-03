import { Button, Tile } from "@carbon/react";
import { Renew, WarningAlt } from "@carbon/react/icons";

import { SETTINGS_HOME_SECTIONS } from "./extension-host";
import { useShellExtensionSlot } from "./useShellExtensionSlot";

/**
 * Cards that modules contribute to the Settings overview
 * (`settings.home.sections`), after the portal's own: each opens the module's own
 * settings page. Renders nothing while they load, when none apply to the user, or
 * when extension slots are off.
 */
export function SettingsSectionExtensions() {
  const slot = useShellExtensionSlot();
  if (!slot) return null;
  const { ExtensionSlot, access, configuration, services } = slot;
  return (
    <ExtensionSlot
      name={SETTINGS_HOME_SECTIONS}
      label="Module settings"
      access={access}
      configuration={configuration}
      services={services}
      unstyled
      className="settings-card-grid settings-card-grid--extensions"
      itemClassName="settings-card-grid__extension"
      // A loading line would make the grid jump: show the card once it is mounted.
      renderLoading={() => null}
      renderError={({ instance, retry }) => (
        <Tile className="settings-card">
          <div className="settings-card__heading">
            <WarningAlt size={20} />
            <h3>{instance.title}</h3>
          </div>
          <p className="settings-card__text">This section could not be shown.</p>
          <div className="settings-card__actions">
            <Button size="sm" kind="ghost" renderIcon={Renew} onClick={retry}>
              Try again
            </Button>
          </div>
        </Tile>
      )}
    />
  );
}
