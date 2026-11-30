---
"@moh-sso/email": patch
---

Offer Retry only for failed emails. Bulk retry skips selected emails that have not failed and says how many it skipped, because the backend now requeues a failed email in place and refuses any other status.
