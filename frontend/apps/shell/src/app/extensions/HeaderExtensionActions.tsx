import { HeaderGlobalAction } from "@carbon/react";
import { WarningAlt } from "@carbon/react/icons";

import { SHELL_HEADER_ACTIONS } from "./extension-host";
import { useShellExtensionSlot } from "./useShellExtensionSlot";
import "./header-extension-actions.scss";

/**
 * Actions that modules contribute to the primary navigation bar
 * (`shell.header.actions`), before the portal's own actions. Renders nothing while
 * they load, when none apply to the user, or when extension slots are off.
 */
export function HeaderExtensionActions() {
  const slot = useShellExtensionSlot();
  if (!slot) return null;
  const { ExtensionSlot, access, configuration, services } = slot;
  return (
    <ExtensionSlot
      name={SHELL_HEADER_ACTIONS}
      label="Module actions"
      access={access}
      configuration={configuration}
      services={services}
      unstyled
      className="moh-header-extensions"
      itemClassName="moh-header-extensions__item"
      // A loading line would push the bar's own actions around: show nothing until mounted.
      renderLoading={() => null}
      renderError={({ instance, retry }) => (
        <HeaderGlobalAction
          aria-label={`${instance.title} could not be shown. Try again`}
          tooltipAlignment="center"
          onClick={retry}
        >
          <WarningAlt size={20} />
        </HeaderGlobalAction>
      )}
    />
  );
}
