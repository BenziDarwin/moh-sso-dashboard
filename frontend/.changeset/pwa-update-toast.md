---
"@moh-sso/ui": patch
"@moh-sso/shell": patch
---

The "new portal version" toast appears once and stays until acted on, with a working Refresh button. A toast with `timeout: 0` now stays until dismissed, a toast's action is shown as a button, and `useToast()` returns the same object on every render.
