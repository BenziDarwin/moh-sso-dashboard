---
"@moh-sso/ui": patch
"@moh-sso/shell": patch
---

Ship a 119×128 portal logo (8.9 KB) instead of the 1200×1286 original (548 KB). The headers show it at 30–32 px, and `@moh-sso/ui` embedded it as base64, which added about 730 KB to the package and to the shell bundle built from it.
