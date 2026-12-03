---
"@moh-sso/report-scheduler": minor
---

Add a read-only scheduled-reports summary extension for dashboard slots, published as the `./extensions` entry (`dist/extensions.js`): it holds the extension's metadata, and loads the widget and its styles only when a slot shows it. The widget needs `report_scheduler:read` and the `data-statistics` system, and lists the next runs with a link to the Report Scheduler.
