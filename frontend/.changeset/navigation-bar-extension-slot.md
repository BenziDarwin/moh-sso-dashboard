---
"@moh-sso/shell": minor
"@moh-sso/microfrontend": patch
---

The primary navigation bar has an extension slot, `shell.header.actions`, on every signed-in page (admin and user layouts). Modules contribute compact actions that sit before the portal's own actions (health context, notifications, applications, account, logout), up to four. It shows nothing while an action loads, and a compact retry button if one fails. Like the Admin Overview widgets, it is on only when the deployment sets `dashboardExtensions`, and `extensionSlots` can hide, add, configure and reorder its actions.

`ExtensionSlot` now resolves once more after subscribing to the registry, so an extension registered between the slot's first render and its subscription is no longer missed.
