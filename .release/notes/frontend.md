# Frontend 1.17.0

## @moh-sso/announcements 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/rbac@1.17.0
  - @moh-sso/users@1.17.0
  - @moh-sso/api@1.18.0
  - @moh-sso/auth@1.18.0
  - @moh-sso/config@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0
  - @moh-sso/utils@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/audit 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.
- 18a188e: First extensions for the new slots. Report Scheduler adds "My scheduled reports" to the account panel (`report_scheduler:read` and Data & Statistics) and "Schedule a report" to the Admin Overview's Quick actions (`report_scheduler:create`). Audit publishes an `./extensions` entry with "Recent activity" in the Users row menu (`audit:read`): a user's latest audit events (10, from the last 30 days; `limit` and `days` are settings) with a link to the Audit logs. The shell loads Audit's extensions along with Report Scheduler's.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/api@1.18.0
  - @moh-sso/config@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- Add the first extensions for the shell and Users slots (`18a188ef`)

## @moh-sso/clients 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/rbac@1.17.0
  - @moh-sso/api@1.18.0
  - @moh-sso/auth@1.18.0
  - @moh-sso/config@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/types@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/data-validation 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/api@1.18.0
  - @moh-sso/config@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/data-visualizer 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/api@1.18.0
  - @moh-sso/config@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/documents 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/users@1.17.0
  - @moh-sso/api@1.18.0
  - @moh-sso/auth@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0
  - @moh-sso/utils@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/e-services 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/email 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/rbac@1.17.0
  - @moh-sso/api@1.18.0
  - @moh-sso/auth@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/issue-tracker 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.
- ba97102: Issue Tracker publishes an `./extensions` entry with "Issues assigned to me", a
  navigation bar action (`shell.header.actions`) that counts the signed-in user's open
  issues and opens the Issue Tracker's "Assigned to me" tab. The shell loads it.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/data-visualizer@1.17.0
  - @moh-sso/api@1.18.0
  - @moh-sso/auth@1.18.0
  - @moh-sso/config@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- Add "Issues assigned to me" to the navigation bar (`ba971022`)

## @moh-sso/rbac 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/users@1.17.0
  - @moh-sso/api@1.18.0
  - @moh-sso/auth@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/types@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/report-browser 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/report-scheduler 0.18.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.
- 18a188e: First extensions for the new slots. Report Scheduler adds "My scheduled reports" to the account panel (`report_scheduler:read` and Data & Statistics) and "Schedule a report" to the Admin Overview's Quick actions (`report_scheduler:create`). Audit publishes an `./extensions` entry with "Recent activity" in the Users row menu (`audit:read`): a user's latest audit events (10, from the last 30 days; `limit` and `days` are settings) with a link to the Audit logs. The shell loads Audit's extensions along with Report Scheduler's.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/api@1.18.0
  - @moh-sso/auth@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- Add the first extensions for the shell and Users slots (`18a188ef`)

## @moh-sso/shell 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.
- c8080f5: The primary navigation bar has an extension slot, `shell.header.actions`, on every signed-in page (admin and user layouts). Modules contribute compact actions that sit before the portal's own actions (health context, notifications, applications, account, logout), up to four. It shows nothing while an action loads, and a compact retry button if one fails. Like the Admin Overview widgets, it is on only when the deployment sets `dashboardExtensions`, and `extensionSlots` can hide, add, configure and reorder its actions.

  `ExtensionSlot` now resolves once more after subscribing to the registry, so an extension registered between the slot's first render and its subscription is no longer missed.

- 1a935ec: Two more extension slots. `admin.home.quick-actions` adds module cards to the Admin Overview's Quick actions, after the portal's own (the section also appears for a user without built-in actions when a contribution applies). `shell.account.links` adds module links to the "Your account" panel, after the portal's own links; navigating from one closes the panel. Each shows up to six, nothing while loading, and a retry in the host's own style when one fails. Both follow `dashboardExtensions` and `extensionSlots`, like the other slots.
- 04eb226: The Settings overview has an extension slot, `settings.home.sections`: modules add a card for their own settings page after the portal's sections (Profile, Security, Notifications, Preferences), up to eight. It shows nothing while a card loads and a retry card when one fails, and follows `dashboardExtensions` and `extensionSlots` like the other slots.

### Patch Changes

- 18a188e: First extensions for the new slots. Report Scheduler adds "My scheduled reports" to the account panel (`report_scheduler:read` and Data & Statistics) and "Schedule a report" to the Admin Overview's Quick actions (`report_scheduler:create`). Audit publishes an `./extensions` entry with "Recent activity" in the Users row menu (`audit:read`): a user's latest audit events (10, from the last 30 days; `limit` and `days` are settings) with a link to the Audit logs. The shell loads Audit's extensions along with Report Scheduler's.
- ba97102: Issue Tracker publishes an `./extensions` entry with "Issues assigned to me", a
  navigation bar action (`shell.header.actions`) that counts the signed-in user's open
  issues and opens the Issue Tracker's "Assigned to me" tab. The shell loads it.
- Updated dependencies
- Updated dependencies [18a188e]
- Updated dependencies [ba97102]
- Updated dependencies [c8080f5]
- Updated dependencies [6283a9b]
- Updated dependencies [7c48c02]
- Updated dependencies [ef66547]
- Updated dependencies [dbba3b0]
  - @moh-sso/announcements@1.17.0
  - @moh-sso/audit@1.17.0
  - @moh-sso/clients@1.17.0
  - @moh-sso/data-validation@1.17.0
  - @moh-sso/data-visualizer@1.17.0
  - @moh-sso/documents@1.17.0
  - @moh-sso/e-services@1.17.0
  - @moh-sso/email@1.17.0
  - @moh-sso/issue-tracker@1.17.0
  - @moh-sso/rbac@1.17.0
  - @moh-sso/report-browser@1.17.0
  - @moh-sso/report-scheduler@0.18.0
  - @moh-sso/surveillance@1.17.0
  - @moh-sso/users@1.17.0
  - @moh-sso/utilities@1.17.0
  - @moh-sso/api@1.18.0
  - @moh-sso/auth@1.18.0
  - @moh-sso/config@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/state@1.18.0
  - @moh-sso/types@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- Add "Issues assigned to me" to the navigation bar (`ba971022`)
