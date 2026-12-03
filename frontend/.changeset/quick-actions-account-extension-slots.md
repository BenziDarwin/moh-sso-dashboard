---
"@moh-sso/shell": minor
---

Two more extension slots. `admin.home.quick-actions` adds module cards to the Admin Overview's Quick actions, after the portal's own (the section also appears for a user without built-in actions when a contribution applies). `shell.account.links` adds module links to the "Your account" panel, after the portal's own links; navigating from one closes the panel. Each shows up to six, nothing while loading, and a retry in the host's own style when one fails. Both follow `dashboardExtensions` and `extensionSlots`, like the other slots.
