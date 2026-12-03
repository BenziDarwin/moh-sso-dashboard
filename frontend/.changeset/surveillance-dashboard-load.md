---
"@moh-sso/surveillance": patch
---

The dashboard loads faster: the 8 MB sub-county boundary file is downloaded only when a district is opened, alerts are requested for the selected week only, and each side panel waits for its own data rather than for every request. The map says it is loading its boundaries instead of reporting that none are available.
