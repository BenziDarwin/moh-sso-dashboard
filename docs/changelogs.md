# Changelogs

Each released part of the portal keeps its own changelog. The release tooling writes them; this section publishes them as they are in the repository.

| Changelog | What it covers | How entries are written |
| --- | --- | --- |
| [Backend](../backend/CHANGELOG.md) | The backend API, workers and database migrations (`backend/vX.Y.Z` tags) | `make release-prepare` lists the commits that changed `backend/` since the previous backend tag. Upgrade notes written above the `<!-- scoped-source-changes -->` marker are kept. |
| [Platform core](../backend/core/CHANGELOG.md) | The `backend/core` Go module used by compiled modules (`backend/core/vX.Y.Z` tags) | Written by hand when the module changes. |
| Frontend apps and shared packages | Each app under `frontend/apps` and package under `frontend/packages`, listed in the sidebar | [Changesets](../frontend/docs/versioning.md) added with each change, applied at release time. |

Upgrade notes call out changes operators must act on, such as new settings or changed defaults. Read them before deploying a release.

To write release notes and changelogs, see [Releasing frontend and backend](releasing.md#release-notes-and-changelogs).
