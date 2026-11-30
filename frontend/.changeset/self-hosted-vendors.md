---
"@moh-sso/shell": patch
---

Serve React, Carbon, Redux, React Router and single-spa from the portal's own origin instead of esm.sh. Production builds bundle each shared dependency from the lockfile into one content-hashed file under `/assets/vendor/`, and Carbon carries only the components and icons the apps import. Loading the shared dependencies goes from 326 cross-origin requests (950 KiB gzipped) to 12 same-origin requests (327 KiB gzipped) that browsers cache permanently. The shell now loads the same copies through the import map instead of bundling its own React, Carbon, Redux and router, and `index.html` preloads the ones the shell needs at startup.
