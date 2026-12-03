---
"@moh-sso/microfrontend": minor
---

Add extension parcels and instance mounting: `createReactExtensionParcel` gives each extension instance its own React root and providers, `mountExtensionInstance` loads, mounts, updates and unmounts one instance safely against load/mount/unmount races (through single-spa's `mountParcel` in orchestrated mode), and `useMountParcel` exposes the enclosing application's `mountParcel`, which `createReactMicrofrontendLifecycle` now provides.
