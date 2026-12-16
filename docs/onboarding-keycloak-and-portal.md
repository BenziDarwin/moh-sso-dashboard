# Keycloak or portal: where each onboarding step happens

Onboarding an application changes two separate systems. This page says, for every
step, which one you are changing, where you click, and what a missed step looks
like. It is for portal and identity administrators. The examples use the Partners
Portal ([`infra/applications/partners-portal`](https://github.com/mohuganda/moh-sso-dashboard/tree/main/infra/applications/partners-portal)),
a hosted module with the client ID `partners` and the access role
`partners_portal_access`.

## Two systems, two records

| | **Keycloak** (identity) | **Portal** (registry and RBAC, in the portal database) |
| --- | --- | --- |
| Holds | The OAuth client, its client roles, and which users and groups hold those roles | The application entry, its lifecycle status, its launch and navigation settings, the access roles that let users in, and the permissions mapped to each role |
| Decides | What a user's token says they hold | What the portal shows and allows for what the token says |
| Changed from | Keycloak's own console, **or** portal screens that call Keycloak for you | Portal screens only |

**A user sees an application only when both agree.** Keycloak must put the role in
the user's token, and the portal must list that role as an access role of an
*active*, enabled application. The role has the same name in both places, but they
are **two separate records**: creating one never creates the other.

```mermaid
flowchart LR
  subgraph K[Keycloak]
    C[Client partners] --> R[Client role partners_portal_access]
    R --> U[Granted to user or group]
  end
  subgraph P[Portal database]
    S[Application partners: active, enabled] --> A[Access role partners_portal_access]
  end
  U -- "in the user's token" --> T{Names match?}
  A --> T
  T -- yes --> Tile[Tile and route appear]
```

### Portal screens that change Keycloak

Some portal screens are a front end for Keycloak. They save **nothing** in the
portal database; they call Keycloak's admin API. Knowing which ones avoids
looking for a record in the wrong place.

| Portal screen | Writes to |
| --- | --- |
| **Admin → Clients → Onboard application** | Keycloak: creates or updates the client |
| **Admin → Clients →** a client **→ Client roles** (also on the onboarding result screen) | Keycloak: creates the client role |
| **Admin → Clients →** enable switch | Keycloak: the client's enabled flag |
| **Admin → Users →** a user **→ Roles and access → Application roles** | Keycloak: grants or removes the user's client roles |
| **Admin → Systems → Import manifest** | Portal only |
| **Admin → RBAC →** an application **→ Application lifecycle**, **System Roles**, **Access Roles**, permission matrix | Portal only |

## The full process

Each step is labelled with the system it changes. Steps 1–3 are in Keycloak, 4–6
in the portal, 7 in Keycloak again. **Step 3 is the one most often missed**,
because nothing fails at the time: the application still reaches *active*, and
then nobody sees it.

| # | Step | System changed | Where you click | Done for you? |
| --- | --- | --- | --- | --- |
| 1 | Create the client | **Keycloak** | Admin → Clients → Onboard application | No |
| 2 | Enable the client | **Keycloak** | Admin → Clients, enable switch | No: onboarding leaves it disabled |
| 3 | Create the client role `partners_portal_access` | **Keycloak** | Admin → Clients → `partners` → Client roles | **No.** The manifest import does not do it |
| 4 | Import the manifest | **Portal** | Admin → Systems → Import manifest | Creates the application entry and the portal's copy of `partners_portal_access` as its access role |
| 5 | Review: configured → validated → approved → active | **Portal** | Admin → RBAC → `partners` → Application lifecycle | No |
| 6 | Map permissions to the role (only if needed) | **Portal** | Admin → RBAC → `partners` → System Roles, permission matrix | No |
| 7 | Grant the role to users or groups | **Keycloak** | Admin → Users → user → Roles and access → Application roles | No |
| 8 | User signs in again, tile appears | — | — | — |

### 1. Create the client · Keycloak

**Admin → Clients → Onboard application**, then **Import a draft from another
environment** with the draft for this environment
(`onboarding-draft.production.json`). Review and apply. The portal creates the
client in Keycloak and checks what Keycloak stored. The result screen says
*Provisioned and verified. Client is disabled*.

Leave **Register an external portal launcher entry** off for a hosted module: the
manifest creates the portal entry in step 4.

### 2. Enable the client · Keycloak

**Admin → Clients**, find `partners`, switch it on. Until then Keycloak refuses
sign-ins to it. You can do this after step 3.

### 3. Create the client role · Keycloak

Either right after onboarding, on the result screen, by expanding **Configure
client roles (optional)**, or later from **Admin → Clients → `partners` → Client
roles**:

1. Click **Add role**.
2. **Role name:** `partners_portal_access`, exactly as written in the manifest's
   `spec.access.roles`. A different spelling or case is a different role.
3. **Description:** for example *Opens the Partners Portal*.
4. Save. The role appears in the list.

The screen says *optional* because a client does not need roles to exist. An
application with an access role in its manifest does: **every role in
`spec.access.roles` must be created here.**

In Keycloak's own console the same step is **Clients → `partners` → Roles →
Create role**.

### 4. Import the manifest · Portal

**Admin → Systems → Import manifest**, choose `production.yaml`, **Validate and
preview**, tick the review box, **Import reviewed manifest**. The preview lists
`partners_portal_access` under the access roles and **Local role definitions to
create**. Those are the **portal's** records. The warning *Client roles must exist
in Keycloak* refers to step 3.

### 5. Review the application · Portal

**Admin → RBAC**, select `partners`, and in **Application lifecycle** enter a
reason and click, one step at a time: **Configure → Validate → Approve →
Activate**. An import leaves the application *registered*. Approving and
activating need `rbac:roles:write` as well as `rbac:write`.

Validation checks the portal's records only. It passes even when the Keycloak
role from step 3 is missing.

### 6. Map permissions to the role · Portal (only if needed)

Entry to the application comes from the access role. To open it, the user also
needs `systems:launch`, which every holder of the realm role `user` (the default
for human accounts, see [standard user defaults](standard-user-defaults.md))
already has. Map permissions to `partners_portal_access` on **Admin → RBAC →
`partners` → System Roles** only if:

- Partners users don't hold the `user` realm role: add `portal:access`,
  `systems:read` and `systems:launch`; or
- the module calls protected portal APIs: add the permissions those routes need.

A manifest import never changes role permissions.

### 7. Grant the role · Keycloak

**Admin → Users**, open the user, **Roles and access**, then under **Application
roles** search for *Partners*, expand it, tick `partners_portal_access` and save.
For many users, grant it to a group instead ([RBAC groups](rbac-groups.md)), or in
Keycloak's console under **Users → user → Role mapping** or **Groups → group →
Role mapping**.

Two things about this screen:

- It lists only applications that are **active and enabled** in the portal, with
  the roles the **portal** knows. If Partners isn't listed, finish step 5.
- Saving writes to **Keycloak**. If the Keycloak role from step 3 is missing, the
  save fails with *Unable to update user access* and the role is not granted.

### 8. Check · both

The user signs out and in again: an existing token doesn't gain new roles. The
Partners tile appears and `/apps/extensions/partners` opens. **Admin → RBAC →
Effective Access** for the user shows `partners` among their systems.

## Checking each side

| To check | System | Where |
| --- | --- | --- |
| The client exists, is public, enabled | Keycloak | Admin → Clients → `partners` |
| The client role exists | Keycloak | Admin → Clients → `partners` → Client roles |
| The user holds the role | Keycloak | Admin → Users → user → Roles and access → Application roles |
| The application is active with the access role | Portal | Admin → RBAC → `partners`: lifecycle status and Access Roles |
| The portal resolves access for the user | Portal | Admin → RBAC → Effective Access |

## When the tile doesn't appear

| Symptom | Missing step | System |
| --- | --- | --- |
| Partners isn't in the user's **Application roles** list | 5: the application isn't active | Portal |
| Saving the user's access fails | 3: the client role doesn't exist | Keycloak |
| The role was granted but there's no tile | 8: the user hasn't signed in again | — |
| Still no tile after signing in again, and Effective Access doesn't list `partners` | The Keycloak role and the portal access role are spelled differently | Keycloak or portal |
| Effective Access lists `partners` but there's no tile | 6: the user lacks `systems:launch` | Portal |
| Sign-in to the module fails (*client disabled*, *invalid redirect*) | 2, or the draft's URLs | Keycloak |

## Other kinds of application

- **External application** (opens in a new tab): the same steps, except step 4 is
  either the onboarding option **Register an external portal launcher entry** or
  a manifest with `launch.mode: external`. The application's own roles (for
  example `viewer`, `operator`) are client roles in Keycloak too.
- **Module of an existing system:** no new client. Its roles are client roles of
  the parent system's client, created in step 3 on that client.

## Related

- [Application and system onboarding handbook](platform-onboarding.md)
- [Application manifests](application-manifests.md), including what an import does not do
- [Hosted modules](hosted-modules.md)
- [Partners Portal files and troubleshooting](https://github.com/mohuganda/moh-sso-dashboard/blob/main/infra/applications/partners-portal/README.md)
