# Frontend 1.27.0

## @moh-sso/announcements 1.27.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [cd38982]
- Updated dependencies
- Updated dependencies [512912b]
  - @moh-sso/users@1.27.0
  - @moh-sso/rbac@1.27.0
  - @moh-sso/framework@1.28.0
  - @moh-sso/utils@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/audit 1.27.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/clients 1.27.0

### Minor Changes

- cd38982: More actions for administrators:

  - Users: delete a user, resend the onboarding email, send a verification email, and see a user's sessions, ending one or signing them out everywhere.
  - Clients: rotate a confidential client's secret, shown once, and see who is signed in through a client and sign them all out.
  - RBAC: remove a machine client or an application's identity sync with a reason, duplicate an application or a group, and export an application as a manifest.

- Automatic minor release of all frontend apps and shared packages.
- 512912b: Retired applications can be deleted from the RBAC Lifecycle tab, after typing the client ID and a reason, with an opt-in to delete the Keycloak client too. The Clients page can delete a client after typing its client ID, and refuses one the portal still registers as an application.

### Patch Changes

- Updated dependencies [cd38982]
- Updated dependencies
- Updated dependencies [512912b]
  - @moh-sso/rbac@1.27.0
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- Clients: see who is signed in through a client and sign them out (`3cd7cf09`)
- Clients: rotate a confidential client's secret (`2947a6bc`)
- Delete retired applications and Keycloak clients from the admin console (`512912ba`)

## @moh-sso/data-validation 1.27.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/data-visualizer 1.27.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/documents 1.27.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [cd38982]
- Updated dependencies
  - @moh-sso/users@1.27.0
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/e-services 1.27.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/email 1.27.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [cd38982]
- Updated dependencies
- Updated dependencies [512912b]
  - @moh-sso/rbac@1.27.0
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/issue-tracker 1.27.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- bdb5fa5: An issue opens on its own page (`issues/<code>`) without a Back to Issues button: the Issues breadcrumb and the browser's back button return to the list. Breadcrumbs show record codes such as HMIS-7 as written.
- Updated dependencies
  - @moh-sso/data-visualizer@1.27.0
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- Issue tracker: go back with the breadcrumbs instead of a Back button (`bdb5fa58`)

## @moh-sso/rbac 1.27.0

### Minor Changes

- cd38982: More actions for administrators:

  - Users: delete a user, resend the onboarding email, send a verification email, and see a user's sessions, ending one or signing them out everywhere.
  - Clients: rotate a confidential client's secret, shown once, and see who is signed in through a client and sign them all out.
  - RBAC: remove a machine client or an application's identity sync with a reason, duplicate an application or a group, and export an application as a manifest.

- Automatic minor release of all frontend apps and shared packages.
- 512912b: Retired applications can be deleted from the RBAC Lifecycle tab, after typing the client ID and a reason, with an opt-in to delete the Keycloak client too. The Clients page can delete a client after typing its client ID, and refuses one the portal still registers as an application.

### Patch Changes

- Updated dependencies [cd38982]
- Updated dependencies
  - @moh-sso/users@1.27.0
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- RBAC: duplicate a group (`52326f72`)
- RBAC: export an application as a manifest (`3ee25476`)
- RBAC: duplicate an application (`b64b3741`)
- RBAC: remove an application's identity sync (`9d31482f`)
- RBAC: remove a machine client from an application (`6ff57d26`)
- Delete retired applications and Keycloak clients from the admin console (`512912ba`)

## @moh-sso/report-browser 1.27.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/report-scheduler 0.28.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/shell 1.27.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- bdb5fa5: An issue opens on its own page (`issues/<code>`) without a Back to Issues button: the Issues breadcrumb and the browser's back button return to the list. Breadcrumbs show record codes such as HMIS-7 as written.
- Updated dependencies [cd38982]
- Updated dependencies
- Updated dependencies [512912b]
- Updated dependencies [bdb5fa5]
  - @moh-sso/users@1.27.0
  - @moh-sso/clients@1.27.0
  - @moh-sso/rbac@1.27.0
  - @moh-sso/announcements@1.27.0
  - @moh-sso/audit@1.27.0
  - @moh-sso/data-validation@1.27.0
  - @moh-sso/data-visualizer@1.27.0
  - @moh-sso/documents@1.27.0
  - @moh-sso/e-services@1.27.0
  - @moh-sso/email@1.27.0
  - @moh-sso/issue-tracker@1.27.0
  - @moh-sso/report-browser@1.27.0
  - @moh-sso/report-scheduler@0.28.0
  - @moh-sso/surveillance@1.27.0
  - @moh-sso/utilities@1.27.0
  - @moh-sso/api@1.28.0
  - @moh-sso/auth@1.28.0
  - @moh-sso/config@1.28.0
  - @moh-sso/microfrontend@1.28.0
  - @moh-sso/state@1.28.0
  - @moh-sso/types@1.28.0
  - @moh-sso/ui@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- Issue tracker: go back with the breadcrumbs instead of a Back button (`bdb5fa58`)

## @moh-sso/surveillance 1.27.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/documents@1.27.0
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/users 1.27.0

### Minor Changes

- cd38982: More actions for administrators:

  - Users: delete a user, resend the onboarding email, send a verification email, and see a user's sessions, ending one or signing them out everywhere.
  - Clients: rotate a confidential client's secret, shown once, and see who is signed in through a client and sign them all out.
  - RBAC: remove a machine client or an application's identity sync with a reason, duplicate an application or a group, and export an application as a manifest.

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies [cd38982]
- Updated dependencies
- Updated dependencies [512912b]
  - @moh-sso/clients@1.27.0
  - @moh-sso/rbac@1.27.0
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- Users: keep Delete user last in the row menu (`d045e948`)
- Sessions: let administrators see and end a user's sessions (`56a48d7b`)
- Users: resend onboarding and verification emails (`0954e2a7`)
- Users: delete a user from the row menu (`d6ed669f`)

## @moh-sso/utilities 1.27.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/framework@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/api 1.28.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/auth@1.28.0
  - @moh-sso/config@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/auth 1.28.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/api@1.28.0
  - @moh-sso/config@1.28.0
  - @moh-sso/state@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/config 1.28.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/types@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/extensions 1.28.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/framework 1.28.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/api@1.28.0
  - @moh-sso/auth@1.28.0
  - @moh-sso/config@1.28.0
  - @moh-sso/microfrontend@1.28.0
  - @moh-sso/state@1.28.0
  - @moh-sso/types@1.28.0
  - @moh-sso/ui@1.28.0
  - @moh-sso/utils@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/microfrontend 1.28.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/auth@1.28.0
  - @moh-sso/config@1.28.0
  - @moh-sso/extensions@1.28.0
  - @moh-sso/state@1.28.0
  - @moh-sso/ui@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/state 1.28.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/api@1.28.0
  - @moh-sso/auth@1.28.0
  - @moh-sso/types@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/types 1.28.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/ui@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/ui 1.28.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/types@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.

## @moh-sso/utils 1.28.0

### Minor Changes

- Automatic minor release of all frontend apps and shared packages.

### Patch Changes

- Updated dependencies
  - @moh-sso/types@1.28.0

<!-- scoped-source-changes -->
### Source changes

Changes since `frontend/v1.26.1`.

- No direct source changes; this release updates version or dependency metadata.
