# Frontend 1.26.1

## @moh-sso/announcements 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
- Updated dependencies [edcef4a]
  - @moh-sso/rbac@1.26.1
  - @moh-sso/users@1.26.1
  - @moh-sso/framework@1.27.1
  - @moh-sso/utils@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/audit 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/clients 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
- Updated dependencies [edcef4a]
  - @moh-sso/rbac@1.26.1
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/data-validation 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/data-visualizer 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/documents 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/users@1.26.1
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/e-services 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/email 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
- Updated dependencies [edcef4a]
  - @moh-sso/rbac@1.26.1
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/issue-tracker 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/data-visualizer@1.26.1
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/rbac 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- edcef4a: Effective access says why a lookup failed: no user has that username or email address, or a user ID isn't a Keycloak UUID. The audit trail's filters fill their row, a date filter is sent only once it's complete, a failure shows the server's reason, and the table no longer says "No RBAC audit events found" when loading failed.
- Updated dependencies
  - @moh-sso/users@1.26.1
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- Make the RBAC audit trail usable and its failures traceable (`48f32e8a`)
- Let Effective access find users by username or email (`edcef4a0`)

## @moh-sso/report-browser 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/report-scheduler 0.27.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/shell 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- 14ed5ae: The "new portal version" toast appears once and stays until acted on, with a working Refresh button. A toast with `timeout: 0` now stays until dismissed, a toast's action is shown as a button, and `useToast()` returns the same object on every render.
- Updated dependencies
- Updated dependencies [edcef4a]
- Updated dependencies [14ed5ae]
  - @moh-sso/announcements@1.26.1
  - @moh-sso/audit@1.26.1
  - @moh-sso/clients@1.26.1
  - @moh-sso/data-validation@1.26.1
  - @moh-sso/data-visualizer@1.26.1
  - @moh-sso/documents@1.26.1
  - @moh-sso/e-services@1.26.1
  - @moh-sso/email@1.26.1
  - @moh-sso/issue-tracker@1.26.1
  - @moh-sso/rbac@1.26.1
  - @moh-sso/report-browser@1.26.1
  - @moh-sso/report-scheduler@0.27.1
  - @moh-sso/surveillance@1.26.1
  - @moh-sso/users@1.26.1
  - @moh-sso/utilities@1.26.1
  - @moh-sso/api@1.27.1
  - @moh-sso/auth@1.27.1
  - @moh-sso/config@1.27.1
  - @moh-sso/microfrontend@1.27.1
  - @moh-sso/state@1.27.1
  - @moh-sso/types@1.27.1
  - @moh-sso/ui@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- Stop the new-version toast from blinking (`14ed5aea`)

## @moh-sso/surveillance 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/documents@1.26.1
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/users 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
- Updated dependencies [edcef4a]
  - @moh-sso/clients@1.26.1
  - @moh-sso/rbac@1.26.1
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/utilities 1.26.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/framework@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/api 1.27.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/auth@1.27.1
  - @moh-sso/config@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/auth 1.27.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/api@1.27.1
  - @moh-sso/config@1.27.1
  - @moh-sso/state@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/config 1.27.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/types@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/extensions 1.27.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/framework 1.27.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
- Updated dependencies [14ed5ae]
  - @moh-sso/api@1.27.1
  - @moh-sso/auth@1.27.1
  - @moh-sso/config@1.27.1
  - @moh-sso/microfrontend@1.27.1
  - @moh-sso/state@1.27.1
  - @moh-sso/types@1.27.1
  - @moh-sso/ui@1.27.1
  - @moh-sso/utils@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/microfrontend 1.27.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
- Updated dependencies [14ed5ae]
  - @moh-sso/auth@1.27.1
  - @moh-sso/config@1.27.1
  - @moh-sso/extensions@1.27.1
  - @moh-sso/state@1.27.1
  - @moh-sso/ui@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/state 1.27.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/api@1.27.1
  - @moh-sso/auth@1.27.1
  - @moh-sso/types@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/types 1.27.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
- Updated dependencies [14ed5ae]
  - @moh-sso/ui@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/ui 1.27.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- 14ed5ae: The "new portal version" toast appears once and stays until acted on, with a working Refresh button. A toast with `timeout: 0` now stays until dismissed, a toast's action is shown as a button, and `useToast()` returns the same object on every render.
- Updated dependencies
  - @moh-sso/types@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- Stop the new-version toast from blinking (`14ed5aea`)

## @moh-sso/utils 1.27.1

### Patch Changes

- Automatic patch release of all frontend apps and shared packages.
- Updated dependencies
  - @moh-sso/types@1.27.1

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.0`.

- No direct source changes; this release updates version or dependency metadata.
