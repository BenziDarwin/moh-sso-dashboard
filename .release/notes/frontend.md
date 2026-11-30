# Frontend 1.12.0

## @moh-sso/announcements 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [f07f989]
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/rbac@1.12.0
  - @moh-sso/users@1.12.0
  - @moh-sso/api@1.13.0
  - @moh-sso/auth@1.13.0
  - @moh-sso/config@1.13.0
  - @moh-sso/microfrontend@1.13.0
  - @moh-sso/utils@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/audit 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/api@1.13.0
  - @moh-sso/config@1.13.0
  - @moh-sso/microfrontend@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/clients 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [f07f989]
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/rbac@1.12.0
  - @moh-sso/api@1.13.0
  - @moh-sso/auth@1.13.0
  - @moh-sso/config@1.13.0
  - @moh-sso/microfrontend@1.13.0
  - @moh-sso/types@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/data-validation 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/api@1.13.0
  - @moh-sso/config@1.13.0
  - @moh-sso/microfrontend@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/data-visualizer 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/api@1.13.0
  - @moh-sso/config@1.13.0
  - @moh-sso/microfrontend@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/documents 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/users@1.12.0
  - @moh-sso/api@1.13.0
  - @moh-sso/auth@1.13.0
  - @moh-sso/microfrontend@1.13.0
  - @moh-sso/utils@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/e-services 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/microfrontend@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/email 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- a7bce7e: Offer Retry only for failed emails. Bulk retry skips selected emails that have not failed and says how many it skipped, because the backend now requeues a failed email in place and refuses any other status.
- f2e2390: The Email Outbox "Retrying" filter and status tag now match the backend's `RETRYING` status. The filter used to ask for `RETRY` and always showed an empty list.
- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [f07f989]
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/rbac@1.12.0
  - @moh-sso/api@1.13.0
  - @moh-sso/auth@1.13.0
  - @moh-sso/microfrontend@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- Match the Email Outbox retry status to the backend's RETRYING (`f2e23907`)
- Retry only failed outbox emails, in place (`a7bce7ec`)

## @moh-sso/issue-tracker 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/data-visualizer@1.12.0
  - @moh-sso/api@1.13.0
  - @moh-sso/auth@1.13.0
  - @moh-sso/config@1.13.0
  - @moh-sso/microfrontend@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- Merge branch 'main' of https://github.com/akileng56/moh-sso-dashboard into fix/biostat-listing (`b64f4da8`)
- Fix group member lists returned (`0ee2fa46`)
- Add status, assignment filters & action unassigned issues (`ed622c0a`)

## @moh-sso/rbac 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- f07f989: Confirm applying or resuming an identity-sync run, and clearing a revocation, in the portal's own modal instead of the browser's native confirm box.
- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/users@1.12.0
  - @moh-sso/api@1.13.0
  - @moh-sso/auth@1.13.0
  - @moh-sso/microfrontend@1.13.0
  - @moh-sso/types@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- Align RBAC loading regressions with the responsive workspace (`8f58f29c`)
- Keep RBAC responsive while loading large health hierarchies (`ce903f22`)

## @moh-sso/report-browser 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/microfrontend@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/report-scheduler 0.13.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/api@1.13.0
  - @moh-sso/auth@1.13.0
  - @moh-sso/microfrontend@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/shell 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- 27bae43: Keep a compact application icon rail on desktop when navigation is collapsed, with permission-filtered nested destinations, a bottom expand control, and saved layout preference. Preserve the mobile drawer and expanded folder state.
