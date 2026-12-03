---
"@moh-sso/surveillance": minor
---

A disease's details page has an extension slot, `surveillance.disease.panels`: other modules add panels (up to four) in the page's aside after its own resources, such as open issues for the district or case definitions for the disease. They receive the page's disease, reporting week and location in `slotState` and update in place when the selection changes. Each shows a loading line, then its content, or a retry when it fails. It follows `dashboardExtensions` and `extensionSlots` like the other slots.
