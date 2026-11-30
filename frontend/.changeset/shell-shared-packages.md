---
"@moh-sso/shell": patch
---

Load `@moh-sso/api`, `auth`, `config`, `state`, `types` and `utils` in the shell from `/packages/`, the copies the microfrontends use, instead of bundling a second copy. The shell and the apps now share one Redux store, one API cache and one token-refresh path. `@moh-sso/ui` and `@moh-sso/microfrontend` stay bundled into the shell.
