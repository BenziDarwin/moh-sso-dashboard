---
"@moh-sso/users": minor
"@moh-sso/microfrontend": minor
---

The Users list's row menu has an extension slot, `users.user.actions`, the first slot hosted by a microfrontend. Other modules add actions on a user (up to five) as menu items after the app's own. Choosing one opens it in a panel with the user (id, username, email, names, enabled) in `slotState`; its code loads only then. Navigating from it closes the panel. It follows `dashboardExtensions` and `extensionSlots` like the shell's slots.

`@moh-sso/microfrontend` adds what an application needs to host a slot: `useAppExtensionSlot(definition, { apiBaseUrl, onNavigate })` registers the slot and returns the registry, access, deployment configuration and services (or null while extension slots are off); `useResolvedSlot` lists a slot's instances for a host that renders them itself; `navigateToPortalUrl` navigates the portal from inside an application's router.
