---
"@moh-sso/shell": minor
---

The Settings overview has an extension slot, `settings.home.sections`: modules add a card for their own settings page after the portal's sections (Profile, Security, Notifications, Preferences), up to eight. It shows nothing while a card loads and a retry card when one fails, and follows `dashboardExtensions` and `extensionSlots` like the other slots.