- Add the first extensions for the shell and Users slots (`18a188ef`)
- Add an extension slot to the Settings overview (`04eb2267`)
- Add extension slots for Quick actions and the account panel (`1a935ec1`)
- Add an extension slot to the primary navigation bar (`c8080f5b`)

## @moh-sso/surveillance 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.
- 7c48c02: A disease's details page has an extension slot, `surveillance.disease.panels`: other modules add panels (up to four) in the page's aside after its own resources, such as open issues for the district or case definitions for the disease. They receive the page's disease, reporting week and location in `slotState` and update in place when the selection changes. Each shows a loading line, then its content, or a retry when it fails. It follows `dashboardExtensions` and `extensionSlots` like the other slots.

### Patch Changes

- 6283a9b: The dashboard's EPI week, region, district and sub-county filters and the disease page's reporting week are searchable Carbon dropdowns (ComboBox): typing narrows the options to those containing the text. Clearing a region, district or sub-county filter goes back to "All".
- ef66547: The dashboard and disease pages open on the newest finished epi week that has reports, instead of a finished week whose data has not arrived yet. When none of a district's sub-county boundaries matches a reporting sub-county, the district view shows the district's own status with an explanation, instead of a map of uncoloured sub-counties.
- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/documents@1.17.0
  - @moh-sso/api@1.18.0
  - @moh-sso/auth@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- Add an extension slot to the surveillance disease page (`7c48c02f`)
- Search all districts without a region and keep typed text (`e2bcd789`)
- Make the surveillance filters searchable (`48fca350`)
- Use Carbon dropdowns for the surveillance filters (`6283a9b4`)
- Open on reported weeks and show unlinked districts' own status (`ef665478`)

## @moh-sso/users 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.
- dbba3b0: The Users list's row menu has an extension slot, `users.user.actions`, the first slot hosted by a microfrontend. Other modules add actions on a user (up to five) as menu items after the app's own. Choosing one opens it in a panel with the user (id, username, email, names, enabled) in `slotState`; its code loads only then. Navigating from it closes the panel. It follows `dashboardExtensions` and `extensionSlots` like the shell's slots.

  `@moh-sso/microfrontend` adds what an application needs to host a slot: `useAppExtensionSlot(definition, { apiBaseUrl, onNavigate })` registers the slot and returns the registry, access, deployment configuration and services (or null while extension slots are off); `useResolvedSlot` lists a slot's instances for a host that renders them itself; `navigateToPortalUrl` navigates the portal from inside an application's router.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/clients@1.17.0
  - @moh-sso/rbac@1.17.0
  - @moh-sso/api@1.18.0
  - @moh-sso/auth@1.18.0
  - @moh-sso/config@1.18.0
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- Add an extension slot to the Users row menu (`dbba3b0c`)

## @moh-sso/utilities 1.17.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
- Updated dependencies [c8080f5]
- Updated dependencies [dbba3b0]
  - @moh-sso/microfrontend@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/api 1.18.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/auth@1.18.0
  - @moh-sso/config@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/auth 1.18.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/api@1.18.0
  - @moh-sso/config@1.18.0
  - @moh-sso/state@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/config 1.18.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/types@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/microfrontend 1.18.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.
- dbba3b0: The Users list's row menu has an extension slot, `users.user.actions`, the first slot hosted by a microfrontend. Other modules add actions on a user (up to five) as menu items after the app's own. Choosing one opens it in a panel with the user (id, username, email, names, enabled) in `slotState`; its code loads only then. Navigating from it closes the panel. It follows `dashboardExtensions` and `extensionSlots` like the shell's slots.

  `@moh-sso/microfrontend` adds what an application needs to host a slot: `useAppExtensionSlot(definition, { apiBaseUrl, onNavigate })` registers the slot and returns the registry, access, deployment configuration and services (or null while extension slots are off); `useResolvedSlot` lists a slot's instances for a host that renders them itself; `navigateToPortalUrl` navigates the portal from inside an application's router.

### Patch Changes

- c8080f5: The primary navigation bar has an extension slot, `shell.header.actions`, on every signed-in page (admin and user layouts). Modules contribute compact actions that sit before the portal's own actions (health context, notifications, applications, account, logout), up to four. It shows nothing while an action loads, and a compact retry button if one fails. Like the Admin Overview widgets, it is on only when the deployment sets `dashboardExtensions`, and `extensionSlots` can hide, add, configure and reorder its actions.

  `ExtensionSlot` now resolves once more after subscribing to the registry, so an extension registered between the slot's first render and its subscription is no longer missed.

- Updated dependencies
  - @moh-sso/auth@1.18.0
  - @moh-sso/state@1.18.0
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- Add an extension slot to the Users row menu (`dbba3b0c`)
- Add an extension slot to the primary navigation bar (`c8080f5b`)

## @moh-sso/state 1.18.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/api@1.18.0
  - @moh-sso/auth@1.18.0
  - @moh-sso/types@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/types 1.18.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/ui@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/ui 1.18.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/types@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/utils 1.18.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/types@1.18.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.16.0`.

- No direct source changes; this release updates version or dependency metadata.
