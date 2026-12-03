---
"@moh-sso/report-scheduler": minor
"@moh-sso/audit": minor
"@moh-sso/shell": patch
---

First extensions for the new slots. Report Scheduler adds "My scheduled reports" to the account panel (`report_scheduler:read` and Data & Statistics) and "Schedule a report" to the Admin Overview's Quick actions (`report_scheduler:create`). Audit publishes an `./extensions` entry with "Recent activity" in the Users row menu (`audit:read`): a user's latest audit events (10, from the last 30 days; `limit` and `days` are settings) with a link to the Audit logs. The shell loads Audit's extensions along with Report Scheduler's.
