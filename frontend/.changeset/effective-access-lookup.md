---
"@moh-sso/rbac": patch
---

Effective access says why a lookup failed: no user has that username or email address, or a user ID isn't a Keycloak UUID. The audit trail's filters fill their row, a date filter is sent only once it's complete, a failure shows the server's reason, and the table no longer says "No RBAC audit events found" when loading failed.
