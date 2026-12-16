# Digital Timesheets (Health Workforce Portal)

The Timesheet and Clinical Training application signs users in with the portal's
Keycloak and appears in the portal as a launcher tile. Both are created only from
the files in this folder. The portal's startup seed and realm exports no longer
define it, and the dedicated reconcile script and client files are gone: the
portal's own onboarding creates the client.

| File | Use |
| --- | --- |
| [`onboarding-draft.production.json`](onboarding-draft.production.json) | Creates the `digital-timesheets` client through **Admin → Clients → Onboard application → Import a draft**. |
| [`onboarding-draft.test.json`](onboarding-draft.test.json) | Creates the laptop test client `digital-timesheets-test` on a portal deployment with `ENVIRONMENT=test` (realm `moh-test`), on the loopback address. |
| [`production.yaml`](production.yaml) | The launcher tile for `portals.health.go.ug`, as the seed used to register it. Import in **Admin → Systems → Import manifest**. |

Production's realm already has `digital-timesheets`, and onboarding refuses a
client that exists, so the production draft is for a realm that doesn't have it
yet.

## Client contract

The drafts use the portal's **Public web application (PKCE)** profile, which
creates exactly the client the Timesheet team asked for:

| Setting | Production | Laptop test |
| --- | --- | --- |
| Client ID | `digital-timesheets` | `digital-timesheets-test` |
| Name | Health Workforce Portal | Health Workforce Portal (laptop test) |
| Redirect URI, exact | `https://timesheet.health.go.ug/auth/sso` | `http://127.0.0.1:8081/auth/sso` |
| Post-logout URI, exact | `https://timesheet.health.go.ug/login` | `http://127.0.0.1:8081/login` |
| Web origin | `https://timesheet.health.go.ug` | `http://127.0.0.1:8081` |

- **Public client, no secret.** Authorization code with S256 PKCE; implicit
  flow, direct password grants, service accounts and front-channel logout off.
  Logout is RP-initiated with an `id_token_hint` and the post-logout URI.
- **Scopes and claims.** Request `scope=openid profile email`. Only `profile`
  and `email` are default scopes; no `roles` and no `offline_access`, and Full
  scope allowed is off. Mappers put `email` and boolean `email_verified` in
  access and ID tokens, and the stable Keycloak user ID in access-token `sub`.
  Tokens are RS256.
- **Roles stay in the application.** The tokens carry no portal roles; the
  Timesheet application decides who can do what.
- **Validation in the application.** Issuer
  `https://auth.health.go.ug/realms/MoH` (production). The Timesheet server
  must verify the signature against discovery's JWKS, require RS256, check
  issuer, expiry, token type and `azp`, and reject unverified emails. First
  login may link by verified email; later logins use the bound `sub`.

## What used to come from the seed

| Seed value | Now |
| --- | --- |
| System `digital-timesheets` ("Health Workforce Portal", "Digital timesheets and clinical training."), external tile, `launchUrl` `https://timesheet.health.go.ug`, category `workforce`, launcher on, side navigation off, new tab | `production.yaml`. |
| Access role `digital-timesheets_access` | `spec.access.roles`. Import creates the portal's copy of the role; it does not create it in Keycloak. |
| `digital-timesheets_access` permissions `portal:access`, `systems:read`, `systems:launch` | **By hand:** a manifest can't set permissions. On **Admin → RBAC**, give the role these three. |

## Checklist

1. **Client:** if the realm has no `digital-timesheets`, onboard it from
   `onboarding-draft.production.json`, review the URLs, apply, and enable it.
2. **Access role in Keycloak:** **Admin → Clients → `digital-timesheets` →
   Client roles** → add `digital-timesheets_access`. The tile shows only to
   users who hold this role on the client.
3. **Import** `production.yaml`. If the portal still has the seeded tile,
   suspend it first; the import updates it in place. Take it through
   configured → validated → approved → active.
4. **Permissions:** give `digital-timesheets_access` `portal:access`,
   `systems:read` and `systems:launch` on **Admin → RBAC**.
5. **Grant access:** assign `digital-timesheets_access` on
   `digital-timesheets` to users or groups in **Admin → Users**.

## Laptop test realm

Onboard `onboarding-draft.test.json` on a portal running with
`ENVIRONMENT=test` against the `moh-test` realm; loopback HTTP is accepted only
there. Onboarding doesn't create users. For the pilot linking checks, create
these synthetic accounts by hand in `moh-test`, disabled until needed, with
temporary passwords set privately and `UPDATE_PASSWORD` required:

| Username | Email | Email verified |
| --- | --- | --- |
| `timesheets-test-trainee` | `timesheets-test-trainee@example.invalid` | Yes |
| `timesheets-test-supervisor` | `timesheets-test-supervisor@example.invalid` | Yes |
| `timesheets-test-coordinator` | `timesheets-test-coordinator@example.invalid` | Yes |
| `timesheets-test-unverified` | `timesheets-test-unverified@example.invalid` | No |

The unverified account must stay unverified: Keycloak signs it in, and the
Timesheet server must refuse it.