- dc91e61: Preload the current route's microfrontend (its modules, packages and stylesheet) when the shell starts, so the app downloads while the shell authenticates instead of after.
- afc942a: Serve React, Carbon, Redux, React Router and single-spa from the portal's own origin instead of esm.sh. Production builds bundle each shared dependency from the lockfile into one content-hashed file under `/assets/vendor/`, and Carbon carries only the components and icons the apps import. Loading the shared dependencies goes from 326 cross-origin requests (950 KiB gzipped) to 12 same-origin requests (327 KiB gzipped) that browsers cache permanently. The shell now loads the same copies through the import map instead of bundling its own React, Carbon, Redux and router, and `index.html` preloads the ones the shell needs at startup.
- 7ad8d54: Load `@moh-sso/api`, `auth`, `config`, `state`, `types` and `utils` in the shell from `/packages/`, the copies the microfrontends use, instead of bundling a second copy. The shell and the apps now share one Redux store, one API cache and one token-refresh path. `@moh-sso/ui` and `@moh-sso/microfrontend` stay bundled into the shell.
- 9a4d49a: Ship a 119×128 portal logo (8.9 KB) instead of the 1200×1286 original (548 KB). The headers show it at 30–32 px, and `@moh-sso/ui` embedded it as base64, which added about 730 KB to the package and to the shell bundle built from it.
- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [a7bce7e]
- Updated dependencies [f2e2390]
- Updated dependencies [f07f989]
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/announcements@1.12.0
  - @moh-sso/audit@1.12.0
  - @moh-sso/clients@1.12.0
  - @moh-sso/data-validation@1.12.0
  - @moh-sso/data-visualizer@1.12.0
  - @moh-sso/documents@1.12.0
  - @moh-sso/e-services@1.12.0
  - @moh-sso/email@1.12.0
  - @moh-sso/issue-tracker@1.12.0
  - @moh-sso/rbac@1.12.0
  - @moh-sso/report-browser@1.12.0
  - @moh-sso/report-scheduler@0.13.0
  - @moh-sso/surveillance@1.12.0
  - @moh-sso/users@1.12.0
  - @moh-sso/utilities@1.12.0
  - @moh-sso/api@1.13.0
  - @moh-sso/auth@1.13.0
  - @moh-sso/config@1.13.0
  - @moh-sso/microfrontend@1.13.0
  - @moh-sso/state@1.13.0
  - @moh-sso/types@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- Merge pull request #419 from jabahum/perf/microfrontend-assets (`a80b0bb8`)
- Add a collapsible icon rail to application navigation (`27bae434`)
- Preload the current route's microfrontend when the shell starts (`dc91e614`)
- Shrink the portal logo from 548 KB to 8.9 KB (`9a4d49ac`)
- Move the admin navigation toggle to the bottom and remove duplicate crest (`8c0f418a`)
- Retain an icon rail when admin navigation is collapsed (`9eda2692`)

## @moh-sso/surveillance 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/documents@1.12.0
  - @moh-sso/api@1.13.0
  - @moh-sso/auth@1.13.0
  - @moh-sso/microfrontend@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/users 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [f07f989]
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/clients@1.12.0
  - @moh-sso/rbac@1.12.0
  - @moh-sso/api@1.13.0
  - @moh-sso/auth@1.13.0
  - @moh-sso/config@1.13.0
  - @moh-sso/microfrontend@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/utilities 1.12.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/microfrontend@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/api 1.13.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/auth@1.13.0
  - @moh-sso/config@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/auth 1.13.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/api@1.13.0
  - @moh-sso/config@1.13.0
  - @moh-sso/state@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/config 1.13.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/types@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/microfrontend 1.13.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0
  - @moh-sso/auth@1.13.0
  - @moh-sso/state@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/state 1.13.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/api@1.13.0
  - @moh-sso/auth@1.13.0
  - @moh-sso/types@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/types 1.13.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [27bae43]
- Updated dependencies
- Updated dependencies [9a4d49a]
  - @moh-sso/ui@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/ui 1.13.0

### Minor Changes

- 27bae43: Keep a compact application icon rail on desktop when navigation is collapsed, with permission-filtered nested destinations, a bottom expand control, and saved layout preference. Preserve the mobile drawer and expanded folder state.
- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- 9a4d49a: Ship a 119×128 portal logo (8.9 KB) instead of the 1200×1286 original (548 KB). The headers show it at 30–32 px, and `@moh-sso/ui` embedded it as base64, which added about 730 KB to the package and to the shell bundle built from it.
- Updated dependencies
  - @moh-sso/types@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- Merge pull request #419 from jabahum/perf/microfrontend-assets (`a80b0bb8`)
- Add a collapsible icon rail to application navigation (`27bae434`)
- Shrink the portal logo from 548 KB to 8.9 KB (`9a4d49ac`)

## @moh-sso/utils 1.13.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/types@1.13.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.11.0`.

- No direct source changes; this release updates version or dependency metadata.
