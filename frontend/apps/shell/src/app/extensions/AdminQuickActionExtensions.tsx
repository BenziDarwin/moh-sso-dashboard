import { WarningAlt } from "@carbon/react/icons";

import { QuickAction } from "@/app/home/components/quick-action/quick-action.component";

import { ADMIN_HOME_QUICK_ACTIONS } from "./extension-host";
import type { ShellExtensionSlot } from "./useShellExtensionSlot";

/**
 * Quick actions that modules contribute to the Admin Overview
 * (`admin.home.quick-actions`), as a row after the portal's own. The page decides
 * whether to show the section (`useSlotHasInstances`); this renders the cards.
 */
export function AdminQuickActionExtensions({ slot }: { slot: ShellExtensionSlot | null }) {
  if (!slot) return null;
  const { ExtensionSlot, access, configuration, services } = slot;
  return (
    <ExtensionSlot
      name={ADMIN_HOME_QUICK_ACTIONS}
      label="More quick actions"
      access={access}
      configuration={configuration}
      services={services}
      unstyled
      className="home-actions home-actions--extensions"
      itemClassName="home-actions__extension"
      // A loading line would make the grid jump: show the card once it is mounted.
      renderLoading={() => null}
      renderError={({ instance, retry }) => (
        <QuickAction
          icon={<WarningAlt size={20} />}
          label={`${instance.title} could not be shown`}
          description="Try again"
          tone="warning"
          onClick={retry}
        />
      )}
    />
  );
}
