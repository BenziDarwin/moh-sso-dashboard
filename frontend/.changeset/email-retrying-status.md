---
"@moh-sso/email": patch
---

The Email Outbox "Retrying" filter and status tag now match the backend's `RETRYING` status. The filter used to ask for `RETRY` and always showed an empty list.
