import { Button } from "@carbon/react";
import { WarningAlt } from "@carbon/react/icons";

import { SHELL_ACCOUNT_LINKS } from "./extension-host";
import { useShellExtensionSlot } from "./useShellExtensionSlot";

/**
 * Links that modules contribute to the "Your account" panel
 * (`shell.account.links`), after the portal's own. `onNavigate` closes the panel
 * when an extension navigates, as the portal's own links do.
 */
export function AccountLinkExtensions({ onNavigate }: { onNavigate: () => void }) {
  const slot = useShellExtensionSlot({ onNavigate });
  if (!slot) return null;
  const { ExtensionSlot, access, configuration, services } = slot;
  return (
    <ExtensionSlot
      name={SHELL_ACCOUNT_LINKS}
      label="More links"
      access={access}
      configuration={configuration}
      services={services}
      unstyled
      className="shell-account__extensions"
      itemClassName="shell-account__extension"
      renderLoading={() => null}
      renderError={({ instance, retry }) => (
        <Button kind="tertiary" renderIcon={WarningAlt} onClick={retry}>
          {instance.title} could not be shown. Try again
        </Button>
      )}
    />
  );
}
